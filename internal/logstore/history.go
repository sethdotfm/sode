package logstore

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// Actor is the part of an API actor that History keeps: internal/app's Actor less its request state. The fields and
// their JSON names are the same as there, so an entry reads the same as before.
type Actor struct {
	Kind  string `json:"kind"`
	Name  string `json:"name"`
	Key   string `json:"key,omitempty"`
	Owner string `json:"owner,omitempty"`
	Via   string `json:"via,omitempty"`
	// Assistant: the key was an assistant key (ADR 0016).
	Assistant bool `json:"assistant,omitempty"`
}

// Entry is one History entry: a take, an External or a Protect.
type Entry struct {
	ID     int       `json:"id"`
	Time   time.Time `json:"time"`
	Client string    `json:"client"`
	Actor  *Actor    `json:"actor,omitempty"` // set for an API actor: Client then holds its label, never an address
	// BrowserOf: a take made while stepped in (stepin.go). Client is the stepped-in user; this is the
	// original user, or the address with nobody signed in. Apart from Client so filters match the actor only.
	BrowserOf   string   `json:"browserOf,omitempty"`
	Src         int      `json:"src"`
	SrcName     string   `json:"srcName"`
	Dst         int      `json:"dst"`
	DstName     string   `json:"dstName"`
	Levels      []int    `json:"levels"`
	Prev        [][2]int `json:"prev"` // [UI level, src] before the take, or on dst for a Protect entry; src -1 = nothing routed
	OK          bool     `json:"ok"`
	Err         string   `json:"err,omitempty"`
	Undo        *int     `json:"undo,omitempty"`
	Retry       *int     `json:"retry,omitempty"`
	Failed      []int    `json:"failed,omitempty"`  // levels the router never confirmed or that were not sent
	Now         [][2]int `json:"now,omitempty"`     // [UI level, src] the router reported for Failed levels afterwards (-1 = nothing routed); none = no answer
	Already     []int    `json:"already,omitempty"` // levels that were already on Src (router confirmed, no change)
	Group       string   `json:"group,omitempty"`
	GroupN      int      `json:"groupN,omitempty"`
	Preset      string   `json:"preset,omitempty"`   // name of the preset this take was fired from (browser-supplied, cleaned)
	PresetID    string   `json:"presetId,omitempty"` // its hidden id, for Rights
	Ext         bool     `json:"ext,omitempty"`
	FollowGroup string   `json:"followGroup,omitempty"`
	Follow      *int     `json:"follow,omitempty"` // ext only: ID of the take this seems to follow (External follow)
	Found       bool     `json:"found,omitempty"`  // ext only: changed without a Connected; seen when Sode re-read the router
	Late        []int    `json:"late,omitempty"`   // levels that were in Failed until the router confirmed them after the take gave up
	Unsent      []int    `json:"unsent,omitempty"`
	SendErr     string   `json:"sendErr,omitempty"`
	Cut         bool     `json:"cut,omitempty"` // the router changed under the take, so its Failed levels only got no answer
	// Panel and Instance name the panel page that made the take (panelNames). With a user's key they are the
	// page's own word, which the log marks unverified. PanelID is the panel's id, which a rename leaves, so the
	// Undo cell (panelundo.go) matches by it.
	Panel    string `json:"panel,omitempty"`
	PanelID  string `json:"panelId,omitempty"`
	Instance string `json:"instance,omitempty"`
	// Router is the router UID and RouterTitle its title when the entry was made. They keep
	// the entry readable after a rename or a delete.
	Router      string `json:"router,omitempty"`
	RouterTitle string `json:"routerTitle,omitempty"`
	// Protect: "set" or "clear" for a Protect Sode set or cleared on every level (protect.go); Src is -1. Still is
	// the levels Sode still holds after a failed one.
	Protect string `json:"protect,omitempty"`
	Still   []int  `json:"still,omitempty"`
	// HoldKind and Device: an External Protect entry (protext.go), "protect" or "routerLock" (holdKindWord) and
	// the device that set the hold.
	HoldKind string `json:"holdKind,omitempty"`
	Device   int    `json:"device,omitempty"`
	// A tie take (tietake.go). Tie: this entry is a hop before the last, and it feeds the tie line with this id. The
	// entry of the destination asked for is the last hop, so Src is the real crosspoint on the router of Dst. Its Origin
	// is the typed source. Hops are the hops before the last, upstream first. ViaPrev is the Via chain of each typed
	// level before the take.
	Tie     string     `json:"tie,omitempty"`
	Origin  *TieEnd    `json:"origin,omitempty"`
	Hops    []TieHop   `json:"hops,omitempty"`
	ViaPrev []ViaLevel `json:"viaPrev,omitempty"`
	// Also: an External on the upstream end of a tie line. The destinations downstream that it also changes, as
	// Sode worked them out when it wrote the entry (tievia.go).
	Also []TieAlso `json:"also,omitempty"`
	// AlsoOthers counts the destinations of Also that the hidden visibility of a caller leaves out (apiView.Entry), as
	// `others` in a 409 body. Sode sets it only on the copy that a hidden caller gets.
	AlsoOthers int `json:"alsoOthers,omitempty"`
}

// LogLine is the entry as one line of Sode's own log. off turns 0-based numbers into the router's display numbers.
func (e *Entry) LogLine(off int) string {
	undo := "-"
	if e.Undo != nil {
		undo = fmt.Sprint(*e.Undo)
	}
	retry := "-"
	if e.Retry != nil {
		retry = fmt.Sprint(*e.Retry)
	}
	result := "ok"
	if !e.OK {
		result = e.Err
	}
	group := "-"
	if e.Group != "" {
		group = fmt.Sprintf("%s/%d", e.Group, e.GroupN)
	}
	if e.Ext && e.Protect != "" {
		return fmt.Sprintf("EXT protect=%s kind=%s device=%d dst=%d %q levels=%v found=%t",
			e.Protect, e.HoldKind, e.Device, e.Dst+off, e.DstName, e.Levels, e.Found)
	}
	if e.Ext {
		follow := "-"
		if e.Follow != nil {
			follow = fmt.Sprint(*e.Follow)
		}
		followGroup := "-"
		if e.FollowGroup != "" {
			followGroup = e.FollowGroup
		}
		return fmt.Sprintf("EXT src=%d %q dst=%d %q levels=%v group=%s follow=%s followGroup=%s found=%t",
			e.Src+off, e.SrcName, e.Dst+off, e.DstName, e.Levels, group, follow, followGroup, e.Found)
	}
	client := e.Client
	if e.BrowserOf != "" {
		client += " (browser of " + e.BrowserOf + ")"
	}
	if e.Protect != "" {
		return fmt.Sprintf("PROTECT client=%s protect=%s dst=%d %q levels=%v still=%v undo=%s group=%s result=%q",
			client, e.Protect, e.Dst+off, e.DstName, e.Levels, e.Still, undo, group, result)
	}
	return fmt.Sprintf("TAKE client=%s src=%d %q dst=%d %q levels=%v undo=%s retry=%s group=%s result=%q",
		client, e.Src+off, e.SrcName, e.Dst+off, e.DstName, e.Levels, undo, retry, group, result)
}

// History: append-only JSONL; only line offsets are kept in memory. With no path, entries
// live in memory. mu guards all of it. Append, Update and Clear write the file, so never call them with App.mu held.
type History struct {
	mu   sync.Mutex
	path string
	f    *os.File
	offs []int64 // start of each entry's line, by index: id - base
	size int64
	mem  []Entry
	// oldRouter gives the router of an entry with no router (an older release wrote it). In Sode it is routerUIDOf's
	// answer for a blank UID. That is the one router, or blank with two or more routers, so the entry is on no router.
	// The file keeps the blank.
	oldRouter func() string
	// base is the id of the first entry. Clear moves it past the last id, so an id from before the Clear never names
	// a new entry. OpenHistory reads it from the first line; a restart with an empty file starts at 0 again.
	base int
}

// index is the line of entry id. Caller holds mu.
func (h *History) index(id int) (int, bool) {
	n := len(h.offs)
	if h.f == nil {
		n = len(h.mem)
	}
	i := id - h.base
	return i, i >= 0 && i < n
}

// logFileMode: History, the sent log and the Settings saves log hold names, addresses and settings, so only Sode's user
// reads them.
const logFileMode = 0o600

func OpenHistory(path string) (*History, error) {
	h := &History{}
	if path == "" {
		return h, nil
	}
	// A rewrite cut short by a kill leaves its temp file.
	old, _ := filepath.Glob(path + ".tmp-*")
	for _, p := range old {
		os.Remove(p)
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, logFileMode)
	if err != nil {
		return nil, err
	}
	f.Chmod(logFileMode) // a file an older release made 0644
	r := bufio.NewReader(f)
	var off int64
	for {
		line, err := r.ReadBytes('\n')
		if err == io.EOF {
			if len(line) > 0 { // torn final write: drop it
				log.Printf("history: dropping %d-byte partial last line", len(line))
				if err := f.Truncate(off); err != nil {
					return nil, err
				}
			}
			break
		}
		if err != nil {
			return nil, err
		}
		h.offs = append(h.offs, off)
		off += int64(len(line))
	}
	h.f, h.size, h.path = f, off, path
	if len(h.offs) > 0 {
		if e, err := h.at(0); err == nil && e.ID > 0 {
			h.base = e.ID
		}
	}
	log.Printf("history: %s, %d entries", path, len(h.offs))
	return h, nil
}

// On error e.ID is -1, since the next entry takes the id.
func (h *History) Append(e *Entry) (err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	defer func() {
		if err != nil {
			e.ID = -1
		}
	}()
	if h.f == nil {
		e.ID = h.base + len(h.mem)
		h.mem = append(h.mem, *e)
		return nil
	}
	e.ID = h.base + len(h.offs)
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if _, err := h.f.WriteAt(b, h.size); err != nil {
		return err
	}
	h.offs = append(h.offs, h.size)
	h.size += int64(len(b))
	return nil
}

// Update rewrites the file (temp file, rename) since a line's length changes; rare (late
// confirm), so callers keep it off hot paths (App.lateWorker).
func (h *History) Update(id int, fn func(*Entry)) (Entry, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	i, ok := h.index(id)
	if !ok {
		return Entry{}, false
	}
	if h.f == nil {
		// Copy: entries already handed out share the slices.
		e := h.mem[i].Clone()
		fn(&e)
		e.ID = id
		h.mem[i] = e
		return e, true
	}
	e, err := h.at(i)
	if err != nil {
		log.Printf("history: update %d: %v", id, err)
		return Entry{}, false
	}
	old, _ := json.Marshal(e)
	fn(&e)
	e.ID = id
	b, err := json.Marshal(e)
	if err != nil {
		log.Printf("history: update %d: %v", id, err)
		return e, false
	}
	if string(b) == string(old) {
		return e, true
	}
	b = append(b, '\n')
	if err := h.rewrite(i, b); err != nil {
		log.Printf("history: update %d: %v", id, err)
		return e, false
	}
	return e, true
}

// i is the line index (index). Caller holds mu.
func (h *History) rewrite(i int, line []byte) error {
	start, end := h.offs[i], h.size
	if i+1 < len(h.offs) {
		end = h.offs[i+1]
	}
	tmp, err := os.CreateTemp(filepath.Dir(h.path), filepath.Base(h.path)+".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op after the rename
	_, err = io.Copy(tmp, io.NewSectionReader(h.f, 0, start))
	if err == nil {
		_, err = tmp.Write(line)
	}
	if err == nil {
		_, err = io.Copy(tmp, io.NewSectionReader(h.f, end, h.size-end))
	}
	if err == nil && config.SyncWrites() {
		err = tmp.Sync()
	}
	if err == nil {
		err = os.Rename(tmp.Name(), h.path)
	}
	if err != nil {
		tmp.Close()
		return err
	}
	// tmp is the log now and already open read-write, so no reopen can fail and leave h.f
	// on the replaced file.
	h.f.Close()
	h.f = tmp
	delta := int64(len(line)) - (end - start)
	for j := i + 1; j < len(h.offs); j++ {
		h.offs[j] += delta
	}
	h.size += delta
	return nil
}

// Clone gives e with slices of its own, so a change to one does not change the other.
func (e Entry) Clone() Entry {
	e.Levels = slices.Clone(e.Levels)
	e.Prev = slices.Clone(e.Prev)
	e.Failed = slices.Clone(e.Failed)
	e.Now = slices.Clone(e.Now)
	e.Already = slices.Clone(e.Already)
	e.Late = slices.Clone(e.Late)
	e.Unsent = slices.Clone(e.Unsent)
	e.Hops = slices.Clone(e.Hops)
	e.ViaPrev = slices.Clone(e.ViaPrev)
	e.Also = slices.Clone(e.Also)
	return e
}

// Clear gives the number of entries it cleared. It truncates first, so a file that cannot be written keeps its entries
// here too.
func (h *History) Clear() (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.f != nil {
		if err := h.f.Truncate(0); err != nil {
			return 0, err
		}
	}
	n := max(len(h.mem), len(h.offs))
	h.base += n
	h.mem, h.offs, h.size = nil, nil, 0
	return n, nil
}

// A page that ends inside a group runs to the end of the group, so a confirm's takes come back together.
func (h *History) Page(before, n int) ([]Entry, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	total := len(h.offs)
	if h.f == nil {
		total = len(h.mem)
	}
	total += h.base
	if before < 0 || before > total {
		before = total
	}
	out := []Entry{}
	for id := before - 1; id >= h.base; id-- {
		e, err := h.read(id - h.base)
		if err != nil { // one bad line must not hide all older entries
			log.Printf("history: entry %d skipped: %v", id, err)
			continue
		}
		if len(out) >= n && (e.Group == "" || e.Group != out[len(out)-1].Group) {
			break
		}
		out = append(out, e)
	}
	return out, nil
}

// SetOldRouter sets the function that gives the router of an entry with no router. Page and Get call it under the
// lock of h, so fn must not call h.
func (h *History) SetOldRouter(fn func() string) {
	if h == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	h.oldRouter = fn
}

func (h *History) Get(id int) (Entry, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	i, ok := h.index(id)
	if !ok {
		return Entry{}, false
	}
	e, err := h.read(i)
	if err != nil {
		return Entry{}, false
	}
	e.ID = id
	return e, true
}

// Len is the number of entries since the last Clear.
func (h *History) Len() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.f == nil {
		return len(h.mem)
	}
	return len(h.offs)
}

// read is at with the router of an older entry filled (oldRouter). Caller holds mu.
func (h *History) read(i int) (Entry, error) {
	e, err := h.at(i)
	if e.Router == "" && h.oldRouter != nil {
		e.Router = h.oldRouter()
	}
	return e, err
}

// i is the line index (index). Caller holds mu.
func (h *History) at(i int) (Entry, error) {
	if h.f == nil {
		return h.mem[i], nil
	}
	end := h.size
	if i+1 < len(h.offs) {
		end = h.offs[i+1]
	}
	buf := make([]byte, end-h.offs[i])
	if _, err := h.f.ReadAt(buf, h.offs[i]); err != nil {
		return Entry{}, err
	}
	var e Entry
	if err := json.Unmarshal(buf, &e); err != nil {
		return Entry{}, fmt.Errorf("history entry %d: %w", i+h.base, err)
	}
	return e, nil
}

package logstore

import (
	"encoding/json"
	"fmt"
	"slices"
	"time"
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
	Unread      []int    `json:"unread,omitempty"` // levels whose Prev is the last source that Sode heard: the router did not answer the check before take
	SendErr     string   `json:"sendErr,omitempty"`
	Cut         bool     `json:"cut,omitempty"` // the router changed under the take, so its Failed levels only got no answer
	// Panel and Instance name the panel page that made the take (panelNames). With a user's key they are the
	// page's own word, which the log marks unverified. PanelID is the panel's id, which a rename leaves, so the
	// Undo cell (panelundo.go) matches by it.
	Panel    string `json:"panel,omitempty"`
	PanelID  string `json:"panelId,omitempty"`
	Instance string `json:"instance,omitempty"`
	// InstanceID is the random ID of the page that made the take (panelundo.go). Whoever reads one can undo the takes of
	// that page, so it has no JSON name here, and nothing that Sode sends has it. Only the file has it (fileEntry).
	InstanceID string `json:"-"`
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
	// Who is the same for two entries whose hidden Client and BrowserOf are the same. Sode sets it only on the copy that
	// a page gets with an address taken out (internal/app/historyaddr.go), never in the file.
	Who string `json:"who,omitempty"`
}

// fileEntry is an Entry as the History file has it.
type fileEntry struct {
	Entry
	InstanceID string `json:"instanceId,omitempty"`
}

func marshalFile(e Entry) ([]byte, error) { return json.Marshal(fileEntry{e, e.InstanceID}) }

func unmarshalFile(b []byte) (Entry, error) {
	var f fileEntry
	err := json.Unmarshal(b, &f)
	f.Entry.InstanceID = f.InstanceID
	return f.Entry, err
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
		if e.Src < 0 {
			return fmt.Sprintf("EXT src=nothing dst=%d %q levels=%v group=%s follow=%s followGroup=%s found=%t",
				e.Dst+off, e.DstName, e.Levels, group, follow, followGroup, e.Found)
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

// Clone gives e with slices of its own, so a change to one does not change the other.
func (e Entry) Clone() Entry {
	e.Levels = slices.Clone(e.Levels)
	e.Prev = slices.Clone(e.Prev)
	e.Failed = slices.Clone(e.Failed)
	e.Now = slices.Clone(e.Now)
	e.Already = slices.Clone(e.Already)
	e.Late = slices.Clone(e.Late)
	e.Unsent = slices.Clone(e.Unsent)
	e.Unread = slices.Clone(e.Unread)
	e.Hops = slices.Clone(e.Hops)
	e.ViaPrev = slices.Clone(e.ViaPrev)
	e.Also = slices.Clone(e.Also)
	return e
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// watch reads Sode and not the routers. Sode already has a link to each router, and its Communication Log has each
// drop, also one between two reads. A second client on a router would add load and would not see how Sode's link does.

const (
	pollEvery   = 10 * time.Second
	reportEvery = time.Minute
	// A Late result comes some seconds after its take, so each read of History goes back this far.
	lateWithin = 2 * time.Minute
	slowAckMs  = 300 // as the Router uptime graph (internal/logstore, uptime.go)
	pageRows   = 500
	keepDrops  = 50
	keepPoints = 240
)

// reader has one method, and it can only send GET. Keep it so: TestWatchIsReadOnly holds the rule.
type reader struct {
	base, key string
	hc        *http.Client
}

// get gives the time of Sode's own clock, which the rows of its log have too.
func (r *reader) get(path string, q url.Values, into any) (time.Time, error) {
	req, err := http.NewRequest(http.MethodGet, r.base+"/api/v1"+path+"?"+q.Encode(), nil)
	if err != nil {
		return time.Time{}, err
	}
	if r.key != "" {
		req.Header.Set("Authorization", "Bearer "+r.key)
	}
	res, err := r.hc.Do(req)
	if err != nil {
		return time.Time{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		var e struct {
			Error struct{ Code, Message string }
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&e)
		return time.Time{}, errors.New(strings.TrimSpace(fmt.Sprintf("GET %s: %s %s %s", path, res.Status, e.Error.Code, e.Error.Message)))
	}
	if err := json.NewDecoder(res.Body).Decode(into); err != nil {
		return time.Time{}, fmt.Errorf("GET %s: %w", path, err)
	}
	at, err := http.ParseTime(res.Header.Get("Date"))
	if err != nil {
		at = time.Now()
	}
	return at, nil
}

type statusBody struct {
	State   string `json:"state"`
	Routers []struct {
		UID    string `json:"uid"`
		Prefix string `json:"prefix"`
		Title  string `json:"title"`
		Router string `json:"router"`
	} `json:"routers"`
	Version string  `json:"version"`
	Uptime  int64   `json:"uptimeSeconds"`
	Live    *uint64 `json:"memoryLiveBytes"` // nil from a Sode that does not give it
	Held    uint64  `json:"memoryHeldBytes"`
	Log     int64   `json:"logBytes"`
	Lost    int64   `json:"logLost"`
}

type page[T any] struct {
	Entries []T   `json:"entries"`
	More    bool  `json:"more"`
	Total   int64 `json:"total"`
}

type routerSum struct {
	name, link            string
	downAt                time.Time // zero while the link is up
	restarted             bool      // the link is down since Sode started, and not after a drop
	drops, silent, backUp int
	down                  time.Duration
	messages, bad, slow   int
	worst                 float64
	takes                 int
	late, failed          map[int]bool // entry ids; a Late result takes the entry out of failed
}

type drop struct {
	at     time.Time
	router *routerSum
	why    string
	back   time.Time
}

// point is one line of the memory table.
type point struct {
	at         time.Time
	live, held uint64
	rows, size int64
	drops      int
}

type watcher struct {
	r     *reader
	every time.Duration
	limit time.Duration
	note  func(format string, args ...any) // the progress lines

	version    string
	start, now time.Time // Sode's clock
	early      bool
	lastSeq    int64
	lastID     int
	entriesAt  time.Time
	uptime     int64
	restarts   int
	changed    int // router changes in Settings
	apiReads   int
	lost       int64
	noMemory   bool
	reads      int
	readErrs   int
	readErr    error
	routers    []*routerSum
	byUID      map[string]*routerSum
	drops      []*drop
	dropCount  int
	points     []point
	newest     point // of the last good read, also when points has no room for it
	stride     int   // each point stands for this many reads
}

func runWatch(args []string, out, errOut io.Writer) int {
	var base, keyFile, report string
	var limit time.Duration
	fs := newFlags("watch", errOut)
	fs.StringVar(&base, "sode", "", "the address of Sode, http:// or https://")
	fs.DurationVar(&limit, "for", 0, "how long to watch, for example 30m or 72h")
	fs.StringVar(&keyFile, "key-file", "", "a file with the API key in its first line")
	fs.StringVar(&report, "report", "", "a new file for the report")
	if fs.Parse(args) != nil {
		return exitStop
	}
	u, err := url.Parse(base)
	switch {
	case fs.NArg() > 0:
		return stopf(errOut, "%q is not a flag.", fs.Arg(0))
	case err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https"):
		return stopf(errOut, "Give the address of Sode as -sode http://<address>.")
	case u.User != nil || u.RawQuery != "" || u.Fragment != "":
		return stopf(errOut, "The address of Sode must have no user, key or query.")
	case limit <= 0:
		return stopf(errOut, "Give the time with -for, for example -for 8h.")
	}
	key := os.Getenv("SODE_KEY")
	if keyFile != "" {
		b, err := os.ReadFile(keyFile)
		if err != nil {
			return stopf(errOut, "The key file: %v", err)
		}
		key, _, _ = strings.Cut(strings.TrimSpace(string(b)), "\n")
	}
	if key = strings.TrimSpace(key); strings.ContainsFunc(key, func(c rune) bool { return c <= ' ' || c > '~' }) {
		return stopf(errOut, "The API key has a character that no key has.") // net/http would print the key in its error
	}
	save := func(string) error { return nil }
	if report != "" {
		f, err := os.OpenFile(report, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return stopf(errOut, "The report file: %v", err)
		}
		f.Close()
		save = func(text string) error { return os.WriteFile(report, []byte(text), 0o600) }
	}
	w := newWatcher(strings.TrimRight(u.String(), "/"), key, limit)
	w.note = func(format string, args ...any) { fmt.Fprintf(errOut, format+"\n", args...) }
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	context.AfterFunc(ctx, stop) // a second Ctrl+C ends the check at once
	if err := w.run(ctx, save); err != nil {
		if report != "" {
			os.Remove(report) // it is empty
		}
		return stopf(errOut, "The check did not start: %v", err)
	}
	text := w.report()
	fmt.Fprint(out, text)
	if err := save(text); err != nil {
		return stopf(errOut, "The report file: %v", err)
	}
	return exitOK
}

func newWatcher(base, key string, limit time.Duration) *watcher {
	hc := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &watcher{r: &reader{base, key, hc}, every: pollEvery, limit: limit, note: func(string, ...any) {}, byUID: map[string]*routerSum{}, stride: 1}
}

// run watches until the limit or the end of ctx. It gives an error only when the first read fails.
func (w *watcher) run(ctx context.Context, save func(string) error) error {
	if err := w.begin(); err != nil {
		return err
	}
	w.note("Watching %s (%s) for %v. Press Ctrl+C to stop early and get the report.", w.r.base, w.version, w.limit)
	end := time.NewTimer(w.limit)
	defer end.Stop()
	tick := time.NewTicker(w.every)
	defer tick.Stop()
	saved := time.Now()
	for {
		select {
		case <-ctx.Done():
			w.early = true
			w.poll()
			return nil
		case <-end.C:
			w.poll()
			return nil
		case <-tick.C:
			w.poll()
		}
		if time.Since(saved) >= reportEvery {
			saved = time.Now()
			if err := save(w.report()); err != nil {
				w.note("The report file: %v", err)
			}
		}
	}
}

// begin finds the newest row and the newest entry. All that comes after them counts.
func (w *watcher) begin() error {
	w.lastSeq, w.lastID = -1, -1
	one := url.Values{"n": {"1"}}
	var rows page[logstore.Sent]
	if _, err := w.r.get("/log", url.Values{"n": {strconv.Itoa(pageRows)}}, &rows); err != nil {
		return err
	}
	for _, e := range rows.Entries {
		w.lastSeq = max(w.lastSeq, seqOf(e))
	}
	var entries page[logstore.Entry]
	if _, err := w.r.get("/history", one, &entries); err != nil {
		return err
	}
	for _, e := range entries.Entries {
		w.lastID = max(w.lastID, e.ID)
	}
	at, err := w.status(rows.Total)
	if err != nil {
		return err
	}
	w.start, w.entriesAt = at, at
	return nil
}

// seqOf is -1 for a Settings saves row: its seq is that of the row that came next.
func seqOf(e logstore.Sent) int64 {
	if e.Save != nil {
		return -1
	}
	return e.Seq
}

func (w *watcher) poll() {
	w.reads++
	if err := w.readAll(); err != nil {
		w.readErrs++
		if w.readErr == nil || w.readErr.Error() != err.Error() {
			w.note("%s  a read failed: %v", time.Now().Format(time.TimeOnly), err)
		}
		w.readErr = err
	}
}

func (w *watcher) readAll() error {
	total, err := w.log()
	if err != nil {
		return err
	}
	if err := w.history(); err != nil {
		return err
	}
	_, err = w.status(total)
	return err
}

func (w *watcher) status(rows int64) (time.Time, error) {
	var s statusBody
	at, err := w.r.get("/status", nil, &s)
	if err != nil {
		return at, err
	}
	if s.Uptime < w.uptime {
		w.restarts++
		w.note("%s  Sode started again", at.Local().Format(time.TimeOnly))
	}
	w.now, w.version, w.uptime, w.lost = at, s.Version, s.Uptime, s.Lost
	for _, r := range s.Routers {
		k := w.router(r.UID)
		k.name = strings.TrimSpace(r.Prefix + " " + r.Title)
		if k.link == "" && r.Router != string(swp08.StateUp) {
			k.downAt, k.restarted = at, true
		}
		k.link = r.Router
	}
	p := point{at: at, held: s.Held, rows: rows, size: s.Log, drops: w.dropCount}
	if w.noMemory = s.Live == nil; !w.noMemory {
		p.live = *s.Live
	}
	w.add(p)
	return at, nil
}

// add keeps at most keepPoints points for a watch of any length: when they are full, every second one goes.
func (w *watcher) add(p point) {
	w.newest = p
	if w.reads%w.stride != 0 {
		return
	}
	w.points = append(w.points, p)
	if len(w.points) < keepPoints {
		return
	}
	half := w.points[:0]
	for i := 0; i < len(w.points); i += 2 {
		half = append(half, w.points[i])
	}
	w.points = half
	w.stride *= 2
}

func (w *watcher) router(uid string) *routerSum {
	k := w.byUID[uid]
	if k == nil {
		k = &routerSum{name: uid, late: map[int]bool{}, failed: map[int]bool{}}
		w.byUID[uid] = k
		w.routers = append(w.routers, k)
	}
	return k
}

// log counts the rows since the last read, oldest first, and gives how many rows the log has.
func (w *watcher) log() (int64, error) {
	var rows []logstore.Sent
	var total int64
	last, before := w.lastSeq, int64(-1)
	for {
		var p page[logstore.Sent]
		q := url.Values{"n": {strconv.Itoa(pageRows)}, "before": {strconv.FormatInt(before, 10)}}
		if _, err := w.r.get("/log", q, &p); err != nil {
			return 0, err
		}
		own := slices.DeleteFunc(p.Entries, func(e logstore.Sent) bool { return seqOf(e) < 0 })
		if before < 0 {
			total = p.Total
			if len(own) > 0 && own[0].Seq < last {
				last = -1 // a log in memory starts again with Sode
			}
		}
		for _, e := range own {
			if e.Seq > last {
				rows = append(rows, e)
			}
		}
		if len(own) == 0 || !p.More || own[len(own)-1].Seq <= last+1 {
			break
		}
		before = own[len(own)-1].Seq
	}
	slices.Reverse(rows)
	for _, e := range rows {
		w.row(e)
		last = e.Seq
	}
	w.lastSeq = last
	return total, nil
}

func (w *watcher) row(e logstore.Sent) {
	switch {
	case e.Kind == "server" && e.Result == "start":
		for _, k := range w.routers {
			k.downAt, k.restarted = e.Time, true
		}
	case e.Kind == "link" && e.Result == "changed":
		w.changed++
	case e.Kind == "link" && e.Router != "":
		w.linkRow(w.router(e.Router), e)
	case e.Kind == "api" && e.Why == "read":
		w.apiReads++
	case e.Cmd >= 0 && e.Router != "":
		k := w.router(e.Router)
		k.messages++
		if e.Result != swp08.TxAck || e.Tries > 1 {
			k.bad++
		}
		if e.AckMs > slowAckMs {
			k.slow++
		}
		k.worst = max(k.worst, e.AckMs)
	}
}

// linkRow: an outage can have more than one down row, since Sode writes one more when the reason changes.
func (w *watcher) linkRow(k *routerSum, e logstore.Sent) {
	up := e.Result == logstore.StateUp
	switch {
	case up && !k.downAt.IsZero():
		k.down += e.Time.Sub(k.downAt)
		k.downAt = time.Time{}
		if !k.restarted {
			k.backUp++
			for _, d := range slices.Backward(w.drops) {
				if d.router == k {
					d.back = e.Time
					break
				}
			}
			w.note("%s  %s: up again", e.Time.Local().Format(time.TimeOnly), k.name)
		}
		k.restarted = false
	case !up && k.link == "": // a router that somebody added now, and it was never up
		k.downAt, k.restarted = e.Time, true
	case !up && k.downAt.IsZero():
		k.downAt = e.Time
		k.drops++
		w.dropCount++
		if e.Err == swp08.ErrSilent.Error() {
			k.silent++
		}
		w.drops = append(w.drops, &drop{at: e.Time, router: k, why: e.Err})
		if len(w.drops) > keepDrops {
			w.drops = w.drops[1:]
		}
		w.note("%s  %s: down: %s", e.Time.Local().Format(time.TimeOnly), k.name, e.Err)
	}
}

// history counts the takes since the start, and reads those of the last minutes again, since a Result can come Late.
func (w *watcher) history() error {
	var entries []logstore.Entry
	var at time.Time
	first, before := w.lastID, -1
	since := w.entriesAt.Add(-lateWithin)
	for {
		var p page[logstore.Entry]
		q := url.Values{"n": {strconv.Itoa(pageRows)}, "before": {strconv.Itoa(before)}}
		t, err := w.r.get("/history", q, &p)
		if err != nil {
			return err
		}
		if before < 0 {
			at = t
			if len(p.Entries) == 0 || p.Entries[0].ID < first {
				first = -1 // a cleared History, or one in memory after a start
			}
		}
		entries = append(entries, p.Entries...)
		n := len(p.Entries)
		if n == 0 || !p.More || (p.Entries[n-1].ID <= first && p.Entries[n-1].Time.Before(since)) {
			break
		}
		before = p.Entries[n-1].ID
	}
	newest := first
	for _, e := range entries {
		if e.Ext || e.Protect != "" || e.Router == "" || e.Time.Before(w.start) {
			continue
		}
		k := w.router(e.Router)
		if e.ID > first {
			k.takes++
			newest = max(newest, e.ID)
		}
		if len(e.Late) > 0 {
			k.late[e.ID] = true
		}
		if e.OK {
			delete(k.failed, e.ID)
		} else {
			k.failed[e.ID] = true
		}
	}
	w.lastID, w.entriesAt = newest, at
	return nil
}

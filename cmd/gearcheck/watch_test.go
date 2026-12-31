package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/app"
	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
	"github.com/sethdotfm/sode/web"
)

// answers is a Sode that says what the test sets.
type answers struct {
	mu      sync.Mutex
	status  map[string]any
	rows    []logstore.Sent // oldest first
	entries []logstore.Entry
	fail    bool
	auth    string
}

func (a *answers) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.auth = r.Header.Get("Authorization")
	if a.fail {
		rw.WriteHeader(http.StatusForbidden)
		fmt.Fprint(rw, `{"error":{"code":"scope","message":"no scope log"}}`)
		return
	}
	var v any = a.status
	switch r.URL.Path {
	case "/api/v1/log":
		es := slices.Clone(a.rows)
		slices.Reverse(es)
		v = map[string]any{"entries": es, "total": len(es)}
	case "/api/v1/history":
		es := slices.Clone(a.entries)
		slices.Reverse(es)
		v = map[string]any{"entries": es}
	}
	json.NewEncoder(rw).Encode(v)
}

func status(uptime int, links ...string) map[string]any {
	var rs []map[string]any
	for i, l := range links {
		rs = append(rs, map[string]any{"uid": fmt.Sprintf("u%d", i), "prefix": string(rune('A' + i)), "title": "Router", "router": l})
	}
	return map[string]any{"routers": rs, "version": "Test 1", "uptimeSeconds": uptime, "memoryLiveBytes": 5_000_000, "memoryHeldBytes": 20_000_000, "logBytes": 1_000_000, "logLost": 0}
}

func startWatch(t *testing.T, a *answers) *watcher {
	t.Helper()
	srv := httptest.NewServer(a)
	t.Cleanup(srv.Close)
	w := newWatcher(srv.URL, "", time.Hour)
	if err := w.begin(); err != nil {
		t.Fatal(err)
	}
	return w
}

func has(t *testing.T, text string, lines ...string) {
	t.Helper()
	flat := regexp.MustCompile(` +`).ReplaceAllString(text, " ")
	for _, l := range lines {
		if !strings.Contains(flat, l) {
			t.Errorf("the report has no %q", l)
		}
	}
	if t.Failed() {
		t.Log(text)
	}
}

// Drops are counted from the log, so one between two reads counts too. A row before the start does not.
func TestWatchCountsDropsLateAndRestarts(t *testing.T) {
	now := time.Now()
	link := func(seq int64, router, result, why string, at time.Duration) logstore.Sent {
		return logstore.Sent{Seq: seq, Time: now.Add(at), Kind: "link", Cmd: -1, Router: router, Result: result, Err: why}
	}
	msg := func(seq int64, router, result string, tries int, ms float64) logstore.Sent {
		return logstore.Sent{Seq: seq, Time: now, Kind: "connect", Cmd: 0x82, Router: router, Result: result, Tries: tries, AckMs: ms}
	}
	a := &answers{status: status(100, "up", "up"), rows: []logstore.Sent{link(1, "u0", "down", "old", -time.Hour), link(2, "u0", "up", "", -time.Hour)},
		entries: []logstore.Entry{{ID: 4, Time: now.Add(-time.Hour), Router: "u0"}}}
	w := startWatch(t, a)
	w.poll()

	a.mu.Lock()
	a.rows = append(a.rows,
		msg(3, "u0", "ack", 1, 12), msg(4, "u0", "noack", 3, 0), msg(5, "u1", "ack", 1, 850),
		link(6, "u0", "down", swp08.ErrSilent.Error(), time.Second), link(7, "u0", "down", "connection refused", 2*time.Second), link(8, "u0", "up", "", 4*time.Second),
		logstore.Sent{Seq: 9, Time: now, Kind: "settings", Cmd: -1, Save: &logstore.SettingsSave{}})
	a.entries = append(a.entries, logstore.Entry{ID: 5, Time: now.Add(time.Second), Router: "u1", Failed: []int{1}})
	a.mu.Unlock()
	w.poll()
	w.poll() // the same rows again do not count two times
	has(t, w.report(), "A Router up 1 1 1 3s", "B Router up 0 0 0 0s", "A Router 2 1 0 12 ms 0 0 0", "B Router 1 0 1 850 ms 1 0 1",
		"A Router 3s "+swp08.ErrSilent.Error(), "A Router: drops for no reply: 1.")

	// The failed take is Late, and Sode starts again. Its link comes up, and that is no reconnect of the router.
	a.mu.Lock()
	a.entries[1].OK, a.entries[1].Failed, a.entries[1].Late = true, nil, []int{1}
	a.status = status(3, "up", "up")
	a.rows = append(a.rows, logstore.Sent{Seq: 9, Time: now.Add(5 * time.Second), Kind: "server", Cmd: -1, Result: "start"},
		link(10, "u0", "up", "", 6*time.Second), link(11, "u1", "up", "", 6*time.Second))
	a.mu.Unlock()
	w.poll()
	has(t, w.report(), "starts in this check: 1", "A Router up 1 1 1 4s", "B Router up 0 0 0 1s", "B Router 1 0 1 850 ms 1 1 0")
}

func TestWatchOfAQuietSodeHasNothingToSay(t *testing.T) {
	w := startWatch(t, &answers{status: status(100, "up")})
	w.poll()
	has(t, w.report(), "- Nothing. No link dropped", "5.0 MB 20.0 MB 0 1.0 MB 0")
}

// A Sode that cannot be read for a time does not end the check, and the report says so.
func TestWatchGoesOnAfterAFailedRead(t *testing.T) {
	a := &answers{status: status(100, "up")}
	w := startWatch(t, a)
	a.mu.Lock()
	a.fail = true
	a.mu.Unlock()
	w.poll()
	a.mu.Lock()
	a.fail = false
	a.mu.Unlock()
	w.poll()
	has(t, w.report(), "Reads of Sode that failed: 1 of 2", "no scope log")
}

func TestWatchKeepsFewPoints(t *testing.T) {
	w := newWatcher("", "", time.Hour)
	for i := range 100_000 {
		w.reads = i
		w.add(point{rows: int64(i)})
	}
	if len(w.points) >= keepPoints || w.newest.rows != 99_999 {
		t.Errorf("%d points, newest %d", len(w.points), w.newest.rows)
	}
	if p := pick(w.points, memoryLines); len(p) != memoryLines || p[0].rows != 0 {
		t.Errorf("picked %v", p)
	}
}

// The key comes from the environment or a file, and nothing prints it.
func TestWatchNeverPrintsTheKey(t *testing.T) {
	const key = "sode_invented-key-for-this-test"
	a := &answers{status: status(100, "up")}
	srv := httptest.NewServer(a)
	defer srv.Close()
	file := filepath.Join(t.TempDir(), "key")
	report := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(file, []byte(key+"\nmore\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (int, string) {
		var out bytes.Buffer
		return runWatch(append([]string{"-sode", srv.URL, "-for", "1ms"}, args...), &out, &out), out.String()
	}
	code, out := run("-key-file", file, "-report", report)
	saved, _ := os.ReadFile(report)
	if code != exitOK || a.auth != "Bearer "+key || !strings.Contains(string(saved), "ROUTER LINKS") || strings.Contains(out+string(saved), key) {
		t.Errorf("file: exit %d, header %q\n%s", code, a.auth, out)
	}
	if code, _ := run("-report", report); code != exitStop {
		t.Errorf("it wrote over a report, exit %d", code)
	}
	t.Setenv("SODE_KEY", key)
	a.fail = true
	if code, out := run(); code != exitStop || a.auth != "Bearer "+key || strings.Contains(out, key) || !strings.Contains(out, "no scope log") {
		t.Errorf("environment: exit %d, header %q\n%s", code, a.auth, out)
	}
	t.Setenv("SODE_KEY", key+"\x01")
	if code, out := run(); code != exitStop || strings.Contains(out, key) {
		t.Errorf("a bad key: exit %d\n%s", code, out)
	}
}

func TestWatchNeedsAnAddressAndATime(t *testing.T) {
	for _, args := range [][]string{{}, {"-for", "1m"}, {"-sode", "http://127.0.0.1:9"}, {"-sode", "127.0.0.1:9", "-for", "1m"}, {"-sode", "http://a:b@127.0.0.1:9", "-for", "1m"}} {
		if code := runWatch(args, io.Discard, io.Discard); code != exitStop {
			t.Errorf("%q: exit %d", args, code)
		}
	}
}

// tap sits between Sode and a simulator. It keeps what Sode sends and can cut the link.
type tap struct {
	addr, sim string
	mu        sync.Mutex
	sent      [][]byte
	conns     []net.Conn
}

func newTap(t *testing.T, sim string) *tap {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p := &tap{addr: ln.Addr().String(), sim: sim}
	t.Cleanup(func() { ln.Close(); p.cut() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			s, err := net.Dial("tcp", sim)
			if err != nil {
				c.Close()
				continue
			}
			p.mu.Lock()
			p.conns = append(p.conns, c, s)
			p.mu.Unlock()
			go func() { io.Copy(c, s); c.Close() }()
			go func() { io.Copy(io.MultiWriter(s, &tapWriter{p: p}), c); s.Close() }()
		}
	}()
	return p
}

type tapWriter struct {
	p   *tap
	dec swp08.Decoder
}

func (w *tapWriter) Write(b []byte) (int, error) {
	w.p.mu.Lock()
	defer w.p.mu.Unlock()
	w.dec.Feed(b, func(f swp08.Frame) {
		if f.Kind == swp08.KindMsg {
			w.p.sent = append(w.p.sent, f.Msg)
		}
	})
	return len(b), nil
}

func (p *tap) cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range p.conns {
		c.Close()
	}
	p.conns = nil
}

func (p *tap) kinds() map[string]int {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := map[string]int{}
	for _, m := range p.sent {
		out[swp08.DescribeTx(m).Kind]++
	}
	return out
}

func startSim(t *testing.T, bin string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	_, port, _ := net.SplitHostPort(addr)
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "SIM_PORT="+port, "SIM_SOURCES=20", "SIM_DESTS=20", "SIM_LEVELS=2")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	waitFor(t, "the simulator", func() bool {
		c, err := net.Dial("tcp", addr)
		if err == nil {
			c.Close()
		}
		return err == nil
	})
	return addr
}

func waitFor(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); !ok(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%s: not in 20 s", what)
		}
	}
}

// A real Sode with two simulators. The caller is allowed to take, Protect and undo, so it is the check that holds back
// and not the scopes.
func TestWatchIsReadOnly(t *testing.T) {
	if testing.Short() {
		t.Skip("slow: it builds the simulator and waits for a reconnect")
	}
	dir := t.TempDir()
	bin := filepath.Join(dir, "swp08sim")
	if out, err := exec.Command("go", "build", "-o", bin, "github.com/sethdotfm/sode/cmd/swp08sim").CombinedOutput(); err != nil {
		t.Fatalf("build swp08sim: %v\n%s", err, out)
	}
	taps := []*tap{newTap(t, startSim(t, bin)), newTap(t, startSim(t, bin))}

	c := config.Defaults()
	r := c.DefaultRouter()
	r.UID, r.Prefix, r.Title, r.Address, r.Levels = "a1a1a1a1", "A", "Main", taps[0].addr, 2
	b := r
	b.UID, b.Prefix, b.Title, b.Address = "b2b2b2b2", "B", "Annex", taps[1].addr
	c.Routers = []config.Router{r, b}
	config.UseTestCosts()
	pin, err := config.HashPin("482913")
	if err != nil {
		t.Fatal(err)
	}
	c.Users = []config.User{{ID: "u-chief", Name: "Chief", Pin: pin, Len: 6, Role: config.RoleAdministrator}}
	c.API.GuestEnabled = true
	c.GuestAPIScopes = []string{config.ScopeStatus, config.ScopeLog, config.ScopeHistory, config.ScopeTake, config.ScopeProtect, config.ScopePresets}
	c.Normalize()
	path := filepath.Join(dir, "config.yaml")
	if err := config.Save(path, c); err != nil {
		t.Fatal(err)
	}
	c, _, err = config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	hist, err := logstore.OpenHistory(filepath.Join(dir, "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	sent, err := logstore.OpenSentLog(filepath.Join(dir, "sent.jsonl"), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	a, err := app.New(c, path, hist, sent, false)
	if err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	ran := make(chan struct{})
	go func() { a.Run(ctx); close(ran) }()
	defer func() { stop(); <-ran }()

	var mu sync.Mutex
	asked := map[string]int{}
	sode := a.Handler(web.FS)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		asked[r.Method+" "+r.URL.Path]++
		mu.Unlock()
		sode.ServeHTTP(w, r)
	}))
	defer srv.Close()
	healthy := func() bool {
		rec := httptest.NewRecorder()
		sode.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
		return rec.Code == http.StatusOK
	}
	waitFor(t, "both links", healthy)
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	w := newWatcher(srv.URL, "", time.Hour)
	w.every = 100 * time.Millisecond
	wctx, early := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- w.run(wctx, func(string) error { return nil }) }()
	waitFor(t, "some reads", func() bool {
		if len(done) > 0 {
			t.Fatal(<-done)
		}
		mu.Lock()
		defer mu.Unlock()
		return asked["GET /api/v1/log"] > 3
	})
	taps[1].cut()
	waitFor(t, "the drop", func() bool { return !healthy() })
	waitFor(t, "the reconnect", healthy)
	early()
	if err := <-done; err != nil {
		t.Fatal(err)
	}

	has(t, w.report(), "stopped early", "A Main up 0 0 0", "B Annex up 1 0 1", "B Annex: drops of the link: 1.", "It sent nothing to a router.")
	if strings.Contains(w.report(), "not given") {
		t.Error("no memory in the report")
	}
	mu.Lock()
	defer mu.Unlock()
	for q := range asked {
		if !slices.Contains([]string{"GET /api/v1/status", "GET /api/v1/log", "GET /api/v1/history"}, q) {
			t.Errorf("it asked %s", q)
		}
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(before, after) {
		t.Error("the settings file changed")
	}
	if n := hist.Len(); n != 0 {
		t.Errorf("History has %d entries", n)
	}
	// Sode itself reads names, routes and Protects. Nothing else goes out.
	for i, p := range taps {
		for k := range p.kinds() {
			if !slices.Contains([]string{"interrogate", "tallyDump", "protectDump", "srcNames", "dstNames"}, k) {
				t.Errorf("router %d got %s", i, k)
			}
		}
	}

	// The other command, on a simulator: only an ACK comes back, as from the Ultrix.
	p := newTap(t, taps[0].sim)
	var out bytes.Buffer
	code := runConnect([]string{"-router", p.addr, "-dst", "3", "-level", "0"}, strings.NewReader("read\nconnect\n"), true, &out, &out)
	if code != exitOK || p.kinds()["connect"] != 1 {
		t.Errorf("exit %d, the simulator got %v", code, p.kinds())
	}
	has(t, out.String(), "no, only an ACK came", "3 before and 3 after. It stayed.")
}

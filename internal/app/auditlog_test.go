package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// signIns are the sign-in rows of a reply, as the bytes that the reader gets.
func signIns(t *testing.T, entries any) string {
	t.Helper()
	b, _ := json.Marshal(entries)
	var rows []map[string]any
	if err := json.Unmarshal(b, &rows); err != nil {
		t.Fatal(err)
	}
	var out []any
	for _, e := range rows {
		if e["why"] == "userSignIn" {
			out = append(out, e)
		}
	}
	b, _ = json.Marshal(out)
	return string(b)
}

// Only an Administrator gets the address of a sign-in, in each place that gives the rows. The refused row of a browser
// with nobody signed in has the address in By too, also in a file from before.
func TestSignInAddressIsForAnAdministrator(t *testing.T) {
	a, _, _, _ := keyedPanel(t)
	stop := startLog(t, a)
	defer stop()
	old := event(kindCommand, "userSignIn", "10.9.9.9", "refused")
	a.logEvent(old)
	guest, bo, ada := dialPeer(t, a), dialPeer(t, a), dialPeer(t, a)
	bo.signIn("Bo", "567890")
	ada.signIn("Ada", "2468")
	peers := map[string]*wsPeer{"Guest": guest, "Bo": bo, "Ada": ada}
	for _, p := range peers {
		p.send(map[string]any{"t": "log", "before": -1, "n": 100})
		p.until("logPage")
	}
	seen := func(who, where, rows string) {
		t.Helper()
		if n := strings.Count(rows, `"why":"userSignIn"`); n < 2 {
			t.Errorf("%s, %s: %d sign-in rows: %s", who, where, n, rows)
		}
		if admin := who == "Ada"; strings.Contains(rows, "127.0.0.1") != admin || strings.Contains(rows, `"addr"`) != admin {
			t.Errorf("%s, %s: %s", who, where, rows)
		}
	}
	// Live rows, in a batch with no Settings saves row.
	d := dialPeer(t, a)
	d.ask("userSignIn", 1, map[string]any{"user": "Ana", "pin": "9999"})
	d.ask("userSignIn", 2, map[string]any{"user": "Ana", "pin": "1234"})
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if rows := logged(t, a); strings.Count(signIns(t, rows), `"by":"Ana"`) > 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no sign-in row")
		}
	}
	a.flush()
	for who, p := range peers {
		var rows []any
		for strings.Count(signIns(t, rows), "userSignIn") < 2 {
			rows = append(rows, p.until("logAdd")["entries"].([]any)...)
		}
		seen(who, "live", signIns(t, rows))
		p.send(map[string]any{"t": "log", "before": -1, "n": 100})
		page := signIns(t, p.until("logPage")["entries"])
		seen(who, "page", page)
		if strings.Contains(page, "10.9.9.9") != (who == "Ada") {
			t.Errorf("%s: the old row: %s", who, page)
		}
		if who != "Ada" && !strings.Contains(page, `"by":"a browser"`) {
			t.Errorf("%s: By of a refused row: %s", who, page)
		}
	}
	req := logDownloadReq{Parts: []string{partLog}, For: "full"}
	for who, tok := range map[string]string{"Guest": "", "Bo": tokenFor(t, a, "Bo", "567890"), "Ada": tokenFor(t, a, "Ada", "2468")} {
		seen(who, "download", signIns(t, readReply(t, logDownload(t, a, tok, req)).Log))
	}
	rec := apiSend(a, "GET", "/api/v1/log?n=500", apiTestKey(t, a, keyOwner{Kind: actorClient, Name: "LogBot"}, "Reader", time.Time{}), "")
	var body struct{ Entries []logstore.Sent }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	seen("LogBot", "API", signIns(t, body.Entries))
}

// The row of the tries past triesLogged has the address too.
func TestManyRefusedSignInsRowHasTheAddress(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	c := &client{ip: "10.0.0.1", viaProxy: true, send: make(chan []byte, 64)}
	for range triesLogged + 3 {
		a.refusedTry(c, c.ip, "userSignIn", "Ana", "as Ana", nil)
	}
	a.flushAuthFails(time.Now().Add(2 * time.Minute))
	e := lastRow(t, a, "userSignIn", triesLogged+1)
	if !strings.Contains(e.Note, "3 more refused") || e.Addr != "10.0.0.1" || !e.AddrProxy {
		t.Fatalf("row %+v", e)
	}
	if e := forReader([]logstore.Sent{e}, false)[0]; e.Addr != "" || e.AddrProxy || e.By != noAddrBy {
		t.Fatalf("a Standard user's row %+v", e)
	}
}

func TestProxyAddr(t *testing.T) {
	cfg := userApp(t, false).r().cfg
	cfg.TrustedProxies = []string{"10.0.0.2"}
	trusted, err := cfg.Proxies()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, peer, header, value string
		ip                        string
		proxy                     bool
	}{
		{"a browser", "10.0.0.7:1", "", "", "10.0.0.7", false},
		{"a proxy that is named", "10.0.0.2:1", "X-Forwarded-For", "10.0.0.7", "10.0.0.7", false},
		{"a browser at a trusted address", "10.0.0.2:1", "", "", "10.0.0.2", false},
		{"a proxy that is named and gives no address", "10.0.0.2:1", "X-Forwarded-Proto", "https", "10.0.0.2", true},
		{"a proxy that is not named", "10.0.0.3:1", "X-Forwarded-For", "10.0.0.7", "10.0.0.3", true},
		{"one with X-Real-IP", "10.0.0.3:1", "X-Real-IP", "10.0.0.7", "10.0.0.3", true},
		{"one with only the scheme", "10.0.0.3:1", "X-Forwarded-Proto", "https", "10.0.0.3", true},
	} {
		r := httptest.NewRequest("GET", "/ws", nil)
		r.RemoteAddr = c.peer
		if c.header != "" {
			r.Header.Set(c.header, c.value)
		}
		ip := clientIP(r, trusted)
		if got := proxyAddr(r, trusted, ip); ip != c.ip || got != c.proxy {
			t.Errorf("%s: %s, proxy %v", c.name, ip, got)
		}
	}
}

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.b.Write(p) }
func (s *syncBuf) lines(part string) (out []string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for l := range strings.Lines(s.b.String()) {
		if strings.Contains(l, part) {
			out = append(out, l)
		}
	}
	return out
}

// With no writer, as when the disk does not answer: a full queue holds nobody and the takes go out. The server's log
// says how many rows are lost, one line in each period.
func TestFullQueueSaysSoAndStopsNoTake(t *testing.T) {
	a, f := protectApp(t)
	var out syncBuf
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	const every = 300 * time.Millisecond
	go func() { a.tellDrops(ctx, 5*time.Millisecond, every); close(ended) }()
	room := cap(a.evq) - len(a.evq)
	for range room {
		a.commandBy("Ana", "fill", "ok", "", nil)
	}
	time.Sleep(50 * time.Millisecond)
	const part = "the queue was full"
	if l := out.lines(part); len(l) != 0 {
		t.Fatalf("with no drop: %q", l)
	}
	a.commandBy("Ana", "one", "ok", "", nil)
	waitFor(t, "the line", func() bool { return len(out.lines(part)) == 1 })
	if l := out.lines(part)[0]; !strings.Contains(l, "1 row is") {
		t.Fatal(l)
	}
	start := time.Now()
	for range 40 {
		a.mu.Lock()
		a.commandBy("Ana", "more", "ok", "", nil)
		a.mu.Unlock()
	}
	for range cap(a.txq) + 2 - len(a.txq) {
		a.onTx(swp08.TxEvent{})
	}
	if _, err := a.sendTracked(f.u, f.u.ext, swp08.ExtConnect(0, 0, 3, 5), swp08.Why{Reason: swp08.ReasonTake}); err != nil {
		t.Fatalf("a take with a full queue: %v", err)
	}
	waitFor(t, "the line", func() bool { return len(out.lines(part)) == 2 })
	if d := time.Since(start); d < every/2 {
		t.Fatalf("the second line came after %v", d)
	}
	if l := out.lines(part)[1]; !strings.Contains(l, fmt.Sprint(42)+" rows are") {
		t.Fatal(l)
	}
	if n := a.txLost.Load(); n != 43 {
		t.Fatalf("the page's count is %d, want 43", n)
	}
	a.commandBy("Ana", "last", "ok", "", nil)
	cancel()
	<-ended
	if l := out.lines(part); len(l) != 3 {
		t.Fatalf("the last count did not go out at the stop: %q", l)
	}
}

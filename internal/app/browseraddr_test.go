package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

func TestHideAddrs(t *testing.T) {
	for in, want := range map[string]string{
		"10.0.0.5":        "a browser",
		"2001:db8::5":     "a browser",
		"::1":             "a browser",
		"fe80::1%en0":     "a browser",
		"::ffff:10.0.0.5": "a browser",
		"panel wall (Lobby Wall), instance 10.0.0.5: missed its keepalive for 8s": "panel wall (Lobby Wall), instance a browser: missed its keepalive for 8s",
		"panel wall, instance Desk, at 10.0.0.5":                                  "panel wall, instance Desk, at a browser",
		"to Lobby, keyless from 2001:db8::5.":                                     "to Lobby, keyless from a browser.",
		"read tcp 10.0.0.1:8080->10.0.0.5:51234: connection reset by peer":        "read tcp a browser->a browser: connection reset by peer",
		"read tcp [::1]:8080->[fe80::1%en0]:51234: broken pipe":                   "read tcp a browser->a browser: broken pipe",
		"unverified via: face:10.0.0.5":                                           "unverified via: face:a browser",
		"sign-in from ::1.":                                                       "sign-in from a browser.",
		"from ::1: gone":                                                          "from a browser: gone",
		"at 2001:db8::.":                                                          "at a browser.",
		"at 2001:db8::: gone":                                                     "at a browser: gone",
		"at [2001:db8::]:80.":                                                     "at a browser.",
		// No address.
		"":    "",
		"Ana": "Ana",
		"full log, 16 Log rows, 2026-11-19 10:00:00 to 2026-11-19 10:11:39 UTC": "full log, 16 Log rows, 2026-11-19 10:00:00 to 2026-11-19 10:11:39 UTC",
		"2 presets: added Cam 1.5; removed A: b, fade":                          "2 presets: added Cam 1.5; removed A: b, fade",
		"Sode 2.0.0-rc.3": "Sode 2.0.0-rc.3",
	} {
		if got := hideAddrs(in); got != want {
			t.Errorf("%q\n got %q\nwant %q", in, got, want)
		}
	}
}

// The walk takes each kind of row with each why that the source writes, and an address in each text that a row has. A
// reader who is not an Administrator gets none. The rows about a router keep the address of the router.
func TestNoRowGivesABrowserAddress(t *testing.T) {
	whys, _ := serverLogWhys(t)
	for k := range policy {
		whys[k] = true
	}
	for _, w := range keptLogWhys {
		whys[w] = true
	}
	kinds := map[string]int{kindBrowser: -1, kindCommand: -1, kindAPI: -1, logstore.KindSettings: -1, "connect": 2, "interrogate": 1, "keepalive": 1,
		"tallyDump": 21, "srcNames": 100, "dstNames": 102, "protectDump": 19, "protectSet": 12, "protectClear": 14, "salvoStage": 120, "salvoStageExt": 120, "salvoGo": 121, "other": 7}
	n := 0
	for kind, cmd := range kinds {
		for _, why := range slices.Sorted(maps.Keys(whys)) {
			for _, ip := range []string{"10.7.7.7", "2001:db8::77"} {
				e := logstore.Sent{Kind: kind, Cmd: cmd, Why: why, By: ip, Note: "browser of " + ip + ", at " + ip, Addr: ip, AddrProxy: true}
				if cmd < 0 {
					e.Err = "read tcp 192.0.2.9:80->" + "[" + ip + "]:5000: reset"
				}
				if kind == logstore.KindSettings {
					e.Save = &logstore.SettingsSave{}
				}
				if !adminOnly(e) {
					t.Fatalf("%s %s: the live feed sends one form to all", kind, why)
				}
				b, _ := json.Marshal(forReader([]logstore.Sent{e}, false))
				if strings.Contains(string(b), ip) || strings.Contains(string(b), "addr") {
					t.Fatalf("%s %s: %s", kind, why, b)
				}
				if got := forReader([]logstore.Sent{e}, true)[0]; got.By != ip || got.Addr != ip {
					t.Fatalf("an Administrator's row %+v", got)
				}
				n++
			}
		}
	}
	if n < 2000 {
		t.Fatalf("only %d rows", n)
	}
	router := []logstore.Sent{
		{Kind: kindLink, Cmd: -1, Result: "down", Note: "10.7.7.7:8910", Err: "dial tcp 10.7.7.7:8910: refused"},
		{Kind: "connect", Cmd: 2, By: "Ana", Err: "write tcp 10.0.0.1:5->10.7.7.7:8910: broken pipe"},
	}
	if got := forReader(router, false); got[0].Note != router[0].Note || got[0].Err != router[0].Err || got[1].Err != router[1].Err {
		t.Fatalf("the address of the router went: %+v", got)
	}
}

// The rows that a browser with nobody signed in causes for real, in each place that gives rows. A search or a filter of
// /log works on what the page got, so it cannot find an address that is not there.
func TestSignedOutBrowserIsABrowserInEachFeed(t *testing.T) {
	a, f, _, id := keyedPanel(t)
	defer startLog(t, a)()
	f.seed(2, 9, 0)
	bo, ada := dialPeer(t, a), dialPeer(t, a)
	bo.signIn("Bo", "567890")
	ada.signIn("Ada", "2468")
	peers := map[string]*wsPeer{"Bo": bo, "Ada": ada}
	for _, p := range peers {
		p.send(map[string]any{"t": "log", "before": -1, "n": 500})
		p.until("logPage")
	}
	d := dialPeer(t, a)
	d.send(map[string]any{"t": "take", "id": 1, "items": []map[string]any{{"src": 1, "dst": 2, "levels": []int{1}}}})
	d.send(map[string]any{"t": "stepIn", "id": 2, "user": "Ana", "pin": "9999"})
	d.ws.CloseNow()
	pan, _ := a.panels.Get(id)
	a.apiEvent(sodeActor, "panelLost", "ok", panelTag(pan, "127.0.0.1")+": missed its keepalive for 46s", nil)
	a.apiEvent(sodeActor, "streamDisconnect", "ok", "closed", errors.New("read tcp 127.0.0.1:1->127.0.0.1:2: reset"))
	logDownload(t, a, "", logDownloadReq{Parts: []string{partLog}, For: "full"}) // from 192.0.2.1
	a.commandBy("Sode", "rereadNames", "sent", "the end", nil)
	lastRow(t, a, "download")
	waitFor(t, "the disconnect", func() bool {
		return slices.ContainsFunc(logged(t, a), func(e logstore.Sent) bool { return e.Kind == kindBrowser && e.Why == "disconnect" })
	})
	a.flush()

	check := func(who, where string, entries any) {
		t.Helper()
		b, _ := json.Marshal(entries)
		var rows []logstore.Sent
		if err := json.Unmarshal(b, &rows); err != nil {
			t.Fatal(err)
		}
		seen, hidden := map[string]bool{}, 0
		for _, e := range rows {
			text := fmt.Sprintf("%s|%s|%s|%s", e.By, e.Note, e.Err, e.Addr)
			if e.Kind == kindLink || e.Kind == kindServer {
				continue
			}
			if strings.Contains(text, "127.0.0.1") || strings.Contains(text, "192.0.2.1") {
				seen[e.Kind+" "+e.Why] = true
			}
			if strings.Contains(text, aBrowser) {
				hidden++
			}
		}
		if who == "Ada" && len(seen) < 4 || who != "Ada" && (len(seen) > 0 || hidden < 4) {
			t.Errorf("%s, %s: addresses in %v, %d rows with %q", who, where, slices.Sorted(maps.Keys(seen)), hidden, aBrowser)
		}
	}
	for who, p := range peers {
		var live []any
		for !strings.Contains(fmt.Sprint(live), "192.0.2.1") && !strings.Contains(fmt.Sprint(live), "download") {
			live = append(live, p.until("logAdd")["entries"].([]any)...)
		}
		check(who, "live", live)
		p.send(map[string]any{"t": "log", "before": -1, "n": 500})
		check(who, "page", p.until("logPage")["entries"])
	}
	req := logDownloadReq{Parts: []string{partLog}, For: "filtered"}
	check("Bo", "download", readReply(t, logDownload(t, a, tokenFor(t, a, "Bo", "567890"), req)).Log)
	check("Ada", "download", readReply(t, logDownload(t, a, tokenFor(t, a, "Ada", "2468"), req)).Log)
	check("Guest", "download", readReply(t, logDownload(t, a, "", req)).Log)
	rec := apiSend(a, "GET", "/api/v1/log?n=500", apiTestKey(t, a, keyOwner{Kind: actorClient, Name: "LogBot"}, "Reader", time.Time{}), "")
	var body struct{ Entries []logstore.Sent }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	check("LogBot", "API", body.Entries)
}

// A bad key from a program is the address of an API client, which each reader keeps. From a browser it is not.
func TestBadKeyRowKeepsTheAddressOfAnAPIClient(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	for ip, agent := range map[string]string{"10.0.0.1": "curl/8.7", "10.0.0.2": "Mozilla/5.0 (X11; Linux x86_64)"} {
		r := httptest.NewRequest("GET", "/api/v1/names", nil)
		r.RemoteAddr = ip + ":4000"
		r.Header.Set("User-Agent", agent)
		r.Header.Set("Authorization", "Bearer not-a-key")
		a.Handler(nil).ServeHTTP(httptest.NewRecorder(), r)
	}
	a.flushAuthFails(time.Now().Add(2 * time.Minute))
	lastRow(t, a, "authFailed", 2)
	var by []string
	for _, e := range forReader(logged(t, a), false) {
		if e.Why == "authFailed" {
			by = append(by, e.By)
		}
	}
	slices.Sort(by)
	if fmt.Sprint(by) != "[10.0.0.1 a browser]" {
		t.Fatalf("By %q", by)
	}
}

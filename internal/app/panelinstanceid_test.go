package app

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// Invented instance IDs, in the form a panel page makes.
const (
	instIDA = "a1b2c3d4e5f60718293a4b5c6d7e8f90"
	instIDB = "0f9e8d7c6b5a49382716f5e4d3c2b1a0"
)

func instHeads(panel, name, id string) map[string]string {
	h := map[string]string{}
	for k, v := range map[string]string{"X-Sode-Panel": panel, "X-Sode-Instance": name, "X-Sode-Instance-Id": id} {
		if v != "" {
			h[k] = v
		}
	}
	return h
}

func panelTake(t *testing.T, a *App, key, body string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	rec := apiPost(a, "/api/v1/takes", key, body, hdr)
	if rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	return rec
}

func TestPanelUndoMatchesTheInstanceID(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, `{"name":"Desk"}`)
	f.seed(2, 1, 0)
	f.seed(4, 1, 0)
	dsts := func(name, inst string) []int {
		t.Helper()
		u := undoNext(t, a, id, cy, instHeads(id, name, inst))
		if u == nil {
			return nil
		}
		return undoDsts(u)
	}
	want := func(what string, got []int, want ...int) {
		t.Helper()
		if !slices.Equal(got, want) {
			t.Errorf("%s: the next undo is on %v, want %v", what, got, want)
		}
	}

	panelTake(t, a, cy, `{"routes":[{"src":2,"dst":2,"levels":[1]}]}`, instHeads(id, "", instIDA))
	want("a page with no name", dsts("", instIDA), 2)
	want("the same page after a rename", dsts("Front desk", instIDA), 2)
	want("another page with no name", dsts("", instIDB))
	want("a caller with no name and no ID", dsts("", ""))

	panelTake(t, a, cy, `{"routes":[{"src":3,"dst":4,"levels":[1]}]}`, instHeads(id, "Lobby", instIDB))
	want("one name with another ID", dsts("Lobby", instIDA), 2)
	want("a caller with no ID uses the name", dsts("lobby", ""), 4)

	// The ID counts within its panel only.
	other := makePanel(t, a, cy, `{"name":"Other"}`)
	if u := undoNext(t, a, other, cy, instHeads(other, "", instIDA)); u != nil {
		t.Errorf("the ID undoes across panels: %v", u)
	}

	if rec := apiPost(a, "/api/v1/panels/"+id+"/undo", cy, ``, instHeads(id, "", instIDA)); rec.Code != 200 {
		t.Fatalf("undo: %d %s", rec.Code, rec.Body)
	}
	if s := fakeTally(f, 2); s != 1 {
		t.Fatalf("dst 2 has %d after the undo, want 1", s)
	}
	want("the page with its take undone", dsts("", instIDA))
}

// An entry from before the ID has a name only.
func TestPanelUndoOldEntryUsesTheName(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, `{"name":"Desk"}`)
	f.seed(2, 1, 0)
	panelTake(t, a, cy, `{"routes":[{"src":2,"dst":2,"levels":[1]}]}`, instHeads(id, "Lobby", ""))
	if u := undoNext(t, a, id, cy, instHeads(id, "Lobby", instIDA)); u == nil {
		t.Error("a page with an ID does not find its older take by the name")
	}
	if u := undoNext(t, a, id, cy, instHeads(id, "Desk", instIDA)); u != nil {
		t.Errorf("another name finds the take: %v", u)
	}
}

// Two pages of a Public panel at one address have one name.
func TestPublicPanelUndoIsPerPage(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, publicPanel+`,"clientRights":{"sources":[{"n":1},{"n":2}],"dsts":[{"n":2}]}}`)
	key := publicKeyOf(t, a, id)
	f.seed(2, 1, 0)
	panelTake(t, a, key, `{"routes":[{"src":2,"dst":2,"levels":[1]}]}`, instHeads("", "", instIDA))
	if u := undoNext(t, a, id, key, instHeads("", "", instIDA)); u == nil {
		t.Error("the page cannot undo its own take")
	}
	if u := undoNext(t, a, id, key, instHeads("", "", instIDB)); u != nil {
		t.Errorf("another page at the same address undoes it: %v", u)
	}
}

func TestInstanceIDLengthAndCharacters(t *testing.T) {
	for in, want := range map[string]string{
		instIDA:                         instIDA,
		" " + instIDA + " ":             instIDA,
		strings.Repeat("a", 16):         strings.Repeat("a", 16),
		strings.Repeat("a", 64):         strings.Repeat("a", 64),
		"":                              "",
		strings.Repeat("a", 15):         "",
		strings.Repeat("a", 65):         "",
		"a1b2c3d4e5f60718 93a4b5c6":     "",
		"a1b2c3d4e5f60718\n93a4b5c6":    "",
		`a1b2c3d4e5f60718"93a4b5c6`:     "",
		"a1b2c3d4e5f60718é93a4b5c6d7e8": "",
	} {
		if got := cleanInstanceID(in); got != want {
			t.Errorf("%q gives %q, want %q", in, got, want)
		}
	}
}

// Whoever reads an instance ID can undo the takes of that page, so nothing that Sode sends holds one.
func TestNoAnswerHoldsAnInstanceID(t *testing.T) {
	a, f, _, id := keyedPanel(t)
	f.seed(2, 1, 0)
	defer startLog(t, a)()
	guest, ada := dialPeer(t, a), dialPeer(t, a)
	ada.signIn("Ada", "2468")
	key := userKey(t, a, "Ada")
	lifeCommit(t, a, func(c *config.Config) {
		for i := range c.APIClients {
			if c.APIClients[i].Name == "PanelsBot" {
				c.APIClients[i].Scopes = []string{config.ScopeHistory, config.ScopeLog}
			}
		}
	})
	reader := apiTestKey(t, a, keyOwner{Kind: actorClient, Name: "PanelsBot"}, "Reader", time.Time{})
	s := strmDial(t, strmServer(t, a), reader, "history")
	s.next() // hello
	no := func(what string, v any) {
		t.Helper()
		b, ok := v.(string)
		if !ok {
			j, _ := json.Marshal(v)
			b = string(j)
		}
		if strings.Contains(b, instIDA) || strings.Contains(b, "instanceId") {
			t.Errorf("%s holds the instance ID: %s", what, b)
		}
	}
	heads := instHeads(id, "Lobby", instIDA)

	no("the answer of a take", panelTake(t, a, key, `{"routes":[{"src":3,"dst":2,"levels":[1]},{"src":3,"dst":4,"levels":[1]}]}`, heads).Body.String())
	es, _ := a.hist.Page(-1, 5)
	i := slices.IndexFunc(es, func(e logstore.Entry) bool { return e.PanelID == id })
	if i < 0 || es[i].InstanceID != instIDA {
		t.Fatalf("History has no entry with the ID: %+v", es)
	}
	e := es[i]
	for who, p := range map[string]*wsPeer{"a Guest": guest, "an Administrator": ada} {
		no("the live push to "+who, p.until("entry"))
		p.send(map[string]any{"t": "history", "before": -1, "n": 50})
		no("a page of "+who, p.until("history"))
	}
	if m := s.next(); !strings.Contains(string(jsonOf(m)), `"panelId"`) {
		t.Errorf("the stream gave no entry of the panel: %+v", m)
	} else {
		no("the stream", m)
	}
	no("the hello", dialPeer(t, a).hello)
	if rec := apiSend(a, "POST", "/api/v1/panels/"+id+"/instances", key, `{"device":"Lobby"}`); rec.Code >= 300 {
		t.Fatalf("keepalive: %d %s", rec.Code, rec.Body)
	}

	// The two streams of an open panel page: the beat, then the line that ends each one.
	srv := strmServer(t, a)
	for path, rename := range map[string]func() string{
		"/instances/stream?device=Booth": func() string { return `"instance":"Booth"` },
		"/instances/keyless?instance=Hall": func() string {
			return `"keyless":"` + keylessRow(t, a, id, key, "Hall")["keyless"].(string) + `"`
		},
	} {
		req, _ := http.NewRequest("GET", srv.URL+"/api/v1/panels/"+id+path, nil)
		for k, v := range heads {
			req.Header.Set(k, v)
		}
		if strings.Contains(path, "stream") {
			req.Header.Set("Authorization", "Bearer "+key)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil || resp.StatusCode != 200 {
			t.Fatalf("%s: %v %v", path, resp, err)
		}
		if rec := apiSend(a, "POST", "/api/v1/panels/"+id+"/instances/rename", key, `{`+rename()+`,"name":"Stage"}`); rec.Code != 200 {
			t.Fatalf("rename: %d %s", rec.Code, rec.Body)
		} else {
			no("the answer of a rename", rec.Body.String())
		}
		lines, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || !strings.Contains(string(lines), `"t":"rename"`) {
			t.Fatalf("%s: %q %v", path, lines, err)
		}
		no("GET "+path, string(lines))
		no("the headers of "+path, resp.Header)
	}

	// Each other GET route, so a new one is checked too.
	saw := map[string]bool{}
	for _, r := range apiRoutes {
		if r.Method != "GET" || strings.HasSuffix(r.Path, "/stream") || strings.HasSuffix(r.Path, "/keyless") {
			continue
		}
		for _, k := range []string{key, reader} {
			rec := apiDo(a, "GET", strings.NewReplacer("{id}", id, "{art}", "x", "{icon}", "x").Replace(r.Path), k, heads)
			saw[r.Path] = saw[r.Path] || rec.Code == 200
			no("GET "+r.Path, rec.Body.String())
		}
	}
	for _, p := range []string{"/history", "/log", "/panels", "/panels/{id}", "/panels/{id}/undo", "/history/groups/last"} {
		if !saw[apiBase+p] {
			t.Errorf("GET %s did not answer 200, so this test does not check it", p)
		}
	}
	bot := assistantKey(t, a, "Cy", nil)
	no("sode_history", mcpDo(t, a, bot, "sode_history", map[string]any{"limit": 50}))
	if m := mcpDo(t, a, bot, "sode_history", map[string]any{"find": instIDA}); len(m["entries"].([]any)) != 0 {
		t.Errorf("a search finds the ID: %v", m)
	}

	no("the answer of an undo", apiPost(a, "/api/v1/panels/"+id+"/undo", key, ``, heads).Body.String())
	waitLogged(t, a, 1)
	ada.send(map[string]any{"t": "log", "before": -1, "n": 200})
	no("the Communication Log", ada.until("logPage"))
	no("the Log download", logDownload(t, a, "", logDownloadReq{Parts: []string{partLog}, For: "full"}).Body.String())
	zip, err := a.buildExport(exportReq{Categories: exportCategoryNames(), IncludePins: true})
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range unzipAll(t, zip) {
		no("the export, "+name, string(body))
	}
	b, _ := json.Marshal(e)
	no("an entry as JSON", string(b))
}

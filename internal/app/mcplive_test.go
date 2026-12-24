package app

import (
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

var takeScopes = append(slices.Clone(assistantDefaultScopes), config.ScopeTake)

// liveTieApp is presetTieApp with an assistant key of Ana and Assistant takes on.
func liveTieApp(t *testing.T) (a *App, fa, fb *fakeRouter, key string) {
	t.Helper()
	a, fa, fb, _ = presetTieApp(t)
	lifeCommit(t, a, func(c *config.Config) { c.API.AssistantTakes = true })
	return a, fa, fb, assistantKey(t, a, "Ana", takeScopes)
}

// distinctSends: a take sends its routes at the same time, so the levels of two routes can mix.
func distinctSends(sent []string) []string {
	slices.Sort(sent)
	return slices.Compact(sent)
}

func takeArgs(routes ...map[string]any) map[string]any {
	list := make([]any, len(routes))
	for i, r := range routes {
		list[i] = r
	}
	return map[string]any{"take": map[string]any{"routes": list}}
}

func tieAsk(more map[string]any) map[string]any {
	r := map[string]any{"src": "CAM 4", "dst": "B MON 2", "levels": []int{1}}
	for k, v := range more {
		r[k] = v
	}
	return r
}

func TestMCPTieTakeShowsTheEffectsAndSendsNothing(t *testing.T) {
	a, fa, fb, key := liveTieApp(t)
	sentA, sentB := fa.sends(), fb.sends()
	before, _ := a.hist.Page(-1, 1)
	got := mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(nil), map[string]any{"src": "CAM 4", "dst": "MON 1", "levels": []int{1}}))
	if fa.sends() != sentA || fb.sends() != sentB {
		t.Fatal("the first call sent something")
	}
	if after, _ := a.hist.Page(-1, 1); len(after) != len(before) {
		t.Fatal("the first call made a History entry")
	}
	if got["sent"] != false || got["results"] != nil || !strings.Contains(textOf(got["otherRoutes"]), "1 route") || !strings.Contains(textOf(got["next"]), "Wait for the yes") {
		t.Fatalf("answer: %v", got)
	}
	r := mapOf(dig(got, "routes", 0))
	p := mapOf(dig(r, "paths", 0))
	if len(r["paths"].([]any)) != 1 || dig(p, "tie_lines", 0) != "t1" || textOf(p["seen"]) == "" || dig(p, "through", 0, "tieLine") != "TIE 3" || dig(p, "through", 0, "changes") != true {
		t.Fatalf("path: %v", p)
	}
	if !strings.Contains(textOf(r["dst"]), "B MON 2") || !strings.Contains(textOf(p["affectedWillGet"]), "CAM 4") || !strings.Contains(textOf(p["summary"]), "2 other destinations") {
		t.Fatalf("route: %v", r)
	}
	g := mapOf(dig(p, "affected", 0))
	names := fmt.Sprint(g["destinations"])
	if !strings.Contains(names, "B MON 20") || !strings.Contains(names, "B MON 21") || fmt.Sprint(g["levels"]) != "[1]" || textOf(g["now"]) == "" || p["unknown"] != nil {
		t.Fatalf("affected: %v", p)
	}
}

func TestMCPTieTakeGoesWithThePathAndTheEffects(t *testing.T) {
	a, fa, fb, key := liveTieApp(t)
	sent := connectLog(fa, fb)
	look := mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(nil)))
	seen := dig(look, "routes", 0, "paths", 0, "seen")
	for _, c := range []struct {
		code string
		more map[string]any
	}{
		{"tie_confirm_needed", map[string]any{"tie_lines": []string{"t1"}}},
		{"bad_argument", map[string]any{"seen": seen}},
		{"tie_line_changed", map[string]any{"tie_lines": []string{"t1"}, "seen": "0123456789abcdef0123"}},
		{"tie_line_changed", map[string]any{"tie_lines": []string{"t9"}, "seen": seen}},
		{"bad_argument", map[string]any{"tie_lines": []string{}, "seen": seen}},
		// The seal is for these ends and levels only.
		{"tie_line_changed", map[string]any{"tie_lines": []string{"t1"}, "seen": seen, "dst": "B MON 20"}},
		{"bad_argument", map[string]any{"tie_lines": []string{"t1"}, "seen": seen, "dst": "MON 1"}},
	} {
		mcpRefused(t, a, key, "sode_take", c.code, takeArgs(tieAsk(c.more)))
	}
	other := assistantKey(t, a, "Ana", takeScopes)
	mcpRefused(t, a, other, "sode_take", "tie_line_changed", takeArgs(tieAsk(map[string]any{"tie_lines": []string{"t1"}, "seen": seen})))
	if s := sent(); len(s) != 0 {
		t.Fatalf("a refused take sent %v", s)
	}
	got := mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(map[string]any{"tie_lines": []string{"t1"}, "seen": seen})))
	if got["ok"] != true || got["connected"] != 1.0 || dig(got, "results", 0, "tieLines", 0, "tieLine") != "TIE 3" {
		t.Fatalf("take: %v", got)
	}
	// The tie line changes on each of its levels.
	if s := slices.Compact(sent()); !slices.Equal(s, []string{"A 4>10", "B 5>2"}) {
		t.Fatalf("sent %v", s)
	}
}

func TestMCPTieTakeRefusesAfterAChange(t *testing.T) {
	a, fa, fb, key := liveTieApp(t)
	wire := a.r().levelsOf(a.r().cfg.Routers[0].UID).byUI[1].Wire
	look := func() any {
		return dig(mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(nil))), "routes", 0, "paths", 0, "seen")
	}
	take := func(seen any) map[string]any {
		return takeArgs(tieAsk(map[string]any{"tie_lines": []string{"t1"}, "seen": seen}))
	}
	seen := look()
	fb.seed(20, 7, wire) // B MON 20 leaves the tie line: fewer effects are a change too
	sent := connectLog(fa, fb)
	m := mcpRefused(t, a, key, "sode_take", "tie_line_changed", take(seen))
	fresh := dig(m, "routes", 0, "paths", 0, "seen")
	if fresh == nil || fresh == seen || !strings.Contains(textOf(m["message"]), "again") || strings.Contains(fmt.Sprint(m["routes"]), "B MON 20") {
		t.Fatalf("refusal: %v", m)
	}
	fa.seed(10, 6, wire) // the tie line carries a different source
	m = mcpRefused(t, a, key, "sode_take", "tie_line_changed", take(fresh))
	if s := sent(); len(s) != 0 {
		t.Fatalf("a stale take sent %v", s)
	}
	mcpDo(t, a, key, "sode_take", take(dig(m, "routes", 0, "paths", 0, "seen")))
	if s := distinctSends(sent()); len(s) != 2 {
		t.Fatalf("sent %v", s)
	}
}

func TestMCPTieTakeSaysWhatIsUnknown(t *testing.T) {
	a, _, _, _ := liveTieApp(t)
	key := assistantKey(t, a, "Ana", []string{config.ScopeNames, config.ScopeTake})
	p := mapOf(dig(mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(nil))), "routes", 0, "paths", 0))
	if !strings.Contains(fmt.Sprint(p["unknown"]), `"tally" scope`) || !strings.Contains(fmt.Sprint(p["affected"]), "B MON 20") {
		t.Fatalf("path: %v", p)
	}
}

func TestMCPTieTakeSkipsAProtectedPath(t *testing.T) {
	a, _, _, key := liveTieApp(t)
	a.mu.Lock()
	a.firstUnit().router.protect[10] = map[int]protHold{1: {dev: 99, kind: swp08.KindProtect}}
	a.mu.Unlock()
	m, code := mcpTry(t, a, key, "sode_take", takeArgs(tieAsk(nil)))
	if code == "" && dig(m, "routes", 0, "paths", 0, "seen") != nil || !strings.Contains(fmt.Sprint(m), "Protect") {
		t.Fatalf("%s %v", code, m)
	}
}

func TestMCPTieEffectsAreNeverCutInSilence(t *testing.T) {
	var many []mcpAffected
	var names []string
	for i := range 900 {
		names = append(names, fmt.Sprintf("B.%d A LONG MONITOR NAME", i))
	}
	many = append(many, mcpAffected{Router: "B", Destinations: names})
	one := func(paths ...mcpTiePath) []mcpTieRoute { return []mcpTieRoute{{Paths: paths}} }
	long := mcpTiePath{TieLines: []string{"t1"}, Seen: "x", Affected: many, total: 900}
	short := mcpTiePath{TieLines: []string{"t2"}, Seen: "y"}
	if fitTieRoutes(one(long, short), 14000) {
		t.Fatal("a first path that is too long fits")
	}
	if m := tooMany(one(long), "").Message; !strings.Contains(m, "leaves out 900") {
		t.Fatal(m)
	}
	got := one(short, long)
	if !fitTieRoutes(got, 14000) || got[0].Paths[1].Seen != "" || got[0].Paths[1].CannotUse == "" || got[0].Paths[0].Seen != "y" {
		t.Fatalf("%+v", got)
	}
}

func TestMCPTakePresetWithTieLines(t *testing.T) {
	a, fa, fb, key := liveTieApp(t)
	wire := a.r().levelsOf(a.r().cfg.Routers[0].UID).byUI[1].Wire
	sent := connectLog(fa, fb)
	look := mcpDo(t, a, key, "sode_take_preset", map[string]any{"name": "show"})
	if s := sent(); len(s) != 0 || look["sent"] != false || textOf(look["seen"]) == "" || !strings.Contains(fmt.Sprint(look["routes"]), "B MON 20") || dig(look, "routes", 0, "paths", 0, "seen") != nil {
		t.Fatalf("sent %v, answer %v", s, look)
	}
	fb.seed(20, 7, wire)
	m := mcpRefused(t, a, key, "sode_take_preset", "tie_line_changed", map[string]any{"name": "Show", "seen": look["seen"]})
	if s := sent(); len(s) != 0 || textOf(m["seen"]) == "" {
		t.Fatalf("sent %v, refusal %v", s, m)
	}
	got := mcpDo(t, a, key, "sode_take_preset", map[string]any{"name": "Show", "seen": m["seen"]})
	if got["ok"] != true || got["connected"] != 2.0 || got["preset"] != "Show" || !strings.Contains(fmt.Sprint(got["results"]), "B MON 2") || !strings.Contains(fmt.Sprint(got["results"]), "MON 1") {
		t.Fatalf("take: %v", got)
	}
	if s := distinctSends(sent()); len(s) != 3 {
		t.Fatalf("sent %v", s)
	}
	// An edit of the preset ends the seal, also when the tie lines are the same.
	look = mcpDo(t, a, key, "sode_take_preset", map[string]any{"name": "Show"})
	lifeCommit(t, a, func(c *config.Config) { c.Presets[0].Items[1].Src.N = 5 })
	mcpRefused(t, a, key, "sode_take_preset", "tie_line_changed", map[string]any{"name": "Show", "seen": look["seen"]})
	if s := distinctSends(sent()); len(s) != 3 {
		t.Fatalf("sent %v", s)
	}
}

func TestMCPTakePresetScopesAndSwitch(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, func(c *config.Config) {
		c.Presets = []config.Preset{{ID: "desk", Name: "Desk / 1", Items: []config.PresetItem{{Src: c.SourceRef(1, ""), Dsts: []config.Ref{c.DestinationRef(2, "")}, Levels: []int{1}}}}}
	})
	key := assistantKey(t, a, "Cy", takeScopes)
	args := map[string]any{"name": "desk / 1"}
	if m := mcpRefused(t, a, key, "sode_take_preset", "scope", args); !strings.Contains(textOf(m["message"]), "Assistant takes is off") {
		t.Fatalf("switch off: %v", m)
	}
	noPresets := assistantKey(t, a, "Cy", []string{config.ScopeNames, config.ScopeTake})
	if m := textOf(mcpRefused(t, a, noPresets, "sode_take_preset", "scope", args)["message"]); !strings.Contains(m, `"presets" scope`) || !strings.Contains(m, "Assistant takes is off") {
		t.Fatalf("no presets scope, switch off: %v", m)
	}
	lifeCommit(t, a, func(c *config.Config) { c.API.AssistantTakes = true })
	if m := textOf(mcpRefused(t, a, noPresets, "sode_take_preset", "scope", args)["message"]); !strings.Contains(m, `"presets" scope`) || strings.Contains(m, "Assistant takes") {
		t.Fatalf("no presets scope: %v", m)
	}
	if m := textOf(mcpRefused(t, a, assistantKey(t, a, "Cy", nil), "sode_take_preset", "scope", args)["message"]); !strings.Contains(m, `"take" scope`) {
		t.Fatalf("no take scope: %v", m)
	}
	mcpRefused(t, a, key, "sode_take_preset", "unknown_name", map[string]any{"name": "Nope"})
	mcpRefused(t, a, key, "sode_take_preset", "tie_line_changed", map[string]any{"name": "Desk / 1", "seen": "x"})
	mcpRefused(t, a, key, "sode_take_preset", "bad_argument", map[string]any{"name": "Desk / 1", "confirmed": true})
	got := mcpDo(t, a, key, "sode_take_preset", args)
	if got["ok"] != true || dig(got, "results", 0, "dst", "name") != "MON A003" || dig(got, "results", 0, "dst", "router") != uidA {
		t.Fatalf("take: %v", got)
	}
}

func TestMCPUndo(t *testing.T) {
	a, _, _ := mcpTwoRouters(t, nil)
	key := assistantKey(t, a, "Cy", takeScopes)
	mcpRefused(t, a, key, "sode_undo", "scope", map[string]any{"entry": 1})
	lifeCommit(t, a, func(c *config.Config) { c.API.AssistantTakes = true })
	noHistory := assistantKey(t, a, "Cy", []string{config.ScopeNames, config.ScopeTake})
	if m := mcpRefused(t, a, noHistory, "sode_undo", "scope", map[string]any{"entry": 1}); !strings.Contains(textOf(m["message"]), `"history" scope`) {
		t.Fatalf("no history scope: %v", m)
	}
	take := func(src string) any {
		return dig(mcpDo(t, a, key, "sode_take", takeArgs(map[string]any{"src": src, "dst": "MON A003", "levels": []int{1}})), "results", 0, "entry")
	}
	take("CAM A 1")
	id := take("CAM A 2")
	got := mcpDo(t, a, key, "sode_undo", map[string]any{"entry": id})
	if got["ok"] != true || got["undoOf"] != id || dig(got, "results", 0, "src", "name") != "CAM A 1" || dig(got, "results", 0, "dst", "name") != "MON A003" {
		t.Fatalf("undo: %v", got)
	}
	mcpRefused(t, a, key, "sode_undo", "not_found", map[string]any{"entry": 999999})
	mcpRefused(t, a, key, "sode_undo", "bad_argument", map[string]any{})

	uid := a.r().cfg.Routers[0].UID
	add := func(e logstore.Entry) int {
		e.Router, e.Time, e.Dst, e.Levels = uid, time.Now(), 2, []int{1}
		if err := a.hist.Append(&e); err != nil {
			t.Fatal(err)
		}
		return e.ID
	}
	before, _ := a.hist.Page(-1, 1)
	first := before[0].ID
	if m := mcpRefused(t, a, key, "sode_undo", "nothing_to_do", map[string]any{"entry": add(logstore.Entry{Src: 1})}); strings.Contains(textOf(m["message"]), "/api") {
		t.Fatalf("%v", m)
	}
	mcpRefused(t, a, key, "sode_undo", "conflict", map[string]any{"entry": add(logstore.Entry{Protect: "on"})})
	mcpRefused(t, a, key, "sode_undo", "conflict", map[string]any{"entry": add(logstore.Entry{Src: 1, Tie: "t1"})})
	if after, _ := a.hist.Page(-1, 1); after[0].ID != first+3 {
		t.Fatalf("a refused Undo made entry %+v", after[0])
	}
}

func TestMCPUndoOfATieTakeThatMoved(t *testing.T) {
	a, fa, fb, key := liveTieApp(t)
	uidA := a.r().cfg.Routers[0].UID
	wire := a.r().levelsOf(uidA).byUI[1].Wire
	fb.seed(2, 5, wire) // B MON 2 already has the tie line, so the Undo would leave it on a changed one
	seen := dig(mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(nil))), "routes", 0, "paths", 0, "seen")
	got := mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(map[string]any{"tie_lines": []string{"t1"}, "seen": seen})))
	id := dig(got, "results", 0, "entry")
	sent := connectLog(fa, fb)
	m := mcpRefused(t, a, key, "sode_undo", "tie_line_changed", map[string]any{"entry": id})
	if msg := textOf(m["message"]); strings.Contains(msg, "POST") || !strings.Contains(msg, "Sode page") || len(sent()) != 0 {
		t.Fatalf("refusal: %v", m)
	}
}

// The hop entry of a real tie take: its Undo would switch the tie line under the destination entry.
func TestMCPUndoOfHopRefused(t *testing.T) {
	a, fa, fb, key := liveTieApp(t)
	seen := dig(mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(nil))), "routes", 0, "paths", 0, "seen")
	mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(map[string]any{"tie_lines": []string{"t1"}, "seen": seen})))
	es, _ := a.hist.Page(-1, 10)
	i := slices.IndexFunc(es, func(e logstore.Entry) bool { return e.Tie != "" })
	if i < 0 || !es[i].OK {
		t.Fatalf("no hop entry in %+v", es)
	}
	sent := connectLog(fa, fb)
	mcpRefused(t, a, key, "sode_undo", "conflict", map[string]any{"entry": es[i].ID})
	if got := sent(); len(got) != 0 {
		t.Fatalf("connects %v", got)
	}
}

func TestMCPLiveToolsAskForAYes(t *testing.T) {
	a := panelsApp(t)
	res := mcpSend(t, a, assistantKey(t, a, "Cy", nil), "initialize", map[string]any{"protocolVersion": "2025-06-18"})
	texts := map[string]string{"instructions": textOf(res["instructions"])}
	for _, tl := range mcpTools {
		if strings.Contains(tl.scope, config.ScopeTake) {
			texts[tl.Name] = tl.Description
		}
	}
	if len(texts) != 4 {
		t.Fatalf("live tools: %d", len(texts)-1)
	}
	for name, s := range texts {
		for _, w := range []string{"Ask first", "wait for the yes", "not yet that yes", "need not ask"} {
			if !strings.Contains(s, w) {
				t.Errorf("%s does not say %q", name, w)
			}
		}
	}
}

func TestAssistantKeyNeverProtects(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, func(c *config.Config) { c.API.AssistantTakes = true })
	if _, err := (&assistantReq{Scopes: []string{config.ScopeProtect}}).scopes(); err == nil {
		t.Fatal("a new assistant key can have protect")
	}
	o := ownerOf(a, "Cy")
	u, _ := a.r().cfg.FindUserByID(o.User)
	old, _, err := a.keys.createAssistant(o, "Old", time.Time{}, 0, pinFP(u.Pin), []string{config.ScopeTake, config.ScopeProtect, config.ScopeNames})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"POST", "DELETE"} {
		if rec := apiSend(a, m, "/api/v1/protected/2?router="+uidA, old, ""); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"scope"`) {
			t.Errorf("%s: %d %s", m, rec.Code, rec.Body)
		}
	}
	if who := mcpDo(t, a, old, "sode_whoami", nil); strings.Contains(fmt.Sprint(who["scopes"]), "protect") || who["take"] != "on" {
		t.Fatalf("whoami: %v", who)
	}
	// A user's key goes past the scope check. This router has no device number for Protects.
	if rec := apiSend(a, "POST", "/api/v1/protected/2?router="+uidA, userKey(t, a, "Cy"), ""); rec.Code != http.StatusConflict {
		t.Fatalf("user key: %d %s", rec.Code, rec.Body)
	}
}

func TestAssistantKeyNeverDeletesAPanel(t *testing.T) {
	a := panelsApp(t)
	owner := userKey(t, a, "Cy")
	id := makePanel(t, a, owner, `{"name":"Desk"}`)
	key := assistantKey(t, a, "Cy", nil)
	for _, p := range []string{id, "p-00000000"} {
		if rec := apiSend(a, "DELETE", "/api/v1/panels/"+p, key, ""); rec.Code != 403 || !strings.Contains(rec.Body.String(), "assistant_key_refused") {
			t.Fatalf("%s: %d %s", p, rec.Code, rec.Body)
		}
	}
	fullPanel(t, a, owner, id)
	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+id, owner, ""); rec.Code >= 300 {
		t.Fatalf("user key: %d %s", rec.Code, rec.Body)
	}
}

func TestAssistantKeyNeverDeletesPanelParts(t *testing.T) {
	a := panelsApp(t)
	key, user := assistantKey(t, a, "Cy", nil), userKey(t, a, "Cy")
	fill := strings.NewReplacer("{id}", "p-00000000", "{art}", "x", "{sid}", "x", "{icon}", "x")
	refused := map[string]bool{}
	for _, rt := range apiRoutes {
		if rt.Method != "DELETE" || rt.Scope == config.ScopeProtect {
			continue
		}
		path := strings.TrimPrefix(rt.Path, apiBase)
		no := func(key string) bool {
			rec := apiSend(a, "DELETE", fill.Replace(rt.Path), key, "")
			return rec.Code == http.StatusForbidden && strings.Contains(rec.Body.String(), "assistant_key_refused")
		}
		refused[path] = no(key)
		if no(user) {
			t.Errorf("%s refuses a user's key", path)
		}
	}
	want := map[string]bool{
		"/panels/{id}": true, "/panels/{id}/artwork/{art}": true, "/panels/{id}/key": true, "/panel-sets/{sid}": true,
		"/default-artwork": true, "/icon-library/{icon}": true, "/panel-templates/{id}": true,
		"/panels/{id}/watch": false, "/panels/{id}/instances/hide": false,
	}
	if !maps.Equal(refused, want) {
		t.Errorf("refused: %v, want %v", refused, want)
	}
}

func pagesPanel(t *testing.T) (a *App, key, id string) {
	t.Helper()
	a, uidA, _ := mcpTwoRouters(t, nil)
	id = makePanel(t, a, userKey(t, a, "Cy"), `{"name":"Desk","slug":"desk","rows":4,"cols":4,"future":{"x":1},"settings":{"mode":"take","guard":true},"pages":[
		{"id":"one","name":"Main","cells":[{"r":1,"c":1,"kind":"goToPage","page":"two"},{"r":1,"c":2,"kind":"goToPage","page":"three"}]},
		{"id":"two","name":"Cams","cells":[{"r":1,"c":1,"kind":"source","n":0,"router":"`+uidA+`","caption":"Wide","art":"icon:camera"},{"r":2,"c":2,"kind":"goToPage","page":"one"}]},
		{"id":"three","cells":[{"r":3,"c":3,"kind":"goToPage","page":"two","caption":"Back"}]}]}`)
	return a, assistantKey(t, a, "Cy", nil), id
}

func TestMCPPagesAddRenameRemove(t *testing.T) {
	a, key, id := pagesPanel(t)
	was := fullPanel(t, a, key, id)
	got := mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": id,
		"pages": map[string]any{
			"add":    []any{map[string]any{"name": "Audio"}},
			"rename": []any{map[string]any{"page": 1, "name": "Home"}},
			"remove": []any{map[string]any{"page": 2, "name": "cams"}},
		},
		// 3 and 4 are numbers from before the call: the Page with no name, and the added one.
		"cells": []any{map[string]any{"page": 4, "r": 1, "c": 1, "kind": "goToPage", "toPage": 3}, map[string]any{"page": 3, "r": 1, "c": 1, "kind": "goToPage", "toPage": 4}},
	})
	now := fullPanel(t, a, key, id)
	pages := now["pages"].([]any)
	if len(pages) != 3 || dig(pages, 0, "id") != "one" || dig(pages, 0, "name") != "Home" || dig(pages, 1, "id") != "three" || dig(pages, 2, "name") != "Audio" || dig(pages, 2, "enabled") != true {
		t.Fatalf("pages: %v", pages)
	}
	added := dig(pages, 2, "id")
	if dig(pages, 2, "cells", 0, "page") != "three" || dig(pages, 1, "cells", 1, "page") != added {
		t.Fatalf("Go to Page: %v", pages)
	}
	if !reflect.DeepEqual(dig(pages, 0, "cells"), dig(was, "pages", 0, "cells")) || !reflect.DeepEqual(dig(pages, 1, "cells", 0), dig(was, "pages", 2, "cells", 0)) {
		t.Fatalf("other cells changed: %v", pages)
	}
	for k, v := range was {
		if !slices.Contains([]string{"pages", "rev", "updated", "updatedBy", "modified"}, k) && !reflect.DeepEqual(v, now[k]) {
			t.Errorf("%s: %v, was %v", k, now[k], v)
		}
	}
	gone := mapOf(dig(got, "pagesRemoved", 0))
	if gone["page"] != 2.0 || gone["name"] != "Cams" || gone["cells"] != 2.0 || !strings.Contains(fmt.Sprint(gone["removedCells"]), "r2 c2 goToPage to Page 1") {
		t.Fatalf("removed: %v", gone)
	}
	if fmt.Sprint(got["goToPageWithNoPage"]) != "[map[c:1 page:1 r:1] map[c:3 page:2 r:3]]" || got["cellsRemoved"] != nil {
		t.Fatalf("answer: %v", got)
	}
	if dig(got, "pageList", 1, "was") != 3.0 || dig(got, "pageList", 2, "was") != nil || dig(got, "cells", 0, "page") != 3.0 || dig(got, "cells", 0, "toPage") != 2.0 {
		t.Fatalf("new numbers: %v", got)
	}
}

func TestMCPPagesRefuseWhatIsNotClear(t *testing.T) {
	a, key, id := pagesPanel(t)
	was := fullPanel(t, a, key, id)
	rm := func(rs ...any) map[string]any { return map[string]any{"remove": rs} }
	pg := func(n int, name string) any {
		if name == "" {
			return map[string]any{"page": n}
		}
		return map[string]any{"page": n, "name": name}
	}
	many := slices.Repeat([]any{map[string]any{"name": "New"}}, 14)
	for _, c := range []struct {
		want string
		args map[string]any
	}{
		{"at least one Page", map[string]any{"pages": rm(pg(1, "Main"), pg(2, "Cams"), pg(3, ""))}},
		{"the name of Page 2 is", map[string]any{"pages": rm(pg(2, ""))}},
		{"the name of Page 2 is", map[string]any{"pages": rm(pg(2, "Main"))}},
		{"has no name", map[string]any{"pages": rm(pg(3, "Cams"))}},
		{"two times", map[string]any{"pages": rm(pg(2, "Cams"), pg(2, "Cams"))}},
		{"not both", map[string]any{"pages": map[string]any{"remove": []any{pg(2, "Cams")}, "rename": []any{pg(2, "X")}}}},
		{"from 1 to 3", map[string]any{"pages": rm(pg(4, ""))}},
		{"at most 16", map[string]any{"pages": map[string]any{"add": many}}},
		{"at most 40", map[string]any{"pages": map[string]any{"add": []any{map[string]any{"name": strings.Repeat("x", 41)}}}}},
		{"nothing to do", map[string]any{"pages": map[string]any{"add": []any{}}}},
		{"removes Page 2", map[string]any{"pages": rm(pg(2, "Cams")), "cells": []any{map[string]any{"page": 2, "r": 1, "c": 1}}}},
		{"removes it", map[string]any{"pages": rm(pg(2, "Cams")), "cells": []any{map[string]any{"page": 1, "r": 4, "c": 4, "kind": "goToPage", "toPage": 2}}}},
		{"send page", map[string]any{"pages": rm(pg(1, "Main")), "cells": []any{map[string]any{"r": 1, "c": 1}}}},
	} {
		c.args["panel"] = id
		if m := mcpRefused(t, a, key, "sode_update_panel", "bad_argument", c.args); !strings.Contains(textOf(m["message"]), c.want) {
			t.Errorf("want %q, got %v", c.want, m["message"])
		}
	}
	if !reflect.DeepEqual(was, fullPanel(t, a, key, id)) {
		t.Fatal("a refused call changed the panel")
	}
}

// The second plan counts the path chosen for the first route. So the first answer must do the same, or the same
// effects would need a third call.
func TestMCPTieTakeOfTwoRoutesOnOneTieLine(t *testing.T) {
	a, fa, fb, key := liveTieApp(t)
	two := map[string]any{"dst": "B MON 21"}
	look := mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(nil), tieAsk(two)))
	for i := range 2 {
		if dig(look, "routes", i, "paths", 0, "seen") == nil {
			t.Fatalf("look: %v", look)
		}
	}
	with := func(i int, more map[string]any) map[string]any {
		r := tieAsk(more)
		r["tie_lines"], r["seen"] = []string{"t1"}, dig(look, "routes", i, "paths", 0, "seen")
		return r
	}
	one := with(0, nil)
	delete(one, "seen")
	mcpRefused(t, a, key, "sode_take", "tie_confirm_needed", takeArgs(one, with(1, two)))
	mcpRefused(t, a, key, "sode_take", "tie_confirm_needed", takeArgs(with(0, nil), tieAsk(two)))
	sent := connectLog(fa, fb)
	got := mcpDo(t, a, key, "sode_take", takeArgs(with(0, nil), with(1, two)))
	if got["ok"] != true || got["connected"] != 2.0 {
		t.Fatalf("take: %v, sent %v", got, sent())
	}
}

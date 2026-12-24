package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

const mcpRouterB = "b2b2b2b2"

// mcpTwoRouters: router A (numberOffset 1) and B, with SHARED and VTR as true duplicates across them.
func mcpTwoRouters(t *testing.T, mut func(*config.Config)) (a *App, uidA string, fb *fakeRouter) {
	t.Helper()
	a, _, _ = takerApp(t, func(c *config.Config) {
		cy := mkUser(t, "Cy", "4321")
		cy.Role = config.RoleTrusted
		c.Users = append(c.Users, cy)
		b := moreRouter("B", "Second", "10.0.0.9:8910", 3)
		b.UID = mcpRouterB
		c.Routers = append(c.Routers[:1:1], b)
		c.Routers[0].Title, c.Routers[0].NumberOffset = "First", 1
		if mut != nil {
			mut(c)
		}
	})
	fb, b := addFakeUnit(t, a, a.r().cfg.Routers[1])
	uidA = a.r().cfg.Routers[0].UID
	a.mu.Lock()
	r := a.firstUnit().router
	r.srcNames = map[int]string{0: "CAM A 1", 1: "CAM A 2", 2: "Shared", 3: "VTR", 4: "CAM A 10", 5: " "}
	r.dstNames = map[int]string{0: "MON A001", 1: "MON A002", 2: "MON A003", 3: "REC", 4: "SHARED DST"}
	r.tally = map[int]map[int]int{0: {1: 0, 2: 0, 3: 1}, 1: {1: 2, 2: -1}, 2: {1: 0}}
	b.router.srcNames = map[int]string{0: "GFX 1", 7: "shared", 8: "VTR"}
	b.router.dstNames = map[int]string{0: "MON B001", 1: "REC 2", 2: "Shared Dst"}
	b.router.tally = map[int]map[int]int{0: {1: 7}, 1: {1: 0}}
	r.namesGen++
	r.tallyGen++
	b.router.namesGen++
	b.router.tallyGen++
	a.mu.Unlock()
	return a, uidA, fb
}

func dig(v any, keys ...any) any {
	for _, k := range keys {
		switch k := k.(type) {
		case string:
			m, _ := v.(map[string]any)
			v = m[k]
		case int:
			l, _ := v.([]any)
			if k >= len(l) {
				return nil
			}
			v = l[k]
		}
	}
	return v
}

func rowNames(v any) []string {
	out := []string{}
	l, _ := v.([]any)
	for _, r := range l {
		out = append(out, textOf(mapOf(r)["name"]))
	}
	return out
}

func TestMCPNamesSearch(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, nil)
	key := assistantKey(t, a, "Cy", nil)
	got := mcpDo(t, a, key, "sode_names", map[string]any{"find": "cam a1", "kind": "source"})
	if n := rowNames(dig(got, "routers", 0, "sources", "rows")); !slices.Equal(n, []string{"CAM A 1", "CAM A 10"}) || got["routersWithNoMatch"] != 1.0 {
		t.Fatalf("exact first: %v", got)
	}
	row := mapOf(dig(got, "routers", 0, "sources", "rows", 0))
	if row["n"] != 0.0 || row["shown"] != 1.0 || dig(got, "routers", 0, "router") != uidA || dig(got, "routers", 0, "title") != "First" {
		t.Fatalf("row: %v", got)
	}
	got = mcpDo(t, a, key, "sode_names", map[string]any{"find": "SHARED"})
	if len(got["routers"].([]any)) != 2 {
		t.Fatalf("every router: %v", got)
	}
	got = mcpDo(t, a, key, "sode_names", map[string]any{"router": uidA, "limit": 2})
	if dig(got, "routers", 0, "destinations", "total") != 5.0 || dig(got, "routers", 0, "destinations", "more") != 3.0 || !strings.Contains(textOf(got["note"]), "find") {
		t.Fatalf("no find: %v", got)
	}
	m := mcpRefused(t, a, key, "sode_names", "bad_argument", map[string]any{"search": "x"})
	if !strings.Contains(textOf(m["message"]), "find, kind, limit, router") {
		t.Fatalf("unknown argument: %v", m)
	}
	m = mcpRefused(t, a, key, "sode_names", "unknown_router", map[string]any{"router": "First"})
	if len(m["routers"].([]any)) != 2 || !strings.Contains(textOf(m["message"]), "router") {
		t.Fatalf("unknown router: %v", m)
	}
	mcpRefused(t, a, key, "sode_names", "bad_argument", map[string]any{"limit": 201})
	mcpRefused(t, a, key, "sode_names", "bad_argument", map[string]any{"kind": "camera"})
}

func TestMCPTallyFollowsBothWays(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, nil)
	key := assistantKey(t, a, "Cy", nil)
	got := mcpDo(t, a, key, "sode_tally", map[string]any{"dst": "mon a001"})
	d := mapOf(dig(got, "routers", 0, "destinations", 0))
	if d["name"] != "MON A001" || len(d["routes"].([]any)) != 2 || dig(d, "routes", 0, "src", "name") != "CAM A 1" ||
		!reflect.DeepEqual(dig(d, "routes", 0, "levels"), []any{1.0, 2.0}) || dig(got, "routers", 0, "levels", 0, "label") == nil {
		t.Fatalf("what feeds: %v", got)
	}
	got = mcpDo(t, a, key, "sode_tally", map[string]any{"src": "CAM A 1"})
	if n := rowNames(dig(got, "routers", 0, "destinations")); !slices.Equal(n, []string{"MON A001", "MON A003"}) {
		t.Fatalf("where it goes: %v", got)
	}
	if !reflect.DeepEqual(dig(got, "routers", 0, "destinations", 0, "otherLevels"), []any{3.0}) {
		t.Fatalf("other levels: %v", got)
	}
	got = mcpDo(t, a, key, "sode_tally", map[string]any{"dst_n": 1, "router": uidA})
	r := mapOf(dig(got, "routers", 0, "destinations", 0, "routes", 1))
	if src, has := r["src"]; !has || src != nil {
		t.Fatalf("nothing routed must be null: %v", got)
	}
	m := mcpRefused(t, a, key, "sode_tally", "router_needed", map[string]any{"dst_n": 1})
	if !strings.Contains(textOf(m["message"]), "dst_n") || len(m["routers"].([]any)) != 2 {
		t.Fatalf("router needed: %v", m)
	}
	got = mcpDo(t, a, key, "sode_tally", map[string]any{})
	if len(got["routers"].([]any)) != 2 || !strings.Contains(textOf(got["note"]), "dst") {
		t.Fatalf("no filter: %v", got)
	}
}

func TestMCPTallyFollowsATieLine(t *testing.T) {
	a, _, _, _ := tieApp(t, nil)
	a.r().cfg.API.RateLimit = 0
	key := assistantKey(t, a, "Ana", nil)
	uidA := a.r().cfg.Routers[0].UID
	a.mu.Lock()
	a.firstUnit().router.srcNames[3] = "CAM 3"
	a.firstUnit().router.namesGen++
	a.mu.Unlock()
	got := mcpDo(t, a, key, "sode_tally", map[string]any{"dst": "B MON 20"})
	r := dig(got, "routers", 0, "destinations", 0, "routes", 0)
	if dig(r, "via", 0, "name") != "TIE 3" || dig(r, "origin", "name") != "CAM 3" || dig(r, "origin", "router") != uidA {
		t.Fatalf("via and origin: %v", got)
	}
	got = mcpDo(t, a, key, "sode_tally", map[string]any{"src_n": 3, "router": uidA})
	all := string(mcpJSON(got))
	if !strings.Contains(all, "B MON 20") || !strings.Contains(all, "TO B") {
		t.Fatalf("source through the tie line: %s", all)
	}
}

func TestMCPTallyWithoutNamesIsNumbers(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, nil)
	key := assistantKey(t, a, "Cy", []string{config.ScopeTally})
	got := string(mcpJSON(mcpDo(t, a, key, "sode_tally", map[string]any{"dst_n": 0, "router": uidA})))
	if strings.Contains(got, "MON") || strings.Contains(got, "CAM") || strings.Contains(got, "shown") || !strings.Contains(got, `"src":{"n":1}`) {
		t.Fatalf("numbers only: %s", got)
	}
	m := mcpRefused(t, a, key, "sode_tally", "scope", map[string]any{"dst": "MON A001"})
	if !strings.Contains(textOf(m["message"]), `"names"`) {
		t.Fatalf("scope: %v", m)
	}
}

func TestMCPHiddenItemsStayHidden(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, func(c *config.Config) {
		srcs, dsts := []config.Ref{c.SourceRef(0, "")}, []config.Ref{c.DestinationRef(0, "")}
		u := mkUser(t, "Hal", "8765")
		u.Rights = config.Rights{Sources: &srcs, Dsts: &dsts, Visibility: config.VisHidden}
		c.Users = append(c.Users, u)
	})
	key := assistantKey(t, a, "Hal", nil)
	for tool, args := range map[string]map[string]any{
		"sode_names": {}, "sode_tally": {},
	} {
		got := string(mcpJSON(mcpDo(t, a, key, tool, args)))
		if !strings.Contains(got, "MON A001") || strings.Contains(got, "MON A002") || strings.Contains(got, "CAM A 2") || strings.Contains(got, "GFX") {
			t.Fatalf("%s: %s", tool, got)
		}
	}
	cell := func(c map[string]any) map[string]any {
		return map[string]any{"panel": map[string]any{"name": "P", "cells": []any{c}}}
	}
	for want, c := range map[string]map[string]any{
		"unknown_name": {"r": 1, "c": 1, "kind": "source", "name": "CAM A 2"},
		"unknown_item": {"r": 1, "c": 1, "kind": "source", "n": 1, "router": uidA},
	} {
		if m := mcpRefused(t, a, key, "sode_create_panel", want, cell(c)); strings.Contains(string(mcpJSON(m["candidates"])), "CAM A 2") {
			t.Fatalf("refusal shows a hidden item: %v", m)
		}
	}
}

func TestMCPNamesThatDoNotResolve(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, nil)
	key := assistantKey(t, a, "Cy", nil)
	try := func(want string, c map[string]any) map[string]any {
		c["r"], c["c"] = 1, 1
		return mcpRefused(t, a, key, "sode_create_panel", want, map[string]any{"panel": map[string]any{"name": "P", "cells": []any{c}}})
	}
	m := try("ambiguous_name", map[string]any{"kind": "source", "name": "shared"})
	if len(m["candidates"].([]any)) != 2 || !strings.Contains(textOf(m["message"]), "sk the user which one") || !strings.Contains(textOf(m["message"]), "cells[0]") {
		t.Fatalf("ambiguous: %v", m)
	}
	if c := mapOf(dig(m, "candidates", 0)); c["router"] != uidA || c["title"] != "First" || c["n"] != 2.0 || c["shown"] != 3.0 || c["name"] != "Shared" {
		t.Fatalf("candidate: %v", c)
	}
	m = try("unknown_name", map[string]any{"kind": "source", "name": "cam a"})
	if len(m["candidates"].([]any)) != 3 {
		t.Fatalf("near names: %v", m)
	}
	// 1 is the shown number of CAM A 1: the usual mistake.
	m = try("name_disagrees", map[string]any{"kind": "source", "name": "CAM A 1", "n": 1, "router": uidA})
	if n := rowNames(m["candidates"]); !slices.Equal(n, []string{"CAM A 2", "CAM A 1"}) {
		t.Fatalf("disagrees: %v", m)
	}
	try("router_needed", map[string]any{"kind": "source", "n": 1})
	if m = try("unknown_router", map[string]any{"kind": "source", "n": 1, "router": "nope"}); !strings.Contains(textOf(m["message"]), "cells[0]") {
		t.Fatalf("a router error names its argument: %v", m)
	}
	if len(a.panels.list()) != 0 {
		t.Fatal("a refused create made a panel")
	}
}

func seedHistory(t *testing.T, a *App, uid string, n int) {
	t.Helper()
	for i := range n {
		e := logstore.Entry{Time: time.Now(), Client: "Ana", Router: uid, Src: i % 40, SrcName: fmt.Sprintf("CAM %04d", i), Dst: i % 30, DstName: "MON", OK: true}
		for l := 1; l <= 17; l++ {
			e.Levels, e.Prev = append(e.Levels, l), append(e.Prev, [2]int{l, 1000 + l})
		}
		if i%2 == 0 {
			e.Actor = &logstore.Actor{Kind: actorUser, Name: "Ana", Assistant: true}
		}
		if err := a.hist.Append(&e); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMCPHistoryLimitAndFind(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, nil)
	seedHistory(t, a, uidA, 60)
	key := assistantKey(t, a, "Cy", nil)
	got := mcpDo(t, a, key, "sode_history", map[string]any{"limit": 3})
	es := got["entries"].([]any)
	if len(es) != 3 || dig(es, 0, "id") != 59.0 || got["before"] != 57.0 || dig(es, 0, "assistant") != nil || dig(es, 1, "assistant") != true {
		t.Fatalf("limit: %v", got)
	}
	got = mcpDo(t, a, key, "sode_history", map[string]any{"limit": 1, "before": 57})
	if dig(got, "entries", 0, "id") != 56.0 {
		t.Fatalf("before: %v", got)
	}
	got = mcpDo(t, a, key, "sode_history", map[string]any{"find": "cam 0004"})
	if es = got["entries"].([]any); len(es) != 1 || dig(es, 0, "id") != 4.0 {
		t.Fatalf("find: %v", got)
	}
}

func TestMCPWhoamiGivesTheReason(t *testing.T) {
	a, _, _ := mcpTwoRouters(t, nil)
	who := func(scopes []string) map[string]any {
		return mcpDo(t, a, assistantKey(t, a, "Cy", scopes), "sode_whoami", nil)
	}
	got := who(nil)
	if got["user"] != "Cy" || got["key"] != "Claude" || got["routers"] != 2.0 || !strings.Contains(textOf(got["take"]), "take scope") || strings.Contains(textOf(got["take"]), "Assistant takes") {
		t.Fatalf("no scope: %v", got)
	}
	take := []string{config.ScopeTake}
	if got = who(take); !strings.Contains(textOf(got["take"]), "Assistant takes is off") || got["protect"] != nil || !strings.Contains(textOf(got["never"]), "Protects") {
		t.Fatalf("switch off: %v", got)
	}
	lifeCommit(t, a, func(c *config.Config) { c.API.AssistantTakes = true })
	if got = who(take); got["take"] != "on" {
		t.Fatalf("switch on: %v", got)
	}
}

func TestMCPTakeByName(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, nil)
	key := assistantKey(t, a, "Cy", append(slices.Clone(assistantDefaultScopes), config.ScopeTake))
	routes := func(rs ...any) map[string]any { return map[string]any{"take": map[string]any{"routes": rs}} }
	one := routes(map[string]any{"src": "cam a 2", "dst": map[string]any{"router": uidA, "name": "MON A003"}, "levels": []int{1}})
	if m := mcpRefused(t, a, key, "sode_take", "scope", one); !strings.Contains(textOf(m["message"]), "Assistant takes is off") {
		t.Fatalf("switch off: %v", m)
	}
	lifeCommit(t, a, func(c *config.Config) { c.API.AssistantTakes = true })
	got := mcpDo(t, a, key, "sode_take", one)
	r := mapOf(dig(got, "results", 0))
	if got["ok"] != true || dig(r, "src", "n") != 1.0 || dig(r, "dst", "name") != "MON A003" || r["result"] != "connected" || r["entry"] == nil {
		t.Fatalf("take: %v", got)
	}
	e, _ := a.hist.Get(int(r["entry"].(float64)))
	if e.Src != 1 || e.Dst != 2 || e.Actor == nil || !e.Actor.Assistant {
		t.Fatalf("entry: %+v", e)
	}
	before := e.ID
	mcpRefused(t, a, key, "sode_take", "ambiguous_name", routes(map[string]any{"src": "VTR", "dst": "MON A003"}))
	mcpRefused(t, a, key, "sode_take", "name_disagrees", routes(map[string]any{"src": map[string]any{"router": uidA, "n": 1, "name": "CAM A 1"}, "dst": "MON A003"}))
	mcpRefused(t, a, key, "sode_take", "bad_argument", routes(map[string]any{"src": "CAM A 1", "dst": "MON A003", "ties": []any{}}))
	mcpRefused(t, a, key, "sode_take", "bad_argument", routes(slices.Repeat([]any{map[string]any{"src": "CAM A 1", "dst": "MON A003"}}, 51)...))
	if m, code := mcpTry(t, a, key, "sode_take", routes(map[string]any{"src": "CAM A 1", "dst": "MON B001"})); code != "no_path" ||
		!strings.Contains(textOf(m["message"]), "no tie line goes from") || m["routes"] != nil {
		t.Fatalf("across routers: %s %v", code, m)
	}
	if page, _ := a.hist.Page(-1, 1); page[0].ID != before {
		t.Fatalf("a refused take made entry %+v", page[0])
	}
}

func TestMCPTakeAnswerKeepsEveryRow(t *testing.T) {
	rows, got := make([]mcpTakeRow, mcpTakeMax), apiTakeOut{}
	levels := make([]int, 256)
	for i := range levels {
		levels[i] = i + 1
	}
	for i := range rows {
		rows[i] = mcpTakeRow{Src: mcpRef{Router: "abcdef01", N: 65535, Name: strings.Repeat("Ü", 60)}, Dst: mcpRef{Router: "abcdef01", N: 65535, Name: strings.Repeat("Ü", 60)}}
		got.Results = append(got.Results, apiRouteOut{Levels: levels, Result: "failed", Error: strings.Repeat("x", 500), Entry: ptr(1000000 + i)})
	}
	text, isErr := mcpText(mcpTakeTools[0], takeAnswer(rows, got), nil)
	if isErr || len(text) > mcpAnswerMax || strings.Count(text, `"result":"failed"`) != mcpTakeMax || !strings.Contains(text, `"failed":50`) {
		t.Fatalf("%d bytes, %v: %s", len(text), isErr, cut(text, 400))
	}
}

func TestMCPInnerCallsCountTowardTheRateLimit(t *testing.T) {
	a, _, _ := mcpTwoRouters(t, func(c *config.Config) { c.API.RateLimit = 6 })
	key := assistantKey(t, a, "Cy", nil)
	// The call itself, the routers and two name lists.
	mcpDo(t, a, key, "sode_names", map[string]any{"find": "mon"})
	m := mcpRefused(t, a, key, "sode_names", "rate_limited", map[string]any{"find": "mon"})
	if !regexp.MustCompile(`Wait \d+ seconds`).MatchString(textOf(m["message"])) {
		t.Fatalf("no wait: %v", m)
	}
}

func fullPanel(t *testing.T, a *App, key, ref string) map[string]any {
	t.Helper()
	rec := apiSend(a, "GET", "/api/v1/panels/"+ref, key, "")
	if rec.Code != 200 {
		t.Fatalf("read %s: %d %s", ref, rec.Code, rec.Body)
	}
	return apiBody(t, rec)
}

func TestMCPUpdateKeepsTheRestOfThePanel(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, nil)
	owner := userKey(t, a, "Cy")
	id := makePanel(t, a, owner, `{"name":"Desk","slug":"desk","acts":"public","rows":4,"cols":4,"future":{"x":1},
		"clientRights":{"sources":[{"router":"`+uidA+`","n":0}],"visibility":"readonly"},
		"settings":{"mode":"take","guard":true,"kiosk":true,"levels":{"`+mcpRouterB+`":[1]}},
		"pages":[{"id":"one","name":"Main","cells":[
			{"r":1,"c":1,"rs":2,"cs":2,"kind":"source","n":0,"router":"`+uidA+`","caption":"Wide","art":"icon:camera","artB":"3","hideText":true,"levels":[1,2]},
			{"r":1,"c":3,"rs":1,"cs":1,"kind":"destination","n":0,"router":"`+uidA+`"},
			{"r":4,"c":4,"rs":1,"cs":1,"kind":"take","odd":"kept"}]},
			{"id":"two","name":"More","enabled":false,"cells":[{"r":1,"c":1,"rs":1,"cs":1,"kind":"goToPage","page":"one"}]}]}`)
	key := assistantKey(t, a, "Cy", nil)
	was := fullPanel(t, a, owner, id)
	got := mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": "desk", "cells": []any{map[string]any{"r": 1, "c": 1, "kind": "source", "name": "GFX 1"}}})
	if c := mapOf(dig(got, "cells", 0)); c["name"] != "GFX 1" || c["router"] != mcpRouterB || c["caption"] != "Wide" || c["rs"] != 2.0 {
		t.Fatalf("answer: %v", got)
	}
	now := fullPanel(t, a, owner, id)
	cell := mapOf(dig(now, "pages", 0, "cells", 0))
	if cell["name"] != "GFX 1" || cell["n"] != 0.0 || cell["router"] != mcpRouterB {
		t.Fatalf("cell: %v", cell)
	}
	old := mapOf(dig(was, "pages", 0, "cells", 0))
	cell["name"], cell["router"] = old["name"], old["router"]
	if was["rev"] == now["rev"] {
		t.Fatal("rev did not move")
	}
	now["rev"] = was["rev"]
	if !reflect.DeepEqual(was, now) {
		t.Fatalf("more changed:\n%s\n%s", mcpJSON(was), mcpJSON(now))
	}
	// Settings merge key by key.
	mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": id, "set": map[string]any{"settings": map[string]any{"mode": "instant", "guard": nil}}})
	if s := mapOf(fullPanel(t, a, owner, id)["settings"]); s["mode"] != "instant" || s["guard"] != nil || s["kiosk"] != true {
		t.Fatalf("settings: %v", s)
	}
	bad := func(c map[string]any) {
		t.Helper()
		mcpRefused(t, a, key, "sode_update_panel", "bad_argument", map[string]any{"panel": id, "cells": []any{c}})
	}
	bad(map[string]any{"r": 2, "c": 2, "kind": "take"})                    // inside the merged cell
	bad(map[string]any{"r": 1, "c": 3, "name": "REC"})                     // no kind must not clear
	bad(map[string]any{"r": 5, "c": 1, "kind": "take"})                    // outside
	bad(map[string]any{"r": 3, "c": 4, "rs": 2, "kind": "take"})           // over the Take cell
	bad(map[string]any{"r": 1, "c": 1, "page": 3, "kind": "take"})         // no such Page
	bad(map[string]any{"r": 1, "c": 1, "kind": "take", "colour": "green"}) // a wrong word
	got = mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": id, "cells": []any{map[string]any{"r": 1, "c": 1}, map[string]any{"page": 2, "r": 2, "c": 1, "kind": "goToPage", "toPage": 1}}})
	now = fullPanel(t, a, owner, id)
	if dig(got, "cells", 0, "cleared") != true || len(dig(now, "pages", 0, "cells").([]any)) != 2 || dig(now, "pages", 1, "cells", 1, "page") != "one" {
		t.Fatalf("clear and Page 2: %v %v", got, now["pages"])
	}
	mcpRefused(t, a, key, "sode_update_panel", "bad_argument", map[string]any{"panel": id, "body": map[string]any{}})
	if m := mcpRefused(t, a, key, "sode_get_panel", "not_found", map[string]any{"panel": "nope"}); !strings.Contains(textOf(m["message"]), "sode_list_panels") {
		t.Fatalf("missing: %v", m)
	}
}

// Another save can land between the read and the save of the tool. The save is then refused, and the assistant is told
// which tool reads the panel again.
func TestMCPStaleSaveSaysReadAgain(t *testing.T) {
	a := panelsApp(t)
	owner := userKey(t, a, "Cy")
	id := makePanel(t, a, owner, `{"name":"Desk","cells":[]}`)
	r := httptest.NewRequest("POST", mcpPath, nil)
	r.Header.Set("Authorization", "Bearer "+assistantKey(t, a, "Cy", nil))
	x := &mcpRun{a: a, r: r}
	p, err := x.panelRead(id)
	if err != nil {
		t.Fatal(err)
	}
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, owner, `{"name":"Other","cells":[]}`); rec.Code != 200 {
		t.Fatalf("the other save: %d %s", rec.Code, rec.Body)
	}
	p["name"] = "Mine"
	_, err = x.send("PUT", "/panels/"+id, nil, p)
	var no *mcpRefusal
	if !errors.As(err, &no) || no.Code != "conflict" || !strings.Contains(no.Message, "Nothing was saved") || !strings.Contains(no.Message, "Read the panel again with sode_get_panel") {
		t.Fatalf("stale save: %v", err)
	}
	if now := fullPanel(t, a, owner, id); now["name"] != "Other" {
		t.Fatalf("the stale save changed the panel: %v", now["name"])
	}
}

func TestMCPPresetCellFollowsItsName(t *testing.T) {
	a, _, _ := mcpTwoRouters(t, func(c *config.Config) {
		c.Presets = append(c.Presets, config.Preset{ID: "studio-b", Name: "Studio B", Items: []config.PresetItem{presetItem(1, nil, 2)}})
		for i := range c.Presets {
			for j := range c.Presets[i].Items {
				it := &c.Presets[i].Items[j]
				it.Src.Router, it.Dsts[0].Router = c.Routers[0].UID, c.Routers[0].UID
			}
		}
	})
	key := assistantKey(t, a, "Cy", nil)
	got := mcpDo(t, a, key, "sode_create_panel", map[string]any{"panel": map[string]any{"name": "P", "cells": []any{map[string]any{"r": 1, "c": 1, "kind": "preset", "name": "studio a"}}}})
	id := textOf(got["panel"])
	mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": id, "cells": []any{map[string]any{"r": 1, "c": 1, "kind": "preset", "name": "Studio B"}}})
	if c := mapOf(dig(fullPanel(t, a, key, id), "pages", 0, "cells", 0)); c["id"] != "studio-b" || c["name"] != "Studio B" || c["scope"] != "everyone" {
		t.Fatalf("preset cell: %v", c)
	}
	got = mcpDo(t, a, key, "sode_presets", map[string]any{"find": "studio b"})
	if dig(got, "full", "items", 0, "src", "n") != 1.0 {
		t.Fatalf("full preset: %v", got)
	}
}

func TestMCPGridPanel(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, nil)
	key := assistantKey(t, a, "Cy", nil)
	id := makePanel(t, a, userKey(t, a, "Cy"), `{"name":"G","type":"grid","destinations":{"members":[{"router":"`+uidA+`","n":0}]}}`)
	got := mcpDo(t, a, key, "sode_get_panel", map[string]any{"panel": id})
	if dig(got, "sources", "members") != "all" || dig(got, "destinations", "members", 0, "name") != "MON A001" {
		t.Fatalf("grid: %v", got)
	}
	mcpRefused(t, a, key, "sode_update_panel", "bad_argument", map[string]any{"panel": id, "cells": []any{map[string]any{"r": 1, "c": 1}}})
	mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": id, "set": map[string]any{"name": "Grid 2"}})
	if p := fullPanel(t, a, key, id); p["name"] != "Grid 2" || dig(p, "destinations", "members", 0, "n") != 0.0 {
		t.Fatalf("grid after a rename: %v", p)
	}
}

func TestMCPToolHints(t *testing.T) {
	for _, tl := range mcpTools {
		h := tl.Annotations
		if tl.Title == "" || h.OpenWorld {
			t.Errorf("%s: title %q, open world %v", tl.Name, tl.Title, h.OpenWorld)
		}
		want := map[string]mcpHints{"sode_create_panel": {}, "sode_update_panel": {Destructive: true}, "sode_take": {Destructive: true},
			"sode_take_preset": {Destructive: true}, "sode_undo": {Destructive: true}}
		w, writes := want[tl.Name]
		if !writes {
			w = mcpReads
		}
		if h != w {
			t.Errorf("%s: %+v, want %+v", tl.Name, h, w)
		}
	}
}

var toolWord = regexp.MustCompile("`(sode_[a-z_]+)`")

func TestSkillNamesRealTools(t *testing.T) {
	for _, f := range []string{"../../assistant/sode-studio/SKILL.md", "../../docs/api.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, m := range toolWord.FindAllStringSubmatch(string(b), -1) {
			seen[m[1]] = true
			if _, ok := toolNamed(m[1]); !ok && !strings.HasPrefix(m[1], "sode_ses") {
				t.Errorf("%s names %s, which is not a tool", f, m[1])
			}
		}
		for _, tl := range mcpTools {
			if !seen[tl.Name] {
				t.Errorf("%s does not name %s", f, tl.Name)
			}
		}
	}
}

// mcpLarge: two 2500 by 750 routers with a different source on each of 17 levels. It has 600 History entries and
// 40 panels, one of them with 16 full Pages.
func mcpLarge(t *testing.T) (a *App, key, uidA string) {
	t.Helper()
	a, uidA, _ = mcpTwoRouters(t, func(c *config.Config) {
		c.API.AssistantTakes, c.API.RateLimit = true, 0
		c.Routers[0].Levels, c.Routers[1].Levels = 17, 17
	})
	a.mu.Lock()
	for i, u := range a.unitsInOrder(a.r()) {
		side := string(rune('A' + i))
		u.router.srcNames, u.router.dstNames, u.router.tally = map[int]string{}, map[int]string{}, map[int]map[int]int{}
		for n := range 2500 {
			u.router.srcNames[n] = fmt.Sprintf("CAM %s%04d <&>", side, n+1)
		}
		for n := range 750 {
			u.router.dstNames[n] = fmt.Sprintf("MON %s%03d", side, n+1)
			ls := map[int]int{}
			for l := range 17 {
				ls[l+1] = (n + l*100) % 2500
			}
			u.router.tally[n] = ls
		}
		u.router.namesGen++
		u.router.tallyGen++
	}
	a.mu.Unlock()
	seedHistory(t, a, uidA, 600)
	owner := userKey(t, a, "Cy")
	cells := []string{}
	for i := range 32 {
		cells = append(cells, fmt.Sprintf(`{"r":%d,"c":%d,"kind":"source","n":%d,"router":%q,"caption":"A caption of forty characters, at the most","levels":[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17]}`, i/8+1, i%8+1, i, uidA))
	}
	page := `{"name":"A Page with quite a long name","cells":[` + strings.Join(cells, ",") + `]}`
	makePanel(t, a, owner, `{"name":"Full","slug":"full","pages":[`+strings.Repeat(page+",", 15)+page+`]}`)
	for i := range 39 {
		makePanel(t, a, owner, fmt.Sprintf(`{"name":"Panel with a rather long name, number %d","slug":"panel-%d"}`, i, i))
	}
	return a, assistantKey(t, a, "Cy", append(slices.Clone(assistantDefaultScopes), config.ScopeTake)), uidA
}

func TestMCPAnswersStayUnderTheLimitOnALargeRouter(t *testing.T) {
	slowTest(t)
	a, key, uidA := mcpLarge(t)
	// Straight into the runtime: a save allows 30 presets in a list.
	rt := *a.r()
	rt.cfg.Presets = nil
	for i := range 100 {
		p := config.Preset{ID: fmt.Sprintf("pr-%d", i), Name: fmt.Sprintf("Preset number %d", i)}
		for j := range 40 {
			p.Items = append(p.Items, config.PresetItem{Src: rt.cfg.SourceRef(j, "CAM A LONG NAME"), Dsts: []config.Ref{rt.cfg.DestinationRef(j, "MON A LONG NAME")}, Levels: []int{1}})
		}
		rt.cfg.Presets = append(rt.cfg.Presets, p)
	}
	// The most that one preset can hold.
	wide := config.Preset{ID: "wide", Name: "Wide"}
	for j := range config.MaxPresetTotal {
		wide.Items = append(wide.Items, config.PresetItem{Src: rt.cfg.SourceRef(j, "CAM"), Dsts: []config.Ref{rt.cfg.DestinationRef(j, "MON")}, Levels: []int{1}})
	}
	rt.cfg.Presets = append(rt.cfg.Presets, wide)
	a.rt.Store(&rt)
	var cells, routes []any
	for i := range 32 {
		cells = append(cells, map[string]any{"r": i/8 + 1, "c": i%8 + 1, "kind": "source", "name": fmt.Sprintf("CAM A%04d <&>", i+100)})
	}
	for i := range mcpTakeMax {
		routes = append(routes, map[string]any{"src": fmt.Sprintf("CAM A%04d <&>", i+1), "dst": fmt.Sprintf("MON A%03d", i+1)})
	}
	var pages []any
	for range 16 {
		pages = append(pages, map[string]any{"name": "Page", "cells": cells})
	}
	var removed []any
	for i := range 15 {
		removed = append(removed, map[string]any{"page": i + 2, "name": fullPageName(t, a, key, i+1)})
	}
	page, _ := a.hist.Page(-1, 1)
	last := page[0].ID
	cases := map[string][]map[string]any{
		"sode_whoami": {{}}, "sode_status": {{}}, "sode_routers": {{}},
		"sode_names":        {{}, {"limit": 200}, {"find": "mon"}, {"find": "a", "limit": 200}, {"router": uidA, "kind": "source", "limit": 200}},
		"sode_tally":        {{}, {"limit": 100}, {"dst": "mon", "limit": 100}, {"src": "cam", "limit": 100}, {"dst_n": 5, "router": uidA}},
		"sode_presets":      {{}, {"limit": 200}, {"find": "Preset number 7"}},
		"sode_history":      {{}, {"limit": 100}, {"find": "cam", "limit": 100}},
		"sode_list_panels":  {{}, {"limit": 200}},
		"sode_get_panel":    {{"panel": "full"}, {"panel": "full", "page": 16}},
		"sode_create_panel": {{"panel": map[string]any{"name": "New", "pages": pages}}},
		"sode_update_panel": {{"panel": "full", "set": map[string]any{"name": "Full 2"}, "cells": cells},
			{"panel": "full", "cells": cells, "pages": map[string]any{"remove": removed}}},
		"sode_panel_link":  {{"panel": "full"}},
		"sode_take":        {{"take": map[string]any{"routes": routes}}},
		"sode_take_preset": {{"name": "Wide"}},
		"sode_undo":        {{"entry": last}},
	}
	for _, tl := range mcpTools {
		if len(cases[tl.Name]) == 0 {
			t.Errorf("%s has no case in this test", tl.Name)
		}
		for _, args := range cases[tl.Name] {
			// mcpDo fails on an answer over the limit and on the guard's refusal.
			m := mcpDo(t, a, key, tl.Name, args)
			if len(m) == 1 && m["note"] != nil {
				t.Errorf("%s: only the guard's note", tl.Name)
			}
			t.Logf("%s: %d bytes", tl.Name, len(mcpJSON(m)))
		}
	}
	// Both lists show, however long the first one is.
	got := mcpDo(t, a, key, "sode_names", map[string]any{"limit": 200})
	for i := range 2 {
		if l, _ := dig(got, "routers", i, "destinations", "rows").([]any); len(l) < 10 {
			t.Errorf("router %d: %d destinations", i, len(l))
		}
	}
	got = mcpDo(t, a, key, "sode_get_panel", map[string]any{"panel": "full"})
	if len(got["cells"].([]any)) != 32 && got["more"] == nil {
		t.Errorf("cells lost with no word: %v", got["note"])
	}
}

func fullPageName(t *testing.T, a *App, key string, i int) string {
	t.Helper()
	return textOf(dig(fullPanel(t, a, key, "full"), "pages", i, "name"))
}

func TestMCPBuildsTheMonitorPanelByName(t *testing.T) {
	slowTest(t)
	a, key, uidA := mcpLarge(t)
	found := mcpDo(t, a, key, "sode_names", map[string]any{"find": "MON A00", "kind": "destination"})
	if n := rowNames(dig(found, "routers", 0, "destinations", "rows")); !slices.Equal(n[:4], []string{"MON A001", "MON A002", "MON A003", "MON A004"}) {
		t.Fatalf("monitors: %v", n)
	}
	var cells []any
	for i := range 4 {
		cells = append(cells, map[string]any{"r": 1, "c": i + 1, "kind": "source", "name": fmt.Sprintf("CAM A%04d <&>", i+1)},
			map[string]any{"r": 2, "c": i + 1, "kind": "destination", "name": fmt.Sprintf("MON A%03d", i+1)})
	}
	mcpDo(t, a, key, "sode_create_panel", map[string]any{"panel": map[string]any{"name": "Director", "slug": "director", "acts": "session", "rows": 2, "cols": 4,
		"settings": map[string]any{"mode": "instant"}, "pages": []any{map[string]any{"name": "Main", "cells": cells}}}})
	p, ok := a.panels.bySlug("director")
	if !ok || p.Acts != panelActsSession || p.Settings["mode"] != "instant" || len(p.Pages[0].Cells) != 8 {
		t.Fatalf("panel: %+v", p)
	}
	for _, c := range p.Pages[0].Cells {
		b, _ := json.Marshal(c)
		if n, _ := whole(c["n"]); c["router"] != uidA || n < 0 || n > 3 || textOf(c["name"]) == "" {
			t.Errorf("cell %s", b)
		}
	}
	got := mcpDo(t, a, key, "sode_tally", map[string]any{"dst": "MON A003"})
	if dig(got, "routers", 0, "destinations", 0, "routes", 0, "src", "name") != "CAM A0003 <&>" {
		t.Fatalf("what feeds MON A003: %v", got)
	}
}

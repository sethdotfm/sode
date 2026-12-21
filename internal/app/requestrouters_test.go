package app

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

const reqRouterB = "b9b9b9b9b9b9b9b9"

// blankPreset is a preset as a request sends it with no router.
func blankPreset() []config.Preset {
	return []config.Preset{{ID: "p", Name: "P", Items: []config.PresetItem{presetItem(1, []int{1}, 2)}}}
}

// With one router, a preset and Rights with no router name that router.
func TestRequestBlankRouterIsTheOneRouter(t *testing.T) {
	a := userApp(t, false)
	uid := a.r().cfg.Routers[0].UID
	if err := a.SavePresets(adminClient(t, a), blankPreset()); err != nil {
		t.Fatal(err)
	}
	if it := a.r().cfg.Presets[0].Items[0]; it.Src.Router != uid || it.Dsts[0].Router != uid {
		t.Errorf("preset item %+v, want router %s", it, uid)
	}
	res, err := a.saveKeys(adminClient(t, a), map[string]any{"guestRights": map[string]any{
		"sources": []map[string]any{{"n": 3}}, "levels": []int{1}}})
	if err != nil {
		t.Fatal(err)
	}
	if k, r := firstRefused(res); k != "" {
		t.Fatalf("%s refused: %+v", k, r)
	}
	g := a.r().cfg.GuestRights
	if (*g.Sources)[0].Router != uid || len(g.Levels[uid]) != 1 || g.Levels[""] != nil {
		t.Errorf("guest rights %+v", g)
	}
}

// With two or more routers, a preset or Rights with no router is refused, never put on the default router.
func TestRequestBlankRouterRefusedWithTwoRouters(t *testing.T) {
	a := userApp(t, false)
	addRouter(t, a, reqRouterB, "B", map[int]string{}, map[int]string{})
	if err := a.SavePresets(adminClient(t, a), blankPreset()); !errors.Is(err, errRouterNeeded) {
		t.Errorf("preset with no router: %v, want errRouterNeeded", err)
	}
	for _, rights := range []map[string]any{
		{"sources": []map[string]any{{"n": 3}}},
		{"levels": []int{1}},
	} {
		res, err := a.saveKeys(adminClient(t, a), map[string]any{"guestRights": rights})
		if err != nil {
			t.Fatal(err)
		}
		if k, r := firstRefused(res); k != "guestRights" || r.Err != errRouterNeeded.Error() {
			t.Errorf("rights %v: %s %+v", rights, k, r)
		}
	}
	named := blankPreset()
	named[0].Items[0] = config.PresetItem{Src: config.Ref{Router: reqRouterB, N: 1}, Dsts: []config.Ref{{Router: reqRouterB, N: 2}}, Levels: []int{1}}
	if err := a.SavePresets(adminClient(t, a), named); err != nil {
		t.Errorf("preset that names its router: %v", err)
	}
	if _, err := ownClientRights(config.User{}, &config.Rights{Levels: config.RouterLevels{"": {1}}}, nil, a.r().cfg); !errors.Is(err, errRouterNeeded) {
		t.Errorf("own client rights with no router: %v", err)
	}
}

// Rights that name a router Sode does not have are refused. A preset item on an unknown router is not refused: it is
// Broken (config's validatePresets).
func TestRequestUnknownRouterRefused(t *testing.T) {
	a := userApp(t, false)
	res, err := a.saveKeys(adminClient(t, a), map[string]any{"guestRights": map[string]any{
		"sources": []map[string]any{{"router": "nosuchrouter", "n": 3}}}})
	if err != nil {
		t.Fatal(err)
	}
	if k, _ := firstRefused(res); k != "guestRights" {
		t.Errorf("rights on an unknown router: %+v", res)
	}
}

// The API gives 400 router_needed for a body with no router while Sode has two or more routers.
func TestAPIBodyRouterNeeded(t *testing.T) {
	rec := httptest.NewRecorder()
	failWith(rec, errRouterNeeded)
	if rec.Code != http.StatusBadRequest || apiErrCode(t, rec) != "router_needed" {
		t.Errorf("%d %s", rec.Code, rec.Body)
	}
}

// Sode has two or more routers. A panel or template body is 400 router_needed when a cell, a Grid item, a fixed
// destination or a level list has no router. The same body that names the router saves.
func TestPanelBodyBlankRouterWithTwoRouters(t *testing.T) {
	a := panelsApp(t)
	uid := a.r().cfg.Routers[0].UID
	addRouter(t, a, reqRouterB, "B", map[int]string{}, map[int]string{})
	ana := userKey(t, a, "Ana")
	for _, c := range []struct{ blank, named string }{
		{`{"name":"W","cells":[{"kind":"source","n":1}]}`,
			`{"name":"W","cells":[{"kind":"source","router":"` + uid + `","n":1}]}`},
		{`{"name":"W","settings":{"fixedDests":[{"n":2}]}}`,
			`{"name":"W","settings":{"fixedDests":[{"router":"` + uid + `","n":2}]}}`},
		{`{"name":"W","settings":{"levels":[1]}}`,
			`{"name":"W","settings":{"levels":{"` + uid + `":[1]}}}`},
		{`{"name":"G","type":"grid","settings":{"mode":"take"},"sources":{"members":[{"n":1}]},"destinations":{"members":[]}}`,
			`{"name":"G","type":"grid","settings":{"mode":"take"},"sources":{"members":[{"router":"` + reqRouterB + `","n":1}]},"destinations":{"members":[]}}`},
	} {
		wantErr(t, apiSend(a, "POST", "/api/v1/panels", ana, c.blank), 400, "router_needed")
		if rec := apiSend(a, "POST", "/api/v1/panels", ana, c.named); rec.Code != 201 {
			t.Errorf("%s: %d %s", c.named, rec.Code, rec.Body)
		}
	}
	wantErr(t, apiSend(a, "POST", "/api/v1/panel-templates", ana,
		`{"name":"T","scope":"me","dests":true,"settings":{"fixedDests":[{"n":3}]},"cells":[]}`), 400, "router_needed")
	// A fixed destination on a router Sode does not have is refused.
	wantErr(t, apiSend(a, "POST", "/api/v1/panels", ana, `{"name":"W","settings":{"fixedDests":[{"router":"nosuchrouter","n":2}]}}`), 400, "bad_request")
}

// With one router the same blank bodies name that router.
func TestPanelBodyBlankRouterWithOneRouter(t *testing.T) {
	a := panelsApp(t)
	uid := a.r().cfg.Routers[0].UID
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"W","cells":[{"kind":"source","n":1,"levels":[1]}],"settings":{"levels":[1]}}`)
	p := readPanel(t, a, ana, id)
	if lv, _ := p["settings"].(map[string]any)["levels"].(map[string]any); lv[uid] == nil {
		t.Errorf("levels %v", p["settings"])
	}
	g := makePanel(t, a, ana, `{"name":"G","type":"grid","settings":{"mode":"take"},"sources":{"members":[{"n":1}]},"destinations":{"members":[]}}`)
	if m := readPanel(t, a, ana, g)["sources"].(map[string]any)["members"].([]any)[0].(map[string]any); m["router"] != uid {
		t.Errorf("grid member %v", m)
	}
}

// planPreset reads a blank router as routerUIDOf does: with one router it fires there. With two or more routers, or a
// router Sode does not have, the route is left out.
func TestPlanPresetBlankRouter(t *testing.T) {
	a, _ := apiTestApp(t, nil)
	p := blankPreset()[0]
	plan, perr := planPreset(a, a.r(), p)
	if perr != nil || len(plan.Items) != 1 || plan.Items[0].Router != a.r().cfg.Routers[0].UID {
		t.Fatalf("one router: %+v %v", plan, perr)
	}
	addRouter(t, a, reqRouterB, "B", map[int]string{1: "B CAM"}, map[int]string{2: "B MON"})
	if plan, _ := planPreset(a, a.r(), p); plan != nil && len(plan.Items) != 0 {
		t.Errorf("two routers, blank router: %+v", plan)
	}
	p.Items[0].Src.Router, p.Items[0].Dsts[0].Router = "nosuchrouter", "nosuchrouter"
	if plan, _ := planPreset(a, a.r(), p); plan != nil && len(plan.Items) != 0 {
		t.Errorf("unknown router: %+v", plan)
	}
}

// record keeps the router that its caller names. A blank router stays blank and is never the default router.
func TestRecordKeepsTheCallersRouter(t *testing.T) {
	a := userApp(t, false)
	addRouter(t, a, reqRouterB, "B", map[int]string{}, map[int]string{})
	a.record(&logstore.Entry{Src: 1, Dst: 2, Prev: [][2]int{}, OK: true, Ext: true, Router: reqRouterB})
	a.record(&logstore.Entry{Src: 1, Dst: 3, Prev: [][2]int{}, OK: true, Ext: true})
	es, _ := a.hist.Page(-1, 5)
	got := map[int]string{}
	for _, e := range es {
		got[e.Dst] = e.Router
	}
	if got[2] != reqRouterB || got[3] == a.r().cfg.DefaultRouter().UID {
		t.Errorf("entry routers %v", got)
	}
}

package app

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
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

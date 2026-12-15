package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The first router on the server (routerunit.go): what a blank router UID and an unknown router UID give.

// unit, unitOrFirst and knownRouter read a blank UID as the first router. unitOrFirst gives no unit for a UID that no
// unit has, so a request with such a UID never goes to the first router.
func TestBlankRouterUIDIsTheFirstUnit(t *testing.T) {
	a, fs := threeRouters(t)
	first, b := fs[0].u, fs[1].u
	if a.firstUnit() != first {
		t.Fatalf("firstUnit is %s", a.firstUnit().uid())
	}
	if u, ok := a.unit(""); !ok || u != first {
		t.Errorf(`unit("") = %v %v, want the first unit`, u, ok)
	}
	if _, ok := a.unit("gone"); ok {
		t.Error(`unit("gone") has a unit`)
	}
	for _, uid := range []string{"", first.uid()} {
		if a.unitOrFirst(uid) != first {
			t.Errorf("unitOrFirst(%q) is %s, want the first unit", uid, a.unitOrFirst(uid).uid())
		}
	}
	if u := a.unitOrFirst("gone"); u != nil {
		t.Errorf(`unitOrFirst("gone") is %s, want no unit`, u.uid())
	}
	if a.unitOrFirst(b.uid()) != b {
		t.Error("unitOrFirst of router B")
	}
	for uid, want := range map[string]bool{"": true, first.uid(): true, b.uid(): true, "gone": false} {
		if got := a.knownRouter(uid); got != want {
			t.Errorf("knownRouter(%q) = %v, want %v", uid, got, want)
		}
	}
}

// A commit can give the first router a UID that no unit has yet. Until syncUnitsMu, unitOfRouter gives the first unit
// for that UID, and unit gives nothing.
func TestUnitOfRouterTakesTheNewFirstUIDBeforeTheRename(t *testing.T) {
	a, fs := threeRouters(t)
	cfg := a.r().cfg
	cfg.Routers = append([]config.Router(nil), cfg.Routers...)
	cfg.Routers[0].UID = "newfirst"
	if _, ok := a.unit("newfirst"); ok {
		t.Fatal("a unit has the new UID before the rename")
	}
	if u, ok := a.unitOfRouter(cfg, "newfirst"); !ok || u != fs[0].u {
		t.Errorf("unitOfRouter of the new first UID = %v %v, want the first unit", u, ok)
	}
	if u, ok := a.unitOfRouter(cfg, ""); !ok || u != fs[0].u {
		t.Errorf("unitOfRouter of a blank UID = %v %v, want the first unit", u, ok)
	}
	if _, ok := a.unitOfRouter(cfg, "gone"); ok {
		t.Error("unitOfRouter of an unknown UID has a unit")
	}
}

// A sync can give the first router a UID that no unit has, while the old first UID left the settings. Then the first
// unit stays and gets the new UID (renameFirstMu). The unit object, its link and its state stay; only the key moves.
func TestSyncRenamesTheFirstUnit(t *testing.T) {
	a, fs := threeRouters(t)
	first := fs[0].u
	old := first.uid()
	r := *a.r()
	r.cfg.Routers = append([]config.Router(nil), r.cfg.Routers...)
	r.cfg.Routers[0].UID = "newfirst"
	a.mu.Lock()
	added, gone := a.syncUnitsMu(&r)
	a.mu.Unlock()
	if len(added) != 0 || len(gone) != 0 {
		t.Errorf("added %d, gone %d: want the unit kept", len(added), len(gone))
	}
	if first.uid() != "newfirst" || a.firstUnit() != first || a.units()["newfirst"] != first {
		t.Errorf("first unit uid %q, units %v", first.uid(), a.units())
	}
	if _, ok := a.units()[old]; ok {
		t.Error("the old UID still has a unit")
	}
}

// A blank UID follows the default router: after a reorder it names the new first router, not the router it named
// before. So a stored blank UID is not a stable reference to one router.
func TestBlankRouterUIDFollowsTheReorder(t *testing.T) {
	a, fs := threeRouters(t)
	r := *a.r()
	rs := r.cfg.Routers
	r.cfg.Routers = []config.Router{rs[1], rs[0], rs[2]}
	a.mu.Lock()
	a.syncUnitsMu(&r)
	a.mu.Unlock()
	if a.unitOrFirst("") != fs[1].u {
		t.Errorf(`after the reorder unitOrFirst("") is %s, want router B`, a.unitOrFirst("").uid())
	}
}

// A Protect record of a router that left the settings sends nothing. The default router's Protects and its pending
// hold changes stay as they are.
func TestProtectsOfAnUnknownRouterSendNothing(t *testing.T) {
	a, fs := threeRouters(t)
	next := registerAll(a, &client{ip: "10.0.0.50"})
	a.mu.Lock()
	fs[0].u.router.pendProt = []protChange{{Dst: 4, Level: 1, Dev: 9}}
	a.broadcastProtectsMu("gone")
	pend := len(fs[0].u.router.pendProt)
	a.mu.Unlock()
	for _, m := range next() {
		if m["t"] == "protected" {
			t.Errorf("a record of an unknown router sent %v", m)
		}
	}
	if pend != 1 {
		t.Errorf("the default router has %d pending hold changes, want 1", pend)
	}
	a.mu.Lock()
	a.broadcastProtectsMu(fs[0].u.uid())
	a.mu.Unlock()
	var got bool
	for _, m := range next() {
		got = got || m["t"] == "protected" && m["routerUid"] == fs[0].u.uid()
	}
	if !got {
		t.Error("the default router's record sent no protected message")
	}
}

// A commit can give the default router a UID that no unit has yet. Until the rename, a preset save and an export
// still use the default router's names. A UID with no unit gives no names.
func TestNamesOfTheNewFirstUIDBeforeTheRename(t *testing.T) {
	a, fs := threeRouters(t)
	a.mu.Lock()
	fs[0].u.router.dstNames = map[int]string{4: "VTR 4"}
	fs[1].u.router.dstNames = map[int]string{4: "B 4"}
	a.mu.Unlock()
	cfg := a.r().cfg
	cfg.Routers = append([]config.Router(nil), cfg.Routers...)
	cfg.Routers[0].UID = "newfirst"
	preset := func() []config.Preset {
		return []config.Preset{{ID: "p", Name: "P", Items: []config.PresetItem{{Src: config.Ref{N: 1}, Dsts: []config.Ref{{N: 4}}}}}}
	}
	if got := a.namePresets(cfg, "newfirst", preset())[0].Items[0].Dsts[0].Name; got != "VTR 4" {
		t.Errorf("preset of the new first UID: destination name %q, want VTR 4", got)
	}
	if got := a.namePresets(cfg, "gone", preset())[0].Items[0].Dsts[0].Name; got != "" {
		t.Errorf("preset of an unknown UID: destination name %q, want none", got)
	}
	if tb := a.liveNamesTable(cfg, "newfirst"); len(tb.Destinations) != 1 || tb.Destinations[0].Name != "VTR 4" || tb.Router != "newfirst" {
		t.Errorf("export of the new first UID: %+v", tb)
	}
	if tb := a.liveNamesTable(cfg, "gone"); len(tb.Sources)+len(tb.Destinations) != 0 {
		t.Errorf("export of an unknown UID: %+v, want an empty table", tb)
	}
}

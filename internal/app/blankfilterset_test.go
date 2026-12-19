package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// A filter set with no router and a number term was made for the one router, the first. When the first router goes,
// the set is listed and marked Broken (kind router) with no UID written. A set that names the UID is marked too.
func TestBlankFilterSetWithNumbersIsMarkedWhenTheFirstRouterGoes(t *testing.T) {
	a, _ := threeRouters(t)
	cfg := a.r().cfg
	first := cfg.Routers[0].UID
	cfg.FilterSets = []config.FilterSet{{ID: "blank", Name: "Blank", Dst: "3"}, {ID: "named", Name: "Named", Router: first, Dst: "3"}}
	uses := map[string]bool{}
	for _, u := range routerUses(cfg, nil, first) {
		uses[u.Name] = true
	}
	if !uses["Blank"] || !uses["Named"] {
		t.Errorf("routerUses of the first router lists %v, want Blank and Named", uses)
	}
	dropRouter(&cfg, first)
	b := cfg.FilterSets[0].Broken
	if len(b) != 1 || b[0].Kind != config.MissingRouter || b[0].Ref.Router != first {
		t.Errorf("the blank set is marked %v, want one router mark", b)
	}
	if cfg.FilterSets[0].Router != "" {
		t.Errorf("the blank set got router %q", cfg.FilterSets[0].Router)
	}
	if len(cfg.FilterSets[1].Broken) == 0 {
		t.Error("the set that names the first router is not marked")
	}
}

// A set with no router and only name terms names no number, so it belongs to no router. A range term counts as a
// number, and so does a text that does not parse.
func TestBlankFilterSetKeepsNamesOnly(t *testing.T) {
	a, _ := threeRouters(t)
	cfg := a.r().cfg
	first := cfg.Routers[0].UID
	cfg.FilterSets = []config.FilterSet{
		{ID: "names", Name: "Names", Dst: "cam, /^mon/"},
		{ID: "range", Name: "Range", Src: "cam", Dst: "1-4"},
		{ID: "bad", Name: "Bad", Dst: "\"open"},
	}
	for _, u := range routerUses(cfg, nil, first) {
		if u.Name == "Names" {
			t.Error("the set with name terms only is listed")
		}
	}
	dropRouter(&cfg, first)
	for i, want := range []bool{false, true, true} {
		if got := len(cfg.FilterSets[i].Broken) > 0; got != want {
			t.Errorf("set %s: marked %v, want %v", cfg.FilterSets[i].Name, got, want)
		}
	}
}

// Removal of a router that is not the first leaves the first router, which the blank set was made for.
func TestBlankFilterSetStaysWhenAnotherRouterGoes(t *testing.T) {
	a, _ := threeRouters(t)
	cfg := a.r().cfg
	other := cfg.Routers[1].UID
	cfg.FilterSets = []config.FilterSet{{ID: "blank", Name: "Blank", Dst: "3"}}
	if u := routerUses(cfg, nil, other); len(u) != 0 {
		t.Errorf("routerUses lists %v", u)
	}
	dropRouter(&cfg, other)
	if b := cfg.FilterSets[0].Broken; len(b) != 0 {
		t.Errorf("the blank set is marked %v", b)
	}
}

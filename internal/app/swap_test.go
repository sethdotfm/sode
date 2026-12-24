package app

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// swapApp: Ada (Administrator), Ana and Bo (Standard), 50 named sources and destinations read twice. Destination
// 23 as shown is N 22 (numberOffset 1). Every item below uses it, except Bo's "Keep".
func swapApp(t *testing.T) (*App, string) {
	t.Helper()
	a := futureApp(t, "routers: [{address: 127.0.0.1:1}]\nusers:\n  - name: a\n  - name: b\n")
	var srcs, dsts []string
	for i := 1; i <= 50; i++ {
		srcs, dsts = append(srcs, fmt.Sprintf("CAM %d", i)), append(dsts, fmt.Sprintf("MON %d", i))
	}
	readNames(a, srcs, dsts)
	readNames(a, srcs, dsts)
	uid := a.r().cfg.Routers[0].UID
	ref := func(n int, name string) config.Ref { return config.Ref{Router: uid, N: n, Name: name} }
	preset := func(id, name string, dsts ...config.Ref) config.Preset {
		return config.Preset{ID: id, Name: name, Items: []config.PresetItem{{Src: ref(0, "CAM 1"), Dsts: dsts}}}
	}
	a.cfgMu.Lock()
	err := a.commit(func(c *config.Config) error {
		c.Presets = []config.Preset{
			preset("p1", "Studio", ref(22, "MON 23"), ref(39, "MON 40")),
			preset("p2", "Spare", ref(22, "MON 23")),
		}
		c.Presets[0].Broken = []config.Missing{{Kind: config.MissingDestination, Ref: ref(22, "MON 23")}}
		c.FilterSets = []config.FilterSet{{Name: "Desk", Dst: `23, !"MON 23", MON`, Sode: true}}
		for i := range c.Users {
			u := &c.Users[i]
			switch u.Name {
			case "Ana":
				u.Profile.Presets = []config.Preset{preset("a1", "Ana's", ref(22, "MON 23"))}
			case "Bo":
				u.Profile.Presets = []config.Preset{preset("b1", "Bo's", ref(22, "MON 23")), preset("b2", "Keep", ref(5, "MON 6"))}
				u.Profile.FilterSets = []config.FilterSet{{Name: "Mine", Dst: `"MON 23"`, Sode: true}}
			}
		}
		return nil
	}, commitOpts{})
	a.cfgMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	cells := []map[string]any{{"kind": "destination", "router": uid, "n": 22, "name": "MON 23"}}
	for _, who := range []string{"Ana", "Bo"} {
		if _, err := a.panels.create(Panel{Name: who + " desk", Owner: userID(t, a, who), Rows: 1, Cols: 1,
			Pages: []PanelPage{{ID: "pg-1", Enabled: true, Cells: cells}}}); err != nil {
			t.Fatal(err)
		}
	}
	return a, uid
}

// A Request approval card shows the staged Swap with every count, panels too, and writes nothing.
func TestSwapShowsOnApprovalCard(t *testing.T) {
	a, _ := swapApp(t)
	req, _ := json.Marshal(swapReq{Side: config.MissingDestination, From: 22, To: 39,
		Items: []string{"preset/everyone/p1", "panel/" + panelNamed(t, a, "Ana desk").ID}})
	ch, _ := a.askChanges(map[string]fieldEdit{swapKey: {Value: req}}, config.RoleAdministrator)
	if len(ch) != 1 || ch[0].Key != swapKey || string(ch[0].New) != `{"Ana":1,"Everyone":1}` {
		t.Fatalf("card changes: %+v", ch)
	}
	if dstCellN(panelNamed(t, a, "Ana desk")) != 22 {
		t.Fatal("the card wrote the panel")
	}
}

func swapItems(t *testing.T, r map[string]any) map[string]map[string]any {
	t.Helper()
	if r["ok"] != true {
		t.Fatalf("swapList: %v", r)
	}
	out := map[string]map[string]any{}
	l, _ := r["items"].([]any)
	for _, x := range l {
		it := x.(map[string]any)
		out[it["name"].(string)] = it
	}
	return out
}

func panelNamed(t *testing.T, a *App, name string) Panel {
	t.Helper()
	for _, p := range a.panels.list() {
		if p.Name == name {
			return p
		}
	}
	t.Fatalf("no panel %s", name)
	return Panel{}
}

func dstCellN(p Panel) int {
	r, _ := cellRef(p.Pages[0].Cells[0])
	return r.N
}

func swapProfile(a *App, name string) config.Profile {
	u, _ := a.r().cfg.FindUserByName(name)
	return u.Profile
}

func TestSwapDestinationUpdatesEveryTickedItem(t *testing.T) {
	a, uid := swapApp(t)
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.signIn("Ada", "2468")
	list := swapItems(t, p.ask("swapList", 1, map[string]any{"swap": map[string]any{"side": "destination", "from": 22}}))
	for _, name := range []string{"Studio", "Spare", "Desk", "Ana's", "Bo's", "Mine", "Ana desk", "Bo desk"} {
		if list[name] == nil {
			t.Fatalf("swapList left out %s: %v", name, list)
		}
	}
	if list["Keep"] != nil {
		t.Fatalf("swapList has an item that does not use destination 23: %v", list["Keep"])
	}
	if list["Studio"]["broken"] != true || list["Spare"]["broken"] == true {
		t.Fatalf("broken flags: Studio %v, Spare %v", list["Studio"], list["Spare"])
	}
	if list["Ana's"]["owner"] != "Ana" || list["Studio"]["owner"] != "" {
		t.Fatalf("owners: %v %v", list["Ana's"], list["Studio"])
	}
	var ticked []string
	for name, it := range list {
		if name != "Spare" {
			ticked = append(ticked, it["id"].(string))
		}
	}
	r := p.ask("settingsSave", 2, map[string]any{"fields": map[string]any{
		"swap": map[string]any{"value": map[string]any{"router": uid, "side": "destination", "from": 22, "to": 39, "items": ticked}},
	}})
	wantSaved(t, r, "swap")

	cfg := a.r().cfg
	studio, spare := cfg.Presets[0], cfg.Presets[1]
	if d := studio.Items[0].Dsts; len(d) != 1 || d[0].N != 39 || d[0].Name != "MON 40" {
		t.Errorf("Studio holds 23 and 40; want one destination 40, got %+v", d)
	}
	if len(studio.Broken) != 0 {
		t.Errorf("Studio keeps the Broken mark of destination 23: %+v", studio.Broken)
	}
	if spare.Items[0].Dsts[0].N != 22 {
		t.Errorf("Spare was not ticked but changed: %+v", spare.Items[0].Dsts)
	}
	if got := cfg.FilterSets[0].Dst; got != `40, !"MON 40", MON` {
		t.Errorf("Desk filter = %q", got)
	}
	if d := swapProfile(a, "Ana").Presets[0].Items[0].Dsts[0]; d.N != 39 || d.Name != "MON 40" {
		t.Errorf("Ana's preset: %+v", d)
	}
	bo := swapProfile(a, "Bo")
	if bo.Presets[0].Items[0].Dsts[0].N != 39 || bo.Presets[1].Items[0].Dsts[0].N != 5 {
		t.Errorf("Bo's presets: %+v", bo.Presets)
	}
	if bo.FilterSets[0].Dst != `"MON 40"` {
		t.Errorf("Bo's filter set: %q", bo.FilterSets[0].Dst)
	}
	for _, name := range []string{"Ana desk", "Bo desk"} {
		if n := dstCellN(panelNamed(t, a, name)); n != 39 {
			t.Errorf("%s: cell n = %d", name, n)
		}
	}

	rows := waitSaves(t, a, 1)
	f, ok := fieldsByKey(rows[0])["swap"]
	if !ok {
		t.Fatalf("no swap field in the Settings saves row: %+v", rows[0].Save)
	}
	var counts map[string]int
	if err := json.Unmarshal(f.New, &counts); err != nil {
		t.Fatal(err)
	}
	if want := map[string]int{"Everyone": 2, "Ana": 2, "Bo": 3}; !mapsEqual(counts, want) {
		t.Errorf("counts per owner = %v, want %v (label %q)", counts, want, f.Label)
	}
	if f.Label != "Swap destination 23 for 40" {
		t.Errorf("label = %q", f.Label)
	}
}

func mapsEqual(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func TestSwapMineTouchesOnlyOwnItems(t *testing.T) {
	a, uid := swapApp(t)
	defer startLog(t, a)()
	admin := dialPeer(t, a)
	admin.signIn("Ada", "2468")
	all := swapItems(t, admin.ask("swapList", 1, map[string]any{"swap": map[string]any{"side": "destination", "from": 22}}))

	p := dialPeer(t, a)
	p.signIn("Bo", "567890")
	mine := swapItems(t, p.ask("swapList", 1, map[string]any{"swap": map[string]any{"side": "destination", "from": 22, "mine": true}}))
	got := slices.Sorted(func(yield func(string) bool) {
		for k := range mine {
			if !yield(k) {
				return
			}
		}
	})
	if want := []string{"Bo desk", "Bo's", "Mine"}; !slices.Equal(got, want) {
		t.Fatalf("Bo's list = %v, want %v", got, want)
	}
	if r := p.ask("swapList", 2, map[string]any{"swap": map[string]any{"side": "destination", "from": 22}}); r["ok"] == true {
		t.Fatalf("a Standard user listed everyone's items: %v", r)
	}
	var ids []string
	for _, it := range all {
		ids = append(ids, it["id"].(string))
	}
	r := p.ask("swapMine", 3, map[string]any{"swap": map[string]any{"router": uid, "side": "destination", "from": 22, "to": 39, "items": ids}})
	if r["ok"] != true {
		t.Fatalf("swapMine: %v", r)
	}
	cfg := a.r().cfg
	if cfg.Presets[0].Items[0].Dsts[0].N != 22 || cfg.FilterSets[0].Dst != `23, !"MON 23", MON` {
		t.Errorf("Bo's Swap changed Everyone items: %+v %q", cfg.Presets[0].Items[0].Dsts, cfg.FilterSets[0].Dst)
	}
	if swapProfile(a, "Ana").Presets[0].Items[0].Dsts[0].N != 22 || dstCellN(panelNamed(t, a, "Ana desk")) != 22 {
		t.Errorf("Bo's Swap changed Ana's items")
	}
	bo := swapProfile(a, "Bo")
	if bo.Presets[0].Items[0].Dsts[0].N != 39 || bo.FilterSets[0].Dst != `"MON 40"` || dstCellN(panelNamed(t, a, "Bo desk")) != 39 {
		t.Errorf("Bo's own items not swapped: %+v %q", bo.Presets[0].Items[0].Dsts, bo.FilterSets[0].Dst)
	}
	sv := p.ask("settingsSave", 4, map[string]any{"fields": map[string]any{
		"swap": map[string]any{"value": map[string]any{"router": uid, "side": "destination", "from": 22, "to": 39, "items": ids}},
	}})
	wantRefused(t, sv, "swap", "needs Approval")
}

func TestSwapSourceFilterNumberTermsUseShownNumbers(t *testing.T) {
	sw := swapper{uid: "r", from: 2, to: 11, off: 1, toName: `CAM "12"`, fromNames: []string{"CAM 3"}}
	s := config.FilterSet{Src: `3,  "cam 3" , 'CAM 3', /CAM 3/, 2-4, !3`}
	if !sw.filterSet(&s) {
		t.Fatal("not changed")
	}
	if want := `12,  "CAM ""12""" , 'CAM 3', /CAM 3/, 2-4, !12`; s.Src != want {
		t.Fatalf("src = %q, want %q", s.Src, want)
	}
}

// A filter set with no router is no router: with two or more routers the Swap changes none of its number terms.
func TestSwapSkipsNumberTermsOfABlankSetWithTwoRouters(t *testing.T) {
	sw := swapper{uid: "r", many: true, from: 2, to: 11, off: 1, toName: "CAM 12", fromNames: []string{"CAM 3"}}
	s := config.FilterSet{Src: `3, "CAM 3", !3`}
	if !sw.filterSet(&s) || s.Src != `3, "CAM 12", !3` {
		t.Errorf("blank set: %q", s.Src)
	}
	s = config.FilterSet{Router: "r", Src: `3, !3`}
	if !sw.filterSet(&s) || s.Src != `12, !12` {
		t.Errorf("set on the router: %q", s.Src)
	}
	s = config.FilterSet{Src: "3"}
	if sw.filterSet(&s) || s.Src != "3" {
		t.Errorf("blank set of number terms only: %q", s.Src)
	}
}

// The exact terms of a filter set with no router match on every router. With two or more routers, the Swap on any
// router renames such a term only when that changes nothing on the other routers. So no other router has the old name
// or the new one, and To has a name. A number term would mean no number.
func TestSwapRenamesExactTermsOfABlankSetOnlyWhenNoOtherRouterHasThem(t *testing.T) {
	sw := func(elsewhere ...string) swapper {
		o := map[string]bool{}
		for _, n := range elsewhere {
			o[normName(n)] = true
		}
		return swapper{uid: "b", many: true, from: 2, to: 11, off: 1, toName: "CAM 12", fromNames: []string{"CAM 3"}, elsewhere: o}
	}
	marked := []config.Missing{{Kind: config.MissingSource, Ref: config.Ref{N: -1, Name: "CAM 3"}}}
	s := config.FilterSet{Src: `"CAM 3"`, Broken: marked}
	if b := sw(); !b.filterSet(&s) || s.Src != `"CAM 12"` || len(s.Broken) != 0 {
		t.Errorf("not the default router, no other router has the names: %q %+v", s.Src, s.Broken)
	}
	for _, other := range []string{"CAM 3", "cam 12"} {
		s = config.FilterSet{Src: `"CAM 3"`}
		if b := sw(other); b.filterSet(&s) || s.Src != `"CAM 3"` {
			t.Errorf("another router has %q: %q", other, s.Src)
		}
	}
	s = config.FilterSet{Src: `"CAM 3"`}
	noName := sw()
	noName.toName = ""
	if noName.filterSet(&s) || s.Src != `"CAM 3"` {
		t.Errorf("To has no name: %q", s.Src)
	}
	s = config.FilterSet{Router: "a", Src: `"CAM 3"`}
	if b := sw(); b.filterSet(&s) {
		t.Errorf("a set of router A: %q", s.Src)
	}
}

// The stored panel keeps its list; only the edge and fixed destinations change.
func TestSwapGridEdgeAndFixedDestinations(t *testing.T) {
	a, uid := swapApp(t)
	ref := func(n int, name string) config.Ref { return config.Ref{Router: uid, N: n, Name: name} }
	grid, err := a.panels.create(Panel{Name: "Grid", Type: panelTypeGrid, Owner: userID(t, a, "Bo"),
		Settings: map[string]any{panelFixedKey: []config.Ref{ref(22, "MON 23"), ref(39, "MON 40")}},
		Sources:  &GridEdge{Members: GridMembers{All: true}},
		Destinations: &GridEdge{
			Members: GridMembers{List: []config.Ref{ref(22, "MON 23"), ref(39, "MON 40"), ref(5, "MON 6")}},
			Items:   []GridItem{{Router: uid, N: 22, Name: "MON 23", Art: "old"}, {Router: uid, N: 39, Name: "MON 40", Art: "kept"}},
		}})
	if err != nil {
		t.Fatal(err)
	}
	p := dialPeer(t, a)
	p.signIn("Bo", "567890")
	list := swapItems(t, p.ask("swapList", 1, map[string]any{"swap": map[string]any{"side": "destination", "from": 22, "mine": true}}))
	if list["Grid"] == nil {
		t.Fatalf("Grid not listed: %v", list)
	}
	if got, _ := a.panels.Get(grid.ID); got.Rev != grid.Rev || got.Destinations.Members.List[0].N != 22 || dstCellN(panelNamed(t, a, "Bo desk")) != 22 {
		t.Fatalf("the list changed a stored panel: %+v", got.Destinations)
	}
	r := p.ask("swapMine", 2, map[string]any{"swap": map[string]any{"router": uid, "side": "destination", "from": 22, "to": 39,
		"items": []string{list["Grid"]["id"].(string)}}})
	if r["ok"] != true {
		t.Fatalf("swapMine: %v", r)
	}
	got, _ := a.panels.Get(grid.ID)
	var ns []int
	for _, m := range got.Destinations.Members.List {
		ns = append(ns, m.N)
	}
	if !slices.Equal(ns, []int{39, 5}) {
		t.Errorf("members = %v, want [39 5]", ns)
	}
	if it := got.Destinations.Items; len(it) != 1 || it[0].N != 39 || it[0].Art != "kept" {
		t.Errorf("items = %+v, want To's settings kept", it)
	}
	if fixed, _ := fixedList(got.Settings[panelFixedKey]); len(fixed) != 1 || fixed[0].N != 39 {
		t.Errorf("fixed = %+v", fixed)
	}
	if dstCellN(panelNamed(t, a, "Bo desk")) != 22 {
		t.Error("an unticked panel changed")
	}
}

func TestSwapSourceChangesPresetSource(t *testing.T) {
	sw := swapper{uid: "r", from: 0, to: 4, toName: "CAM 5", fromNames: []string{"CAM 1"}}
	p := config.Preset{Items: []config.PresetItem{{Src: config.Ref{Router: "r", N: 0, Name: "CAM 1"}, Dsts: []config.Ref{{Router: "r", N: 0}}}},
		Moved: []config.Missing{{Kind: config.MissingSource, Ref: config.Ref{Router: "r", N: 0}}}}
	if !sw.preset(&p) || p.Items[0].Src.N != 4 || p.Items[0].Src.Name != "CAM 5" || p.Items[0].Dsts[0].N != 0 || len(p.Moved) != 0 {
		t.Fatalf("preset = %+v", p)
	}
	sw.fromNames = append(sw.fromNames, "CAM 5")
	s := config.FilterSet{Src: `"cam 5"`}
	if sw.filterSet(&s) {
		t.Fatalf("a term that already names To changed: %q", s.Src)
	}
}

// A Swap that would take a user's Me items past the profile cap is refused and writes nothing.
func TestSwapMineRefusedPastProfileCap(t *testing.T) {
	a, uid := swapApp(t)
	bo := userID(t, a, "Bo")
	var ps []config.Preset
	var ids []string
	for i := range 3 {
		p := config.Preset{ID: fmt.Sprintf("big%d", i), Name: fmt.Sprintf("Big %d", i)}
		for range 80 {
			p.Items = append(p.Items, config.PresetItem{Src: config.Ref{Router: uid}, Dsts: []config.Ref{{Router: uid, N: 22}}})
		}
		ps, ids = append(ps, p), append(ids, "preset/"+bo+"/"+p.ID)
	}
	a.cfgMu.Lock()
	err := a.commit(func(c *config.Config) error {
		for i := range c.Users {
			if c.Users[i].ID != bo {
				continue
			}
			pr := &c.Users[i].Profile
			pr.Presets, pr.FilterSets, pr.Prefs = ps, nil, map[string]string{"pad": ""}
			b, _ := json.Marshal(pr)
			pr.Prefs["pad"] = strings.Repeat("x", config.MaxProfileBytes-len(b)-200)
		}
		return nil
	}, commitOpts{})
	a.cfgMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	before := swapProfile(a, "Bo")
	p := dialPeer(t, a)
	p.signIn("Bo", "567890")
	r := p.ask("swapMine", 1, map[string]any{"swap": map[string]any{"router": uid, "side": "destination", "from": 22, "to": 39, "items": ids}})
	if r["ok"] == true || !strings.Contains(fmt.Sprint(r["err"]), "too large") {
		t.Fatalf("swapMine passed the cap: %v", r)
	}
	if after := swapProfile(a, "Bo"); !reflect.DeepEqual(after.Presets, before.Presets) {
		t.Fatal("a refused Swap changed Bo's presets")
	}
	if err := a.r().cfg.Validate(); err != nil {
		t.Fatal(err)
	}
}

// Swap lists each tie line with an end on From, and moves an end only when it is ticked. A user's own Swap never
// lists one.
func TestSwapTieLines(t *testing.T) {
	ref := func(router string, n int, name string) config.Ref {
		return config.Ref{Router: router, N: n, Name: name}
	}
	c := config.Config{TieLines: []config.TieLine{
		{ID: "t3", Name: "TIE 3", From: ref("r", 22, "MON 23"), To: ref("s", 1, "FROM A"), Moved: []config.Missing{
			{Kind: config.MissingDestination, Ref: ref("r", 22, "MON 23"), Now: "MON 23 OLD"},
			{Kind: config.MissingSource, Ref: ref("s", 1, "FROM A"), Now: "FROM A NEW"},
		}},
		{ID: "t4", Name: "TIE 4", From: ref("r", 22, "MON 23"), To: ref("s", 2, "FROM A 2")},
		{ID: "t5", Name: "TIE 5", From: ref("s", 22, "B MON"), To: ref("r", 22, "CAM 23")},
	}}
	sw := swapper{uid: "r", dst: true, from: 22, to: 39, toName: "MON 40"}
	var got []string
	listed := c.Clone()
	sw.config(&listed, "", everyItem, func(it swapItem) { got = append(got, it.ID+" "+it.Kind+" "+it.Name) })
	if want := []string{"tieLine/t3 tieLine TIE 3", "tieLine/t4 tieLine TIE 4"}; !slices.Equal(got, want) {
		t.Fatalf("listed %v, want %v", got, want)
	}
	got = nil
	mine := c.Clone()
	sw.config(&mine, "u1", everyItem, func(it swapItem) { got = append(got, it.ID) })
	if len(got) != 0 || !reflect.DeepEqual(mine.TieLines, c.TieLines) {
		t.Fatalf("a user's own Swap listed or moved tie lines: %v", got)
	}

	saved := c.Clone()
	sw.config(&saved, "", pickOf([]string{"tieLine/t3"}), func(swapItem) {})
	t3, t4 := saved.TieLines[0], saved.TieLines[1]
	if t3.From.N != 39 || t3.From.Name != "MON 40" || t3.Name != "TIE 3" || t3.To.N != 1 {
		t.Errorf("TIE 3 %+v", t3)
	}
	if len(t3.Moved) != 1 || t3.Moved[0].Kind != config.MissingSource {
		t.Errorf("TIE 3 marks %+v, want only the source end's", t3.Moved)
	}
	if t4.From.N != 22 || saved.TieLines[2].To.N != 22 {
		t.Errorf("an unticked tie line moved: %+v %+v", t4, saved.TieLines[2])
	}
	if c.TieLines[0].From.N != 22 || len(c.TieLines[0].Moved) != 2 {
		t.Errorf("the Swap changed the list it was given: %+v", c.TieLines[0])
	}
}

// A Swap on router B changes only router B's references, in router B's own numbering, and its Settings saves row
// names the router. Router A's preset and a filter set with no router (router A's) keep their numbers.
func TestSwapOnSecondRouter(t *testing.T) {
	a := futureApp(t, "routers:\n  - {address: 127.0.0.1:1}\n  - {address: 127.0.0.1:2, prefix: B, title: Stage 2, numberOffset: 0}\n")
	defer startLog(t, a)()
	uids := routerUIDs(a)
	ua, ub := uids[0], uids[1]
	var dsts []string
	for i := 1; i <= 50; i++ {
		dsts = append(dsts, fmt.Sprintf("B MON %d", i))
	}
	u, _ := a.unit(ub)
	readUnitNames(a, u, []string{"B CAM 1"}, dsts)
	ref := func(router string, n int) config.Ref { return config.Ref{Router: router, N: n, Name: "x"} }
	a.cfgMu.Lock()
	err := a.commit(func(c *config.Config) error {
		c.Presets = []config.Preset{
			{ID: "pa", Name: "On A", Items: []config.PresetItem{{Src: ref(ua, 0), Dsts: []config.Ref{ref(ua, 22)}}}},
			{ID: "pb", Name: "On B", Items: []config.PresetItem{{Src: ref(ub, 0), Dsts: []config.Ref{ref(ub, 22)}}}},
		}
		c.FilterSets = []config.FilterSet{{Name: "A desk", Dst: "23", Sode: true}, {Name: "B desk", Router: ub, Dst: "22", Sode: true}}
		return nil
	}, commitOpts{})
	a.cfgMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	p := dialPeer(t, a)
	p.signIn("Ada", "2468")
	list := swapItems(t, p.ask("swapList", 1, map[string]any{"swap": map[string]any{"router": ub, "side": "destination", "from": 22}}))
	if len(list) != 2 || list["On B"] == nil || list["B desk"] == nil {
		t.Fatalf("router B's list: %v", list)
	}
	r := p.ask("settingsSave", 2, map[string]any{"fields": map[string]any{
		"swap": map[string]any{"value": map[string]any{"router": ub, "side": "destination", "from": 22, "to": 39,
			"items": []any{list["On B"]["id"], list["B desk"]["id"]}}},
	}})
	wantSaved(t, r, "swap")
	cfg := a.r().cfg
	if d := cfg.Presets[1].Items[0].Dsts[0]; d.N != 39 || d.Name != "B MON 40" || d.Router != ub {
		t.Errorf("router B's preset: %+v", d)
	}
	if d := cfg.Presets[0].Items[0].Dsts[0]; d.N != 22 {
		t.Errorf("router A's preset changed: %+v", d)
	}
	if fa, fb := cfg.FilterSets[0].Dst, cfg.FilterSets[1].Dst; fa != "23" || fb != "39" {
		t.Errorf("filter sets: A %q, B %q", fa, fb)
	}
	if f := fieldsByKey(waitSaves(t, a, 1)[0])["swap"]; f.Label != "Swap destination 22 for 39 on B Stage 2" {
		t.Errorf("label = %q", f.Label)
	}
	if r := p.ask("swapList", 3, map[string]any{"swap": map[string]any{"router": "nope", "side": "destination", "from": 22}}); r["ok"] == true {
		t.Errorf("an unknown router listed: %v", r)
	}
}

func TestSwapMineNeedsALiveSignIn(t *testing.T) {
	a, uid := swapApp(t)
	c, _ := signedIn(t, a, "10.0.0.1", "567890")
	held, _ := signedIn(t, a, "10.0.0.2", "567890")
	req := swapReq{Router: uid, Side: config.MissingDestination, From: 22, To: 39, Items: []string{"preset/" + userID(t, a, "Bo") + "/b1"}}
	a.UserLock(held)
	if held.userID() == "" {
		t.Fatal("the Lock signed the page out")
	}
	if n, err := a.swapMine(held, req); err == nil || n != 0 {
		t.Errorf("under the Lock: swapped %d items, err %v", n, err)
	}
	newPin(t, a, "Bo", "246813")
	if n, err := a.swapMine(c, req); err == nil || n != 0 {
		t.Errorf("after a new PIN: swapped %d items, err %v", n, err)
	}
	if got := swapProfile(a, "Bo").Presets[0].Items[0].Dsts[0].N; got != 22 {
		t.Errorf("the preset has destination %d", got)
	}
	if _, err := a.swapList(c, swapReq{Router: uid, Side: config.MissingDestination, From: 22, Mine: true}); err == nil {
		t.Error("the list of own items was given")
	}
}

package app

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// liveThree is threeApp with an assistant key of Ana and Assistant takes on.
func liveThree(t *testing.T, mut func(*config.Config)) (a *App, fa, fb, fc *fakeRouter, key string) {
	t.Helper()
	a, fa, fb, fc, _ = threeApp(t, mut)
	a.mu.Lock()
	b, c := a.units()[uidB].router, a.units()[uidC].router
	a.firstUnit().router.dstNames[1], b.srcNames[7], b.dstNames[30], c.dstNames[2], c.dstNames[3] = "MON 1", "B VTR", "TO C", "C MON 2", "C MON 3"
	a.mu.Unlock()
	lifeCommit(t, a, func(c *config.Config) { c.API.AssistantTakes = true })
	return a, fa, fb, fc, assistantKey(t, a, "Ana", takeScopes)
}

// feedAsk routes CAM 4 to TO B, the upstream end of TIE 3.
func feedAsk(more map[string]any) map[string]any {
	r := map[string]any{"src": "CAM 4", "dst": "TO B", "levels": []int{1}}
	for k, v := range more {
		r[k] = v
	}
	return r
}

func firstPath(m map[string]any) map[string]any { return mapOf(dig(m, "routes", 0, "paths", 0)) }

func wireOf(a *App, level int) int {
	return a.r().levelsOf(a.r().cfg.Routers[0].UID).byUI[level].Wire
}

func TestMCPTakeThatFeedsATieLine(t *testing.T) {
	a, fa, fb, fc, key := liveThree(t, nil)
	sentA, sentB, sentC := fa.sends(), fb.sends(), fc.sends()
	look := mcpDo(t, a, key, "sode_take", takeArgs(feedAsk(nil), map[string]any{"src": "CAM 4", "dst": map[string]any{"router": a.r().cfg.Routers[0].UID, "n": 1}, "levels": []int{1}}))
	if fa.sends() != sentA || fb.sends() != sentB || fc.sends() != sentC || look["sent"] != false {
		t.Fatalf("the first call sent something: %v", look)
	}
	p := firstPath(look)
	text := fmt.Sprint(p["affected"])
	// C MON 1 is two tie lines away.
	for _, w := range []string{"B MON 20", "B MON 21", "C MON 1", "A.4"} {
		if !strings.Contains(text, w) {
			t.Errorf("no %q in %s", w, text)
		}
	}
	if dig(p, "feeds", 0) != "TIE 3" || p["tie_lines"] != nil || p["unknown"] != nil || !strings.Contains(textOf(p["affectedWillGet"]), "CAM 4 on level 1") ||
		!strings.Contains(textOf(p["summary"]), "4 other destinations") || dig(look, "routes", 0, "dstNow", 0, "src") == nil || !strings.HasPrefix(textOf(look["otherRoutes"]), "1 route ") {
		t.Fatalf("look: %v", look)
	}
	seen := p["seen"]
	sent := connectLog(fa, fb)
	mcpRefused(t, a, key, "sode_take", "tie_line_changed", takeArgs(feedAsk(map[string]any{"seen": "0123456789abcdef0123"})))
	mcpRefused(t, a, key, "sode_take", "tie_line_changed", takeArgs(feedAsk(map[string]any{"seen": seen, "levels": []int{2}})))
	mcpRefused(t, a, key, "sode_take", "bad_argument", takeArgs(feedAsk(map[string]any{"seen": seen, "tie_lines": []string{"t1"}})))
	fc.seed(2, 7, wireOf(a, 1)) // one more destination, two tie lines away
	m := mcpRefused(t, a, key, "sode_take", "tie_line_changed", takeArgs(feedAsk(map[string]any{"seen": seen})))
	if s := sent(); len(s) != 0 || !strings.Contains(textOf(firstPath(m)["summary"]), "5 other destinations") {
		t.Fatalf("sent %v, refusal %v", s, m)
	}
	got := mcpDo(t, a, key, "sode_take", takeArgs(feedAsk(map[string]any{"seen": firstPath(m)["seen"]})))
	if s := sent(); got["ok"] != true || !slices.Equal(s, []string{"A 4>10"}) {
		t.Fatalf("sent %v, take %v", s, got)
	}
	// The same take again changes nothing downstream, and it says so.
	if p := firstPath(mcpDo(t, a, key, "sode_take", takeArgs(feedAsk(nil)))); p["affected"] != nil || !strings.Contains(textOf(p["summary"]), "already") {
		t.Fatalf("again: %v", p)
	}
}

func TestMCPTakeThatFeedsAnIdleTieLine(t *testing.T) {
	a, _, fb, key := liveTieApp(t)
	fb.seed(20, 7, wireOf(a, 1))
	fb.seed(21, 7, wireOf(a, 1))
	p := firstPath(mcpDo(t, a, key, "sode_take", takeArgs(feedAsk(nil))))
	if textOf(p["seen"]) == "" || !strings.Contains(textOf(p["summary"]), "No destination uses it now") {
		t.Fatalf("path: %v", p)
	}
	mcpDo(t, a, key, "sode_take", takeArgs(feedAsk(map[string]any{"seen": p["seen"]})))
}

func TestMCPTakeThatFeedsNoTieLineIsOneCall(t *testing.T) {
	a, _, _, key := liveTieApp(t)
	got := mcpDo(t, a, key, "sode_take", takeArgs(map[string]any{"src": "CAM 4", "dst": "MON 1", "levels": []int{1}}))
	if got["ok"] != true || got["connected"] != 1.0 {
		t.Fatalf("take: %v", got)
	}
	// The call, the routers, two name lists, the tie lines and the take: no tally and no status.
	b, uidA, _ := mcpTwoRouters(t, func(c *config.Config) { c.API.RateLimit, c.API.AssistantTakes = 6, true })
	key = assistantKey(t, b, "Cy", takeScopes)
	mcpDo(t, b, key, "sode_take", takeArgs(map[string]any{"src": map[string]any{"router": uidA, "n": 1}, "dst": map[string]any{"router": uidA, "n": 2}, "levels": []int{1}}))
}

func TestMCPTakeSaysThatItCannotReadTheTieLines(t *testing.T) {
	a, uidA, _ := mcpTwoRouters(t, func(c *config.Config) { c.API.RateLimit, c.API.AssistantTakes = 3, true })
	key := assistantKey(t, a, "Cy", takeScopes)
	before, _ := a.hist.Page(-1, 1)
	m := mcpRefused(t, a, key, "sode_take", "rate_limited", takeArgs(map[string]any{"src": map[string]any{"router": uidA, "n": 1}, "dst": map[string]any{"router": uidA, "n": 2}, "levels": []int{1}}))
	if after, _ := a.hist.Page(-1, 1); !strings.Contains(textOf(m["message"]), "could not read the tie lines") || len(after) != len(before) {
		t.Fatalf("refusal: %v", m)
	}
}

func TestMCPMixedTakeIsTwoCalls(t *testing.T) {
	a, fa, fb, _, key := liveThree(t, nil)
	// One route across routers, and one on B that feeds TIE 9.
	across := tieAsk(nil)
	feeds := map[string]any{"src": map[string]any{"router": uidB, "n": 7}, "dst": map[string]any{"router": uidB, "n": 30}, "levels": []int{1}}
	look := mcpDo(t, a, key, "sode_take", takeArgs(across, feeds))
	if dig(look, "routes", 0, "paths", 0, "tie_lines", 0) != "t1" || dig(look, "routes", 1, "paths", 0, "feeds", 0) != "TIE 9" || look["otherRoutes"] != nil {
		t.Fatalf("look: %v", look)
	}
	across["tie_lines"], across["seen"] = []string{"t1"}, dig(look, "routes", 0, "paths", 0, "seen")
	sent := connectLog(fa, fb)
	m := mcpRefused(t, a, key, "sode_take", "tie_confirm_needed", takeArgs(across, feeds))
	if len(sent()) != 0 || len(m["routes"].([]any)) != 2 {
		t.Fatalf("sent %v, refusal %v", sent(), m)
	}
	feeds["seen"] = dig(look, "routes", 1, "paths", 0, "seen")
	if got := mcpDo(t, a, key, "sode_take", takeArgs(across, feeds)); got["ok"] != true || got["connected"] != 2.0 {
		t.Fatalf("take: %v", got)
	}
}

func TestMCPFeedsSayWhatIsUnknown(t *testing.T) {
	a, _, _, _, key := liveThree(t, nil)
	unknown := func(key string) string {
		p := firstPath(mcpDo(t, a, key, "sode_take", takeArgs(feedAsk(nil))))
		if strings.Contains(textOf(p["summary"]), "No destination uses it now") {
			t.Errorf("claims that nothing changes: %v", p)
		}
		return fmt.Sprint(p["unknown"])
	}
	if s := unknown(assistantKey(t, a, "Ana", []string{config.ScopeNames, config.ScopeTake})); !strings.Contains(s, `"tally" scope`) {
		t.Errorf("no tally scope: %s", s)
	}
	if s := unknown(assistantKey(t, a, "Ana", []string{config.ScopeNames, config.ScopeTally, config.ScopeTake})); !strings.Contains(s, `"status" scope`) {
		t.Errorf("no status scope: %s", s)
	}
	a.onUnitState(a.units()[uidC], swp08.StateDown, nil)
	if s := unknown(key); !strings.Contains(s, "C Third is down") {
		t.Errorf("router C down: %s", s)
	}
	// A route across routers says the same.
	p := firstPath(mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(nil))))
	if !strings.Contains(fmt.Sprint(p["unknown"]), "C Third is down") || !strings.Contains(textOf(p["summary"]), "possible that more change") {
		t.Errorf("across, router C down: %v", p)
	}
	a.onUnitState(a.units()[uidB], swp08.StateDown, nil)
	if s := unknown(key); !strings.Contains(s, "B Second is down") {
		t.Errorf("router B down: %s", s)
	}
	mcpRefused(t, a, key, "sode_take", "no_path", takeArgs(tieAsk(nil)))
}

func TestMCPFeedsWithHiddenVisibility(t *testing.T) {
	a, _, _, _ := liveTieApp(t)
	lifeCommit(t, a, func(c *config.Config) {
		i := slices.IndexFunc(c.Users, func(u config.User) bool { return u.Name == "Ana" })
		c.Users[i].Rights = config.Rights{Visibility: config.VisHidden, Sources: &[]config.Ref{{Router: c.Routers[0].UID, N: 4}}, Dsts: &[]config.Ref{{Router: c.Routers[0].UID, N: 10}}}
	})
	p := firstPath(mcpDo(t, a, assistantKey(t, a, "Ana", takeScopes), "sode_take", takeArgs(feedAsk(nil))))
	if s := fmt.Sprint(p); !strings.Contains(s, "this key cannot see") || !strings.Contains(s, "Sode hides some items") || strings.Contains(s, "No destination uses") || strings.Contains(s, "MON 2") {
		t.Fatalf("path: %v", p)
	}
}

func TestMCPTieTakeOverTwoTieLines(t *testing.T) {
	a, fa, fb, fc, key := liveThree(t, nil)
	fc.seed(3, 7, wireOf(a, 1))
	ask := map[string]any{"src": "CAM 4", "dst": map[string]any{"router": uidC, "n": 2}, "levels": []int{1}}
	look := mcpDo(t, a, key, "sode_take", takeArgs(ask))
	p := firstPath(look)
	if fmt.Sprint(p["tie_lines"]) != "[t1 t9]" || len(p["through"].([]any)) != 2 || p["unknown"] != nil {
		t.Fatalf("path: %v", p)
	}
	for _, w := range []string{"B MON 20", "B MON 21", "C MON 1", "C.4"} {
		if !strings.Contains(fmt.Sprint(p["affected"]), w) {
			t.Errorf("no %q in %v", w, p["affected"])
		}
	}
	sentA, sentB, sentC := fa.sends(), fb.sends(), fc.sends()
	ask["tie_lines"], ask["seen"] = p["tie_lines"], p["seen"]
	fc.seed(3, 8, wireOf(a, 1))
	m := mcpRefused(t, a, key, "sode_take", "tie_line_changed", takeArgs(ask))
	if fa.sends() != sentA || fb.sends() != sentB || fc.sends() != sentC {
		t.Fatal("a refused take sent something")
	}
	ask["seen"] = firstPath(m)["seen"]
	if got := mcpDo(t, a, key, "sode_take", takeArgs(ask)); got["ok"] != true || len(dig(got, "results", 0, "tieLines").([]any)) != 2 {
		t.Fatalf("take: %v", got)
	}
}

func TestMCPMixedTieLine(t *testing.T) {
	a, fa, _, _, key := liveThree(t, nil)
	fa.seed(10, 6, wireOf(a, 2)) // A.3 on the other levels
	// Across routers: the tie line has a source for each level, and the stale check takes that list.
	p := firstPath(mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(nil))))
	if s := textOf(dig(p, "through", 0, "carriesNow")); !strings.Contains(s, "different sources") || p["seen"] == nil || !strings.Contains(fmt.Sprint(p["affected"]), "C MON 1") {
		t.Fatalf("across: %v", p)
	}
	// On one router: level 2 only, and the whole signal downstream still changes.
	two := feedAsk(map[string]any{"levels": []int{2}})
	q := firstPath(mcpDo(t, a, key, "sode_take", takeArgs(two)))
	if !strings.Contains(textOf(q["affectedWillGet"]), "level 2 of the tie line") || !strings.Contains(fmt.Sprint(q["affected"]), "C MON 1") {
		t.Fatalf("one router: %v", q)
	}
	if got := mcpDo(t, a, key, "sode_take", takeArgs(tieAsk(map[string]any{"tie_lines": p["tie_lines"], "seen": p["seen"]}))); got["ok"] != true {
		t.Fatalf("take: %v", got)
	}
}

func TestMCPPresetThatFeedsATieLine(t *testing.T) {
	a, fa, fb, _, key := liveThree(t, func(c *config.Config) {
		uidA := c.Routers[0].UID
		feed := config.PresetItem{Src: config.Ref{Router: uidA, N: 4}, Dsts: []config.Ref{{Router: uidA, N: 10}, {Router: uidA, N: 1}}, Levels: []int{1}}
		c.Presets = []config.Preset{{ID: "feed", Name: "Feed", Items: []config.PresetItem{feed}},
			{ID: "plain", Name: "Plain", Items: []config.PresetItem{{Src: feed.Src, Dsts: feed.Dsts[1:], Levels: []int{1}}}},
			{ID: "both", Name: "Both", Items: []config.PresetItem{
				{Src: config.Ref{Router: uidB, N: 7}, Dsts: []config.Ref{{Router: uidB, N: 30}}, Levels: []int{1}},
				{Src: feed.Src, Dsts: []config.Ref{{Router: uidB, N: 2}}, Levels: []int{1}, Ties: []string{"t1"}}}}}
	})
	sent := connectLog(fa, fb)
	take := func(name string, seen any) (map[string]any, string) {
		args := map[string]any{"name": name}
		if seen != nil {
			args["seen"] = seen
		}
		return mcpTry(t, a, key, "sode_take_preset", args)
	}
	both, _ := take("Both", nil)
	if s := fmt.Sprint(both["routes"]); len(sent()) != 0 || !strings.Contains(s, "TIE 3") || !strings.Contains(s, "feeds:[TIE 9]") || len(both["routes"].([]any)) != 2 {
		t.Fatalf("both: %v", both)
	}
	look, code := take("Feed", nil)
	if len(sent()) != 0 || code != "" || look["sent"] != false || !strings.Contains(fmt.Sprint(look["routes"]), "C MON 1") {
		t.Fatalf("sent %v, look %v", sent(), look)
	}
	fb.seed(20, 7, wireOf(a, 1))
	m, code := take("Feed", look["seen"])
	if len(sent()) != 0 || code != "tie_line_changed" {
		t.Fatalf("sent %v, %s %v", sent(), code, m)
	}
	if got, _ := take("Feed", m["seen"]); got["ok"] != true || got["connected"] != 2.0 {
		t.Fatalf("take: %v", got)
	}
	if got, _ := take("Plain", nil); got["results"] == nil {
		t.Fatalf("a preset that feeds no tie line needs one call: %v", got)
	}
	both, _ = take("Both", nil)
	if got, _ := take("Both", both["seen"]); got["ok"] != true {
		t.Fatalf("take: %v", got)
	}
}

func TestMCPUndoThatFeedsATieLine(t *testing.T) {
	a, fa, fb, _, key := liveThree(t, nil)
	p := firstPath(mcpDo(t, a, key, "sode_take", takeArgs(feedAsk(nil))))
	id := dig(mcpDo(t, a, key, "sode_take", takeArgs(feedAsk(map[string]any{"seen": p["seen"]}))), "results", 0, "entry")
	sent := connectLog(fa, fb)
	look := mcpDo(t, a, key, "sode_undo", map[string]any{"entry": id})
	if s := fmt.Sprint(look["routes"]); len(sent()) != 0 || look["sent"] != false || look["undoOf"] != id || !strings.Contains(s, "C MON 1") || !strings.Contains(textOf(firstPath(look)["affectedWillGet"]), "A.4") {
		t.Fatalf("sent %v, look %v", sent(), look)
	}
	fb.seed(21, 7, wireOf(a, 1))
	m := mcpRefused(t, a, key, "sode_undo", "tie_line_changed", map[string]any{"entry": id, "seen": look["seen"]})
	if len(sent()) != 0 {
		t.Fatalf("sent %v", sent())
	}
	if got := mcpDo(t, a, key, "sode_undo", map[string]any{"entry": id, "seen": m["seen"]}); got["ok"] != true || !slices.Equal(sent(), []string{"A 3>10"}) {
		t.Fatalf("sent %v, undo %v", sent(), got)
	}
}

// undoParts must agree with planUndo, or the assistant explains a different Undo.
func TestMCPUndoPartsArePlanUndo(t *testing.T) {
	a, _, _, _ := liveTieApp(t)
	uid := a.r().cfg.Routers[0].UID
	for _, e := range []logstore.Entry{
		{OK: true, Levels: []int{1, 2, 3}, Prev: [][2]int{{1, 5}, {2, 6}, {3, -1}}},
		{Levels: []int{1, 2, 3}, Prev: [][2]int{{1, 5}, {2, 5}, {3, 7}}, Now: [][2]int{{1, 5}, {3, 7}}, Late: []int{3}},
	} {
		e.Router, e.Dst, e.Time = uid, 10, time.Now()
		var want []feedPart
		for _, it := range planUndo(a.r(), a.viewOf(config.Rights{}), e).Items {
			want = append(want, feedPart{apiTieEnd{uid, it.Src}, it.Levels})
		}
		if got := undoParts(e); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%v, want %v", got, want)
		}
	}
}

func TestMCPTallyMarksWhatFeedsATieLine(t *testing.T) {
	a, _, _, key := liveTieApp(t)
	if got := mcpDo(t, a, key, "sode_tally", map[string]any{"dst": "TO B"}); fmt.Sprint(dig(got, "routers", 0, "destinations", 0, "feedsTieLines")) != "[TIE 3]" {
		t.Fatalf("tally: %v", got)
	}
	if got := mcpDo(t, a, key, "sode_tally", map[string]any{"dst": "B MON 2"}); dig(got, "routers", 0, "destinations", 0, "feedsTieLines") != nil {
		t.Fatalf("tally: %v", got)
	}
}

// The routes that Sode heard last stay in the answer while the link is down, so the answer says that it is down.
func TestTallySaysThatTheLinkIsDown(t *testing.T) {
	a := panelsApp(t)
	f := newFakeRouter(t, a)
	a.onUnitState(f.u, swp08.StateUp, nil)
	f.seed(2, 1, 0)
	key := assistantKey(t, a, "Cy", nil)
	rest := func() string { return apiSend(a, "GET", "/api/v1/tally", key, "").Body.String() }
	tool := func() string {
		s, isErr := toolText(t, mcpSend(t, a, key, "tools/call", map[string]any{"name": "sode_tally", "arguments": map[string]any{"dst_n": 2}}))
		if isErr {
			t.Errorf("sode_tally failed: %s", s)
		}
		return s
	}
	check := func(when string, up bool) {
		t.Helper()
		r, x := rest(), tool()
		for _, s := range []string{r, x} {
			if !strings.Contains(s, fmt.Sprintf(`"routerUp":%t`, up)) || !strings.Contains(s, `"routerSince":"2`) {
				t.Errorf("%s: want routerUp %t and routerSince in %s", when, up, s)
			}
		}
		if strings.Contains(x, mcpLinkDown) == up {
			t.Errorf("%s: the note about the link: %s", when, x)
		}
	}
	check("up", true)
	f.drop(errors.New("no reply from router"))
	check("down", false)
	f.restore()
	check("up again", true)
}

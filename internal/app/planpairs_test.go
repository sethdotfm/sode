package app

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

type planCaseRoute struct {
	Src    int   `json:"src"`
	Levels []int `json:"levels"`
}

type planCaseEntry struct {
	Name               string          `json:"name"`
	Entry              logstore.Entry  `json:"entry"`
	Routes             []planCaseRoute `json:"routes"`
	Skipped, Untouched []int
}

type planCases struct {
	Undo, Again []planCaseEntry
	Routers     map[string]struct {
		Srcs, Dsts, Defaults []int
		Levels               int
	}
	Ties   []string
	Preset []struct {
		Name  string
		Items []struct {
			Src    string
			Dsts   []string
			Levels []int
			Ties   []string
		}
		Routes []struct {
			Src, Dst string
			Levels   []int
			Ties     []string
		}
		Left int
	}
}

// web/test/planpairs.test.mjs reads the same cases for the page's planner (web/plans.js, web/presetstore.js).
func TestPlansMatchThePage(t *testing.T) {
	b, err := os.ReadFile("../../web/test/plan_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var cs planCases
	if err := json.Unmarshal(b, &cs); err != nil {
		t.Fatal(err)
	}
	if len(cs.Undo) == 0 || len(cs.Again) == 0 || len(cs.Preset) == 0 {
		t.Fatal("no cases")
	}
	a, _, _, _ := tieApp(t, func(c *config.Config) {
		for i, name := range []string{"A", "B"} {
			r := cs.Routers[name]
			var def []string
			for _, l := range r.Defaults {
				def = append(def, strconv.Itoa(l))
			}
			c.Routers[i].Levels, c.Routers[i].DefaultLevels = r.Levels, strings.Join(def, ",")
		}
		t2 := c.TieLines[0]
		t2.ID, t2.Name, t2.From.N, t2.To.N = "t2", "TIE 4", 11, 6
		c.TieLines = append(c.TieLines, t2)
	})
	rt := a.r()
	uid := map[string]string{"A": rt.cfg.Routers[0].UID, "B": rt.cfg.Routers[1].UID, "C": "c3c3c3c3"}
	letter := map[string]string{uid["A"]: "A", uid["B"]: "B"}
	a.mu.Lock()
	for name, r := range cs.Routers {
		u := a.units()[uid[name]].router
		for _, n := range r.Srcs {
			u.srcNames[n] = fmt.Sprint(name, " source ", n)
		}
		for _, n := range r.Dsts {
			u.dstNames[n] = fmt.Sprint(name, " destination ", n)
		}
	}
	a.mu.Unlock()
	view := a.viewOf(config.Rights{})

	entry := func(c planCaseEntry) logstore.Entry {
		e := c.Entry
		e.ID, e.Dst, e.Router = 7, 2, uid["A"]
		return e
	}
	routes := func(p *takePlan) []planCaseRoute {
		var out []planCaseRoute
		if p == nil {
			return nil
		}
		for _, it := range p.Items {
			if it.Dst != 2 || it.Router != uid["A"] {
				t.Errorf("a route to %d on %q", it.Dst, it.Router)
			}
			out = append(out, planCaseRoute{it.Src, it.Levels})
		}
		return out
	}
	for _, c := range cs.Undo {
		p := planUndo(rt, view, entry(c))
		got, want := fmt.Sprint(routes(p), p.Skipped, p.Untouched), fmt.Sprint(c.Routes, c.Skipped, c.Untouched)
		if got != want {
			t.Errorf("undo, %s: got %s, want %s", c.Name, got, want)
		}
	}
	for _, c := range cs.Again {
		p, _ := planAgain(rt, view, entry(c), !c.Entry.OK)
		if got, want := fmt.Sprint(routes(p)), fmt.Sprint(c.Routes); got != want {
			t.Errorf("again, %s: got %s, want %s", c.Name, got, want)
		}
	}

	ref := func(s string) config.Ref {
		r, n, _ := strings.Cut(s, ".")
		i, err := strconv.Atoi(n)
		if err != nil || uid[r] == "" {
			t.Fatalf("bad end %q", s)
		}
		return config.Ref{Router: uid[r], N: i}
	}
	for _, c := range cs.Preset {
		p := config.Preset{ID: "p1", Name: "Show"}
		for _, it := range c.Items {
			x := config.PresetItem{Src: ref(it.Src), Levels: it.Levels, Ties: it.Ties}
			for _, d := range it.Dsts {
				x.Dsts = append(x.Dsts, ref(d))
			}
			p.Items = append(p.Items, x)
		}
		plan, prob := planPreset(a, rt, p)
		if prob != nil {
			t.Errorf("preset, %s: %s", c.Name, prob.Msg)
			continue
		}
		// The plan keeps routes across routers in a list of their own, so the order of the two kinds is not compared.
		got, want := map[string]bool{}, map[string]bool{}
		for _, it := range plan.Items {
			got[fmt.Sprintf("%s.%d>%s.%d %v []", letter[it.Router], it.Src, letter[it.Router], it.Dst, it.Levels)] = true
		}
		for _, r := range plan.TieRoutes {
			got[fmt.Sprintf("%s.%d>%s.%d %v %v", letter[r.src.Router], r.src.N, letter[r.dst.Router], r.dst.N, r.levels, r.ties)] = true
		}
		for _, r := range c.Routes {
			want[fmt.Sprintf("%s>%s %v %v", r.Src, r.Dst, r.Levels, r.Ties)] = true
		}
		if fmt.Sprint(got) != fmt.Sprint(want) || len(plan.Items)+len(plan.TieRoutes) != len(c.Routes) {
			t.Errorf("preset, %s: got %v, want %v", c.Name, got, want)
		}
		if c.Left > 0 && len(plan.LeftOut) != c.Left {
			t.Errorf("preset, %s: left out %q, want %d", c.Name, plan.LeftOut, c.Left)
		}
	}
}

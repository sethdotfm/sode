package config

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func on(uid string, ns ...int) []Ref {
	out := []Ref{}
	for _, n := range ns {
		out = append(out, Ref{Router: uid, N: n})
	}
	return out
}

func refList(ls ...[]Ref) *[]Ref {
	out := []Ref{}
	for _, l := range ls {
		out = append(out, l...)
	}
	return &out
}

// An old file has no allSourcesOn. Its lists allow what they allowed, and a router that they do not name stays with
// no items, also a router that comes later.
func TestOldRightsListsNeverGetWider(t *testing.T) {
	for _, c := range []struct {
		name, file string
		a, b, c    bool // source 1 on routers a and b, and on c, added later
	}{
		{"no list", `{}`, true, true, true},
		{"one router", `{sources: [{router: a, n: 1}]}`, true, false, false},
		{"two routers", `{sources: [{router: a, n: 1}, {router: b, n: 1}]}`, true, true, false},
		{"empty list", `{sources: []}`, false, false, false},
		{"all of one router", `{sources: [{router: a, n: 2}], allSourcesOn: [b]}`, false, true, false},
		{"only allSourcesOn", `{allSourcesOn: [b]}`, false, true, false},
	} {
		var r Rights
		if err := yaml.Unmarshal([]byte(c.file), &r); err != nil {
			t.Fatal(err)
		}
		for round := range 2 {
			for uid, want := range map[string]bool{"a": c.a, "b": c.b, "c": c.c} {
				if got := r.AllowsSource(Ref{Router: uid, N: 1}); got != want {
					t.Errorf("%s, round %d: %s.1 allowed %v, want %v", c.name, round, uid, got, want)
				}
			}
			if !r.AllowsDst(Ref{Router: "a", N: 1}) {
				t.Errorf("%s: a source limit limits destinations", c.name)
			}
			r = r.Tidy()
			b, err := yaml.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			// A release from before allSourcesOn reads only the list, which is then always there.
			if len(r.AllSourcesOn) > 0 && !strings.Contains(string(b), "sources:") {
				t.Errorf("%s: no list beside allSourcesOn:\n%s", c.name, b)
			}
			r = Rights{}
			if err := yaml.Unmarshal(b, &r); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestRightsWithinAndIntersectByRouter(t *testing.T) {
	all := Rights{}
	limitedA := Rights{Sources: refList(on("a", 1, 2)), AllSourcesOn: []string{"b"}}
	oneA := Rights{Sources: refList(on("a", 1))}
	bOnly := Rights{Sources: refList(on("b", 7))}
	allB := Rights{Sources: refList(), AllSourcesOn: []string{"b"}}
	for _, c := range []struct {
		name string
		r, o Rights
		want bool
	}{
		{"itself", limitedA, limitedA, true},
		{"a list in the list", oneA, limitedA, true},
		{"a list on a router with all", bOnly, limitedA, true},
		{"all of b", allB, limitedA, true},
		{"the reverse", limitedA, allB, false},
		{"all of b in a list on b", allB, bOnly, false},
		{"everything", all, limitedA, false},
		{"in everything", limitedA, all, true},
	} {
		if got := c.r.Within(c.o); got != c.want {
			t.Errorf("%s: Within %v, want %v", c.name, got, c.want)
		}
	}

	both := Rights{Sources: refList(on("a", 2, 3), on("b", 7)), AllSourcesOn: []string{"c"}}
	x, y := limitedA.Intersect(both), both.Intersect(limitedA)
	for _, uid := range []string{"a", "b", "c"} {
		for n := range 9 {
			f := Ref{Router: uid, N: n}
			want := limitedA.AllowsSource(f) && both.AllowsSource(f)
			if x.AllowsSource(f) != want || y.AllowsSource(f) != want {
				t.Errorf("%s.%d: %v and %v, want %v", uid, n, x.AllowsSource(f), y.AllowsSource(f), want)
			}
		}
	}
	if !x.Within(limitedA) || !x.Within(both) {
		t.Errorf("the common part %+v is wider than a side", x)
	}
	if got := all.Intersect(limitedA); !reflect.DeepEqual(got.AllSourcesOn, []string{"b"}) || len(*got.Sources) != 2 {
		t.Errorf("common part with everything: %+v", got)
	}

	c := limitedA.Clone()
	c.AllSourcesOn[0] = "z"
	if limitedA.AllSourcesOn[0] != "b" {
		t.Error("Clone shares allSourcesOn")
	}
}

// everyoneAll is a config where Guest, a user and an API client have r.
func everyoneAll(t *testing.T, r Rights) Config {
	t.Helper()
	c := Defaults()
	c.Routers[0].Address = "127.0.0.1:1"
	c.GuestRights = r.Clone()
	c.Users = []User{{ID: "u1", Name: "Cy", Role: RoleStandard, Rights: r.Clone()}}
	c.APIClients = []APIClient{{Name: "Bot", Rights: r.Clone()}}
	c.Normalize()
	return c
}

func holders(c Config) map[string]Rights {
	return map[string]Rights{"Guest": c.GuestRights, "user": c.Users[0].Rights, "client": c.APIClients[0].Rights}
}

func TestNormalizePutsAListBesideAllOn(t *testing.T) {
	for who, r := range holders(everyoneAll(t, Rights{AllSourcesOn: []string{"b", "a", "b"}, AllDstsOn: []string{"a"}})) {
		if r.Sources == nil || r.Dsts == nil || !reflect.DeepEqual(r.AllSourcesOn, []string{"a", "b"}) {
			t.Errorf("%s: %+v", who, r)
		}
	}
}

// A file can name a router that an older release removed. Sode starts, and those Rights allow nothing in its place.
func TestLoadDropsAllOnOfAnUnknownRouter(t *testing.T) {
	c := everyoneAll(t, Rights{AllSourcesOn: []string{"gone"}, AllDstsOn: []string{"gone", "here"}})
	c.Routers[0].UID = "here"
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, _, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for who, r := range holders(got) {
		if len(r.AllSourcesOn) != 0 || !reflect.DeepEqual(r.AllDstsOn, []string{"here"}) {
			t.Errorf("%s: %+v", who, r)
		}
		for _, uid := range []string{"here", "gone", "later"} {
			if f := (Ref{Router: uid, N: 1}); r.AllowsSource(f) || r.AllowsDst(f) != (uid == "here") {
				t.Errorf("%s: source %v and destination %v on %s", who, r.AllowsSource(f), r.AllowsDst(f), uid)
			}
		}
	}
}

func TestRightsAllOnNamesKnownRouters(t *testing.T) {
	c := Defaults()
	c.Routers[0].Address = "127.0.0.1:1"
	c.Normalize()
	uid := c.Routers[0].UID
	c.GuestRights = Rights{AllDstsOn: []string{uid}}
	c.Normalize()
	if c.GuestRights.Dsts == nil {
		t.Error("Normalize puts no list beside allDstsOn")
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"nope", ""} {
		c.GuestRights.AllDstsOn = []string{bad}
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "names a router Sode does not have") {
			t.Errorf("router %q: %v", bad, err)
		}
	}
	b, _ := json.Marshal(Rights{Sources: refList(), AllSourcesOn: []string{"b"}})
	if string(b) != `{"sources":[],"allSourcesOn":["b"]}` {
		t.Errorf("wire %s", b)
	}
}

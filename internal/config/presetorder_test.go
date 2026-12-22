package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type presetOrderCases struct {
	Problems []struct {
		Why     string             `json:"why"`
		Order   []PresetOrderEntry `json:"order"`
		Problem string             `json:"problem"`
	} `json:"problems"`
}

// The page refuses the same orders with the same words (web/striporder.js orderProblem).
func TestPresetOrderCases(t *testing.T) {
	raw, err := os.ReadFile("../../web/test/presetorder_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc presetOrderCases
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Problems) == 0 {
		t.Fatal("no cases")
	}
	for _, c := range doc.Problems {
		if got := PresetOrderProblem(c.Order); got != c.Problem {
			t.Errorf("%s: got %q, want %q", c.Why, got, c.Problem)
		}
	}
	long := make([]PresetOrderEntry, MaxPresetOrder+1)
	for i := range long {
		long[i] = PresetOrderEntry{Preset: fmt.Sprintf("preset:local:p%d", i)}
	}
	if got, want := PresetOrderProblem(long), fmt.Sprintf("the strip order holds at most %d entries", MaxPresetOrder); got != want {
		t.Errorf("long order: got %q, want %q", got, want)
	}
}

// The profile keeps the person's strip order: trimmed, never nil, and a bad one is refused on save.
func TestProfilePresetOrder(t *testing.T) {
	p := Profile{PresetOrder: []PresetOrderEntry{{Preset: " preset:global:a "}, {Preset: "preset:user:b"}}}
	got := p.Normalized().PresetOrder
	if len(got) != 2 || got[0].Preset != "preset:global:a" {
		t.Fatalf("order %+v", got)
	}
	if p.Empty() {
		t.Fatal("a profile with only a strip order is not empty")
	}
	if n := (Profile{}).Normalized().PresetOrder; n == nil {
		t.Fatal("no order must be [] in JSON")
	}
	c := Defaults()
	c.Users = []User{{Name: "Ana", Role: RoleStandard, Profile: Profile{PresetOrder: []PresetOrderEntry{{Preset: "preset:nope:a"}}}}}
	c.Normalize()
	if err := c.Validate(); err == nil {
		t.Fatal("a bad strip order saved")
	}
	c.Users[0].Profile.PresetOrder = []PresetOrderEntry{{Preset: "preset:global:gone"}}
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatalf("an entry on a gone preset is kept until the person saves the order again: %v", err)
	}
}

// Preset keys were removed before a release. A file that holds them still loads, and the next write drops them.
func TestRetiredPresetKeysDrop(t *testing.T) {
	c, err := Parse([]byte(`format: 2
routers: [{uid: r1, address: 127.0.0.1:8910}]
presetKeys: [{key: 1, preset: "preset:global:a"}]
users:
  - name: a
    profile:
      presetKeys: [{key: 2, preset: "preset:user:b"}]
      palettePins: [page:log]
`))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.UnknownKeys(); len(got) != 0 {
		t.Fatalf("UnknownKeys = %q, want none", got)
	}
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := Save(p, c); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); strings.Contains(string(b), "presetKeys") {
		t.Fatalf("a write carries the removed key maps:\n%s", b)
	}
}

// The strip flag (on or off the strip) was removed before a release. An order that holds it loads with its order kept,
// and the next write drops the flag.
func TestRetiredStripFlagDrops(t *testing.T) {
	c, err := Parse([]byte(`format: 2
routers: [{uid: r1, address: 127.0.0.1:8910}]
users:
  - name: a
    profile:
      presetOrder:
        - {preset: "preset:global:b", strip: true}
        - {preset: "preset:user:c", strip: false}
`))
	if err != nil {
		t.Fatal(err)
	}
	if got := c.UnknownKeys(); len(got) != 0 {
		t.Fatalf("UnknownKeys = %q, want none", got)
	}
	if got := c.Users[0].Profile.PresetOrder; len(got) != 2 || got[0].Preset != "preset:global:b" || got[1].Preset != "preset:user:c" {
		t.Fatalf("order %+v", got)
	}
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := Save(p, c); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); strings.Contains(string(b), "strip:") {
		t.Fatalf("a write carries the removed flag:\n%s", b)
	}
}

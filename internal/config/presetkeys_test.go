package config

import (
	"encoding/json"
	"os"
	"slices"
	"testing"
)

type presetKeyCases struct {
	Problems []struct {
		Owner   string      `json:"owner"`
		Keys    []PresetKey `json:"keys"`
		Problem string      `json:"problem"`
	} `json:"problems"`
	Resolve []struct {
		Why      string      `json:"why"`
		Own      []PresetKey `json:"own"`
		Everyone []PresetKey `json:"everyone"`
		Live     []string    `json:"live"`
		Want     []string    `json:"want"`
	} `json:"resolve"`
	Assign []struct {
		Why      string      `json:"why"`
		Map      []PresetKey `json:"map"`
		Resolved []string    `json:"resolved"`
		Exists   []string    `json:"exists"`
		Preset   string      `json:"preset"`
		Want     []PresetKey `json:"want"`
	} `json:"assign"`
	Follow []struct {
		Why      string      `json:"why"`
		Own      []PresetKey `json:"own"`
		Everyone []PresetKey `json:"everyone"`
		Exists   []string    `json:"exists"`
		From     string      `json:"from"`
		To       string      `json:"to"`
		Want     []PresetKey `json:"want"`
	} `json:"follow"`
	Drop []struct {
		Why    string      `json:"why"`
		Map    []PresetKey `json:"map"`
		Preset string      `json:"preset"`
		Want   []PresetKey `json:"want"`
	} `json:"drop"`
}

func readPresetKeyCases(t *testing.T) presetKeyCases {
	t.Helper()
	raw, err := os.ReadFile("../../web/test/presetkey_cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc presetKeyCases
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func refIn(list []string) func(string) bool {
	return func(r string) bool { return slices.Contains(list, r) }
}

func samePresetKeys(a, b []PresetKey) bool {
	return slices.EqualFunc(a, b, func(x, y PresetKey) bool { return x.Key == y.Key && x.Preset == y.Preset })
}

// The page reads the same cases (web/test/presetkeyrules.test.mjs).
func TestPresetKeyCases(t *testing.T) {
	doc := readPresetKeyCases(t)
	for _, c := range doc.Problems {
		if got := PresetKeysProblem(c.Owner, c.Keys); got != c.Problem {
			t.Errorf("%s %+v: got %q, want %q", c.Owner, c.Keys, got, c.Problem)
		}
	}
	for _, c := range doc.Resolve {
		got := ResolvePresetKeys(c.Own, c.Everyone, refIn(c.Live))
		if !slices.Equal(got[:], c.Want) {
			t.Errorf("resolve, %s: got %q, want %q", c.Why, got, c.Want)
		}
	}
	for _, c := range doc.Assign {
		var r [MaxPresetKeys]string
		copy(r[:], c.Resolved)
		if got := WithNewPresetKey(c.Map, r, refIn(c.Exists), c.Preset); !samePresetKeys(got, c.Want) {
			t.Errorf("assign, %s: got %+v, want %+v", c.Why, got, c.Want)
		}
	}
	for _, c := range doc.Follow {
		if got := FollowPresetMove(c.Own, c.Everyone, refIn(c.Exists), c.From, c.To); !samePresetKeys(got, c.Want) {
			t.Errorf("follow, %s: got %+v, want %+v", c.Why, got, c.Want)
		}
	}
	for _, c := range doc.Drop {
		if got := DropPresetKeys(c.Map, c.Preset); !samePresetKeys(got, c.Want) {
			t.Errorf("drop, %s: got %+v, want %+v", c.Why, got, c.Want)
		}
	}
}

// Normalize takes away the entries on a preset that is not there, so a delete or a move in any save changes no
// other key. A Me map keeps a user's own presets and Everyone's.
func TestNormalizeDropsKeysOnGonePresets(t *testing.T) {
	c := Defaults()
	c.Presets = []Preset{{ID: "a", Name: "A"}}
	c.PresetKeys = []PresetKey{{Key: 4, Preset: "preset:global:gone"}, {Key: 2, Preset: "preset:global:a"}}
	c.Users = []User{{Name: "Ana", Role: RoleStandard, Profile: Profile{
		Presets:    []Preset{{ID: "m", Name: "M"}},
		PresetKeys: []PresetKey{{Key: 1, Preset: "preset:user:m"}, {Key: 3, Preset: "preset:user:gone"}, {Key: 5, Preset: "preset:global:a"}, {Key: 6, Preset: "preset:global:gone"}},
	}}}
	c.Normalize()
	if want := []PresetKey{{Key: 2, Preset: "preset:global:a"}}; !samePresetKeys(c.PresetKeys, want) {
		t.Fatalf("Everyone's keys %+v, want %+v", c.PresetKeys, want)
	}
	if want := []PresetKey{{Key: 1, Preset: "preset:user:m"}, {Key: 5, Preset: "preset:global:a"}}; !samePresetKeys(c.Users[0].Profile.PresetKeys, want) {
		t.Fatalf("Me keys %+v, want %+v", c.Users[0].Profile.PresetKeys, want)
	}
	c.PresetKeys = nil
	c.Normalize()
	if c.PresetKeys == nil {
		t.Fatal("no keys must be [] in JSON")
	}
}

func TestValidateRefusesBadPresetKeys(t *testing.T) {
	c := Defaults()
	c.Presets = []Preset{{ID: "a", Name: "A", Items: []PresetItem{refItem(1, nil, 2)}}, {ID: "b", Name: "B", Items: []PresetItem{refItem(1, nil, 3)}}}
	c.PresetKeys = []PresetKey{{Key: 1, Preset: "preset:global:a"}, {Key: 1, Preset: "preset:global:b"}}
	c.Normalize()
	if err := c.Validate(); err == nil {
		t.Fatal("a repeated key saved")
	}
	c.PresetKeys = []PresetKey{{Key: 1, Preset: "preset:global:a"}}
	c.Users = []User{{Name: "Ana", Role: RoleStandard, Profile: Profile{PresetKeys: []PresetKey{{Key: 12, Preset: "preset:global:a"}}}}}
	c.Normalize()
	if err := c.Validate(); err == nil {
		t.Fatal("a Me key 12 saved")
	}
	c.Users[0].Profile.PresetKeys = []PresetKey{{Key: 2, Preset: "preset:global:b"}}
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func keyPreset(id, name string, dst int) Preset {
	return Preset{ID: id, Name: name, Items: []PresetItem{refItem(1, nil, dst)}}
}

// A new Everyone preset takes the lowest key free for the person who saves it: their own Me keys count.
func TestEveryoneSaveGivesANewPresetTheLowestFreeKey(t *testing.T) {
	c := Defaults()
	c.Presets = []Preset{keyPreset("a", "A", 1)}
	c.PresetKeys = []PresetKey{{Key: 1, Preset: "preset:global:a"}}
	c.Users = []User{{ID: "u1", Name: "Ana", Role: RoleTrusted, Profile: Profile{
		Presets: []Preset{keyPreset("m", "M", 2)}, PresetKeys: []PresetKey{{Key: 2, Preset: "preset:user:m"}},
	}}}
	was := c.Presets
	c.Presets = append(slices.Clone(c.Presets), keyPreset("", "New", 3))
	c.PresetKeysAfterEveryoneSave(was, "u1")
	id := c.Presets[1].ID
	if id == "" {
		t.Fatal("the new preset has no id")
	}
	if want := []PresetKey{{Key: 1, Preset: "preset:global:a"}, {Key: 3, Preset: "preset:global:" + id}}; !samePresetKeys(c.PresetKeys, want) {
		t.Fatalf("Everyone's keys %+v, want %+v", c.PresetKeys, want)
	}
	// A rename changes no key.
	was = c.Presets
	c.Presets = slices.Clone(c.Presets)
	c.Presets[0].Name = "A2"
	c.PresetKeysAfterEveryoneSave(was, "")
	if len(c.PresetKeys) != 2 {
		t.Fatalf("a rename changed the keys: %+v", c.PresetKeys)
	}
}

// Me to Everyone is a copy into Everyone, then a delete from Me. The copy moves the user's own key with it.
func TestMovesBetweenMeAndEveryoneKeepTheKey(t *testing.T) {
	c := Defaults()
	c.Presets = []Preset{keyPreset("a", "A", 1)}
	c.PresetKeys = []PresetKey{{Key: 1, Preset: "preset:global:a"}}
	c.Users = []User{{ID: "u1", Name: "Ana", Role: RoleTrusted, Profile: Profile{
		Presets: []Preset{keyPreset("m", "M", 2)}, PresetKeys: []PresetKey{{Key: 4, Preset: "preset:user:m"}},
	}}}
	was := c.Presets
	c.Presets = append(slices.Clone(c.Presets), keyPreset("m", "M", 2))
	c.PresetKeysAfterEveryoneSave(was, "u1")
	p := &c.Users[0].Profile
	wasMe := p.Presets
	p.Presets = nil
	c.PresetKeysAfterProfileSave(&c.Users[0], wasMe)
	c.Normalize()
	if want := []PresetKey{{Key: 1, Preset: "preset:global:a"}}; !samePresetKeys(c.PresetKeys, want) {
		t.Fatalf("Everyone's keys %+v, want %+v", c.PresetKeys, want)
	}
	if want := []PresetKey{{Key: 4, Preset: "preset:global:m"}}; !samePresetKeys(c.Users[0].Profile.PresetKeys, want) {
		t.Fatalf("Me keys after the move to Everyone %+v, want %+v", c.Users[0].Profile.PresetKeys, want)
	}

	// And back: a copy into Me takes Everyone's key on it, then the delete from Everyone drops Everyone's entry.
	c.PresetKeys = []PresetKey{{Key: 1, Preset: "preset:global:a"}, {Key: 6, Preset: "preset:global:m"}}
	c.Users[0].Profile.PresetKeys = nil
	p = &c.Users[0].Profile
	wasMe = p.Presets
	p.Presets = []Preset{keyPreset("m", "M", 2)}
	c.PresetKeysAfterProfileSave(&c.Users[0], wasMe)
	was = c.Presets
	c.Presets = c.Presets[:1]
	c.PresetKeysAfterEveryoneSave(was, "u1")
	c.Normalize()
	if want := []PresetKey{{Key: 1, Preset: "preset:global:a"}}; !samePresetKeys(c.PresetKeys, want) {
		t.Fatalf("Everyone's keys %+v, want %+v", c.PresetKeys, want)
	}
	if want := []PresetKey{{Key: 6, Preset: "preset:user:m"}}; !samePresetKeys(c.Users[0].Profile.PresetKeys, want) {
		t.Fatalf("Me keys after the move to Me %+v, want %+v", c.Users[0].Profile.PresetKeys, want)
	}
}

// A new Me preset takes the lowest free key in the user's Me map, unless the keys sent with it name it.
func TestProfileSaveGivesANewPresetAKey(t *testing.T) {
	c := Defaults()
	c.Presets = []Preset{keyPreset("a", "A", 1)}
	c.PresetKeys = []PresetKey{{Key: 1, Preset: "preset:global:a"}}
	c.Users = []User{{ID: "u1", Name: "Ana", Role: RoleStandard}}
	p := &c.Users[0].Profile
	p.Presets = []Preset{keyPreset("", "M", 2)}
	c.PresetKeysAfterProfileSave(&c.Users[0], nil)
	if want := []PresetKey{{Key: 2, Preset: "preset:user:" + p.Presets[0].ID}}; !samePresetKeys(p.PresetKeys, want) {
		t.Fatalf("Me keys %+v, want %+v", p.PresetKeys, want)
	}
	wasMe := p.Presets
	p.Presets = append(slices.Clone(p.Presets), keyPreset("n", "N", 3))
	p.PresetKeys = append(slices.Clone(p.PresetKeys), PresetKey{Key: 8, Preset: "preset:user:n"})
	c.PresetKeysAfterProfileSave(&c.Users[0], wasMe)
	if len(p.PresetKeys) != 2 || p.PresetKeys[1].Key != 8 {
		t.Fatalf("the key sent with the preset was not kept: %+v", p.PresetKeys)
	}
}

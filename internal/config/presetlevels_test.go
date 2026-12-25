package config

import "testing"

func TestPresetTakesEveryLevelOfTheLargestRouter(t *testing.T) {
	with := func(level int) error {
		c := Defaults()
		c.Normalize()
		c.Presets = []Preset{{Name: "Top", Items: []PresetItem{refItem(1, []int{level}, 2)}}}
		return c.Validate()
	}
	if err := with(MaxLevels); err != nil {
		t.Fatal(err)
	}
	if with(MaxLevels+1) == nil {
		t.Fatal("a level that no router has was accepted")
	}
}

// One take of a preset holds the levels of each route, and it must stay under the 64 KiB read limit.
func TestPresetLevelsInTotalAreLimited(t *testing.T) {
	with := func(dsts, levels int) error {
		c := Defaults()
		c.Normalize()
		var lv, ds []int
		for l := range levels {
			lv = append(lv, MaxLevels-l)
		}
		for d := range dsts {
			ds = append(ds, d+1)
		}
		c.Presets = []Preset{{Name: "Top", Items: []PresetItem{refItem(1, lv, ds[:dsts/2]...), refItem(2, lv, ds[dsts/2:]...)}}}
		return c.Validate()
	}
	if err := with(200, MaxPresetLevelTotal/200); err != nil {
		t.Fatal(err)
	}
	if with(200, MaxPresetLevelTotal/200+1) == nil {
		t.Fatal("a preset too large to take was accepted")
	}
}

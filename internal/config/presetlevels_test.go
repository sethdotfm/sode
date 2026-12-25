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

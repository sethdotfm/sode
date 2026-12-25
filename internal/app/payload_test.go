package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// Every owned list at its largest, each character escaped to six bytes in JSON (the worst case).
func maxOwned(t *testing.T) config.Config {
	t.Helper()
	cfg := config.Defaults()
	cfg.Normalize()
	grow := func(try func(*config.Config) bool) {
		for i := 0; ; i++ {
			next := cfg.Clone()
			if !try(&next) {
				return
			}
			next.Normalize()
			if err := next.Validate(); err != nil {
				t.Logf("stop: %v", err)
				return
			}
			cfg = next
		}
	}
	f := 0
	grow(func(c *config.Config) bool {
		c.FilterSets = append(c.FilterSets, config.FilterSet{
			Name: fmt.Sprintf("%02d", f) + strings.Repeat("<", 30),
			Src:  strings.Repeat("<", 500), Dst: strings.Repeat("<", 500), Sode: true, Ext: true, Hidden: true,
		})
		f++
		return len(c.FilterSets) <= 30
	})
	n := 0
	grow(func(c *config.Config) bool {
		n++
		si := (n - 1) / config.MaxPresetItems
		if si >= config.MaxPresets {
			return false
		}
		if len(c.Presets) <= si {
			c.Presets = append(c.Presets, config.Preset{Name: fmt.Sprintf("%02d", si) + strings.Repeat("<", 30)})
		}
		lv := make([]int, 0, 64)
		for l := 1; l <= 64; l++ {
			lv = append(lv, l)
		}
		c.Presets[si].Items = append(c.Presets[si].Items, presetItem(60000+n%5000, lv, n))
		return true
	})
	if len(cfg.FilterSets) == 0 || len(cfg.Presets) == 0 {
		t.Fatal("test config not filled")
	}
	return cfg
}

// The messages that carry the big lists stay under the 64 KiB read limit. A Settings save stays
// under it too, because the lists save apart.
func TestMessageSizes(t *testing.T) {
	cfg := maxOwned(t)
	size := func(v any) int { b, _ := json.Marshal(v); return len(b) }
	const envelope = 1024
	for name, n := range map[string]int{
		"presets":    size(map[string]any{"t": "presets", "presets": cfg.Presets, "id": 1<<31 - 1}),
		"filterSets": size(map[string]any{"t": "filterSets", "sets": cfg.FilterSets, "id": 1<<31 - 1}),
	} {
		t.Logf("%s: %d bytes", name, n)
		if n >= wsReadLimit {
			t.Errorf("%s message is %d bytes, over the %d read limit", name, n, wsReadLimit)
		}
	}
	if n := size(cfg.Presets); n > config.MaxPresetsBytes || n < config.MaxPresetsBytes/2 {
		t.Errorf("max presets are %d bytes, cap %d", n, config.MaxPresetsBytes)
	}
	// The take of the largest preset, as web/plans.js sends it.
	lv := make([]int, config.MaxPresetLevelTotal/config.MaxPresetTotal)
	for i := range lv {
		lv[i] = config.MaxLevels - i
	}
	items := make([]map[string]any, config.MaxPresetTotal)
	for i := range items {
		items[i] = map[string]any{"id": 1<<31 - 1, "src": 65534, "dst": 65000 + i, "levels": lv, "router": "b2b2b2b2"}
	}
	take := size(map[string]any{"t": "take", "items": items})
	t.Logf("take of the largest preset: %d bytes", take)
	if take+envelope >= wsReadLimit {
		t.Errorf("the take of the largest preset is %d bytes, over the %d read limit", take, wsReadLimit)
	}
	// A save of every form key, each with its version, as the one Save sends it.
	fields := map[string]any{}
	for k := range saveFields {
		if !savedApart[k] {
			fields[k] = map[string]any{"value": fieldJSON(cfg, k), "version": fieldVersion(cfg, k)}
		}
	}
	save := size(map[string]any{"t": "settingsSave", "id": 1<<31 - 1, "fields": fields})
	t.Logf("settingsSave of every form key: %d bytes", save)
	if save+envelope >= wsReadLimit {
		t.Errorf("a settingsSave of every form key is %d bytes, over the %d read limit", save, wsReadLimit)
	}
	var hello struct{ Cfg config.Config }
	b, _ := json.Marshal(struct {
		Cfg config.Config `json:"cfg"`
	}{cfg})
	if err := json.Unmarshal(b, &hello); err != nil {
		t.Fatal(err)
	}
	t.Logf("hello cfg: %d bytes", len(b))
}

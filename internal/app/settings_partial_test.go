package app

import (
	"reflect"
	"slices"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

func TestSaveWithDeviceDefaultsReplacesThem(t *testing.T) {
	a := userApp(t, false)
	admin := adminClient(t, a)
	dd := config.DeviceDefaults{Theme: "light", Scale: "115", Density: "1", Layout: "desktop", Clock: "locale", ScrollTop: true, SetStack: "or", NextMode: "fuzzy", StackGap: "30", PaletteChar: "~"}
	mustSave(t, a, admin, map[string]any{"browserDefaults": dd})
	if got := a.r().cfg.DeviceDefaults; !reflect.DeepEqual(got, dd) {
		t.Fatalf("got %+v", got)
	}
	// Booleans in a full object turn off too.
	off := config.DeviceDefaults{Theme: "dark", Scale: "100", Density: "2", Layout: "auto", Clock: "24", SetStack: "and", NextMode: "number", StackGap: "30", PaletteChar: "off"}
	mustSave(t, a, admin, map[string]any{"browserDefaults": off})
	if got := a.r().cfg.DeviceDefaults; !reflect.DeepEqual(got, off) {
		t.Fatalf("got %+v", got)
	}
}

func TestSavePartialDeviceDefaultsMerges(t *testing.T) {
	a := userApp(t, false)
	admin := adminClient(t, a)
	live := config.DeviceDefaults{Theme: "dark", Scale: "150", Density: "3", Layout: "phone", Clock: "12", Flip: true, ScrollTop: true, SetStack: "or", NextMode: "fuzzy", StackGap: "30", PaletteChar: "~"}
	mustSave(t, a, admin, map[string]any{"browserDefaults": live})
	mustSave(t, a, admin, map[string]any{"browserDefaults": map[string]any{"theme": "light"}})
	want := live
	want.Theme = "light"
	if got := a.r().cfg.DeviceDefaults; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

// A list in the save replaces the live list, shorter or empty included.
func TestSaveListFieldsReplace(t *testing.T) {
	a := userApp(t, false)
	admin := adminClient(t, a)
	mustSave(t, a, admin, map[string]any{
		"levelColors":    []string{"#111111", "#222222", "#333333"},
		"trustedProxies": []string{"10.0.0.1", "10.0.0.2"},
	})
	mustSave(t, a, admin, map[string]any{"levelColors": []string{"#999999"}, "trustedProxies": []string{}})
	got := a.r().cfg
	if !slices.Equal(got.LevelColors, []string{"#999999"}) || len(got.TrustedProxies) != 0 {
		t.Fatalf("lists not replaced: %v %v", got.LevelColors, got.TrustedProxies)
	}
	mustSave(t, a, admin, map[string]any{"levelColors": nil})
	if got := a.r().cfg; len(got.LevelColors) != 0 {
		t.Fatalf("null list kept: %v", got.LevelColors)
	}
}

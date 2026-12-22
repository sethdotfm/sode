package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The strip order (GLOSSARY.md, Presets strip order) is each person's: profileSave `presetOrder` keeps it in the
// profile, so it follows a signed-in user. A save of other parts keeps it, and a bad one is refused.
func TestProfileSavePresetOrder(t *testing.T) {
	a := userApp(t, false)
	ana := watched(t, a, "10.0.0.1", "1234")
	order := []config.PresetOrderEntry{{Preset: "preset:user:m1", Strip: true}, {Preset: "preset:global:p1", Strip: false}}
	if _, err := a.ProfileSave(ana, profileReq{Name: "Ana", PresetOrder: order}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ProfileSave(ana, profileReq{Name: "Ana", Prefs: map[string]string{"theme": "dark"}}); err != nil {
		t.Fatal(err)
	}
	got := anasProfile(t, a).PresetOrder
	if len(got) != 2 || got[0].Preset != "preset:user:m1" || !got[0].Strip || got[1].Preset != "preset:global:p1" || got[1].Strip {
		t.Fatalf("order after a save of prefs: %+v", got)
	}
	bad := []config.PresetOrderEntry{{Preset: "preset:global:p1"}, {Preset: "preset:global:p1"}}
	if _, err := a.ProfileSave(ana, profileReq{Name: "Ana", PresetOrder: bad}); err == nil || !strings.Contains(err.Error(), "two times") {
		t.Fatalf("a repeat: %v", err)
	}
	if got := anasProfile(t, a).PresetOrder; len(got) != 2 {
		t.Fatalf("a refused save wrote %+v", got)
	}
	// The profile message carries it; the hello does not.
	b, _ := json.Marshal(profileMsg{T: "profile", Name: "Ana", Profile: anasProfile(t, a).Normalized()})
	if !strings.Contains(string(b), `"presetOrder":[{"preset":"preset:user:m1","strip":true}`) {
		t.Fatalf("profile message %s", b)
	}
}

// The serveProfileSave path reads presetOrder from the message.
func TestProfileSaveMessageCarriesPresetOrder(t *testing.T) {
	var m inMsg
	if err := json.Unmarshal([]byte(`{"t":"profileSave","name":"Ana","presetOrder":[{"preset":"preset:local:x","strip":false}]}`), &m); err != nil {
		t.Fatal(err)
	}
	if len(m.PresetOrder) != 1 || m.PresetOrder[0].Preset != "preset:local:x" || m.PresetOrder[0].Strip {
		t.Fatalf("read %+v", m.PresetOrder)
	}
}

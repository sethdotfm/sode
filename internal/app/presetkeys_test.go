package app

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

func keysOf(list []config.PresetKey) map[int]string {
	out := map[int]string{}
	for _, k := range list {
		out[k.Key] = k.Preset
	}
	return out
}

func presetIDNamed(t *testing.T, ps []config.Preset, name string) string {
	t.Helper()
	for _, p := range ps {
		if p.Name == name {
			return p.ID
		}
	}
	t.Fatalf("no preset %q in %+v", name, ps)
	return ""
}

// Everyone's key map: a Trusted user or an Administrator changes it, never a Standard user.
func TestSavePresetKeysEveryone(t *testing.T) {
	a := userApp(t, false)
	ada := adminClient(t, a)
	if err := a.SavePresets(ada, []config.Preset{testPreset("A"), testPreset("B")}); err != nil {
		t.Fatal(err)
	}
	cfg := a.r().cfg
	b := presetIDNamed(t, cfg.Presets, "B")
	if err := a.SavePresetKeys(ada, []config.PresetKey{{Key: 7, Preset: "preset:global:" + b}}); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(a.r().cfg.PresetKeys); len(got) != 1 || got[7] != "preset:global:"+b {
		t.Fatalf("Everyone's keys %v", got)
	}
	ana := watched(t, a, "10.0.0.1", "1234") // Standard
	if err := admitMsg(a, ana, inMsg{T: "presetKeys"}); !isRoleErr(err) {
		t.Fatalf("a Standard user admitted to Everyone's keys: %v", err)
	}
	if err := a.SavePresetKeys(ana, nil); !isRoleErr(err) {
		t.Fatalf("a Standard user saved Everyone's keys: %v", err)
	}
	if err := a.SavePresetKeys(ada, []config.PresetKey{{Key: 1, Preset: "preset:user:x"}}); err == nil {
		t.Fatal("Everyone's keys took a Me preset")
	}
}

// New presets take the lowest free key; a delete takes its key away and moves no other.
func TestPresetSavesKeepKeysInPlace(t *testing.T) {
	a := userApp(t, false)
	ada := adminClient(t, a)
	if err := a.SavePresets(ada, []config.Preset{testPreset("A"), testPreset("B"), testPreset("C")}); err != nil {
		t.Fatal(err)
	}
	cfg := a.r().cfg
	ids := []string{presetIDNamed(t, cfg.Presets, "A"), presetIDNamed(t, cfg.Presets, "B"), presetIDNamed(t, cfg.Presets, "C")}
	got := keysOf(cfg.PresetKeys)
	for i, id := range ids {
		if got[i+1] != "preset:global:"+id {
			t.Fatalf("Everyone's keys %v, want A B C on 1 2 3", got)
		}
	}
	// Delete B: A and C stay on 1 and 3, and the next new preset takes 2.
	if err := a.SavePresets(ada, []config.Preset{cfg.Presets[0], cfg.Presets[2]}); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(a.r().cfg.PresetKeys); len(got) != 2 || got[1] != "preset:global:"+ids[0] || got[3] != "preset:global:"+ids[2] {
		t.Fatalf("after the delete %v", got)
	}
	if err := a.SavePresets(ada, append(a.r().cfg.Presets, testPreset("D"))); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(a.r().cfg.PresetKeys); got[2] != "preset:global:"+presetIDNamed(t, a.r().cfg.Presets, "D") {
		t.Fatalf("the new preset did not take key 2: %v", got)
	}
}

// Me keys ride profileSave. A new Me preset takes the lowest key free for the user, so Everyone's keys count, and
// the user's own key wins per key.
func TestMePresetKeys(t *testing.T) {
	a := userApp(t, false)
	ada := adminClient(t, a)
	if err := a.SavePresets(ada, []config.Preset{testPreset("A")}); err != nil {
		t.Fatal(err)
	}
	ana := watched(t, a, "10.0.0.1", "1234")
	if _, err := a.ProfileSave(ana, profileReq{Name: "Ana", Presets: []config.Preset{testPreset("M")}}); err != nil {
		t.Fatal(err)
	}
	p := anasProfile(t, a)
	m := "preset:user:" + presetIDNamed(t, p.Presets, "M")
	if got := keysOf(p.PresetKeys); len(got) != 1 || got[2] != m {
		t.Fatalf("Me keys %v, want M on 2", got)
	}
	if _, err := a.ProfileSave(ana, profileReq{Name: "Ana", PresetKeys: []config.PresetKey{{Key: 1, Preset: m}}}); err != nil {
		t.Fatal(err)
	}
	if got := keysOf(anasProfile(t, a).PresetKeys); len(got) != 1 || got[1] != m {
		t.Fatalf("Me keys after a key save %v", got)
	}
	if _, err := a.ProfileSave(ana, profileReq{Name: "Ana", PresetKeys: []config.PresetKey{{Key: 1, Preset: "preset:local:x"}}}); err == nil {
		t.Fatal("Me keys took This browser's preset")
	}
	// A delete from Me takes the key away.
	if _, err := a.ProfileSave(ana, profileReq{Name: "Ana", Presets: []config.Preset{}}); err != nil {
		t.Fatal(err)
	}
	if got := anasProfile(t, a).PresetKeys; len(got) != 0 {
		t.Fatalf("Me keys after the delete %+v", got)
	}
}

// A move is a copy into the new scope, then a delete from the old one. The key follows the preset.
func TestMoveBetweenMeAndEveryoneKeepsTheKey(t *testing.T) {
	a := userApp(t, false)
	ada := adminClient(t, a)
	if _, err := a.ProfileSave(ada, profileReq{Name: "Ada", Presets: []config.Preset{testPreset("A"), testPreset("M")}}); err != nil {
		t.Fatal(err)
	}
	u, _ := a.r().cfg.FindUserByName("Ada")
	m := presetIDNamed(t, u.Profile.Presets, "M")
	if got := keysOf(u.Profile.PresetKeys); got[2] != "preset:user:"+m {
		t.Fatalf("Me keys %v", got)
	}
	moved := u.Profile.Presets[1]
	if err := a.SavePresets(ada, []config.Preset{moved}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.ProfileSave(ada, profileReq{Name: "Ada", Presets: u.Profile.Presets[:1]}); err != nil {
		t.Fatal(err)
	}
	cfg := a.r().cfg
	u, _ = cfg.FindUserByName("Ada")
	if presetIDNamed(t, cfg.Presets, "M") != m {
		t.Fatal("the move gave the preset a new id")
	}
	if got := keysOf(u.Profile.PresetKeys); len(got) != 2 || got[2] != "preset:global:"+m {
		t.Fatalf("Me keys after the move %v, want M on 2", got)
	}
	if len(cfg.PresetKeys) != 0 {
		t.Fatalf("the move gave M an Everyone key too: %+v", cfg.PresetKeys)
	}
}

// The hello and the presets message carry Everyone's map, never a Me map.
func TestPresetKeysInTheHelloAndPresetsMessage(t *testing.T) {
	a := userApp(t, true)
	ada := adminClient(t, a)
	if err := a.SavePresets(ada, []config.Preset{testPreset("A")}); err != nil {
		t.Fatal(err)
	}
	ana := watched(t, a, "10.0.0.1", "1234")
	if _, err := a.ProfileSave(ana, profileReq{Name: "Ana", Presets: []config.Preset{testPreset("Secret")}}); err != nil {
		t.Fatal(err)
	}
	mine := "preset:user:" + presetIDNamed(t, anasProfile(t, a).Presets, "Secret")
	a.mu.Lock()
	b := a.hello(helloPage{})
	a.mu.Unlock()
	var h struct {
		Cfg struct {
			PresetKeys []config.PresetKey `json:"presetKeys"`
		} `json:"cfg"`
	}
	if err := json.Unmarshal(b, &h); err != nil {
		t.Fatal(err)
	}
	if len(h.Cfg.PresetKeys) != 1 || !strings.HasPrefix(h.Cfg.PresetKeys[0].Preset, "preset:global:") {
		t.Fatalf("hello presetKeys %+v", h.Cfg.PresetKeys)
	}
	if strings.Contains(string(b), mine) {
		t.Fatal("the hello holds a Me key")
	}
	pm, _ := json.Marshal(presetsMsg{T: "presets", Presets: a.r().cfg.Presets, PresetKeys: a.r().cfg.PresetKeys})
	if !strings.Contains(string(pm), `"presetKeys":[{"key":1,`) {
		t.Fatalf("presets message %s", pm)
	}
}

// The hello reaches a page before its PIN. Its presetKeys entries hold the key and the preset reference, and nothing
// that a stored entry carries beside them, as TestUsernamesStayOutOfPublicMessages does for users.
func TestPresetKeysInTheHelloHoldOnlyKeyAndPreset(t *testing.T) {
	a := userApp(t, true)
	ada := adminClient(t, a)
	if err := a.SavePresets(ada, []config.Preset{testPreset("A")}); err != nil {
		t.Fatal(err)
	}
	lifeCommit(t, a, func(c *config.Config) {
		c.PresetKeys[0].Extra = map[string]any{"owner": "Ana", "role": "administrator"}
	})
	if a.r().cfg.PresetKeys[0].Extra["owner"] != "Ana" {
		t.Fatal("the stored extra did not stay, so this test checks nothing")
	}
	a.mu.Lock()
	b := a.hello(helloPage{})
	a.mu.Unlock()
	var h struct {
		Cfg struct {
			PresetKeys []map[string]any `json:"presetKeys"`
		} `json:"cfg"`
	}
	if err := json.Unmarshal(b, &h); err != nil {
		t.Fatal(err)
	}
	if len(h.Cfg.PresetKeys) != 1 {
		t.Fatalf("hello presetKeys %v", h.Cfg.PresetKeys)
	}
	for _, k := range h.Cfg.PresetKeys {
		ref, _ := k["preset"].(string)
		if len(k) != 2 || k["key"] != 1.0 || !strings.HasPrefix(ref, "preset:global:") {
			t.Fatalf("hello presetKeys entry %v", k)
		}
	}
	if strings.Contains(string(b), `"owner"`) {
		t.Fatalf("the hello holds a stored extra of a key: %s", b)
	}
}

// Everyone's keys go with Everyone's presets in presets.yaml. An import puts a key in where it is free here.
func TestExportImportKeepsEveryonePresetKeys(t *testing.T) {
	a, _, tok := importApp(t)
	pa, pb := testPreset("A"), testPreset("B")
	pa.ID, pb.ID = "aaaa000000000001", "bbbb000000000002"
	lifeCommit(t, a, func(cfg *config.Config) {
		cfg.Presets = []config.Preset{pa, pb}
		cfg.PresetKeys = []config.PresetKey{{Key: 1, Preset: "preset:global:" + pa.ID}, {Key: 3, Preset: "preset:global:" + pb.ID}}
	})
	file := exported(t, a, tok, exportReq{Categories: []string{catPresets}})
	if !strings.Contains(string(unzipAll(t, file)["presets.yaml"]), "presetKeys:") {
		t.Fatal("presets.yaml holds no presetKeys")
	}
	// A picked preset takes only its own key into the file.
	one := unzipAll(t, exported(t, a, tok, exportReq{Categories: []string{catPresets}, Pick: map[string][]string{catPresets: {pb.ID}}}))
	if y := string(one["presets.yaml"]); strings.Contains(y, pa.ID) || !strings.Contains(y, "key: 3") {
		t.Fatalf("one picked preset:\n%s", y)
	}
	pc := testPreset("C")
	pc.ID = "cccc000000000003"
	lifeCommit(t, a, func(cfg *config.Config) {
		cfg.Presets = []config.Preset{pc}
		cfg.PresetKeys = []config.PresetKey{{Key: 1, Preset: "preset:global:" + pc.ID}}
	})
	applied(t, postApply(t, a, tok, file, importReq{Mode: importAdd}))
	got := keysOf(a.r().cfg.PresetKeys)
	if len(got) != 2 || got[1] != "preset:global:"+pc.ID || got[3] != "preset:global:"+pb.ID {
		t.Fatalf("keys after the import %v, want C on 1 and B on 3", got)
	}
}

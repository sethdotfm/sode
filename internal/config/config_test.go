package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	ok := Defaults()
	ok.Routers[0].Address = "10.0.0.5:8910"
	ok.Normalize()
	if err := ok.Validate(); err != nil {
		t.Fatalf("defaults: %v", err)
	}
	for name, mut := range map[string]func(*Config){
		"zero levels":       func(c *Config) { c.Routers[0].Levels = 0 },
		"negative levels":   func(c *Config) { c.Routers[0].Levels = -1 },
		"std matrix 16":     func(c *Config) { c.Routers[0].Matrix = 16 },
		"offset below wire": func(c *Config) { c.Routers[0].LevelWireOffset = -2 },
		"bad router":        func(c *Config) { c.Routers[0].Address = "10.0.0.5" },
		"bad default":       func(c *Config) { c.Routers[0].DefaultLevels = "1-99" },
		"bad name len":      func(c *Config) { c.Routers[0].NameLength = 10 },
		"bad proxy":         func(c *Config) { c.TrustedProxies = []string{"caddy"} },
		"refresh too fast":  func(c *Config) { c.Routers[0].NameRefreshSeconds = 1 },
		"bad color":         func(c *Config) { c.LevelColors = []string{"#12345g"} },
		"bad numbering":     func(c *Config) { c.Routers[0].LevelNumbering = "2" },
		"bad router show":   func(c *Config) { c.RouterShow = "ip" },
		"long router name":  func(c *Config) { c.Routers[0].Title = strings.Repeat("x", 33) },
		"long hidden dsts":  func(c *Config) { c.HiddenDsts = strings.Repeat("x", 501) },
		"bad theme":         func(c *Config) { c.DeviceDefaults.Theme = "blue" },
		"bad layout":        func(c *Config) { c.DeviceDefaults.Layout = "tablet" },
		"bad clock":         func(c *Config) { c.DeviceDefaults.Clock = "13" },
		"bad set stack":     func(c *Config) { c.DeviceDefaults.SetStack = "xor" },
		"bad next":          func(c *Config) { c.DeviceDefaults.NextMode = "random" },
		"bad stack gap":     func(c *Config) { c.DeviceDefaults.StackGap = "45" },
		"letter palette":    func(c *Config) { c.DeviceDefaults.PaletteChar = "p" },
		"plus palette":      func(c *Config) { c.DeviceDefaults.PaletteChar = "+" },
		"unnamed set":       func(c *Config) { c.FilterSets = []FilterSet{{Sode: true}} },
		"same set names":    func(c *Config) { c.FilterSets = []FilterSet{{Name: "A"}, {Name: "a"}} },
		"bad fire mode":     func(c *Config) { c.Routers[0].FireMode = "parallel" },
		"salvo group < 0":   func(c *Config) { c.Routers[0].SalvoGroup = -1 },
		"salvo group > 127": func(c *Config) { c.Routers[0].SalvoGroup = 128 },
		"native matrix 16": func(c *Config) {
			c.Routers[0].FireMode, c.Routers[0].NameRequests, c.Routers[0].Matrix = "native", "ext", 16
		},
	} {
		c := ok.Clone()
		mut(&c)
		if c.Validate() == nil {
			t.Errorf("%s: want error", name)
		}
	}
	native := ok.Clone()
	native.Routers[0].FireMode, native.Routers[0].SalvoGroup = "native", 0
	if err := native.Validate(); err != nil {
		t.Errorf("native, group 0: %v", err)
	}
	if ok.Routers[0].FireMode != "sequential" || ok.Routers[0].SalvoGroup != 127 {
		t.Errorf("fire defaults %q %d", ok.Routers[0].FireMode, ok.Routers[0].SalvoGroup)
	}
	blank := ok.Clone()
	blank.Routers[0].FireMode = " Native "
	blank.Normalize()
	if blank.Routers[0].FireMode != "native" {
		t.Errorf("normalized fire mode %q", blank.Routers[0].FireMode)
	}
	blank.Routers[0].FireMode = ""
	blank.Normalize()
	if blank.Routers[0].FireMode != "sequential" {
		t.Errorf("empty fire mode %q", blank.Routers[0].FireMode)
	}
	ext := ok.Clone()
	ext.Routers[0].NameRequests, ext.Routers[0].Matrix = "ext", 200
	if err := ext.Validate(); err != nil {
		t.Errorf("ext matrix 200: %v", err)
	}
}

func TestSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if _, exists, err := Load(path); exists || err != nil {
		t.Fatalf("missing file: exists=%v err=%v", exists, err)
	}
	c := Defaults()
	c.Routers[0].Address = "10.0.0.5:8910"
	c.TrustedProxies = []string{"10.0.0.2", "172.18.0.0/16"}
	c.Routers[0].LevelNumbering, c.PinWaits = "va", false
	c.HiddenDsts = "MV, !1-5"
	c.FilterSets = []FilterSet{{Name: "All except shader", Dst: "!MON", Sode: true, Ext: true}, {Name: "Panels", Ext: true, Hidden: true}}
	c.Normalize()
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, exists, err := Load(path)
	if err != nil || !exists || !reflect.DeepEqual(got, c) {
		t.Fatalf("round trip: %+v exists=%v err=%v", got, exists, err)
	}
	os.WriteFile(path, []byte("format: 2\nrouters: [{address: 10.0.0.5:8910}]\nlevelz: 3\n"), 0o644)
	if got, _, err := Load(path); err != nil || !slices.Equal(got.UnknownKeys(), []string{"levelz"}) || got.Extra["levelz"] != 3 || !got.PinWaits {
		t.Fatalf("unknown key: %v %v", err, got.Extra)
	}
}

func TestDeviceDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	os.WriteFile(path, []byte("format: 2\nrouters: [{address: 10.0.0.5:8910}]\n"), 0o644)
	c, _, err := Load(path)
	want := DeviceDefaults{Theme: "system", Scale: "100", Density: "2", Layout: "auto", Clock: "24", ScrollTop: true, SetStack: "and", NextMode: "number", StackGap: "30", PaletteChar: ">"}
	if err != nil || !reflect.DeepEqual(c.DeviceDefaults, want) {
		t.Fatalf("old file: %+v %v", c.DeviceDefaults, err)
	}
	os.WriteFile(path, []byte("format: 2\nrouters: [{address: 10.0.0.5:8910}]\nbrowserDefaults:\n  theme: ' Dark '\n  flip: true\n  scale: '130'\n  density: 1\n"), 0o644)
	c, _, err = Load(path)
	want = DeviceDefaults{Theme: "dark", Scale: "130", Density: "1", Layout: "auto", Clock: "24", Flip: true, ScrollTop: true, SetStack: "and", NextMode: "number", StackGap: "30", PaletteChar: ">"}
	if err != nil || !reflect.DeepEqual(c.DeviceDefaults, want) {
		t.Fatalf("partial block: %+v %v", c.DeviceDefaults, err)
	}
	c.DeviceDefaults = DeviceDefaults{}
	c.Normalize()
	if err := c.Validate(); err != nil || c.DeviceDefaults.Theme != "system" || c.DeviceDefaults.Clock != "24" {
		t.Fatalf("blank block: %+v %v", c.DeviceDefaults, err)
	}
	b, _ := json.Marshal(Defaults())
	if !strings.Contains(string(b), `"browserDefaults":{"theme":"system","scale":"100","density":"2","layout":"auto","clock":"24","flip":false,"hideHistory":false,"scrollTop":true,"searchFilters":false,"setStack":"and","nextMode":"number","stackGap":"30","paletteChar":"\u003e"}`) {
		t.Fatalf("json: %s", b)
	}
}

func TestLevelColors(t *testing.T) {
	c := Defaults()
	c.Routers[0].Levels = 3
	c.LevelColors = []string{" #ABC", "", "3A7BD5", "", ""}
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	if want := []string{"#aabbcc", "", "#3a7bd5"}; !reflect.DeepEqual(c.LevelColors, want) {
		t.Fatalf("normalized %q, want %q", c.LevelColors, want)
	}
	got := []string{}
	for _, l := range c.LevelMap() {
		got = append(got, l.Color)
	}
	if want := []string{"#aabbcc", DefaultLevelColors[1], "#3a7bd5"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("level colors %q, want %q", got, want)
	}
}

// A level past the 17 defaults takes the 16 audio colors again, in step with its swatch. So every level has a hex
// color, its number gets readable ink (levels.js inkFor), and only level 1 has the video color. levels.js
// levelDefaultOf takes the hello's levelDefaults in the same way.
func TestLevelColorsGoRoundPastTheDefaults(t *testing.T) {
	c := Defaults()
	c.Routers[0].Levels = 36
	c.LevelColors = []string{}
	c.Normalize()
	ls := c.LevelMap()
	for ui, want := range map[int]string{1: DefaultLevelColors[0], 2: DefaultLevelColors[1], 17: DefaultLevelColors[16],
		18: DefaultLevelColors[1], 19: DefaultLevelColors[2], 33: DefaultLevelColors[16], 34: DefaultLevelColors[1]} {
		if ls[ui-1].Color != want {
			t.Errorf("level %d color %q, want %q", ui, ls[ui-1].Color, want)
		}
	}
	for _, l := range ls {
		if n, _ := strconv.Atoi(l.Swatch); l.UI > 1 && l.Color != DefaultLevelColors[n] {
			t.Errorf("level %d color %q is not the default color of swatch %s", l.UI, l.Color, l.Swatch)
		}
	}
}

func TestParseLevels(t *testing.T) {
	got, err := ParseLevels("3-1, 5,5", 17)
	if err != nil || !reflect.DeepEqual(got, []int{1, 2, 3, 5}) {
		t.Fatalf("got %v %v", got, err)
	}
	for _, bad := range []string{"", "0", "18", "a", "1-"} {
		if _, err := ParseLevels(bad, 17); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestLevelLabels(t *testing.T) {
	c := Defaults()
	c.Routers[0].Levels = 3
	for mode, want := range map[string][]string{"1": {"1", "2", "3"}, "0": {"0", "1", "2"}, "va": {"V", "1", "2"}} {
		c.Routers[0].LevelNumbering = mode
		got := []string{}
		for _, l := range c.LevelMap() {
			got = append(got, l.Label)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: labels %q, want %q", mode, got, want)
		}
	}
}

func TestPin(t *testing.T) {
	h, err := HashPin("4321")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPin(h, "4321") || CheckPin(h, "4322") || CheckPin("", "4321") || CheckPin("x$1$a$b", "4321") {
		t.Fatal("CheckPin")
	}
	if !ValidPinHash(h) || ValidPinHash("1234") || ValidPinHash("") {
		t.Fatal("ValidPinHash")
	}
	c := Defaults()
	c.Users = []User{{ID: "u-1", Name: "Ana", Pin: h, Len: 4}}
	b, _ := json.Marshal(c)
	if strings.Contains(string(b), "pbkdf2") {
		t.Fatal("PIN hash leaks into JSON")
	}
}

func TestFireModeFromEnv(t *testing.T) {
	t.Setenv("SODE_FIRE_MODE", "native")
	t.Setenv("SODE_SALVO_GROUP", "12")
	c, err := FromEnv(Defaults())
	if err != nil || c.Routers[0].FireMode != "native" || c.Routers[0].SalvoGroup != 12 {
		t.Fatalf("%q %d %v", c.Routers[0].FireMode, c.Routers[0].SalvoGroup, err)
	}
}

func TestNameRereadFromEnv(t *testing.T) {
	t.Setenv("SODE_NAME_REREAD_S", "90")
	c, err := FromEnv(Defaults())
	if err != nil || c.Routers[0].NameRefreshSeconds != 90 {
		t.Fatalf("%d %v", c.Routers[0].NameRefreshSeconds, err)
	}
}

// v2 removed the Branding settings. A file that still has them loads, names no unknown key, and no later write
// carries them.
func TestBrandingKeysAreDropped(t *testing.T) {
	for _, border := range []string{"teal", "green", "'#a1b2c3'", "red"} {
		c, err := Parse([]byte("format: 2\nrouters: [{address: 10.0.0.5:8910}]\nbrandText: Studio B\nbrandBorder: " + border + "\n"))
		if err != nil {
			t.Fatalf("%s: %v", border, err)
		}
		if err := c.Validate(); err != nil {
			t.Fatalf("%s: %v", border, err)
		}
		if k := c.UnknownKeys(); len(k) != 0 {
			t.Fatalf("%s: unknown %q", border, k)
		}
		p := filepath.Join(t.TempDir(), "config.yaml")
		if err := Save(p, c); err != nil {
			t.Fatal(err)
		}
		if b, _ := os.ReadFile(p); strings.Contains(string(b), "brand") {
			t.Fatalf("%s: a write carries a Branding key:\n%s", border, b)
		}
	}
}

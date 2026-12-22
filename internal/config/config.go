// Package config loads, validates and saves Sode's YAML settings.
package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// Config is everything editable from the settings dialog. Process-level
// settings (listen address, file paths, debug) stay in env vars.
type Config struct {
	Format int `yaml:"format" json:"-"`
	// Never changes: Item links and import identify this install by it.
	InstallUID string `yaml:"installUid" json:"-"`
	// Routers: every router, in file order (the file's routers list, router.go). The first one is the default router.
	// Defaults, Normalize and Load leave at least one. The JSON of Config has the default router's fields as flat keys
	// (MarshalJSON in router.go).
	Routers []Router `yaml:"-" json:"-"`
	// RouterShow: what the status bar shows next to the Routers icon (address, name or none), the same for every
	// router. Releases before it kept it on each router (`statusLabel` of the first router, read by UnmarshalYAML).
	RouterShow           string   `yaml:"statusLabel" json:"routerShow"`
	ConfirmLockoutMs     int      `yaml:"confirmLockoutMs" json:"confirmLockoutMs"`
	ResultDismissSeconds int      `yaml:"resultDismissSeconds" json:"resultDismissSeconds"`
	ConfirmEnter         bool     `yaml:"confirmEnter" json:"confirmEnter"`
	TrustedProxies       []string `yaml:"trustedProxies" json:"trustedProxies"`
	// HiddenDsts is a History filter expression (web/filter.js) that hides Externals on these destinations; Sode
	// records them anyway.
	HiddenDsts string `yaml:"hiddenDsts,omitempty" json:"hiddenDsts"`
	// HiddenDstsRouter: the router UID whose numbers HiddenDsts's number and range terms mean. Blank is no router, never
	// the default router. With one router, the terms mean that router. With two or more, they match on no router, and
	// Settings refuses them (web/filter.js). Name, exact and regex terms match on every router.
	HiddenDstsRouter string      `yaml:"hiddenDstsRouter,omitempty" json:"hiddenDstsRouter,omitempty"`
	FilterSets       []FilterSet `yaml:"filterSets,omitempty" json:"filterSets"`
	Presets          []Preset    `yaml:"presets,omitempty" json:"presets"`
	// Bookmarks is Everyone's list (GLOSSARY.md, Bookmark).
	Bookmarks []Bookmark `yaml:"bookmarks,omitempty" json:"bookmarks"`
	// PresetKeys is Everyone's key map (GLOSSARY.md, Preset key).
	PresetKeys []PresetKey `yaml:"presetKeys,omitempty" json:"presetKeys"`
	// TieLines: Settings > Routers > Tie lines (tielines.go). An Administrator saves the list apart from the form.
	TieLines []TieLine `yaml:"tieLines,omitempty" json:"tieLines"`
	// TieHopWeight is the cost of each hop that a route through tie lines sends upstream (internal/tieplan).
	TieHopWeight int `yaml:"tieHopWeight" json:"tieHopWeight"`
	// LevelColors[i] is #rrggbb for UI level i+1; "" keeps the default; entries past Levels are unused.
	LevelColors []string `yaml:"levelColors" json:"levelColors"`
	// The Role colors: #rrggbb for every page and panel, or "" for the kit's own color (web/rolecolors.js). Source,
	// Destination and Take take the place of the kit's role and commit colors; Preset has no kit color.
	SourceColor      string `yaml:"sourceColor,omitempty" json:"sourceColor"`
	DestinationColor string `yaml:"destinationColor,omitempty" json:"destinationColor"`
	PresetColor      string `yaml:"presetColor,omitempty" json:"presetColor"`
	TakeColor        string `yaml:"takeColor,omitempty" json:"takeColor"`
	// PinWaits is the Wait after wrong PINs switch. Administrator names wait whatever it says.
	PinWaits       bool           `yaml:"pinWaits" json:"pinWaits"`
	DeviceDefaults DeviceDefaults `yaml:"browserDefaults" json:"browserDefaults"`
	Users          []User         `yaml:"users,omitempty" json:"users"`
	// NewUserDefaults has no value in Defaults: a file from before it loads both off, as new users started then.
	NewUserDefaults NewUserDefaults `yaml:"newUserDefaults" json:"newUserDefaults"`
	Locks           Locks           `yaml:"locks" json:"locks"`
	AutoLockMinutes int             `yaml:"autoLockMinutes" json:"autoLockMinutes"`
	// MaxPinLen is the longest user PIN (4-12).
	MaxPinLen int `yaml:"maxPinLen" json:"maxPinLen"`
	// Clients, Guest rights and scopes stay out of JSON: never sent before the PIN.
	API         APISettings `yaml:"api" json:"api"`
	APIClients  []APIClient `yaml:"apiClients,omitempty" json:"-"`
	GuestRights Rights      `yaml:"guestRights,omitempty" json:"-"`
	// GuestRole: RoleStandard or RoleTrusted, never RoleAdministrator.
	GuestRole      string   `yaml:"guestRole" json:"guestRole"`
	GuestAPIScopes []string `yaml:"guestApiScopes" json:"-"`
	// Off: no panel hands out a Public key (panelpublic.go).
	PublicPanels bool `yaml:"publicPanels" json:"publicPanels"`
	// Prefills a blank new panel's acts only.
	NewPanelActs string `yaml:"newPanelActs" json:"newPanelActs"`
	// RequireHTTPS refuses requests a trusted proxy did not mark secure (ADR 0005).
	RequireHTTPS bool `yaml:"requireHttps" json:"requireHttps"`
	// Extra holds keys a newer release wrote, so a rollback keeps them; never mutated in place, so Clone shares it.
	Extra map[string]any `yaml:",inline" json:"-"`
	// idsFilled: Normalize gave a user an id; Load writes it back, or the next start makes new ones.
	idsFilled bool
}

// PanelActs are a panel's Authentication modes as stored (acts); keep in step with panelActs* in
// internal/app/panelstore.go.
var PanelActs = []string{"session", "api", "both", "public"}

// MaxFilterSetsBytes keeps a filterSets message under the 64 KiB read limit.
const MaxFilterSetsBytes = 48 << 10

// DeviceDefaults mirrors the per-browser prefs in web/prefs.js.
type DeviceDefaults struct {
	Theme string `yaml:"theme" json:"theme"`
	// Scale and Density are the kit's prefs.js steps (web/vendor/belay-ui/js/prefs.js), driven by web/device.js.
	Scale         string `yaml:"scale" json:"scale"`
	Density       string `yaml:"density" json:"density"`
	Layout        string `yaml:"layout" json:"layout"`
	Clock         string `yaml:"clock" json:"clock"`
	Flip          bool   `yaml:"flip" json:"flip"`
	HideHistory   bool   `yaml:"hideHistory" json:"hideHistory"`
	ScrollTop     bool   `yaml:"scrollTop" json:"scrollTop"`
	SearchFilters bool   `yaml:"searchFilters" json:"searchFilters"`
	SetStack      string `yaml:"setStack" json:"setStack"`
	NextMode      string `yaml:"nextMode" json:"nextMode"`
	StackGap      string `yaml:"stackGap" json:"stackGap"`
	// PaletteChar is one of PaletteChars, or "off" for no Palette character.
	PaletteChar string         `yaml:"paletteChar" json:"paletteChar"`
	Extra       map[string]any `yaml:",inline" json:"-"`
}

// deviceEnums: the string device defaults. Allowed values are PrefValues; empty means the Defaults value.
var deviceEnums = []struct {
	pref, msg string
	get       func(*DeviceDefaults) *string
}{
	{"theme", "default theme must be system, light or dark", func(d *DeviceDefaults) *string { return &d.Theme }},
	{"scale", "default scale must be 100, 115, 130 or 150", func(d *DeviceDefaults) *string { return &d.Scale }},
	{"density", "default density must be 1, 2 or 3", func(d *DeviceDefaults) *string { return &d.Density }},
	{"layout", "default layout must be auto, phone or desktop", func(d *DeviceDefaults) *string { return &d.Layout }},
	{"clock", "default clock must be 24, 12 or locale", func(d *DeviceDefaults) *string { return &d.Clock }},
	{"setStack", "default set stacking must be and or or", func(d *DeviceDefaults) *string { return &d.SetStack }},
	{"nextMode", "default next must be number or fuzzy", func(d *DeviceDefaults) *string { return &d.NextMode }},
	{"stackGap", "default stacked rows gap must be 0, 10, 30, 60, 120 or 300 seconds", func(d *DeviceDefaults) *string { return &d.StackGap }},
	{"paletteChar", "default Palette character must be one of " + PaletteChars + " or off", func(d *DeviceDefaults) *string { return &d.PaletteChar }},
}

// Router: as HiddenDstsRouter, blank is no router, never the default router. With one router its number and range
// terms mean that router; with two or more they match on no router. ID is hidden and stays through a rename, as a preset's does. Bookmarks and the
// active set name a set by it.
type FilterSet struct {
	ID     string         `yaml:"id" json:"id"`
	Name   string         `yaml:"name" json:"name"`
	Router string         `yaml:"router,omitempty" json:"router,omitempty"`
	Src    string         `yaml:"src,omitempty" json:"src"`
	Dst    string         `yaml:"dst,omitempty" json:"dst"`
	Sode   bool           `yaml:"sode" json:"sode"`
	Ext    bool           `yaml:"ext" json:"ext"`
	Hidden bool           `yaml:"hidden,omitempty" json:"hidden"`
	Broken []Missing      `yaml:"broken,omitempty" json:"broken,omitempty"`
	Extra  map[string]any `yaml:",inline" json:"-"`
}

func Defaults() Config {
	return Config{
		Format: Format,
		Routers: []Router{{
			Prefix:             "A",
			Matrix:             0,
			Levels:             17,
			LevelWireOffset:    -1,
			NameLength:         12,
			NameRequests:       "std",
			FireMode:           "sequential",
			SalvoGroup:         127,
			NumberOffset:       1,
			NameRefreshSeconds: 60,
			TallyResyncSeconds: 300,
			LevelNumbering:     "1",
		}},
		RouterShow:           "address",
		ConfirmLockoutMs:     500,
		ResultDismissSeconds: 8,
		TieHopWeight:         DefaultTieHopWeight,
		TrustedProxies:       []string{},
		LevelColors:          []string{},
		PinWaits:             true,
		PublicPanels:         true,
		NewPanelActs:         "public",
		MaxPinLen:            DefaultMaxPinLen,
		API:                  DefaultAPISettings(),
		GuestAPIScopes:       slices.Clone(DefaultGuestScopes),
		DeviceDefaults:       DeviceDefaults{Theme: "system", Scale: "100", Density: "2", Layout: "auto", Clock: "24", ScrollTop: true, SetStack: "and", NextMode: "number", StackGap: "30", PaletteChar: PaletteDefault},
	}
}

// Seed only: used to create the config file on first start.
func FromEnv(c Config) (Config, error) {
	var errs []error
	str := func(k string, dst *string) {
		if v, ok := os.LookupEnv(k); ok && v != "" {
			*dst = v
		}
	}
	num := func(k string, dst *int) {
		if v, ok := os.LookupEnv(k); ok && v != "" {
			n, err := strconv.Atoi(v)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", k, err))
				return
			}
			*dst = n
		}
	}
	// The env seeds only the default router.
	r := c.EditDefaultRouter()
	str("SODE_ROUTER", &r.Address)
	num("SODE_MATRIX", &r.Matrix)
	num("SODE_LEVEL_COUNT", &r.Levels)
	num("SODE_LEVEL_WIRE_OFFSET", &r.LevelWireOffset)
	str("SODE_DEFAULT_LEVELS", &r.DefaultLevels)
	num("SODE_NAME_LEN", &r.NameLength)
	str("SODE_NAMES", &r.NameRequests)
	str("SODE_FIRE_MODE", &r.FireMode)
	num("SODE_SALVO_GROUP", &r.SalvoGroup)
	num("SODE_NUM_OFFSET", &r.NumberOffset)
	num("SODE_CONFIRM_LOCKOUT_MS", &c.ConfirmLockoutMs)
	num("SODE_RESULT_DISMISS_S", &c.ResultDismissSeconds)
	num("SODE_TIE_HOP_WEIGHT", &c.TieHopWeight)
	num("SODE_NAME_REREAD_S", &r.NameRefreshSeconds)
	num("SODE_TALLY_RESYNC_S", &r.TallyResyncSeconds)
	str("SODE_LEVEL_NUMBERING", &r.LevelNumbering)
	num("SODE_MAX_PIN_LEN", &c.MaxPinLen)
	boolean := func(k string, dst *bool) {
		if v := os.Getenv(k); v != "" {
			b, err := strconv.ParseBool(v)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", k, err))
			}
			*dst = b
		}
	}
	boolean("SODE_CONFIRM_ENTER", &c.ConfirmEnter)
	if v := os.Getenv("SODE_TRUSTED_PROXIES"); v != "" {
		c.TrustedProxies = nil
		for _, p := range strings.Split(v, ",") {
			if p = strings.TrimSpace(p); p != "" {
				c.TrustedProxies = append(c.TrustedProxies, p)
			}
		}
	}
	return c, errors.Join(errs...)
}

// For the "Filled from" hints. Keep in step with FromEnv, AccessPresetFromEnv and web/setupwizardrules.js keys.
func WizardEnv() map[string]string {
	out := map[string]string{}
	for _, f := range [][2]string{
		{"router", "SODE_ROUTER"}, {"levels", "SODE_LEVEL_COUNT"}, {"levelNumbering", "SODE_LEVEL_NUMBERING"},
		{"numberOffset", "SODE_NUM_OFFSET"}, {"fireMode", "SODE_FIRE_MODE"}, {"group", "SODE_SALVO_GROUP"},
		{"preset", "SODE_ACCESS_PRESET"},
	} {
		if strings.TrimSpace(os.Getenv(f[1])) != "" {
			out[f[0]] = f[1]
		}
	}
	return out
}

// Clone shares no slices, so Normalize cannot touch a config others read.
func (c Config) Clone() Config {
	c.Routers = slices.Clone(c.Routers)
	c.TrustedProxies = slices.Clone(c.TrustedProxies)
	c.LevelColors = slices.Clone(c.LevelColors)
	c.FilterSets = slices.Clone(c.FilterSets)
	c.Presets = ClonePresets(c.Presets)
	c.Bookmarks = CloneBookmarks(c.Bookmarks)
	c.PresetKeys = ClonePresetKeys(c.PresetKeys)
	c.TieLines = CloneTieLines(c.TieLines)
	c.Users = slices.Clone(c.Users)
	for i := range c.Users {
		c.Users[i].Profile = c.Users[i].Profile.Clone()
		c.Users[i].Rights = c.Users[i].Rights.Clone()
	}
	c.APIClients = slices.Clone(c.APIClients)
	for i := range c.APIClients {
		c.APIClients[i].Scopes = slices.Clone(c.APIClients[i].Scopes)
		c.APIClients[i].Rights = c.APIClients[i].Rights.Clone()
	}
	c.GuestRights = c.GuestRights.Clone()
	c.GuestAPIScopes = slices.Clone(c.GuestAPIScopes)
	return c
}

func (c *Config) Normalize() {
	if len(c.Routers) == 0 {
		c.Routers = []Router{{}}
	}
	for i := range c.Routers {
		c.Routers[i].normalize()
	}
	c.InstallUID = strings.TrimSpace(c.InstallUID)
	if c.InstallUID == "" {
		c.InstallUID = newRouterUID()
	}
	if c.RouterShow = strings.ToLower(strings.TrimSpace(c.RouterShow)); c.RouterShow == "" {
		c.RouterShow = "address"
	}
	if c.NewPanelActs = strings.ToLower(strings.TrimSpace(c.NewPanelActs)); c.NewPanelActs == "" {
		c.NewPanelActs = "public"
	}
	c.normalizeUsers()
	c.normalizeAPI()
	c.dropRetiredKeys()
	if c.TrustedProxies == nil {
		c.TrustedProxies = []string{}
	}
	if c.LevelColors == nil {
		c.LevelColors = []string{}
	}
	def := Defaults().DeviceDefaults
	for _, e := range deviceEnums {
		v := e.get(&c.DeviceDefaults)
		if *v = strings.ToLower(strings.TrimSpace(*v)); *v == "" {
			*v = *e.get(&def)
		}
	}
	c.HiddenDsts = strings.TrimSpace(c.HiddenDsts)
	c.FilterSets = normalizeFilterSets(c.FilterSets)
	c.normalizePresets()
	c.Bookmarks = normalizeBookmarks(c.Bookmarks)
	c.TieLines = normalizeTieLines(c.TieLines)
	c.normalizeProfiles()
	c.dropGonePresetKeys()
	markPresetTies(c.Presets, c.TieLines)
	for i := range c.Users {
		markPresetTies(c.Users[i].Profile.Presets, c.TieLines)
	}
	for i, v := range c.LevelColors {
		c.LevelColors[i] = normColor(v)
	}
	for _, p := range c.roleColors() {
		*p.v = normColor(*p.v)
	}
	// Drop trailing blanks so an all-default list saves as [].
	for len(c.LevelColors) > 0 && c.LevelColors[len(c.LevelColors)-1] == "" {
		c.LevelColors = c.LevelColors[:len(c.LevelColors)-1]
	}
}

type roleColor struct {
	name string
	v    *string
}

func (c *Config) roleColors() []roleColor {
	return []roleColor{{"source", &c.SourceColor}, {"destination", &c.DestinationColor}, {"preset", &c.PresetColor}, {"take", &c.TakeColor}}
}

// HexColor: "" or #rrggbb in lower case, as normColor writes it. The one hex check for config colors and a panel cell's
// color; keep in step with web/hexcolor.js.
func HexColor(v string) bool {
	h, ok := strings.CutPrefix(v, "#")
	return v == "" || ok && len(h) == 6 && strings.Trim(h, "0123456789abcdef") == ""
}

func normColor(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	h := strings.TrimPrefix(v, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 || strings.Trim(h, "0123456789abcdef") != "" {
		return v
	}
	return "#" + h
}

var DefaultLevelColors = []string{
	"#7ef962", "#8dafff", "#ff9083", "#f8e95a", "#3bcfcf", "#ef89ff",
	"#00d456", "#66e9ff", "#c1a5ff", "#ffa153", "#a4f2cf", "#ecb7fd",
	"#9cd1ff", "#ccae4e", "#b6e6ff", "#b1e070", "#ffa0be",
}

type Level struct {
	UI     int    `json:"ui"`
	Wire   int    `json:"wire"`
	Label  string `json:"label"`
	Swatch string `json:"swatch"`
	Color  string `json:"color,omitempty"` // overrides Swatch
}

// LevelMap gives the default router's levels.
func (c Config) LevelMap() []Level { return c.LevelMapOf(c.DefaultRouter()) }

// LevelMapOf gives the levels of router rc: its count, wire offset and numbering, with the level colors of the config.
// UI 1 gets the video swatch, the rest the 16 audio swatches. A level with no color of its own takes the default
// colors in turn. Past 17 it starts the 16 audio colors again, in step with the swatches (levels.js levelDefaultOf).
// So every level has a hex color, and only level 1 has the video color.
func (c Config) LevelMapOf(rc Router) []Level {
	out := make([]Level, rc.Levels)
	for i := range out {
		ui := i + 1
		l := Level{UI: ui, Wire: ui + rc.LevelWireOffset, Label: rc.LevelLabel(ui), Swatch: "video"}
		if ui > 1 {
			l.Swatch = fmt.Sprintf("%02d", (ui-2)%16+1)
		}
		if i < len(c.LevelColors) && c.LevelColors[i] != "" {
			l.Color = c.LevelColors[i]
		} else {
			l.Color = DefaultLevelColors[0]
			if i > 0 {
				l.Color = DefaultLevelColors[1+(i-1)%(len(DefaultLevelColors)-1)]
			}
		}
		out[i] = l
	}
	return out
}

// LevelLabel follows the router's Level numbering.
func (r Router) LevelLabel(ui int) string {
	switch r.LevelNumbering {
	case "0":
		return strconv.Itoa(ui - 1)
	case "va":
		if ui == 1 {
			return "V"
		}
		return strconv.Itoa(ui - 1)
	}
	return strconv.Itoa(ui)
}

// LevelsText gives a list of UI levels ("1-3,5", as the file keeps it) in the router's Level numbering. For example,
// "0-2, 4" for 0 numbering and "V, 1-2, 4" for V + A, where V never starts a range. Blank, or a list that does not
// parse, stays as it is.
func (r Router) LevelsText(s string) string {
	ls, err := ParseLevels(s, r.Levels)
	if s == "" || err != nil {
		return s
	}
	slices.Sort(ls)
	var parts []string
	for i := 0; i < len(ls); {
		j := i
		for j+1 < len(ls) && ls[j+1] == ls[j]+1 && !(r.LevelNumbering == "va" && ls[i] == 1) {
			j++
		}
		if i == j {
			parts = append(parts, r.LevelLabel(ls[i]))
		} else {
			parts = append(parts, r.LevelLabel(ls[i])+"-"+r.LevelLabel(ls[j]))
		}
		i = j + 1
	}
	return strings.Join(parts, ", ")
}

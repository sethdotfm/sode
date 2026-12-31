package app

import (
	"encoding/json"
	"io/fs"
	"reflect"
	"regexp"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

func settingsSections(t *testing.T) (order []string, keys map[string][]string) {
	t.Helper()
	b, err := fs.ReadFile(web.FS, "index.html")
	if err != nil {
		t.Fatal(err)
	}
	fieldset := regexp.MustCompile(`(?s)<fieldset class="sode__group[^"]*"[^>]*data-section="([^"]+)"[^>]*>(.*?)</fieldset>`)
	// data-key fields, plus the form fields saveSettings reads by id (settingsform.js readForm).
	field := regexp.MustCompile(`data-key="([^"]+)"|data-gpref="|id="(cfg-colors|cfg-lock-main|cfg-new-persistent)"`)
	byID := map[string]string{"cfg-colors": "levelColors", "cfg-lock-main": "locks", "cfg-new-persistent": "newUserDefaults"}
	keys = map[string][]string{}
	for _, m := range fieldset.FindAllStringSubmatch(string(b), -1) {
		order = append(order, m[1])
		seen := map[string]bool{}
		for _, f := range field.FindAllStringSubmatch(m[2], -1) {
			k := f[1]
			switch {
			case f[2] != "":
				k = byID[f[2]]
			case k == "":
				k = "browserDefaults"
			}
			if !seen[k] {
				seen[k] = true
				keys[m[1]] = append(keys[m[1]], k)
			}
		}
	}
	return order, keys
}

// Each key saves alone, the way a page sends it, and the test reads it back from the live config and config.yaml.
func TestEverySettingsSectionSaves(t *testing.T) {
	order, keys := settingsSections(t)
	// Saved apart from the form: their own messages, or nothing to save yet. The router settings are router keys of
	// the detail view (onesave_routerkeys_test.go); Protects is a list.
	apart := map[string]bool{"this-browser": true, "my-user": true, "protects": true, "api": true, "export-import": true, "run-setup-again": true}
	values := map[string]any{
		"browserDefaults":      config.DeviceDefaults{Theme: "light", Scale: "130", Density: "3", Layout: "desktop", Clock: "12", SetStack: "or", NextMode: "fuzzy", StackGap: "30", PaletteChar: "~"},
		"hiddenDsts":           "65",
		"hiddenDstsRouter":     "", // the app's router, set below
		"levelColors":          []string{"#abcdef"},
		"sourceColor":          "#123456",
		"destinationColor":     "#abcdef",
		"presetColor":          "#7a3ff0",
		"takeColor":            "#ffcc00",
		"confirmLockoutMs":     900,
		"resultDismissSeconds": 9,
		"tieHopWeight":         3,
		"confirmEnter":         true,
		"routerShow":           "name",
		"pinWaits":             false,
		"locks":                config.Locks{Main: true, Log: true, Panel: true},
		"autoLockMinutes":      9,
		"guestRole":            config.RoleTrusted,
		"newUserDefaults":      config.NewUserDefaults{Persistent: true, NoAutoLock: true},
		"trustedProxies":       []string{"10.0.0.2"},
		"publicPanels":         false,
		"scheduledBackup":      false,
		"backupKeep":           5,
		"newPanelActs":         "session",
	}
	// Saved only from an HTTPS address through a trusted proxy; settings_https tests cover it.
	skip := map[string]bool{"requireHttps": true}

	for _, sec := range order {
		if apart[sec] {
			if len(keys[sec]) > 0 {
				t.Errorf("%s is saved apart but has form fields %v", sec, keys[sec])
			}
			continue
		}
		if len(keys[sec]) == 0 {
			t.Errorf("%s has no form field: list it as saved apart", sec)
		}
		for _, k := range keys[sec] {
			if skip[k] {
				continue
			}
			want, ok := values[k]
			if !ok {
				t.Errorf("%s: no test value for %q", sec, k)
				continue
			}
			a := userApp(t, false)
			if k == "hiddenDstsRouter" {
				want = a.r().cfg.Routers[0].UID
			}
			res, err := a.saveKeys(adminClient(t, a), map[string]any{k: want})
			if err != nil {
				t.Errorf("%s: saving %s: %v", sec, k, err)
				continue
			}
			if r := res[k]; r.Status == "refused" {
				t.Errorf("%s: saving %s: %s: %s", sec, k, r.Reason, r.Err)
				continue
			}
			loaded, _, err := config.Load(a.cfgPath)
			if err != nil {
				t.Fatal(err)
			}
			for where, c := range map[string]config.Config{"live": a.r().cfg, "config.yaml": loaded} {
				got := jsonKey(t, c, k)
				if !reflect.DeepEqual(got, jsonValue(t, want)) {
					t.Errorf("%s: %s in %s is %v, want %v", sec, k, where, got, want)
				}
			}
		}
	}
}

func jsonValue(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func jsonKey(t *testing.T, c config.Config, k string) any {
	t.Helper()
	m, _ := jsonValue(t, c).(map[string]any)
	return m[k]
}

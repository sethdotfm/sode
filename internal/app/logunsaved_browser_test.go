package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// The History banner also tells of the Communication Log, in each layout and on /log. It moves no control.
func TestChromeButtonsStayInPlaceLogNotSaved(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	say := func(s logUnsaved) {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.logUnsaved = s
		a.broadcast(logUnsavedMsg{T: "logUnsaved", logUnsaved: s})
	}
	const banner = `([...document.querySelectorAll('[data-history-unsaved]')].find((x) => x.getClientRects().length)?.textContent || '')`
	for _, c := range []struct {
		name, path, control string
		w, h                int
	}{
		{"desktop", "/", "#patch", 1440, 900},
		{"phone", "/", "#m-go", 320, 568},
		{"log", "/log", "#log-uptime-title", 1440, 900},
	} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": c.w, "height": c.h, "deviceScaleFactor": 1, "mobile": c.name == "phone"})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": c.name == "phone", "maxTouchPoints": 5})
		b.open(srv.URL + c.path)
		b.waitFor(c.name+": the page", `document.documentElement.dataset.conn === 'up' && document.fonts.status === 'loaded' && !!document.querySelector('`+c.control+`')?.getClientRects().length`)
		b.stillBoxes(c.control)
		place := `(() => { const r = document.querySelector('` + c.control + `').getBoundingClientRect(); return [r.x, r.y, r.width, r.height].join(' '); })()`
		was := b.eval(place)
		say(logUnsaved{N: 2, Lost: 3, Err: "no space left on device"})
		b.waitFor(c.name+": the banner", banner+`.includes('Communication Log is not saved') && `+banner+`.includes('2 rows are only in memory')`)
		if c.name == "log" {
			b.waitFor("the count of lost rows", `!document.getElementById('log-lost').hidden && document.getElementById('log-lost').textContent.startsWith('3 messages')`)
		}
		b.shot("log-not-saved-" + c.name)
		if now := b.eval(place); now != was {
			t.Errorf("%s: the banner moved %s from %v to %v", c.name, c.control, was, now)
		}
		b.open(srv.URL + c.path)
		b.waitFor(c.name+": the banner after a reload", banner+`.includes('Communication Log is not saved')`)
		say(logUnsaved{Lost: 3})
		b.waitFor(c.name+": the banner goes", banner+` === ''`)
	}
	b.check()
}

// config.yaml lost its users. The page says what to do, and has nothing to press that gives the install away.
func TestChromeSetupShut(t *testing.T) {
	b := startBrowser(t)
	dir := settledTempDir(t)
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path+".prev", []byte("format: 2\nusers:\n  - name: Ana\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	hist, _ := logstore.OpenHistory("")
	a, err := New(config.Defaults(), path, hist, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	shortTimers(a)
	srv := seamServer(t, a)
	for _, c := range []struct {
		name string
		w, h int
	}{{"desktop", 1440, 900}, {"phone", 320, 568}} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": c.w, "height": c.h, "deviceScaleFactor": 1, "mobile": c.name == "phone"})
		b.open(srv.URL + "/")
		b.waitFor(c.name+": the page says it", `document.getElementById('setup-wait-title')?.textContent === 'Settings are missing' && document.fonts.status === 'loaded'`)
		if text, _ := b.eval(`document.getElementById('setup-wait-body').textContent`).(string); !strings.Contains(text, "config.yaml.prev") || !strings.Contains(text, "SODE_SETUP_CODE") {
			t.Errorf("%s: %q", c.name, text)
		}
		if n := b.eval(`[...document.querySelectorAll('#setup button, #setup input')].filter((x) => x.getClientRects().length).length + document.documentElement.scrollWidth - innerWidth`); n != 0.0 {
			t.Errorf("%s: %v controls or pixels too many", c.name, n)
		}
		b.shot("setup-shut-" + c.name)
	}
	b.check()
}

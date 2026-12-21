package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// roleRGB is a JS function that turns any CSS color into "r,g,b" through a canvas.
const roleRGB = `((c) => { const x = document.createElement('canvas').getContext('2d'); x.fillStyle = c; x.fillRect(0, 0, 1, 1); return [...x.getImageData(0, 0, 1, 1).data].slice(0, 3).join(','); })`

// Role colors (Settings > Look and feel > Role colors). An Administrator's colors show on the main page: patch box
// strips, History chips, a preset bookmark, Take and the Confirm button. They show on a Buttons panel (squares) and
// on a Grid panel (names). Words on each fill read at 4.5:1 or more in light and dark, with
// a dark and a light chosen color. A save reaches an open page with no reload, and a cleared color gives the kit's look
// back. An unsaved Save shows the Take color.
func TestChromeRoleColors(t *testing.T) {
	const (
		source      = "#1e3a8a" // dark: white ink
		destination = "#7ae85a" // light: black ink
		preset      = "#d946ef"
		take        = "#2d1b69"
	)
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		withAdministrator(c)
		c.SourceColor, c.DestinationColor, c.PresetColor, c.TakeColor = source, destination, preset, take
		c.Presets = []config.Preset{{ID: "p-in", Name: "Studio In", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}}}
		c.Bookmarks = []config.Bookmark{{Key: "preset:global:p-in", Label: "Studio In"}}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	buttons := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Colors","rows":1,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},
		{"r":1,"c":3,"kind":"preset","scope":"everyone","name":"Studio In"},{"r":1,"c":4,"kind":"take"}]}`, simDst, simSrc))
	grid := makePanel(t, a, ana, `{"name":"Color grid","type":"grid","settings":{"mode":"takeOnly","levels":[1]}}`)
	waitNamesAndTally(t, a, ana)
	// A take to another destination, for a History row; DSM1 keeps its source, so the panel can stage Zoom 1 to it.
	if rec := apiSend(a, "POST", "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":%d,"dst":%d}]}`, simSrc, simDst+1)); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
	}
	rgb := func(hex string) string {
		t.Helper()
		var r, g, bl int
		if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &bl); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprintf("%d,%d,%d", r, g, bl)
	}
	// prop of the first element sel finds, as "r,g,b"; a background image gives its first color.
	shown := func(sel, prop string) string {
		return fmt.Sprint(b.eval(`(() => {
			const n = document.querySelector(` + fmt.Sprintf("%q", sel) + `);
			if (!n) return 'none';
			const v = getComputedStyle(n)[` + fmt.Sprintf("%q", prop) + `];
			const m = /rgba?\([^)]*\)/.exec(v);
			return m ? ` + roleRGB + `(m[0]) : v;
		})()`))
	}
	has := func(what, sel, prop, hex string) {
		t.Helper()
		b.waitFor(what, `(() => { const n = document.querySelector(`+fmt.Sprintf("%q", sel)+`); if (!n) return false;
			const m = /rgba?\([^)]*\)/.exec(getComputedStyle(n)[`+fmt.Sprintf("%q", prop)+`]); return !!m && `+roleRGB+`(m[0]) === '`+rgb(hex)+`'; })()`)
	}
	readable := func(what, sel string) {
		t.Helper()
		for _, theme := range []string{"light", "dark"} {
			b.eval(`document.documentElement.dataset.theme = '` + theme + `'; true`)
			b.waitFor("colors settled", `document.getAnimations().every((a) => a.playState !== 'running')`)
			r, _ := b.eval(contrastJS + `('` + sel + `')`).(float64)
			if r < 4.5 {
				t.Errorf("%s, %s theme: contrast %.2f:1, want at least 4.5:1", what, theme, r)
			}
		}
	}

	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/")
	b.waitFor("the page is up with History and the bookmark", `document.documentElement.dataset.conn === 'up' && !!document.querySelector('.sode__end--src') && !!document.querySelector('[data-bookmark]')`)
	has("the Take shows the Take color", "#patch", "backgroundColor", take)
	has("the Confirm button shows the Take color", "#confirm-ok", "backgroundColor", take)
	has("the Source box strip shows the Source color", "#src", "backgroundImage", source)
	has("the Destination box strip shows the Destination color", "#dst", "backgroundImage", destination)
	has("a History source chip has the Source color as its role bar", ".sode__end--src", "backgroundImage", source)
	has("a History destination chip has the Destination color as its role bar", ".sode__end--dst", "backgroundImage", destination)
	has("a preset bookmark has the Preset color as its role bar", ".sode-chip--preset", "backgroundImage", preset)
	readable("main page Take", "#patch")
	b.shot("main")

	// A save reaches the open page with no reload; a cleared color gives the kit's look back.
	b.eval(`window.sodeNoReload = true; true`)
	if _, err := a.saveKeys(adminClient(t, a), map[string]any{"takeColor": "#ffcc00"}); err != nil {
		t.Fatal(err)
	}
	has("a saved Take color shows at once", "#patch", "backgroundColor", "#ffcc00")
	readable("main page Take in a light color", "#patch")
	if _, err := a.saveKeys(adminClient(t, a), map[string]any{"takeColor": "", "sourceColor": ""}); err != nil {
		t.Fatal(err)
	}
	b.waitFor("a cleared color gives the kit's look back", `!document.documentElement.hasAttribute('data-sode-take') && !document.documentElement.hasAttribute('data-sode-source')`)
	// The button's own transition runs after the change, so the check polls.
	b.waitFor("the Take has the kit's commit fill again", `(() => { const p = document.createElement('i'); p.style.color = 'var(--bl-hue-yellow-fill)'; document.body.append(p);
		const kit = `+roleRGB+`(getComputedStyle(p).color); p.remove(); return `+roleRGB+`(getComputedStyle(document.getElementById('patch')).backgroundColor) === kit; })()`)
	if b.eval(`window.sodeNoReload`) != true {
		t.Error("the page reloaded on a save")
	}
	if _, err := a.saveKeys(adminClient(t, a), map[string]any{"takeColor": take, "sourceColor": source}); err != nil {
		t.Fatal(err)
	}
	has("the Take color is back", "#patch", "backgroundColor", take)

	// An unsaved Save has the Take color.
	b.eval(`document.getElementById('settings-open').click(); true`)
	b.waitFor("Settings", `!!document.getElementById('cfg-role-take')?.offsetParent`)
	b.eval(`(() => { const f = document.getElementById('cfg-hidden'); f.value = '9'; f.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	has("an unsaved Save shows the Take color", "#settings-save", "backgroundColor", take)
	b.eval(`document.getElementById('cfg-role-take').scrollIntoView({ block: 'center' }); true`)
	b.shot("settings")
	if v := fmt.Sprint(b.eval(`document.getElementById('cfg-role-source').value`)); v != source {
		t.Errorf("the Source color field shows %q, want %q", v, source)
	}

	b.open(srv.URL + "/panels/" + buttons)
	signInOnPad(b)
	b.waitFor("the panel is drawn", `!document.documentElement.dataset.sodeLock && document.querySelector('.sode-panel__cell--destination span')?.textContent === 'DSM1' && !document.querySelector('.sode-panel__cell--preset').disabled`)
	has("a panel Source square fills with the Source color", ".sode-panel__cell--source", "backgroundColor", source)
	has("a panel Destination square fills with the Destination color", ".sode-panel__cell--destination", "backgroundColor", destination)
	has("a panel Preset square fills with the Preset color", ".sode-panel__cell--preset", "backgroundColor", preset)
	for _, c := range []struct{ what, sel string }{
		{"Source square", ".sode-panel__cell--source"}, {"Destination square", ".sode-panel__cell--destination"},
		{"Preset square", ".sode-panel__cell--preset"},
	} {
		readable(c.what, c.sel)
	}
	b.shot("buttons")
	// The Take cell is grey until a route is staged; armed, it swells to the Take color with its ring in it.
	b.eval(`document.querySelector('.sode-panel__cell--destination').click(); document.querySelector('.sode-panel__cell--source').click(); true`)
	b.waitFor("armed", `!!document.querySelector('.sode-panel__take--armed')`)
	b.eval(`{ const g = document.getElementById('panel-grid'); g.style.animation = 'none'; g.style.setProperty('--pulse', '0'); } true`)
	has("an armed panel Take has the Take color ring", ".sode-panel__take", "boxShadow", take)
	for _, pulse := range []string{"0", "1"} {
		b.eval(`document.getElementById('panel-grid').style.setProperty('--pulse', '` + pulse + `'); true`)
		readable("armed panel Take, pulse "+pulse, ".sode-panel__take")
	}

	b.open(srv.URL + "/panels/" + grid + "?instance=Desk")
	b.waitFor("the grid", `!document.querySelector('.sode-lock.is-on') && !!`+gridXp(3, 3))
	has("a Grid source name has the Source color", ".sode-gridpanel__src:not([hidden])", "backgroundColor", source)
	has("a Grid destination name has the Destination color", ".sode-gridpanel__dst:not([hidden])", "backgroundColor", destination)
	has("a Grid destination number takes the name's ink", ".sode-gridpanel__dst:not([hidden]) > .sode-gridpanel__num", "color", "#000000")
	readable("Grid source name", ".sode-gridpanel__src:not([hidden])")
	readable("Grid destination name", ".sode-gridpanel__dst:not([hidden])")
	b.shot("grid")
	if s := shown(".sode-gridpanel__src:not([hidden])", "color"); !strings.Contains("255,255,255", s) {
		t.Errorf("Grid source name ink %s, want white on a dark color", s)
	}
}

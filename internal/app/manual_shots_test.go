package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// TestChromeManualShots makes the screenshots of the manual (web/manual/img) from Sode on the simulator, with the
// simulator's invented names. It writes files in the repo, so it runs only when a person asks for it:
//
//	SODE_MANUAL_SHOTS=1 go test ./internal/app -run '^TestChromeManualShots$'
//
// Each shot is 1280 wide, and as high as its shot call says. The pages give the same size in their <img>.
func TestChromeManualShots(t *testing.T) {
	if os.Getenv("SODE_MANUAL_SHOTS") == "" {
		t.Skip("set SODE_MANUAL_SHOTS=1 to write web/manual/img")
	}
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Users = append(c.Users, mkUser(t, "Bo", "5678"))
		c.NewPanelActs = "session"
		item := presetItem
		c.Presets = []config.Preset{
			{ID: "p1", Name: "Show open", Items: []config.PresetItem{item(12, nil, 0), item(13, nil, 1), item(2, nil, 2)}},
			{ID: "p2", Name: "Replay", Items: []config.PresetItem{item(8, nil, 3), item(9, nil, 4)}},
			{ID: "p3", Name: "Remote guests", Items: []config.PresetItem{item(10, nil, 5), item(11, nil, 6)}},
			{ID: "p4", Name: "Bars to all", Items: []config.PresetItem{item(1, nil, 0), item(1, nil, 1)}},
		}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)

	take := func(routes string) {
		t.Helper()
		if rec := apiSend(a, "POST", "/api/v1/takes", ana, `{"routes":[`+routes+`]}`); rec.Code != 200 {
			t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
		}
	}
	route := func(src, dst int) string { return fmt.Sprintf(`{"src":%d,"dst":%d}`, src, dst) }
	take(route(12, 0))
	take(route(13, 1))
	take(route(8, 11))
	take(route(14, 2) + "," + route(15, 3) + "," + route(16, 4))
	if rec := apiSend(a, "POST", "/api/v1/history/3/undo", ana, `{}`); rec.Code != 200 {
		t.Fatalf("undo: %d %s", rec.Code, rec.Body.String())
	}
	take(route(10, 9))

	dir := filepath.Join(repoRoot(), "web", "manual", "img")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	total := 0
	shot := func(name string, height int) {
		t.Helper()
		// The kit's transitions and the images end first.
		b.eval(`new Promise((ok) => setTimeout(ok, 900))`)
		var r struct{ Data []byte }
		if err := json.Unmarshal(b.call("Page.captureScreenshot", map[string]any{"format": "webp", "quality": 80,
			"clip": map[string]any{"x": 0, "y": b.eval(`scrollY`), "width": 1280, "height": height, "scale": 1}}), &r); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".webp"), r.Data, 0o644); err != nil {
			t.Fatal(err)
		}
		total += len(r.Data)
	}
	scheme := func(s string) {
		b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-color-scheme", "value": s}}})
	}
	home := func() {
		t.Helper()
		b.open(srv.URL + "/")
		b.waitFor("the main page", `document.documentElement.dataset.conn === 'up' && !!document.querySelector('#history tbody tr')`)
	}
	click := func(what, js string) {
		t.Helper()
		b.waitFor(what, `!!(`+js+`)`)
		x, y := touchAt(b, js)
		for _, kind := range []string{"mouseMoved", "mousePressed", "mouseReleased"} {
			b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y, "button": "left", "clickCount": 1})
		}
	}
	button := func(text string) string {
		return `[...document.querySelectorAll('main button, .sode-panel button, [data-r]')].find((n) => n.offsetParent && n.textContent.trim().startsWith('` + text + `'))`
	}
	crosspoint := func(src, dst string) string {
		return `document.querySelector('[aria-label*="` + src + ` to "][aria-label*="` + dst + `"]')`
	}
	size := func(height int) {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": height, "deviceScaleFactor": 1, "mobile": false})
	}
	typeIn := func(id, text string) {
		t.Helper()
		b.eval(`document.getElementById('` + id + `').focus(); true`)
		b.call("Input.insertText", map[string]any{"text": text})
	}

	size(800)
	scheme("dark")
	home()
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	scheme("light")
	shot("settings", 700) // with no foot, which names a file of this run
	scheme("dark")

	home()
	b.eval(`(() => { const g = [...document.querySelectorAll('#history button')].find((n) => n.textContent.trim() === '3'); g?.click(); return !!g; })()`)
	b.eval(`scrollTo({ top: document.getElementById('history').getBoundingClientRect().top + scrollY - 260, behavior: 'instant' }); true`)
	shot("history", 800)
	size(1080)
	home()
	typeIn("src", "CAM 5")
	realKey(b, "Tab", "Tab", 9)
	typeIn("dst", "Rec A")
	realKey(b, "Tab", "Tab", 9)
	shot("main", 1080)
	size(800)
	realKey(b, "Enter", "Enter", 13)
	shot("confirm", 560)

	home()
	b.eval(`document.querySelector('.sode__presets-all').click(); true`)
	shot("presets", 800)
	home()
	realKeyMods(b, "e", "KeyE", 'E', modCtrl)
	click("a crosspoint in the popup", crosspoint("CG3 Fill", "DSM1"))
	shot("grid-popup", 800)

	b.open(srv.URL + "/log")
	shot("log", 800)

	cells := ""
	for i, c := range []string{"source:12", "source:13", "source:14", "source:15", "source:8", "source:9", "source:10", "source:2", "destination:0", "destination:1", "destination:2", "destination:3", "destination:4", "destination:9", "destination:10", "destination:11"} {
		var kind string
		var n int
		fmt.Sscanf(c[len(c)-2:], "%d", &n)
		if i < 8 {
			kind = "source"
		} else {
			kind = "destination"
		}
		if _, err := fmt.Sscanf(c, kind+":%d", &n); err != nil {
			t.Fatal(err)
		}
		cells += fmt.Sprintf(`{"r":%d,"c":%d,"kind":%q,"n":%d},`, i/8+1, i%8+1, kind, n)
	}
	panel := makePanel(t, a, ana, `{"name":"Studio desk","rows":3,"cols":8,"cells":[`+cells+`{"r":3,"c":1,"kind":"clear"},{"r":3,"c":8,"kind":"take"}],"settings":{"mode":"take","askInstanceName":false}}`)
	grid := makePanel(t, a, ana, `{"name":"Patch field","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"},"settings":{"askInstanceName":false}}`)
	b.open(srv.URL + "/panels/" + panel)
	click("the cell DSM1", button("DSM1"))
	click("the cell CAM 4", button("CAM 4"))
	shot("buttons-panel", 800)
	b.open(srv.URL + "/panels/editor?panel=" + panel)
	click("the cell CAM 2 in the editor", button("CAM 2"))
	shot("editor", 800)
	b.open(srv.URL + "/panels/" + grid)
	click("a crosspoint", crosspoint("CG3 Fill", "DSM1"))
	shot("grid-panel", 800)
	t.Logf("web/manual/img: %d KB", total/1024)
}

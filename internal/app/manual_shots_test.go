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
// simulator's invented names. It writes files in the repo, so it runs only on request:
//
//	SODE_MANUAL_SHOTS=1 go test ./internal/app -run '^TestChromeManualShots$'
//
// The shots are 1280 wide, and the phone is 390. Each shot call gives the height. The pages give the same size in their
// <img>.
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
	total, wide := 0, 1280
	shot := func(name string, height int) {
		t.Helper()
		// The kit's transitions and the images end first.
		b.eval(`new Promise((ok) => setTimeout(ok, 900))`)
		var r struct{ Data []byte }
		if err := json.Unmarshal(b.call("Page.captureScreenshot", map[string]any{"format": "webp", "quality": 80,
			"clip": map[string]any{"x": 0, "y": b.eval(`scrollY`), "width": wide, "height": height, "scale": 1}}), &r); err != nil {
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
	panel := makePanel(t, a, ana, `{"name":"Studio desk","rows":3,"cols":8,"cells":[`+cells+`{"r":3,"c":1,"kind":"clear"},{"r":3,"c":8,"kind":"take"}],"settings":{"mode":"take","cellShape":"16:9","askInstanceName":false}}`)
	grid := makePanel(t, a, ana, `{"name":"Patch field","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"},"settings":{"askInstanceName":false}}`)
	b.open(srv.URL + "/panels/" + panel)
	click("the cell DSM1", button("DSM1"))
	click("the cell CAM 4", button("CAM 4"))
	shot("buttons-panel", 800)
	b.open(srv.URL + "/panels/editor?panel=" + panel)
	click("the cell CAM 2 in the editor", `[...document.querySelectorAll('.sode-ed__sq')].find((n) => n.textContent.includes('CAM 2'))`)
	shot("editor", 800)
	b.open(srv.URL + "/panels/" + grid)
	click("a crosspoint", crosspoint("CG3 Fill", "DSM1"))
	shot("grid-panel", 800)

	mv := `"kind":"destination","page":"cams","n":`
	sources := ""
	for i := range 10 {
		sources += fmt.Sprintf(`{"r":%d,"c":%d,"kind":"source","n":%d},`, i/4+1, i%4+1, i+12)
	}
	wall := makePanel(t, a, ana, `{"name":"Producer","rows":3,"cols":4,"settings":{"mode":"take","multiview":true,"askInstanceName":false},"pages":[
		{"id":"wall","name":"Multiviewer 1","cells":[{"r":1,"c":1,"rs":2,"cs":2,`+mv+`13},{"r":1,"c":3,`+mv+`14},{"r":2,"c":3,`+mv+`15},{"r":3,"c":1,`+mv+`16},{"r":3,"c":2,`+mv+`17},{"r":3,"c":3,`+mv+`18},{"r":1,"c":4,"rs":3,"kind":"take"}]},
		{"id":"cams","name":"Cameras","cells":[`+sources+`{"r":3,"c":3,"kind":"backToMultiview"},{"r":3,"c":4,"kind":"take"}]}]}`)
	take(route(12, 13) + "," + route(13, 14) + "," + route(14, 15) + "," + route(8, 16) + "," + route(2, 17) + "," + route(10, 18))
	b.open(srv.URL + "/panels/" + wall)
	// A click right after a Page change does nothing (pressguard.js).
	next := func(what, js string) {
		t.Helper()
		b.eval(`new Promise((ok) => setTimeout(ok, 500))`)
		click(what, js)
	}
	next("the large pip", button("MV 1"))
	next("the source CAM 5", button("CAM 5"))
	shot("multiview-sources", 660)
	next("Back to Multiview", button("Back to Multiview"))
	next("the second pip", button("MV 2"))
	next("the source CAM 6", button("CAM 6"))
	next("Back to Multiview", button("Back to Multiview"))
	b.waitFor("Take 2", button("Take 2")+` !== undefined`)
	shot("multiview", 660)
	b.open(srv.URL + "/panels/editor?panel=" + wall)
	b.waitFor("the editor", `document.querySelectorAll('#ed-grid .has-cell').length === 7`)
	b.eval(`document.getElementById('tab-ed-panel').click(); document.getElementById('ed-layouts').click(); true`)
	click("the 1 + 5 layout", `document.getElementById('ed-layout-kind-1+5').closest('label') || document.querySelector('label[for="ed-layout-kind-1+5"]')`)
	shot("multiview-layout", 800)

	wide = 390
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": wide, "height": 780, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/")
	b.waitFor("the Source step of the phone", `document.documentElement.dataset.conn === 'up' && document.getElementById('m-src').offsetParent !== null`)
	phoneType := func(id, text string) {
		b.eval(`(() => { const t = document.getElementById('` + id + `'); t.focus(); t.value = '` + text + `'; t.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	}
	phoneType("m-src", "CAM 5")
	b.waitFor("the match CAM 5", `!!document.querySelector('#m-matches [role="option"] .sode__num')`)
	realClick(b, `#m-matches [role="option"] .sode__num`)
	b.waitFor("the Destination step", `document.getElementById('m-dst').offsetParent !== null`)
	phoneType("m-dst", "Rec")
	b.waitFor("the matches for Rec", `document.querySelectorAll('#m-matches [role="option"]').length > 1`)
	shot("phone", 780)
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": false})
	wide = 1280
	size(800)

	manualSetupShot(t, b, shot)
	manualRouterShots(t, b, shot)
	t.Logf("web/manual/img: %d KB", total/1024)
}

// The Access step of the setup wizard, on an install with no users.
func manualSetupShot(t *testing.T, b *tab, shot func(string, int)) {
	t.Helper()
	sim := startSim(t)
	a := setupApp(t, func(c *config.Config) { c.Routers[0].Address, c.Routers[0].Levels = sim, 17 })
	srv := seamServer(t, a)
	fill := func(id, text string) {
		b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + text + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	}
	next := func(what string) {
		t.Helper()
		b.waitFor(what, `!document.getElementById('setup-next').disabled`)
		b.eval(`document.getElementById('setup-next').click(); true`)
	}
	b.open(srv.URL + "/")
	b.waitFor("the User step", `!!document.getElementById('setup-name')`)
	fill("setup-name", "Ana")
	fill("setup-pin", "1234")
	fill("setup-pin2", "1234")
	next("the User step is complete")
	b.waitFor("the router answers", `(document.getElementById('setup-router-status')?.textContent || '').startsWith('Connected')`)
	next("the Router step is complete")
	b.waitFor("the Access step", `document.getElementById('setup-body').textContent.includes('Secured access')`)
	shot("setup", 800)
}

// Two routers: the Tie line picker, the Rights of a user with limits, and the lost link of the main page.
func manualRouterShots(t *testing.T, b *tab, shot func(string, int)) {
	t.Helper()
	simA, stopA := startSimStoppable(t, simNames(t, "dst 40 Stage 1", "dst 41 Stage 2"))
	simB, stopB := startSimStoppable(t, simNames(t, "src 20 Main 1", "src 21 Main 2", "dst 3 Stage Mon", "dst 4 Side Mon", "dst 5 Foyer"))
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Users = append(c.Users, mkUser(t, "Bo", "5678"))
		c.Routers[0].Title, c.Routers[1].Title = "Main", "Stage"
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "Stage 1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	lifeCommit(t, a, func(c *config.Config) {
		tie := func(id, name string, from, to int) config.TieLine {
			return config.TieLine{ID: id, Name: name, From: config.Ref{Router: uids[0], N: from}, To: config.Ref{Router: uids[1], N: to}}
		}
		c.TieLines = []config.TieLine{tie("aaaaaaaaaaaaaaa1", "Stage 1", 40, 20), tie("aaaaaaaaaaaaaaa2", "Stage 2", 41, 21)}
		some := func(from, to int) *[]config.Ref {
			var refs []config.Ref
			for n := from; n <= to; n++ {
				refs = append(refs, config.Ref{Router: uids[0], N: n})
			}
			return &refs
		}
		c.Users[1].Rights = config.Rights{Sources: some(12, 19), Dsts: some(0, 7), AllSourcesOn: uids[1:], AllDstsOn: uids[1:]}
	})
	feed := fmt.Sprintf(`{"routes":[{"src":{"router":%q,"n":20},"dst":{"router":%q,"n":4}},{"src":{"router":%q,"n":20},"dst":{"router":%q,"n":5}}]}`, uids[1], uids[1], uids[1], uids[1])
	if rec := apiSend(a, "POST", "/api/v1/takes", ana, feed); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
	}

	b.open(srv.URL + "/")
	b.waitFor("the Source box", `document.documentElement.dataset.conn === 'up' && !!document.getElementById('src')`)
	boxPick(b, "src", "CAM 1", "A.13 CAM 1")
	boxPick(b, "dst", "B4", "B.4 Stage Mon")
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the Tie line picker", `!document.getElementById('tiepick').hidden && document.querySelectorAll('.sode-tiepick__choice').length >= 2`)
	shot("tie-picker", 800)

	b.open(srv.URL + "/")
	b.waitFor("the gear", `document.documentElement.dataset.conn === 'up'`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	signInSettings(b)
	press := func(text string) {
		t.Helper()
		find := `[...document.querySelectorAll('button')].find((n) => n.getClientRects().length && n.textContent.trim() === '` + text + `')`
		b.waitFor(text, `!!`+find)
		b.eval(find + `.click(); true`)
	}
	press("Manage users")
	press("Rights")
	b.waitFor("the Rights of Bo", `(() => {
		const who = document.querySelector('[id^="rights-pick"]');
		const bo = [...(who?.options || [])].find((o) => o.textContent.includes('Bo'));
		if (!bo) return false;
		if (who.value !== bo.value) { who.value = bo.value; who.dispatchEvent(new Event('change', {bubbles: true})); }
		return true;
	})()`)
	shot("rights", 800)

	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up'`)
	stopA()
	stopB()
	b.waitFor("the Lost link banner", `document.body.innerText.includes('Lost link')`)
	shot("lost-link", 560)
}

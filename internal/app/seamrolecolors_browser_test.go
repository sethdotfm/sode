package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// Role colors where they meet the other parts changed in the same pass. The check uses a chosen Source, Destination,
// Preset and Take color. The Grid names on the main page and on a Grid panel keep the kit's control corners. Their role
// bars show the chosen colors, and so does a Grid panel name's fill. A History chip's role bar has the Source color,
// and the level swatches in History and the level picks keep the Level colors. The Confirm button has the Take color,
// and the Confirm draws no key cap. A preset bookmark has the Preset color and its words fit. A panel Preset square
// fills with the Preset color. The Preset Organizer rows keep their room.
func TestChromeSeamRoleColors(t *testing.T) {
	const (
		source      = "#1e3a8a"
		destination = "#7ae85a"
		preset      = "#d946ef"
		take        = "#2d1b69"
		level1      = "#ff8800"
		level2      = "#00aaff"
	)
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.SourceColor, c.DestinationColor, c.PresetColor, c.TakeColor = source, destination, preset, take
		c.LevelColors = []string{level1, level2}
		c.Presets = []config.Preset{
			{ID: "p-in", Name: "Studio In", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}},
			{ID: "p-out", Name: "Studio Out", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst+1)}},
			{ID: "p-long", Name: "Evening news studio B with every monitor wall", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst+2)}},
		}
		c.Bookmarks = []config.Bookmark{{Key: "preset:global:p-in", Label: "Studio In"}}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	buttons := makePanel(t, a, ana, `{"name":"Seam","rows":1,"cols":2,"cells":[
		{"r":1,"c":1,"kind":"preset","scope":"everyone","name":"Studio In"},{"r":1,"c":2,"kind":"take"}]}`)
	grid := makePanel(t, a, ana, `{"name":"Seam grid","type":"grid","settings":{"mode":"takeOnly","levels":[1]}}`)
	waitNamesAndTally(t, a, ana)
	if rec := apiSend(a, "POST", "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":%d,"dst":%d,"levels":[1,2]}]}`, simSrc, simDst+1)); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
	}
	q := func(s string) string { return fmt.Sprintf("%q", s) }
	// The first color in prop of the first element sel finds is hex.
	has := func(what, sel, prop, hex string) {
		t.Helper()
		b.waitFor(what, `(() => { const n = document.querySelector(`+q(sel)+`); if (!n) return false;
			const m = /rgba?\([^)]*\)/.exec(getComputedStyle(n)[`+q(prop)+`]); return !!m && `+roleRGB+`(m[0]) === '`+hexRGB(t, hex)+`'; })()`)
	}
	// A Grid name: the kit's control corners and a role bar in the chosen color. On a Grid panel its fill is the Grid's
	// mix of the chosen color (gridpanel.css); the main page Grid's names have the control fill (gridpopup.css).
	gridName := func(what, sel, hex string, mix bool) {
		t.Helper()
		if mix {
			b.waitFor(what+": the chosen color in the Grid mix", `(() => { const n = document.querySelector(`+q(sel)+`); if (!n) return false;
			const p = document.createElement('i'); p.style.backgroundColor = 'color-mix(in oklab, `+hex+` ' + getComputedStyle(n).getPropertyValue('--sode-name-mix') + ', var(--bl-surface-control))';
			document.body.append(p); const want = getComputedStyle(p).backgroundColor; p.remove();
			return getComputedStyle(n).backgroundColor === want; })()`)
		}
		has(what+": the role bar in the chosen color", sel, "boxShadow", hex)
		corner := b.tokenPx(sel, "--bl-radius-control")
		got, _ := b.eval(`parseFloat(getComputedStyle(document.querySelector(` + q(sel) + `)).borderTopLeftRadius)`).(float64)
		if corner <= 0 || got != corner {
			t.Errorf("%s: corner %.2f px, want the kit's control corner %.2f px", what, got, corner)
		}
	}
	// The mark of the level swatch numbered num, in the first shown swatch under sel, is hex.
	swatch := func(what, sel, num, hex string) {
		t.Helper()
		b.waitFor(what, `(() => { const s = [...document.querySelectorAll(`+q(sel)+`)].find((s) => s.offsetParent && s.querySelector('.sode-level__num')?.textContent.trim() === '`+num+`');
			return !!s && `+roleRGB+`(getComputedStyle(s.querySelector('.sode-level__mark')).backgroundColor) === '`+hexRGB(t, hex)+`'; })()`)
	}

	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/")
	b.waitFor("the page is up with History and the bookmark", `document.documentElement.dataset.conn === 'up' && !!document.querySelector('#history .sode__end--src') && !!document.querySelector('[data-bookmark]')`)

	// Main x colors.
	has("a History source chip has the Source color as its role bar", "#history .sode__end--src", "backgroundImage", source)
	has("a History destination chip has the Destination color as its role bar", "#history .sode__end--dst", "backgroundImage", destination)
	swatch("History level 1 keeps level color 1", "#history .sode-level", "1", level1)
	swatch("History level 2 keeps level color 2", "#history .sode-level", "2", level2)
	swatch("level pick 1 keeps level color 1", "#lvl-pick > .sode-level", "1", level1)
	swatch("level pick 2 keeps level color 2", "#lvl-pick > .sode-level", "2", level2)

	// Presets x colors: the bookmark.
	has("a preset bookmark has the Preset color as its role bar", ".sode-chip--preset", "backgroundImage", preset)
	b.noClip("the preset bookmark's words, past its role strip", ".sode-chip--preset")

	// Grid x colors: the main page Grid.
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("the Grid popup", `!document.getElementById('grid-pop').hidden && !!document.querySelector('.sode-gridpop .sode-gridpanel__src:not([hidden])')`)
	gridName("main page Grid source name", ".sode-gridpop .sode-gridpanel__src:not([hidden], [data-picked], [data-target], [data-found])", source, false)
	gridName("main page Grid destination name", ".sode-gridpop .sode-gridpanel__dst:not([hidden], [data-picked], [data-target], [data-found])", destination, false)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("the Grid popup closes", `document.getElementById('grid-pop').hidden`)

	// Confirm x colors.
	popTyped(b, "src", "Zoom 1")
	popTyped(b, "dst", "DSM1")
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the Confirm", `!document.getElementById('confirm').hidden`)
	b.waitFor("the Confirm lockout ends", `!document.getElementById('confirm-ok').disabled`)
	has("the Confirm button shows the Take color", "#confirm-ok", "backgroundColor", take)
	if capped := b.eval(`!!document.querySelector('#confirm-body kbd, #confirm-body .sode__key')`); capped != false {
		t.Error("the Confirm body draws a key cap, want the letter in the sentence and the cap on the button")
	}
	if got := b.eval(`(() => { const k = document.querySelector('#confirm-ok .sode__key')?.textContent;
		return !!k && [...document.querySelectorAll('#confirm-body .sode__prompt strong')].some((s) => s.textContent === k); })()`); got != true {
		t.Error("the Confirm sentence does not name the button's letter in bold")
	}
	b.shot("confirm")
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	b.waitFor("the Confirm closes", `document.getElementById('confirm').hidden`)

	// Presets x colors: the Preset Organizer keeps its room.
	b.open(srv.URL + "/#preset=p-out&install=" + a.r().cfg.InstallUID)
	b.waitFor("the Preset Organizer", `!document.querySelector('.sode__preset-pop').closest('.bl-modal-backdrop').hidden && document.querySelectorAll('.sode__preset-pop .sode__preset-item').length === 3`)
	b.waitFor("the Preset color is set", `document.documentElement.hasAttribute('data-sode-preset')`)
	organizerRoom(t, b, "Preset Organizer with a Preset color")
	b.shot("organizer")

	// Presets x colors: a panel Preset square.
	b.open(srv.URL + "/panels/" + buttons)
	signInOnPad(b)
	b.waitFor("the panel is drawn", `!document.documentElement.dataset.sodeLock && !!document.querySelector('.sode-panel__cell--preset:not(:disabled)')`)
	has("a panel Preset square fills with the Preset color", ".sode-panel__cell--preset", "backgroundColor", preset)

	// Grid x colors: a Grid panel.
	b.open(srv.URL + "/panels/" + grid + "?instance=Desk")
	b.waitFor("the grid", `!document.querySelector('.sode-lock.is-on') && !!`+gridXp(3, 3))
	gridName("Grid panel source name", ".sode-gridpanel__top .sode-gridpanel__src:not([hidden], [data-picked], [data-found])", source, true)
	gridName("Grid panel destination name", ".sode-gridpanel__side .sode-gridpanel__dst:not([hidden], [data-picked], [data-found])", destination, true)
	b.shot("grid")
	b.check()
}

// Settings x colors: the Role colors section heading has the kit's section title look. It has the same font size and
// weight as a Settings > Routers group heading (the bigger Settings headings). The four fields sit under it. Each field, its
// color value and its color button stay inside the screen. In Settings > Routers no field runs past its group. The
// check uses Scale 150 on a desktop and in a 320 px window. The phone layout hides Look and feel, since it is for a
// computer, so the 320 px window uses Use desktop layout.
func TestChromeSeamRoleColorFields(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.SourceColor, c.DestinationColor, c.PresetColor, c.TakeColor = "#1e3a8a", "#7ae85a", "#d946ef", "#2d1b69"
	})
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	scale := func(s string) {
		b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); return true; })`, s))
	}
	// fit gives "" or the first fault of the Role colors section.
	const fit = `(() => {
		const sec = document.querySelector('[data-section="role-colors"]');
		if (!sec?.offsetParent) return 'the Role colors section is not shown';
		const box = (n) => n.getBoundingClientRect();
		const size = (n) => parseFloat(getComputedStyle(n).fontSize);
		const leg = sec.querySelector(':scope > legend'), lr = box(leg);
		const fields = [...sec.querySelectorAll('.bl-field')];
		if (fields.length !== 4) return fields.length + ' fields, want 4';
		const label = fields[0].querySelector('label');
		if (size(leg) <= size(label)) return 'the heading is ' + size(leg) + ' px, not bigger than a label at ' + size(label) + ' px';
		const head = document.querySelector('#router-detail .sode__rgroup > h4.bl-section__title');
		if (!head) return 'no Routers group heading';
		for (const p of ['fontSize', 'fontWeight']) {
			if (getComputedStyle(leg)[p] !== getComputedStyle(head)[p]) return 'the heading ' + p + ' is ' + getComputedStyle(leg)[p] + ', a Routers group heading ' + getComputedStyle(head)[p];
		}
		if (!leg.textContent.trim().startsWith('Role colors')) return 'the heading says ' + leg.textContent;
		for (const f of fields) {
			const r = box(f), input = f.querySelector('input[data-role-color]'), btn = f.querySelector('.sode__colorpick-wrap .bl-btn');
			const name = f.querySelector('label').textContent;
			if (r.top < lr.bottom - 0.5) return name + ' is above its heading';
			for (const [what, n] of [['field', f], ['value', input], ['color button', btn]]) {
				const x = box(n);
				if (x.left < -0.5 || x.right > innerWidth + 0.5) return name + ': the ' + what + ' runs off the screen (' + x.left.toFixed(1) + ' to ' + x.right.toFixed(1) + ' of ' + innerWidth + ')';
			}
			if (input.scrollWidth > input.clientWidth + 0.5) return name + ': the value ' + input.value + ' is cut';
			const i = box(input), b = box(btn);
			if (b.left < i.right - 0.5 && b.top < i.bottom - 0.5 && i.top < b.bottom - 0.5) return name + ': the color button covers the value';
		}
		if (sec.scrollWidth > sec.clientWidth + 0.5) {
			const sr = box(sec), wide = [...sec.querySelectorAll('*')].find((n) => box(n).right > sr.right + 0.5);
			return 'the section scrolls sideways: ' + wide?.className + ' ends at ' + box(wide).right.toFixed(1) + ', the section at ' + sr.right.toFixed(1);
		}
		return '';
	})()`
	// groups gives "" or the first field in Settings > Routers that runs past its group.
	const groups = `(() => {
		const gs = [...document.querySelectorAll('#router-detail .sode__rgroup')].filter((g) => g.offsetParent);
		if (!gs.length) return 'no Routers group is shown';
		for (const g of gs) {
			const gr = g.getBoundingClientRect();
			for (const f of g.querySelectorAll('.sode__fields > .bl-field')) {
				if (!f.offsetParent) continue;
				const r = f.getBoundingClientRect();
				if (r.left < gr.left - 0.5 || r.right > gr.right + 0.5) return 'the ' + (f.querySelector('label')?.textContent ?? 'field') + ' field runs past the ' + g.dataset.group + ' group (' + r.left.toFixed(1) + ' to ' + r.right.toFixed(1) + ', the group ' + gr.left.toFixed(1) + ' to ' + gr.right.toFixed(1) + ')';
			}
		}
		return '';
	})()`
	look := func(what string, root float64) {
		t.Helper()
		rootIs(b, what, root)
		b.waitFor(what+": the Role colors fields", `!!document.getElementById('cfg-role-take')?.offsetParent && document.getElementById('cfg-role-source').value === '#1e3a8a'`)
		b.eval(`document.querySelector('[data-section="role-colors"]').scrollIntoView({ block: 'start' }); true`)
		if msg := fmt.Sprint(b.eval(fit)); msg != "" {
			t.Errorf("%s: %s", what, msg)
		}
		b.eval(`document.querySelector('[data-section="routers"]').scrollIntoView({ block: 'start' }); true`)
		if msg := fmt.Sprint(b.eval(groups)); msg != "" {
			t.Errorf("%s: %s", what, msg)
		}
	}

	sizeTo(b, 1280, 800)
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	scale("150")
	look("desktop, Scale 150", 24)
	b.shot("desktop-150")

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 320, "height": 700, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/#settings")
	b.waitFor("the phone layout with Settings", `document.documentElement.dataset.layout === 'phone' && document.documentElement.dataset.view === 'settings'`)
	b.waitFor("the phone layout keeps Role colors for a computer", `!!document.getElementById('settings-desktop-only')?.offsetParent && !document.getElementById('cfg-role-source').offsetParent`)
	b.eval(`document.querySelector('#settings-desktop-only [data-desktop-layout]').click(); true`)
	b.waitFor("the desktop layout", `document.documentElement.dataset.layout === 'desktop'`)
	scale("150")
	look("320 px phone with the desktop layout, Scale 150", 24)
	b.shot("phone-150")
	scale("")
	b.check()
}

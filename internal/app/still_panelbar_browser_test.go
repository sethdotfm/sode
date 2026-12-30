package app

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// What comes and goes over a panel's cells: the Instance name form, a note, Sign in and the instance name in the
// header. AGENTS.md, Buttons stay in place.

// doublePress sends a real double press at one place, as an impatient hand does.
func doublePress(b *tab, sel string) (x, y float64) {
	b.t.Helper()
	pointAt(b, sel)
	xy := b.eval(fmt.Sprintf(`(() => { const r = document.querySelector(%q).getBoundingClientRect(); return [r.x + r.width / 2, r.y + r.height / 2]; })()`, sel)).([]any)
	for n := 1; n <= 2; n++ {
		for _, k := range []string{"mousePressed", "mouseReleased"} {
			b.call("Input.dispatchMouseEvent", map[string]any{"type": k, "x": xy[0], "y": xy[1], "button": "left", "clickCount": n})
		}
	}
	return xy[0].(float64), xy[1].(float64)
}

// headButtons are the header's buttons and links, but for Rename, which comes with the name.
const headButtons = `JSON.stringify([...document.querySelectorAll('.sode-panels__head button, .sode-panels__head a, .sode-gridpanel__tools > *')].filter((n) => n.getClientRects().length && !n.closest('#panel-instance') && !n.closest('.sode-lock__who')).map((n) => { const r = n.getBoundingClientRect(); return [n.id || n.className, r.x, r.y, r.width, r.height].map((v) => typeof v === 'number' ? Math.round(v * 2) / 2 : v).join(' '); }))`

const longInstance = "Studio two left wall tablet by the door"

// A press on Save of the Instance name form moves no cell, and the second press of a double press takes nothing in
// Instant mode. A note, Sign in, a status, a long name and Rename move no cell either.
func TestChromePanelNameFormKeepsCells(t *testing.T) {
	b := startBrowser(t)
	b.patience = 60 * time.Second
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	buttons := func(more string) string {
		cells := make([]string, 0, 32)
		for i := range 32 {
			kind, n := "source", i+1
			if i == 31 {
				kind, n = "destination", simDst
			}
			cells = append(cells, fmt.Sprintf(`{"r":%d,"c":%d,"kind":%q,"n":%d}`, i/8+1, i%8+1, kind, n))
		}
		return makePanel(t, a, ana, fmt.Sprintf(`{"name":"Buttons %d","rows":4,"cols":8,"cells":[%s],"settings":{"mode":"instant"%s}}`, len(more), strings.Join(cells, ","), more))
	}
	grid := func(more string) string {
		return makePanel(t, a, ana, fmt.Sprintf(`{"name":"Grid %d","type":"grid","sources":{"members":"all"},"destinations":{"members":"all"},"settings":{"mode":"instant","levels":[1]%s}}`, len(more), more))
	}
	const kiosk, bare = `,"kiosk":true`, `,"titleBar":false`
	bs, bk, bb, gs, gk, gb := buttons(""), buttons(kiosk), buttons(bare), grid(""), grid(kiosk), grid(bare)
	historyIDs := func() []any {
		es, _ := apiBody(t, apiDo(a, "GET", "/api/v1/history", ana, nil))["entries"].([]any)
		return es
	}
	signed := false
	for _, c := range []struct {
		name, id string
		w, h     int
		scale    string
		phone    bool
	}{
		{"Buttons", bs, 1440, 900, "100", false},
		{"Buttons, 1024", bs, 1024, 768, "100", false},
		{"Buttons, Scale 130", bs, 1440, 900, "130", false},
		{"Buttons, narrow at Scale 150", bs, 820, 700, "150", false},
		{"Buttons, kiosk", bk, 1440, 900, "100", false},
		{"Buttons, no title bar", bb, 1440, 900, "100", false},
		{"Buttons, phone", bs, 390, 844, "100", true},
		{"Buttons, phone, Scale 130", bs, 390, 844, "130", true},
		{"Buttons, phone, kiosk", bk, 390, 844, "100", true},
		{"Buttons, phone 320, Scale 150", bs, 320, 640, "150", true},
		{"Grid", gs, 1440, 900, "100", false},
		{"Grid, 1024", gs, 1024, 768, "100", false},
		{"Grid, Scale 130", gs, 1440, 900, "130", false},
		{"Grid, 1024 at Scale 130", gs, 1024, 768, "130", false},
		{"Grid, kiosk", gk, 1440, 900, "100", false},
		{"Grid, kiosk, 1024", gk, 1024, 768, "100", false},
		{"Grid, no title bar", gb, 1440, 900, "100", false},
		{"Grid, phone", gs, 390, 844, "100", true},
		{"Grid, phone, kiosk", gk, 390, 844, "100", true},
		{"Grid, phone 320, Scale 150", gs, 320, 640, "150", true},
	} {
		t.Run(c.name, func(sub *testing.T) {
			b.t = sub
			defer func() { b.t = t }()
			b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": c.w, "height": c.h, "deviceScaleFactor": 1, "mobile": c.phone})
			b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": c.phone, "maxTouchPoints": 5})
			b.open(srv.URL + "/panels/" + c.id)
			if !signed {
				signInOnPad(b)
				signed = true
			}
			b.waitFor("the page", `!!document.body && document.readyState === 'complete'`)
			b.eval(`import('/device.js').then((m) => { m.setPref('scale', '` + c.scale + `'); localStorage.removeItem('sode-panel-device'); return true; })`)
			b.open(srv.URL + "/panels/" + c.id)
			ready := `!document.documentElement.hasAttribute('data-sode-lock') && !!document.querySelector('.sode-panel__cell--source, .sode-gridpanel__xp:not([hidden])') && document.fonts.status === 'loaded' && !document.querySelector('[data-opening]')`
			b.waitFor("the panel and the form", ready+` && document.getElementById('panel-device-name').getClientRects().length > 0`)
			// Instant mode sends a source press only with a viewed destination.
			b.eval(`document.querySelector('.sode-panel__cell--destination')?.click(); true`)
			entries := len(historyIDs())
			settle(b)
			cells, head := b.eval(panelBoxes).(string), b.eval(headButtons).(string)
			same := func(when string) {
				sub.Helper()
				laidOut(b)
				if now := b.eval(panelBoxes).(string); now != cells {
					sub.Errorf("%s moved the cells\nwas %.400s\nnow %.400s", when, cells, now)
				}
				if out := evalText(b, fmt.Sprintf(`[...document.querySelectorAll('.sode-panels__head button, .sode-panels__head a, #panel-instance input')].filter((n) => { const r = n.getBoundingClientRect(); return r.width && (r.left < -0.5 || r.right > %d.5); }).map((n) => n.id || n.className).join(', ')`, c.w)); out != "" {
					sub.Errorf("%s: these are off the screen: %s", when, out)
				}
				if now := b.eval(headButtons).(string); now != head {
					sub.Errorf("%s moved the header's buttons\nwas %s\nnow %s", when, head, now)
				}
			}
			b.shot("form")
			if got := evalText(b, `(() => { const i = document.getElementById('panel-device-name'); return i.placeholder + '|' + document.getElementById(i.getAttribute('aria-describedby') || '')?.textContent; })()`); got != "|A name for this instance, for example Lobby tablet." {
				sub.Errorf("the name's field has the placeholder and hint %q", got)
			}
			hinted := b.eval(`(() => { const n = document.getElementById('panel-device-hint'); return n.getClientRects().length > 0 && n.getBoundingClientRect().top < n.parentElement.getBoundingClientRect().bottom - 1; })()`)
			if c.name == "Buttons" || c.name == "Buttons, phone" {
				if hinted != true {
					sub.Error("the hint does not show where there is room")
				}
			}
			// The hint shows whole or not at all.
			if cut := evalText(b, `(() => {
				const n = document.getElementById('panel-device-hint'), box = n.parentElement.getBoundingClientRect(), r = n.getBoundingClientRect();
				const shown = r.width && r.top < box.bottom - 1;
				return shown && (n.scrollWidth > n.clientWidth + 1 || r.right > box.right + 1 || r.bottom > box.bottom + 1 || r.right > innerWidth) ? [r.x, r.y, r.right, r.bottom, 'in', box.right, box.bottom].join(' ') : '';
			})()`); cut != "" {
				sub.Errorf("the hint is cut: %s", cut)
			}
			if bad := evalText(b, `(() => {
				const bad = [], form = document.getElementById('panel-device').getBoundingClientRect();
				for (const n of document.querySelectorAll('#panel-device label, #panel-device input, #panel-device button')) {
					const r = n.getBoundingClientRect();
					if (!r.width || r.left < 0 || r.right > innerWidth + 0.5 || r.bottom > innerHeight + 0.5 || r.left < form.left - 0.5 || r.right > form.right + 0.5) bad.push(n.tagName + ' is cut');
					if (document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2) !== n && !n.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2))) bad.push(n.tagName + ' is covered');
				}
				if (document.getElementById('panel-device-name').getBoundingClientRect().width < 60) bad.push('the field is too narrow');
				for (const n of document.querySelectorAll('.sode-panel__cell, .sode-gridpanel__scroll, #panel-take, #panel-clear, .sode-gridpanel__finds input, #panel-lvl')) {
					const r = n.getBoundingClientRect();
					if (r.width && r.left < form.right - 0.5 && r.right > form.left + 0.5 && r.top < form.bottom - 0.5 && r.bottom > form.top + 0.5) bad.push('the form is over ' + (n.id || n.className));
				}
				return [...new Set(bad)].join('; ');
			})()`); bad != "" {
				sub.Errorf("the form: %s", bad)
			}

			// What the run shows with no press. The next poll takes the note away again, so this measures in one step.
			raw := evalText(b, `(() => {
				const at = () => `+panelBoxes+`, was = at(), bad = [];
				// A Grid panel on the desktop layout has its status in the message box.
				for (const id of ['panels-note', 'panels-signin', ...(document.querySelector('.sode-gridpanel__msg')?.getClientRects().length ? [] : ['panel-status'])]) {
					const n = document.getElementById(id), text = n.textContent;
					if (n.tagName === 'P') n.textContent = 'Sign in to open this panel. Lost contact with Sode. Retrying. Sode is busy.';
					n.hidden = false;
					if (at() !== was) bad.push(id);
					n.hidden = true;
					if (n.tagName === 'P') n.textContent = text;
				}
				return bad.join(', ');
			})()`)
			if raw != "" {
				sub.Errorf("these move the cells when they show: %s", raw)
			}

			// The reason that a run ended wins over the form.
			if hid := evalText(b, `(() => {
				const n = document.getElementById('panels-note'), was = n.className;
				n.className = 'bl-alert bl-alert--error sode-panel__note';
				n.setAttribute('role', 'alert');
				n.innerHTML = '<span>This link was revoked. Ask for a new one.</span>';
				n.hidden = false;
				const r = n.getBoundingClientRect(), at = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
				const bad = !r.width || !n.contains(at) || r.right > innerWidth + 0.5 || r.bottom > innerHeight + 0.5 ? 'at ' + [r.x, r.y, r.width, r.height] + ' under ' + (at?.id || at?.className) : '';
				n.className = was;
				n.removeAttribute('role');
				n.textContent = '';
				n.hidden = true;
				return bad;
			})()`); hid != "" {
				sub.Errorf("the reason of a stop does not show: %s", hid)
			}

			b.eval(`document.getElementById('panel-device-name').focus(); true`)
			b.call("Input.insertText", map[string]any{"text": longInstance})
			same("typing the name")
			x, y := doublePress(b, "#panel-device button")
			b.waitFor("the form goes", `!document.getElementById('panel-device').getClientRects().length`)
			settle(b)
			same("Save")
			b.shot("saved")
			if under := evalText(b, fmt.Sprintf(`document.elementFromPoint(%v, %v)?.closest('.sode-panel__cell, .sode-gridpanel__scroll, button')?.className || ''`, x, y)); under != "" {
				sub.Errorf("after Save, %q is where Save was", under)
			}
			if n := len(historyIDs()) - entries; n != 0 {
				sub.Errorf("a double press on Save sent %d takes", n)
			}
			if b.eval(`!!document.querySelector('#panel-instance button')?.getClientRects().length`) == true {
				b.eval(`document.querySelector('#panel-instance button').click(); true`)
				b.waitFor("the name's field", `!!document.querySelector('#panel-instance input')`)
				same("Rename")
				b.shot("rename")
				b.eval(`(() => { const i = document.querySelector('#panel-instance input'); i.value = 'Bar'; i.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' })); return true; })()`)
				b.waitFor("the short name", `/Bar/.test(document.getElementById('panel-instance').textContent)`)
				same("a short name")
			}
		})
	}
	b.check()
}

// Full width gives the cells a new size, so the second press of a double press does nothing there too.
func TestChromePanelFullWidthDoublePress(t *testing.T) {
	stillRun(t, []stillCase{{"Buttons panel", func(p stillPage) {
		p.run(p.buttons, 1920, 1080, false)
		was := p.eval(`document.getElementById('panel-full').getAttribute('aria-pressed')`)
		doublePress(p.tab, "#panel-full")
		if now := p.eval(`document.getElementById('panel-full').getAttribute('aria-pressed')`); now == was {
			p.t.Errorf("a double press on Full width changed the width two times")
		}
	}, "main", stillSource, stillRefused}})
}

// Kiosk mode takes the header away and the cells take its room (owner), so the second press of a double press does nothing.
func TestChromePanelKioskDoublePress(t *testing.T) {
	stillRun(t, []stillCase{{"Buttons panel", func(p stillPage) {
		p.run(p.buttons, 1440, 900, false)
		p.eval(`window.__hits = 0; document.addEventListener('click', (e) => { if (e.isTrusted && e.target.closest('.sode-panel__cell, .sode-panels')) window.__hits++; }); true`)
		doublePress(p.tab, "#panel-kiosk")
		p.waitFor("the kiosk", `document.documentElement.hasAttribute('data-sode-kiosk')`)
		if n := p.eval(`window.__hits`); n != 1.0 {
			p.t.Errorf("a double press on Kiosk mode reached the page %v times, want 1", n)
		}
	}, "main", stillSource, stillRefused}})
}

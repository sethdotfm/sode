package app

import (
	"fmt"
	"testing"
)

// Text size of a panel: each step gives larger text in the same cell, also where the cell is small. A Buttons panel of
// 8 columns and a Grid panel, on the desktop and on the phone layout.
func TestChromePanelTextSize(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	cells := fmt.Sprintf(`[{"r":1,"c":1,"kind":"source","n":%[1]d,"showId":true},{"r":1,"c":2,"kind":"destination","n":%[2]d},{"r":1,"c":3,"kind":"take"},
		{"r":1,"c":4,"kind":"source","n":5,"caption":"Studio North camera position eleven","art":"icon:tv","labelPos":"bottom"},
		{"r":1,"c":5,"kind":"source","n":6,"fontSize":70},{"r":1,"c":6,"kind":"source","n":7,"fontSize":150},{"r":1,"c":7,"kind":"source","n":8,"art":"icon:tv","hideText":true,"showId":true},
		{"r":2,"c":1,"rs":2,"cs":2,"kind":"source","n":9,"showId":true},{"r":2,"c":3,"rs":1,"cs":3,"kind":"destination","n":2}]`, simSrc, simDst)
	ids := map[string]map[string]string{"buttons": {}, "grid": {}}
	steps := []string{"80", "100", "130"}
	for _, s := range steps {
		ids["buttons"][s] = makePanel(t, a, ana, `{"name":"Size `+s+`","rows":4,"cols":8,"settings":{"fontSize":`+s+`},"cells":`+cells+`}`)
		ids["grid"][s] = makePanel(t, a, ana, `{"name":"Grid `+s+`","type":"grid","settings":{"fontSize":`+s+`}}`)
	}
	waitNamesAndTally(t, a, ana)
	b.open(srv.URL + "/panels/" + ids["buttons"]["100"] + "?instance=Desk")
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.documentElement.dataset.sodeLock`)

	probes := map[string]map[string]string{
		"buttons": {
			"a name":                        `document.querySelectorAll('.sode-panel__cell--source')[0].querySelector('.sode-panel__text')`,
			"an ID":                         `document.querySelectorAll('.sode-panel__cell--source')[0].querySelector('.sode-panel__id')`,
			"a destination":                 `document.querySelector('.sode-panel__cell--destination .sode-panel__text')`,
			"the current source of a cell":  `document.querySelector('.sode-panel__cell--destination small')`,
			"Take":                          `document.querySelector('.sode-panel__take')`,
			"a name in a merged cell":       `document.querySelectorAll('.sode-panel__cell--source')[5].querySelector('.sode-panel__text')`,
			"a name with its own Font size": `document.querySelectorAll('.sode-panel__cell--source')[3].querySelector('.sode-panel__text')`,
			"a long name under artwork":     `document.querySelectorAll('.sode-panel__cell--source')[1].querySelector('.sode-panel__text')`,
		},
		"grid": {
			"a source name":      `document.querySelector('.sode-gridpanel__src:not([hidden]) .sode-gridpanel__text')`,
			"a destination name": `document.querySelector('.sode-gridpanel__dst:not([hidden]) .sode-gridpanel__text')`,
			"a router number":    `document.querySelector('.sode-gridpanel__dst:not([hidden]) .sode-gridpanel__num')`,
		},
	}
	for _, v := range []struct {
		name  string
		w, h  int
		phone bool
	}{{"desktop", 1440, 900, false}, {"tablet", 1024, 768, false}, {"phone", 390, 844, true}} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": v.h, "deviceScaleFactor": 1, "mobile": v.phone})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": v.phone, "maxTouchPoints": 5})
		for kind, want := range probes {
			last := map[string]float64{}
			for _, s := range steps {
				at := v.name + " " + kind + " " + s
				b.open(srv.URL + "/panels/" + ids[kind][s] + "?instance=Desk")
				ready := `document.querySelectorAll('.sode-panel__cell').length === 9 && document.querySelector('.sode-panel__cell--source .sode-panel__text')?.textContent === 'Zoom 1'`
				if kind == "grid" {
					ready = `!!document.querySelector('.sode-gridpanel__dst:not([hidden]) .sode-gridpanel__num')?.textContent`
				}
				b.waitFor(at+": drawn", fmt.Sprintf(`(document.documentElement.dataset.layout === 'phone') === %v && !document.documentElement.dataset.sodeLock && %s`, v.phone, ready))
				for what, node := range want {
					px, _ := b.eval(`parseFloat(getComputedStyle(` + node + `).fontSize)`).(float64)
					// A long name already fills its cell, so a larger step cannot make it larger (web/namefit.js).
					if what == "a long name under artwork" && px > last[what]-0.5 {
						continue
					}
					if px <= last[what] {
						t.Errorf("%s: %s is %.2f px, want more than %.2f px of the step below", at, what, px, last[what])
					}
					last[what] = px
				}
				if kind == "buttons" {
					b.waitFor(at+": the cell's own Font size works in a small cell", `(() => { const px = (i) => parseFloat(getComputedStyle(document.querySelectorAll('.sode-panel__cell--source')[i].querySelector('.sode-panel__text')).fontSize); return px(2) < px(0) && px(0) < px(3); })()`)
					b.waitFor(at+": each ID is whole in its cell", `document.querySelectorAll('.sode-panel__id').length > 0 && [...document.querySelectorAll('.sode-panel__id')].every((n) => { const r = n.getBoundingClientRect(), c = n.closest('.sode-panel__cell').getBoundingClientRect(); return r.width > 0 && r.left >= c.left && r.right <= c.right && r.top >= c.top && r.bottom <= c.bottom; })`)
					b.waitFor(at+": artwork is never under a label at the bottom", `(() => { const c = document.querySelectorAll('.sode-panel__cell--source')[1]; return c.querySelector('.sode-panel__art').getBoundingClientRect().bottom <= c.querySelector('.sode-panel__text').getBoundingClientRect().top + 0.5; })()`)
				}
				b.shot(fmt.Sprintf("%s-%s-%s", kind, v.name, s))
			}
		}
	}
	b.check()
}

// The Panel tab's Text size. A panel with another stored number keeps it, and shows no step, until someone picks one.
func TestChromePanelEditorTextSize(t *testing.T) {
	b, a, ana, id := editorTab(t, `{"name":"Custom","rows":2,"cols":4,"settings":{"fontSize":115},"cells":[{"r":1,"c":1,"kind":"source","n":1}]}`)
	b.eval(`document.getElementById('tab-ed-panel').click();
		window.picked = () => document.querySelector('#ed-set-text input:checked')?.value || '';
		window.note = () => document.getElementById('ed-set-text-note').textContent;
		window.tops = () => [...document.querySelectorAll('#ed-set-text label, #ed-set-theme')].map((n) => Math.round(n.getBoundingClientRect().top * 10) + ':' + Math.round(n.getBoundingClientRect().left * 10)).join(); true`)
	b.waitFor("no step, and the stored size in words", `picked() === '' && note() === 'Custom size, 115%'`)
	b.eval(`document.getElementById('ed-set-text').scrollIntoView({ block: 'center' }); true`)
	b.shotOf("custom", "#ed-side")
	b.eval(`window.blPrefs.set('scale', '150'); true`)
	b.waitFor("the three steps are whole in the sidebar at Scale 150", `(() => { const s = document.getElementById('ed-side').getBoundingClientRect(), l = [...document.querySelectorAll('#ed-set-text label')]; return getComputedStyle(document.documentElement).fontSize === '24px' && l.length === 3 && l.every((n) => { const r = n.getBoundingClientRect(); return r.left >= s.left && r.right <= s.right && n.scrollWidth <= n.clientWidth + 1; }); })()`)
	b.eval(`document.getElementById('ed-set-text').scrollIntoView({ block: 'center' }); true`)
	b.shotOf("custom-150", "#ed-side")
	b.eval(`window.blPrefs.set('scale', '100'); true`)
	b.waitFor("Scale 100 is back", `getComputedStyle(document.documentElement).fontSize === '16px'`)
	// The sidebar takes some frames to settle at the new Scale.
	b.waitFor("the sidebar stands still", `new Promise((ok) => { const was = tops(); setTimeout(() => ok(tops() === was), 300); })`)
	b.eval(`window.at = tops(); document.getElementById('ed-set-text-130').click(); true`)
	b.waitFor("Large is picked and nothing moves", `picked() === '130' && note() !== 'Custom size, 115%' && tops() === at`)
	b.shotOf("large", "#ed-side")
	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitSaved("saved")
	if got := readPanel(t, a, ana, id)["settings"].(map[string]any)["fontSize"]; got != 130.0 {
		t.Errorf("stored fontSize %v, want 130", got)
	}
	b.eval(`document.getElementById('ed-set-text-100').click(); document.getElementById('ed-save').click(); true`)
	b.waitSaved("saved as Medium")
	if got, has := readPanel(t, a, ana, id)["settings"].(map[string]any)["fontSize"]; has {
		t.Errorf("Medium stored fontSize %v, want none", got)
	}
	b.check()
}

package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

func TestChromeEditorSidebar(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)

	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleTrusted })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Side panel","rows":2,"cols":2,"cells":[{"r":1,"c":1,"rs":1,"cs":1,"kind":"take"}]}`)
	b.open(srv.URL + "/panels/editor?panel=" + id)
	b.waitFor("PIN pad", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
	b.padName("Ana")
	for _, d := range "1234" {
		b.eval(fmt.Sprintf(`document.querySelector('.sode-lock__key[data-key="%c"]').click()`, d))
	}
	b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]').click()`)
	b.waitFor("lock gone", `!document.documentElement.dataset.sodeLock`)
	b.waitFor("panel loaded and the sidebar built", `document.getElementById('ed-name').value === 'Side panel' && !!document.querySelector('#ed-side .bl-tab')`)

	tab := `document.querySelector('#ed-side .bl-tab[aria-selected="true"]')?.textContent`
	b.waitFor("opens on Panel", tab+` === 'Panel'`)

	b.eval(`document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"]').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, clientX: document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"]').getBoundingClientRect().x + 4, clientY: document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"]').getBoundingClientRect().y + 4 }))`)
	b.waitFor("a selected square switches to Cell", tab+` === 'Cell'`)
	b.eval(`const c = document.getElementById('ed-cell-caption'); c.value = 'Go live'; c.dispatchEvent(new Event('input', { bubbles: true })); true`)
	b.waitFor("the caption shows in the grid", `document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"] .sode-ed__text')?.textContent === 'Go live'`)
	b.waitFor("an unset cell font size shows 100, so the arrows start there", `document.getElementById('ed-cell-size').value === '100'`)
	b.eval(`const s = document.getElementById('ed-cell-size'); s.value = '150'; s.dispatchEvent(new Event('input', { bubbles: true })); true`)

	label := `[...document.querySelectorAll('#ed-cell-label button')]`
	b.waitFor("the Label selector is off until the cell has artwork", label+`.map((x) => x.textContent).join() === 'Hide,Top,Middle,Bottom' && `+label+`.every((x) => x.disabled && x.offsetParent && x.getAttribute('aria-pressed') === 'false')`)
	b.eval(`[...document.querySelectorAll('#panel-ed-cell .bl-btn')].find((x) => x.textContent === 'Choose icon').click(); true`)
	b.waitFor("the picker offers the cell kind icons in Icon A", `!!document.querySelector('.sode-side__icons[aria-label="Icon A"] button[aria-label="arrow-right-from-line"]') && !!document.querySelector('.sode-side__icons[aria-label="Icon A"] button[aria-label="eraser"]')`)
	b.eval(`window.findIcon = (text) => { const f = document.querySelector('#panel-ed-cell .sode-side__find'); f.value = text; f.dispatchEvent(new Event('input')); };
		window.shownIcons = () => [...document.querySelectorAll('#panel-ed-cell .sode-side__icons[aria-label="Icon A"] button')].filter((x) => x.offsetParent).map((x) => x.getAttribute('aria-label'));
		window.allIcons = shownIcons().join(); findIcon('video'); true`)
	b.waitFor("the icon search shows the name match first, then the words", `shownIcons()[0] === 'video' && shownIcons().includes('film') && !shownIcons().includes('tv')`)
	b.eval(`document.querySelector('#panel-ed-cell .sode-side__find').scrollIntoView({ block: 'start' }); true`)
	b.shot("icon-search-cell")
	b.eval(`findIcon(''); true`)
	b.waitFor("an empty search shows every icon in its order", `shownIcons().join() === allIcons`)
	b.eval(`document.querySelector('.sode-side__icons[aria-label="Icon A"] button[aria-label="tv"]').click(); true`)
	b.waitFor("the first artwork puts the label at the bottom, under it", `document.querySelector('#ed-cell-label [aria-pressed="true"]')?.textContent === 'Bottom' && !document.querySelector('#ed-cell-label button:disabled')`)
	b.waitFor("the square shows Icon A", `!!document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"] .sode-panel__art-a')`)
	b.waitFor("the Icon A and Icon B lists start at one height, under Default icons, with Uploaded icons below both", `(() => {
		const a = document.querySelector('.sode-side__icons[aria-label="Icon A"]').getBoundingClientRect(), b = document.querySelector('.sode-side__icons[aria-label="Icon B"]').getBoundingClientRect();
		const hs = [...document.querySelectorAll('#panel-ed-cell .sode-side__picker-h')], up = document.getElementById('ed-lib-open').getBoundingClientRect();
		return Math.abs(a.top - b.top) < 2 && hs.map((h) => h.textContent).join() === 'Default icons,Uploaded icons' && hs[0].getBoundingClientRect().bottom <= a.top && up.top >= Math.max(a.bottom, b.bottom);
	})()`)
	b.waitFor("Icon A and Icon B sit side by side, each with None in its header", `(() => { const a = document.querySelector('.sode-side__icons[aria-label="Icon A"]'); const b = document.querySelector('.sode-side__icons[aria-label="Icon B"]'); const ra = a.getBoundingClientRect(); const rb = b.getBoundingClientRect(); const ta = a.parentNode.getBoundingClientRect().top; const tb = b.parentNode.getBoundingClientRect().top; return ra.width > 0 && rb.width > 0 && rb.left >= ra.right && Math.abs(tb - ta) < 2 && a.parentNode.querySelector('.sode-side__col-top').textContent.includes('None') && b.parentNode.querySelector('.sode-side__col-top').textContent.includes('None') && getComputedStyle(a).overflowY === 'scroll' && getComputedStyle(b).overflowY === 'scroll'; })()`)
	b.waitFor("Icon A and Icon B columns are the same width", `(() => { const w = (l) => document.querySelector('.sode-side__icons[aria-label="' + l + '"]').parentNode.getBoundingClientRect().width; return w('Icon A') > 0 && Math.abs(w('Icon A') - w('Icon B')) < 2; })()`)
	b.waitFor("the Icon B column lists digits and letters", `!!document.querySelector('.sode-side__icons[aria-label="Icon B"] button[aria-label="16"]') && !!document.querySelector('.sode-side__icons[aria-label="Icon B"] button[aria-label="Z"]')`)
	b.eval(`document.querySelector('.sode-side__icons[aria-label="Icon B"] button[aria-label="2"]').click(); true`)
	b.waitFor("the square shows Icon B beside Icon A", `(() => { const a = document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"] .sode-panel__art-a'); const b = document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"] .sode-panel__art-b'); return !!a && b?.textContent === '2' && b.getBoundingClientRect().left >= a.getBoundingClientRect().right; })()`)
	b.eval(label + `[0].click(); true`)
	b.waitFor("Hide shows as the choice", `document.querySelector('#ed-cell-label [aria-pressed="true"]')?.textContent === 'Hide'`)
	b.waitFor("the editor square hides its text as the panel will", `document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"]').dataset.hideText === '1' && document.querySelector('.sode-ed__sq[data-r="1"][data-c="1"] .sode-ed__text').getBoundingClientRect().width <= 1`)

	b.eval(`document.getElementById('tab-ed-panel').click(); document.getElementById('ed-set-titleBar').click(); true`)
	b.waitFor("Rows and Columns are in the Panel tab, not the toolbar", `!!document.querySelector('#panel-ed-panel #ed-rows') && !!document.querySelector('#panel-ed-panel #ed-cols') && !document.querySelector('.sode-ed__bar #ed-rows')`)
	b.waitFor("Columns and Rows share one line, Columns first", `(() => { const q = (id) => document.getElementById(id).getBoundingClientRect(); return Math.abs(q('ed-rows').top - q('ed-cols').top) < 2 && q('ed-rows').left > q('ed-cols').right; })()`)
	b.waitFor("Columns and Rows are the kit's number fields, and Tab goes from Columns to Rows", `document.querySelectorAll('#panel-ed-panel .sode-side__step input').length === 2 && [...document.querySelectorAll('#panel-ed-panel .sode-side__step input')].every((x) => x.parentNode.classList.contains('bl-number-wrap')) && !document.querySelector('#panel-ed-panel .sode-side__step button') && (() => { const f = [...document.querySelectorAll('#panel-ed-panel input, #panel-ed-panel button, #panel-ed-panel select')].filter((x) => x.tabIndex >= 0 && !x.disabled && x.offsetParent); return f[f.indexOf(document.getElementById('ed-cols')) + 1] === document.getElementById('ed-rows'); })()`)
	b.waitFor("an unset panel font size shows 100, so the arrows start there", `(() => { const f = document.getElementById('ed-set-font'); f.stepUp(); const up = f.value; f.stepDown(); return up === '101' && f.value === '100'; })()`)
	b.eval(`const r = document.getElementById('ed-rows'); r.value = '3'; r.dispatchEvent(new Event('change', { bubbles: true }));
		// A press on the up glyph of the kit's drawn pair (number.js) steps Columns.
		const box = document.getElementById('ed-cols').getBoundingClientRect();
		document.getElementById('ed-cols').dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, clientX: box.right - 6, clientY: box.top + 6 }));
		document.dispatchEvent(new PointerEvent('pointerup', { bubbles: true, button: 0 })); true`)
	b.waitFor("the grid took the new size", `document.getElementById('ed-rows').value === '3' && document.getElementById('ed-cols').value === '3'`)
	b.waitFor("Take button behavior follows Mode, and Updates is gone", `document.getElementById('ed-set-guard').closest('.sode__field').previousElementSibling.contains(document.getElementById('ed-set-mode')) && ![...document.querySelectorAll('#panel-ed-panel .sode-side__h')].some((h) => h.textContent === 'Updates')`)
	// Landscape asks for fullscreen on a press too, so the editor says so beside both switches.
	fsNote := `document.getElementById('ed-fullscreen-note').textContent`
	b.eval(`document.getElementById('ed-set-landscape').click(); true`)
	b.waitFor("landscape says a press enters fullscreen", `document.getElementById('ed-set-landscape').closest('.sode__field').textContent.includes('A press also goes to full screen') && `+fsNote+`.includes('Keep the page in landscape is on, so a press still goes to full screen')`)
	b.eval(`document.getElementById('ed-set-fullscreen').click(); true`)
	b.waitFor("with fullscreen on the note is gone", fsNote+` === ''`)
	b.waitFor("Ask users to set an instance name starts on", `document.getElementById('ed-set-askInstanceName').checked`)
	b.eval(`document.getElementById('ed-set-askInstanceName').click(); true`)
	b.waitFor("with no subset stored every level box is ticked", `(() => { const l = [...document.querySelectorAll('#panel-ed-panel .sode__picker .sode__pick')]; return l.length > 0 && l.every((x) => x.getAttribute('aria-pressed') === 'true'); })()`)
	b.eval(`document.querySelector('#panel-ed-panel .sode__picker .sode__pick').click(); true`)
	b.waitFor("the first level goes off and All is offered again", `(() => { const p = document.querySelector('#panel-ed-panel .sode__picker .sode__pick'); return p.getAttribute('aria-pressed') === 'false' && !document.querySelector('#panel-ed-panel .sode__all').disabled; })()`)
	b.eval(`document.getElementById('ed-set-guard-hold').click(); true`)
	b.eval(`document.getElementById('tab-ed-access').click(); true`)
	b.waitFor("Access says who it acts as", `document.getElementById('panel-ed-access').textContent.includes('Authentication mode') && !document.getElementById('ed-acts-api').disabled`)
	box := `document.querySelector('#panel-ed-access .sode-ov__keyconfirm')`
	b.eval(`document.getElementById('ed-acts-api').click(); true`)
	b.waitFor("the switch warns what it does to keys and asks for the Confirm", `!`+box+`.hidden && `+box+`.textContent.includes('makes the panel its own API client, with no keys yet') && !!`+box+`.querySelector('.sode__key--locked')`)
	b.eval(`[...` + box + `.querySelectorAll('button')].find((x) => x.textContent === 'Cancel').click(); true`)
	b.waitFor("Cancel puts User back and saves nothing", box+`.hidden && document.getElementById('ed-acts-session').checked && !document.getElementById('ed-acts-api').checked`)
	if body := apiDo(a, "GET", "/api/v1/panels/"+id, ana, nil).Body.String(); strings.Contains(body, `"acts":"api"`) {
		t.Errorf("a cancelled switch was saved: %s", body)
	}
	b.eval(`document.getElementById('ed-acts-api').click(); true`)
	b.waitFor("the letter is live after the lockout", `!`+box+`.hidden && !`+box+`.querySelector('.sode__key--locked')`)
	b.eval(`document.activeElement.dispatchEvent(new KeyboardEvent('keydown', { key: ` + box + `.querySelector('.sode__key').textContent.toLowerCase(), bubbles: true })); true`)
	b.waitSaved("the Confirm saves at once")
	b.waitFor("the Confirm applies the switch", `document.getElementById('panel-ed-access').textContent.includes('Make links: Share > Link with key')`)
	b.shot("access")

	rec := apiDo(a, "GET", "/api/v1/panels/"+id, ana, nil)
	body := rec.Body.String()
	// settings.levels lists the levels under the router UID.
	var saved struct {
		Settings struct {
			Levels map[string][]int `json:"levels"`
		} `json:"settings"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if lv := saved.Settings.Levels[a.r().cfg.Routers[0].UID]; len(lv) == 0 || lv[0] != 2 {
		t.Errorf("the saved panel lacks the level subset without level 1 on its router: %s", body)
	}
	for _, want := range []string{`"caption":"Go live"`, `"fontSize":150`, `"titleBar":false`, `"guard":"hold"`, `"fullscreen":true`, `"askInstanceName":false`, `"hideText":true`, `"art":"icon:tv"`, `"artB":"2"`, `"rows":3`, `"cols":3`, `"acts":"api"`, `"client":"Panel ` + id + `"`} {
		if !strings.Contains(body, want) {
			t.Errorf("the saved panel lacks %s: %s", want, body)
		}
	}
	b.waitFor("Access names the client", `document.getElementById('panel-ed-access').textContent.includes('API client: Panel `+id+`. Its Rights:')`)

	b.eval(`document.getElementById('ed-acts-both').click(); true`)
	b.waitFor("API to Both says it keeps the client and keys", `document.getElementById('panel-ed-access').textContent.includes("Both keeps the panel's API client and every instance key") && `+box+`.hidden`)
	if body := apiDo(a, "GET", "/api/v1/panels/"+id, ana, nil).Body.String(); !strings.Contains(body, `"acts":"both"`) || !strings.Contains(body, `"client":"Panel `+id+`"`) {
		t.Errorf("API to Both did not save Both with the same client: %s", body)
	}

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1600, "height": 600, "deviceScaleFactor": 1, "mobile": false})
	b.waitFor("the sidebar is beside the grid", `document.getElementById('ed-side').getBoundingClientRect().left >= document.getElementById('ed-grid').getBoundingClientRect().right`)
	side := `document.getElementById('ed-side')`
	for _, tb := range []string{"cell", "panel", "access"} {
		b.eval(`document.getElementById('tab-ed-` + tb + `').click(); scrollTo({ top: scrollY + ` + side + `.getBoundingClientRect().top, behavior: 'instant' }); true`)
		b.waitFor(tb+" tab fits its column and the window", `(() => { const s = `+side+`; const r = s.getBoundingClientRect(); return document.getElementById('tab-ed-`+tb+`').getAttribute('aria-selected') === 'true' && s.scrollWidth <= s.clientWidth + 1 && r.top >= 0 && r.bottom <= innerHeight + 1; })()`)
		b.shot("sidebar-short-" + tb)
	}
	b.eval(`document.getElementById('tab-ed-panel').click(); true`)
	b.waitFor("the Panel tab scrolls inside the sidebar", `(() => { const s = `+side+`; if (s.scrollHeight <= s.clientHeight) return false; s.scrollTop = 200; return s.scrollTop > 0; })()`)
	b.check()
}

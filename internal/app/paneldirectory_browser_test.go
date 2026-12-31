package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

const (
	directoryTiles = `[...document.querySelectorAll('#public-list .sode-pub__tile')]`
	directoryNames = directoryTiles + `.map((x) => x.querySelector('.sode-pub__name').textContent).join('|')`
	listNames      = `[...document.querySelectorAll('#panels-list .sode-ov__item strong')].map((x) => x.textContent).join('|')`
)

// directoryBrowser is Sode with the page locks on, a set of panels, and a browser with nobody signed in. more adds Public
// panels until the page scrolls.
func directoryBrowser(t *testing.T, more int) (b *tab, a *App, url, ana string, ids map[string]string) {
	t.Helper()
	b = startBrowser(t)
	a = simApp(t, startSim(t), func(c *config.Config) {
		c.Users[0].Role = config.RoleTrusted
		c.Locks = config.Locks{Main: true, Panel: true}
	})
	srv := seamServer(t, a)
	ana = userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	ids = map[string]string{}
	add := func(name, rest string) {
		ids[name] = makePanel(t, a, ana, fmt.Sprintf(`{"name":%q,"rows":2,"cols":4,"cells":[{"r":1,"c":1,"kind":"source","n":%d},{"r":2,"c":3,"cs":2,"kind":"take"}]%s}`, name, simSrc, rest))
	}
	add("Lobby", `,"acts":"public","settings":{"askInstanceName":false}`)
	add("Studio wall", `,"acts":"public","settings":{"askInstanceName":false,"kiosk":true,"wake":true}`)
	add("Truck", `,"acts":"public","settings":{"askInstanceName":false,"kiosk":true,"fullscreen":true}`)
	add("Backstage", `,"acts":"public","hideFromDirectory":true`)
	add("Desk", `,"settings":{"kiosk":true}`)
	for i := range more {
		add(fmt.Sprintf("Wall %d", i+1), `,"acts":"public"`)
	}
	return b, a, srv.URL, ana, ids
}

func (b *tab) signInAna() {
	b.t.Helper()
	b.waitFor("the PIN pad", padShown)
	b.padName("Ana")
	for _, d := range "1234" {
		b.eval(fmt.Sprintf(`document.querySelector('.sode-lock__key[data-key="%c"]').click()`, d))
	}
	b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]').click()`)
	b.waitFor("lock gone", `!document.documentElement.dataset.sodeLock`)
}

func TestChromePublicDirectory(t *testing.T) {
	b, a, url, _, ids := directoryBrowser(t, 0)
	b.open(url + "/panels/public")
	b.waitFor("the listed panels", directoryNames+` === 'Lobby|Studio wall|Truck'`)
	b.waitFor("no PIN pad and no sign-in", `document.querySelector('.sode-lock') && !document.documentElement.dataset.sodeLock && !`+padShown)
	if got := b.eval(`[...document.querySelectorAll('main a, main button')].filter((x) => x.offsetParent).map((x) => x.getAttribute('aria-label') || x.textContent.trim()).filter((x) => /edit|new panel|share|delete|settings|palette/i.test(x)).join('|')`); got != "" {
		t.Errorf("a signed-out person sees %v", got)
	}
	if html, _ := b.eval(`document.documentElement.outerHTML`).(string); strings.Contains(html, "Backstage") || strings.Contains(html, "Desk") {
		t.Error("the page holds the name of a panel that it must not list")
	}
	b.waitFor("the header has no Server, no Router and no address, and the Panels icon stays here", `(() => {
		const h = document.querySelector('.sode-bar');
		return !h.querySelector('.sode__conn') && !/Server|Router|\d+\.\d+/.test(h.textContent) && h.querySelector('.sode-bar__panels').getAttribute('href') === 'panels/public' && document.getElementById('public-down').hidden; })()`)
	down := func(lost bool, want string) {
		b.eval(fmt.Sprintf(`import('./core.js').then((m) => { m.S.wsLost = %v; m.emit('conn'); return true; })`, lost))
		b.waitFor("the sentence under the header", fmt.Sprintf(`document.querySelector('.sode-bar').nextElementSibling.id === 'public-down' && document.getElementById('public-down').textContent === %q && document.getElementById('public-down').hidden === %v`, want, !lost))
	}
	down(true, "Sode does not answer. The panels do not work until it is back.")
	b.shot("down")
	down(false, "")
	b.waitFor("the picture of each panel", directoryTiles+`.every((x) => x.querySelectorAll('.sode-ov__thumb .sode-ov__k-source').length === 1 && x.querySelectorAll('.sode-ov__thumb .sode-ov__k-take').length === 1)`)
	b.waitFor("the tags", directoryTiles+`.map((x) => [...x.querySelectorAll('.bl-badge')].map((y) => y.textContent).join('+')).join('|') === '|Kiosk mode+Stays awake|Kiosk mode+Full screen'`)

	chip := func(id string) string { return `document.querySelector('#public-chips [data-chip="` + id + `"]')` }
	b.waitFor("only chips that a listed panel has show", `[...document.querySelectorAll('#public-chips button')].filter((x) => x.offsetParent).map((x) => x.dataset.chip).join() === 'kiosk,fullscreen,wake'`)
	b.eval(chip("kiosk") + `.click(); true`)
	b.waitFor("Kiosk mode filters", directoryNames+` === 'Studio wall|Truck' && `+chip("kiosk")+`.getAttribute('aria-pressed') === 'true'`)
	b.eval(chip("wake") + `.click(); true`)
	b.waitFor("two chips combine", directoryNames+` === 'Studio wall' && document.getElementById('public-note').textContent === '1 of 3 panels'`)
	b.eval(chip("fullscreen") + `.click(); true`)
	b.waitFor("no match", `document.querySelector('#public-list .bl-empty__msg')?.textContent.startsWith('No panel has Kiosk mode, Full screen')`)
	b.eval(`document.querySelector('#public-list .bl-empty button').click(); true`)
	b.waitFor("Clear shows them all", directoryNames+` === 'Lobby|Studio wall|Truck' && !document.querySelector('#public-chips [aria-pressed="true"]') && document.activeElement.id === 'public-find'`)

	// Keyboard only: find, Enter to the tile, Enter to open it.
	b.call("Input.insertText", map[string]any{"text": "lob"})
	b.waitFor("Find", directoryNames+` === 'Lobby'`)
	b.shot("directory")
	b.key("Enter", "Enter", 13, "\r")
	b.waitFor("the tile has the focus", `document.activeElement.classList.contains('sode-pub__tile')`)
	b.key("Enter", "Enter", 13, "\r")
	b.waitFor("the panel opened", `location.pathname === '/panels/`+ids["Lobby"]+`' && document.getElementById('panel-title')?.textContent === 'Lobby' && document.querySelectorAll('.sode-panel__cell').length === 2`)
	b.waitFor("its header has no Kiosk mode and no Full width button for a person who cannot edit, and the Panels icon opens the directory", `(() => {
		const seen = (id) => document.getElementById(id).getClientRects().length > 0;
		return !seen('panel-kiosk') && !seen('panel-full') && seen('panel-screen') && !!document.querySelector('.sode-panels--full') && document.querySelector('#panel-home a').getAttribute('href') === 'panels/public' && !/Panel|Instance/.test(document.querySelector('.sode-panels__head').textContent.replace('Lobby', '')); })()`)
	b.shot("public-panel")
	b.waitFor("with no PIN pad", `document.querySelector('.sode-lock') && !`+padShown+` && document.getElementById('panels-signin').hidden`)
	b.check()

	b.open(url + "/panels/public")
	b.waitFor("the directory again", directoryNames+` === 'Lobby|Studio wall|Truck'`)
	setPublicPanels(t, a, false)
	b.waitFor("Public panels allowed off, on the open page", `document.querySelector('#public-list .bl-empty__msg')?.parentElement.textContent.startsWith('Public panels are off')`)
	b.check()

	b.open(url + "/panels")
	b.waitFor("the panels page still asks for the PIN, with no way to a directory that is off", padShown+` && document.getElementById('lock-public').hidden`)
	setPublicPanels(t, a, true)
	b.waitFor("Public panels under Sign in", `(() => { const l = document.getElementById('lock-public'), k = document.querySelector('.sode-lock__key--go').getBoundingClientRect(), r = l.getBoundingClientRect(); return !l.hidden && r.top >= k.bottom && r.width < k.width; })()`)
	b.shot("sign-in")
	for _, z := range [][2]int{{320, 568}, {390, 844}, {844, 390}, {1440, 900}} {
		sizeTo(b, z[0], z[1])
		b.shot(fmt.Sprintf("sign-in-%dx%d", z[0], z[1]))
		b.waitFor(fmt.Sprintf("Public panels and each digit can be reached at %dx%d", z[0], z[1]), `(() => {
			const all = [...document.querySelectorAll('.sode-lock__key, #lock-public')];
			return all.length > 10 && all.every((x) => { x.scrollIntoView({ block: 'nearest' }); const r = x.getBoundingClientRect(); return r.top >= -1 && r.bottom <= innerHeight + 1 && r.left >= -1 && r.right <= innerWidth + 1; }); })()`)
	}
	b.eval(`document.getElementById('lock-public').click(); true`)
	b.waitFor("the button opens the directory", `location.pathname === '/panels/public' && `+directoryNames+` === 'Lobby|Studio wall|Truck'`)
}

func TestChromePanelChips(t *testing.T) {
	b, _, url, _, _ := directoryBrowser(t, 0)
	b.open(url + "/panels")
	b.signInAna()
	all := `'Backstage|Desk|Lobby|Studio wall|Truck'`
	b.waitFor("the panels", listNames+` === `+all)
	chip := func(id string) string { return `document.querySelector('#panels-chips [data-chip="` + id + `"]')` }
	title := `document.querySelector('#panels-detail h1')?.firstChild.textContent`
	b.waitFor("the first panel is open", title+` === 'Backstage'`)
	seen := `[...document.querySelectorAll('#panels-chips button')].filter((x) => x.offsetParent).map((x) => x.dataset.chip).join()`
	b.waitFor("only chips that a panel has show", seen+` === 'kiosk,fullscreen,wake'`)
	b.eval(chip("fullscreen") + `.click(); true`)
	b.waitFor("the chip filters the list and the open panel stays", listNames+` === 'Truck' && `+title+` === 'Backstage'`)
	b.shot("chips")
	b.eval(`document.getElementById('panels-find').focus(); true`)
	b.key("ArrowDown", "ArrowDown", 40, "")
	b.waitFor("a step goes to the first shown panel", title+` === 'Truck'`)
	b.waitFor("the tags of the open panel", `[...document.querySelectorAll('#panels-detail .sode-ov__big .bl-badge')].map((x) => x.textContent).join() === 'Kiosk mode,Full screen'`)
	b.eval(chip("fullscreen") + `.click(); ` + chip("kiosk") + `.click(); true`)
	b.waitFor("Kiosk mode", listNames+` === 'Desk|Studio wall|Truck'`)
	b.eval(chip("fullscreen") + `.click(); ` + chip("wake") + `.click(); true`)
	b.waitFor("no match", `document.querySelector('#panels-list .bl-empty__msg')?.textContent.includes('Kiosk mode, Full screen and Stays awake')`)
	b.eval(`document.querySelector('#panels-list [data-clear-find]').click(); true`)
	b.waitFor("Clear", listNames+` === `+all+` && !document.querySelector('#panels-chips [aria-pressed="true"]')`)
	b.eval(`document.getElementById('panels-public').click(); true`)
	b.waitFor("the link to the directory", `location.pathname === '/panels/public' && `+directoryNames+` === 'Lobby|Studio wall|Truck'`)
	b.check()
}

func TestChromeEditorHideFromDirectory(t *testing.T) {
	b, a, url, _, ids := directoryBrowser(t, 0)
	b.open(url + "/panels/editor?panel=" + ids["Lobby"])
	b.signInAna()
	b.waitFor("panel loaded", `document.getElementById('ed-name').value === 'Lobby' && !!document.querySelector('#ed-side .bl-tab')`)
	b.eval(`document.getElementById('tab-ed-access').click(); true`)
	box := `document.getElementById('ed-hide-directory')`
	b.waitFor("the setting is off and enabled", box+` && !`+box+`.checked && !`+box+`.disabled && document.getElementById('ed-hide-directory-note').textContent.includes('plain link still opens it')`)
	b.eval(box + `.click(); true`)
	b.waitFor("an unsaved edit", `document.getElementById('ed-state').textContent !== 'Saved'`)
	b.shot("hide")
	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitSaved("the setting saves")
	if p, _ := a.panels.Get(ids["Lobby"]); !p.hidden() {
		t.Error("the saved panel is not hidden")
	}
	b.reload()
	b.signInAna()
	b.waitFor("the setting after a reload", `document.getElementById('ed-name')?.value === 'Lobby' && `+box+`?.checked`)
	b.open(url + "/panels/editor?panel=" + ids["Desk"])
	b.signInAna()
	b.waitFor("disabled on a panel that is not Public", `document.getElementById('ed-name')?.value === 'Desk' && `+box+`?.disabled`)
	b.check()
}

// A chip press that leaves fewer rows must not make the page shorter: the browser would scroll it, with the chips.
func TestChromeButtonsStayInPlaceDirectory(t *testing.T) {
	b, _, url, _, ids := directoryBrowser(t, 14)
	size := func(w, h int, phone bool) {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": phone})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": phone, "maxTouchPoints": 5})
	}
	pressed := func(sel string) string {
		return `document.querySelector('` + sel + `').getAttribute('aria-pressed') === 'true'`
	}
	for _, s := range []struct {
		name  string
		w, h  int
		phone bool
	}{{"desktop", 1280, 500, false}, {"phone", 375, 700, true}} {
		size(s.w, s.h, s.phone)
		b.open(url + "/panels/public")
		b.waitFor("the tiles", directoryTiles+`.length === 17 && document.fonts.status === 'loaded'`)
		// Small on the desktop, a full control high on the phone.
		size, want := "--bl-control-h-sm", b.boxes("#public-chips .sode-chip")
		if s.phone {
			size = "--bl-control-h"
		}
		if h := b.tokenPx("#public-chips", size); want[0].height() < h-layoutTol || want[0].height() > h+layoutTol {
			t.Errorf("%s: a filter chip is %.1f px high, want %.1f", s.name, want[0].height(), h)
		}
		b.shot("chips-" + s.name)
		b.eval(`scrollTo({ top: 50, behavior: 'instant' }); true`)
		for _, c := range []string{"kiosk", "wake", "fullscreen"} {
			sel := `#public-chips [data-chip="` + c + `"]`
			b.pressHoldsStill(s.name+", directory chip "+c, "main", sel, pressed(sel))
		}
		b.pressHoldsStill(s.name+", directory Clear", "main", "#public-list .bl-empty button", directoryTiles+`.length === 17`)
	}
	size(1280, 500, false)
	b.open(url + "/panels")
	b.signInAna()
	b.waitFor("the list", `document.querySelectorAll('#panels-list .sode-ov__item').length === 19 && document.fonts.status === 'loaded'`)
	b.eval(`scrollTo({ top: 50, behavior: 'instant' }); true`)
	for _, c := range []string{"kiosk", "wake", "fullscreen"} {
		sel := `#panels-chips [data-chip="` + c + `"]`
		b.pressHoldsStill("panels page chip "+c, "main", sel, pressed(sel))
	}

	size(1440, 900, false)
	b.open(url + "/panels/editor?panel=" + ids["Lobby"])
	b.signInAna()
	b.waitFor("panel loaded", `document.getElementById('ed-name')?.value === 'Lobby' && !!document.querySelector('#ed-side .bl-tab') && document.fonts.status === 'loaded'`)
	b.eval(`document.getElementById('tab-ed-access').click(); true`)
	b.waitFor("the setting", `!!document.getElementById('ed-hide-directory')?.offsetParent`)
	b.pressHoldsStill("Hide from public directory", "main", "#panel-ed-access label:has(#ed-hide-directory)", `document.getElementById('ed-hide-directory').checked`)
	b.leave.Store(true)
}

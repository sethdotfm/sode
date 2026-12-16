package app

import (
	"context"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// A fresh install with a config path opens the setup wizard. Finish leaves a signed-in Administrator with
// the router and Standard access on disk, and nothing is written before it.
func TestChromeSetupWizard(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	t.Setenv("SODE_ROUTER", sim) // cmd/sode puts it in the config, as the edit below does

	a := setupApp(t, func(c *config.Config) { c.Routers[0].Address = sim })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	type_ := func(id, text string) {
		b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + text + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	}
	next := `document.getElementById('setup-next')`
	// Each step name shows on one line inside the steps row, and the dialog starts below the row.
	// The administrator line shows once, on Style & User only.
	adminLine := func(step string, want int) {
		b.waitFor(step+": the administrator line", `[...document.querySelectorAll('#setup-body *')].filter((n) => n.children.length === 0 && n.textContent === 'This user will be the administrator.').length === `+strconv.Itoa(want))
	}
	stepsFit := func(step string) {
		b.waitFor(step+": the step names fit the steps row", `(() => {
			const row = document.getElementById('setup-steps').getBoundingClientRect();
			const dialog = document.getElementById('setup-dialog').getBoundingClientRect();
			const labels = [...document.querySelectorAll('#setup-steps .sode-setup__label')];
			return labels.length === 4 && labels.every((l) => {
				const r = l.getBoundingClientRect();
				const line = parseFloat(getComputedStyle(l).lineHeight) || r.height;
				return r.left >= row.left - 0.5 && r.right <= row.right + 0.5 && r.top >= row.top - 0.5 && r.bottom <= row.bottom + 0.5
					&& l.getClientRects().length === 1 && r.height <= line * 1.5;
			}) && row.bottom < dialog.top;
		})()`)
	}

	b.open(srv.URL + "/")
	b.waitFor("the wizard", `!document.getElementById('setup').hidden && document.documentElement.hasAttribute('data-sode-setup')`)
	b.waitFor("the patch page is hidden", `getComputedStyle(document.getElementById('patch-view')).display === 'none'`)
	b.waitFor("Welcome", `document.getElementById('setup-title').textContent === 'Set up Sode'`)
	stepsFit("Style & User")
	adminLine("Style & User", 1)
	// The footer gives the reason for a disabled Next as a muted hint, in red only for a real mistake. Its text is on
	// the centre line of the Next label.
	foot := func(what, text string, hint bool) {
		b.waitFor(what, `(() => {
			const err = document.getElementById('setup-err');
			const nextBtn = document.getElementById('setup-next');
			if (err.textContent !== '`+text+`' || err.classList.contains('is-hint') !== `+strconv.FormatBool(hint)+` || err.getAttribute('role') !== 'status') return false;
			const probe = document.createElement('span');
			probe.style.color = 'var(' + (`+strconv.FormatBool(hint)+` ? '--bl-text-muted' : '--bl-status-error') + ')';
			err.parentElement.append(probe);
			const want = getComputedStyle(probe).color;
			probe.remove();
			const mid = (n) => { const r = document.createRange(); r.selectNodeContents(n); const q = r.getBoundingClientRect(); return (q.top + q.bottom) / 2; };
			return getComputedStyle(err).color === want && Math.abs(mid(err) - mid(nextBtn)) <= 0.5;
		})()`)
	}
	foot("the first view says why Next is off, as a hint", "Enter your name.", true)

	type_("setup-brandText", "Studio B")
	foot("the optional site name brings no red", "Enter your name.", true)
	b.waitFor("the name shows live in the bar", `(() => { const t = document.querySelector('#home-bar .sode-panels__title'); return !!t.offsetParent && t.textContent.trim() === 'Studio B'; })()`)
	b.waitFor("the bar of Settings and /log: site name and status, no links, no Lock, no big name", `(() => {
		const bar = document.getElementById('home-bar');
		const shown = (n) => !!n && getComputedStyle(n).display !== 'none';
		return shown(bar.querySelector('.sode__conn')) && !shown(bar.querySelector('.sode-bar__tools'))
			&& ![...document.querySelectorAll('.sode-lock__who')].some(shown) && !document.querySelector('#setup .sode__mark');
	})()`)
	b.waitFor("the dialog has the bar's edges", `(() => {
		const bar = document.getElementById('home-bar').getBoundingClientRect();
		const dialog = document.getElementById('setup-dialog').getBoundingClientRect();
		return Math.abs(bar.left - dialog.left) <= 1 && Math.abs(bar.right - dialog.right) <= 1;
	})()`)
	b.waitFor("each color has its name, and no retired color shows", `[...document.querySelectorAll('.sode-setup__swatch-name')].map((n) => n.offsetParent && n.textContent).join(' ') === 'Off Blue Teal Violet Lilac Custom'`)
	b.waitFor("the heading and the label say Theme Color", `[...document.querySelectorAll('#setup-body .sode-setup__h')].some((h) => h.textContent === 'Sode Server Name and Theme Color')
		&& document.getElementById('setup-brand-label').textContent === 'Theme color'`)
	b.eval(`(() => { const c = document.querySelector('input[name="brandBorder"][type="color"]'); c.value = '#e05050'; c.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.waitFor("a custom color near a state color shows the caution note", `getComputedStyle(document.getElementById('setup-brand-caution')).visibility === 'visible'`)
	b.eval(`document.querySelector('input[name="brandBorder"][value="teal"]').click(); true`)
	b.waitFor("the border shows live", `document.querySelector('.sode__brandframe').dataset.brand === 'teal'`)
	b.waitFor("Teal shows no note", `getComputedStyle(document.getElementById('setup-brand-caution')).visibility === 'hidden'`)
	b.waitFor("Name, PIN and Repeat PIN are a third each, in one row", `(() => {
		const r = ['setup-name', 'setup-pin', 'setup-pin2'].map((id) => document.getElementById(id).getBoundingClientRect());
		const body = document.getElementById('setup-body').getBoundingClientRect();
		return r.every((x) => Math.abs(x.width - r[0].width) <= 1 && Math.abs(x.top - r[0].top) <= 1) && r[0].width < body.width / 3;
	})()`)
	type_("setup-name", "Ada")
	foot("a name and no PIN yet is a hint", "A PIN has 4 to 8 digits.", true)
	type_("setup-pin", "2468")
	type_("setup-pin2", "2469")
	b.waitFor("PINs that differ stop Next", next+`.disabled && `+next+`.textContent === 'Next'`)
	foot("PINs that differ are a mistake", "The PINs differ.", false)
	type_("setup-pin2", "2468")
	b.waitFor("Next", `!`+next+`.disabled`)
	b.waitFor("Restore from a backup sits beside it", `!document.getElementById('setup-restore').hidden`)
	b.eval(next + `.click(); true`)

	b.waitFor("Router, filled from the config", `document.getElementById('setup-router')?.value === '`+sim+`'`)
	stepsFit("Router")
	adminLine("Router", 0)
	b.waitFor("the Connection heading names the first router", `[...document.querySelectorAll('#setup-body .sode-setup__h')].some((h) => h.textContent === 'Connection: Add your first router')`)
	b.waitFor("Router title, with the default title of Add router", `document.getElementById('setup-routerTitle')?.value === 'Router A'
		&& document.querySelector('label[for="setup-routerTitle"]').textContent === 'Router title'`)
	b.waitFor("Level numbering shows the real ranges, as the detail view does", `(() => { const n = +document.getElementById('setup-levels').value;
		return [...document.querySelectorAll('label[for^="setup-levelNumbering-"]')].map((l) => l.textContent).join(' | ') === '1–' + n + ' | 0–' + (n - 1) + ' | V, 1–' + (n - 1); })()`)
	type_("setup-routerTitle", "Studio Ultrix")
	b.waitFor("the env hint under Address", `document.getElementById('setup-router')?.parentElement.querySelector('.sode__hint')?.textContent === 'Filled from SODE_ROUTER.'`)
	status := `(document.getElementById('setup-router-status')?.textContent || '')`
	found := `/^Connected: \d+ sources? and \d+ destinations? discovered\.$/.test(` + status + `)`
	b.waitFor("the router answers with its counts", found)
	type_("setup-router", "127.0.0.1:1")
	b.waitFor("a dead address", status+` === 'No answer yet. Sode keeps trying.'`)
	type_("setup-router", sim)
	b.waitFor("the router answers again", found)
	b.eval(`document.getElementById('setup-fireMode-native').click(); true`)
	b.waitFor("Router salvo shows group 127", `document.getElementById('setup-group')?.value === '127'`)
	b.eval(`document.getElementById('setup-fireMode-sequential').click(); true`)
	if _, err := os.Stat(a.cfgPath); !os.IsNotExist(err) {
		t.Fatalf("config written before Finish: %v", err)
	}
	b.eval(next + `.click(); true`)

	b.waitFor("Access, Standard preselected", `document.querySelector('.sode-setup__sheet thead th.is-picked')?.dataset.preset === 'standard'`)
	stepsFit("Access")
	adminLine("Access", 0)
	b.waitFor("Access rows are tight and striped", `(() => {
		const rows = [...document.querySelectorAll('.sode-setup__sheet tbody tr')];
		const rem = parseFloat(getComputedStyle(document.documentElement).fontSize);
		const bg = (r) => getComputedStyle(r).backgroundColor;
		return rows.length > 2 && rows.every((r) => r.getBoundingClientRect().height < 2 * rem)
			&& bg(rows[0]) !== bg(rows[1]) && bg(rows[0]) === bg(rows[2]);
	})()`)
	b.waitFor("Access words: the corner says who, the rows say what", `(() => {
		const sheet = document.querySelector('.sode-setup__sheet');
		return sheet.querySelector('.sode-setup__corner').textContent === 'A person who is not signed in can:'
			&& [...sheet.querySelectorAll('tbody th')].map((h) => h.textContent).join(' | ') === 'Change routes | Change routes across routers | Change shared presets and filter sets | Open public panels | Read names and tally from another app, without a key | Take from another app, without a key';
	})()`)
	for _, p := range []string{"open", "standard", "secured"} {
		b.sameLeft("the "+p+" heading over its Yes and No", `.sode-setup__sheet th[data-preset="`+p+`"] .bl-check`, `.sode-setup__sheet td[data-preset="`+p+`"] > span`)
	}
	// Text middles, since a cell's box is as tall as its row whatever the text does in it.
	b.waitFor("the corner and the preset names: one size, one centre line", `(() => {
		const sheet = document.querySelector('.sode-setup__sheet');
		const corner = sheet.querySelector('.sode-setup__corner');
		const names = [...sheet.querySelectorAll('thead .bl-check__label')];
		const r = document.createRange();
		r.selectNodeContents(corner);
		const mid = (q) => (q.top + q.bottom) / 2;
		const m = mid(r.getBoundingClientRect());
		const size = getComputedStyle(corner).fontSize;
		return names.length === 3 && names.every((n) => Math.abs(mid(n.getBoundingClientRect()) - m) <= 0.5 && getComputedStyle(n).fontSize === size);
	})()`)
	b.waitFor("each row label on the centre line of its Yes and No", `(() => {
		const rows = [...document.querySelectorAll('.sode-setup__sheet tbody tr')];
		const mid = (q) => (q.top + q.bottom) / 2;
		const r = document.createRange();
		return rows.length === 6 && rows.every((row) => {
			r.selectNodeContents(row.querySelector('th'));
			const m = mid(r.getBoundingClientRect());
			const spans = [...row.querySelectorAll('td > span')];
			return spans.length > 0 && spans.every((s) => Math.abs(mid(s.getBoundingClientRect()) - m) <= 0.5);
		});
	})()`)
	b.waitFor("Finish", next+`.textContent === 'Finish'`)
	b.eval(`document.querySelector('[data-go="0"]').click(); true`)
	b.waitFor("a chip goes back and keeps the answers", `document.getElementById('setup-name')?.value === 'Ada'`)
	b.waitFor("Access is visited, not finished: it keeps its number", `(() => {
		const lis = [...document.querySelectorAll('#setup-steps li')];
		return lis.map((li) => li.className || '-').join(' ') === 'is-now is-done - -'
			&& lis[2].querySelector('.sode-setup__dot').textContent === '3' && !!lis[1].querySelector('.sode-setup__dot .bl-icon');
	})()`)
	b.waitFor("a done chip's check is 1rem, the weight of a digit", `(() => {
		const r = document.querySelector('#setup-steps .is-done .sode-setup__dot .bl-icon').getBoundingClientRect();
		const rem = parseFloat(getComputedStyle(document.documentElement).fontSize);
		return Math.abs(r.width - rem) <= 0.5 && Math.abs(r.height - rem) <= 0.5;
	})()`)
	b.eval(`document.querySelector('[data-go="2"]').click(); true`)
	b.waitFor("and forward again", next+`.textContent === 'Finish'`)
	b.eval(next + `.click(); true`)

	b.waitFor("Done", `document.getElementById('setup-title').textContent === 'Sode is set up'`)
	b.waitFor("Congratulations, then a line that names user, router and preset", `(() => { const p = document.getElementById('setup-done-text');
		return p.innerText === 'Congratulations!\nYou are signed in as Ada and connected to the router at `+sim+` with Standard access permissions.'
			&& p.querySelector('.bl-text-strong')?.textContent === 'Ada' && p.querySelector('.bl-text-mono')?.textContent === '`+sim+`'; })()`)
	b.waitFor("earlier steps lock", `!document.querySelector('#setup-steps [data-go]')`)
	b.waitFor("Finish drops the kept answers", `sessionStorage.getItem('sode-setup-answers') === null`)
	c := loadFile(t, a.cfgPath)
	if ada, ok := c.FindUserByName("Ada"); !ok || ada.Role != config.RoleAdministrator || c.Routers[0].Address != sim || c.Routers[0].Title != "Studio Ultrix" || !c.PinWaits || c.BrandBorder != "teal" {
		t.Fatalf("after Finish: %+v", c)
	}
	b.waitFor("signed in", `!!localStorage.getItem('sode-session')`)
	b.waitFor("the next steps, with no backup or tablet link", `[...document.querySelectorAll('.sode-setup__next a')].map((a) => a.textContent + '>' + (a.dataset.section || a.getAttribute('href'))).join(' | ')
		=== 'Add another router>routers | Adjust level colors>level-colors | Add more users>users | Create your first panel>panels/editor'`)

	// Next steps: a column beside the text, its heading level with the first line, links in text color.
	b.waitFor("the Next steps heading on the centre line of the text's first line", `(() => {
		const r = document.createRange();
		const mid = (n) => { r.selectNodeContents(n); const q = r.getClientRects()[0]; return (q.top + q.bottom) / 2; };
		return Math.abs(mid(document.querySelector('.sode-setup__next h3')) - mid(document.getElementById('setup-done-text'))) <= 0.5;
	})()`)
	b.gapX("the Next steps column beside the text", "--bl-space-8", ".sode-setup__done > div:first-child", ".sode-setup__next")
	b.waitFor("the next steps in text color, not muted", `(() => {
		const a = document.querySelector('.sode-setup__next a');
		const probe = document.createElement('span');
		probe.style.color = 'var(--bl-text)';
		a.parentElement.append(probe);
		const want = getComputedStyle(probe).color;
		probe.remove();
		return getComputedStyle(a).color === want;
	})()`)

	b.eval(`document.getElementById('setup-open').click(); true`)
	b.waitFor("Open Sode shows the patch page", `document.getElementById('setup').hidden && getComputedStyle(document.getElementById('patch-view')).display !== 'none'`)
	// Run setup again with no reload: the first run's SODE_ROUTER hint is not true of the saved address.
	b.eval(`location.hash = '#settings'; true`)
	b.waitFor("Run setup again ready", `(() => { const x = document.getElementById('setup-again-open'); return !!x?.offsetParent && !x.disabled; })()`)
	b.eval(`document.getElementById('setup-again-open').click(); true`)
	b.waitFor("Run setup again", `!!document.getElementById('setup-brandText') && !`+next+`.disabled`)
	b.eval(next + `.click(); true`)
	b.waitFor("its Address has no Filled from hint", `!!document.getElementById('setup-router') && !document.getElementById('setup-router').parentElement.querySelector('.sode__hint')`)
	b.eval(`document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })); true`)
	b.waitFor("Escape closes it", `document.getElementById('setup').hidden`)
	b.open(srv.URL + "/")
	b.waitFor("no wizard after a reload", `!!document.getElementById('src') && document.getElementById('setup').hidden`)
	b.check()
}

// Each next step on Done opens Settings at its section.
func TestChromeSetupDoneNextSteps(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	for _, section := range []string{"routers", "level-colors"} {
		a := setupApp(t, func(c *config.Config) { c.Routers[0].Address = sim })
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { a.Run(ctx); close(done) }()
		srv := httptest.NewServer(a.Handler(web.FS))

		type_ := func(id, text string) {
			b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + text + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
		}
		next := `document.getElementById('setup-next')`
		b.open(srv.URL + "/")
		b.waitFor(section+": Welcome", `document.getElementById('setup-title')?.textContent === 'Set up Sode'`)
		b.eval(`sessionStorage.clear(); true`)
		type_("setup-name", "Ada")
		type_("setup-pin", "2468")
		type_("setup-pin2", "2468")
		b.waitFor(section+": Next", `!`+next+`.disabled`)
		b.eval(next + `.click(); true`)
		b.waitFor(section+": Router", `!!document.getElementById('setup-router') && !`+next+`.disabled`)
		b.eval(next + `.click(); true`)
		b.waitFor(section+": Access", next+`.textContent === 'Finish' && !`+next+`.disabled`)
		b.eval(next + `.click(); true`)
		b.waitFor(section+": Done", `document.getElementById('setup-title').textContent === 'Sode is set up'`)
		b.eval(`document.querySelector('.sode-setup__next a[data-section="` + section + `"]').click(); true`)
		b.waitFor(section+": Settings open at the section", `(() => {
			const f = document.querySelector('fieldset[data-section="`+section+`"]');
			const r = f.getBoundingClientRect();
			return document.getElementById('setup').hidden && document.documentElement.dataset.view === 'settings'
				&& !!f.offsetParent && r.top >= -1 && r.top < innerHeight / 2;
		})()`)
		b.check()
		srv.CloseClientConnections()
		srv.Close()
		cancel()
		<-done
	}
}

// Multi destination take behavior has a help button in the wizard and next to the setting in Settings > Routers. Its
// tip says what each choice does. The button takes focus, and its tip shows whole inside the window (tipShows,
// tooltip_browser_test.go).
func TestChromeSetupFireModeHelp(t *testing.T) {
	b := startBrowser(t, mouseFlags...)
	sim := startSim(t)
	a := setupApp(t, func(c *config.Config) { c.Routers[0].Address = sim })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	type_ := func(id, text string) {
		b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + text + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	}
	next := `document.getElementById('setup-next')`
	// field gives the elements that the tip must not cover: the choices the help is about (A1-14).
	helpOK := func(where, id, field string) {
		b.waitFor(where+": a focusable help button with the tip", `(() => {
			const h = document.getElementById('`+id+`');
			if (!h || h.tagName !== 'BUTTON' || h.tabIndex < 0 || !h.classList.contains('bl-btn--ghost') || !h.classList.contains('bl-btn--icon')) return false;
			if (!h.querySelector('use[href$="circle-help"]') || !/One after another/.test(h.parentElement.dataset.blTip) || !/Router salvo/.test(h.parentElement.dataset.blTip)) return false;
			h.focus();
			return document.activeElement === h;
		})()`)
		b.waitFor(where+": the help button in the window", `(() => {
			const h = document.getElementById('`+id+`');
			h.blur();
			h.scrollIntoView({ block: 'center', behavior: 'instant' });
			const r = h.getBoundingClientRect();
			return r.top >= 0 && r.bottom <= innerHeight;
		})()`)
		mouseTo(b, "#"+id)
		b.waitFor(where+": the tip shows whole, wrapped in a column, clear of the choices", tipShows("#"+id)+` && document.querySelector('body > .sode__tip').getBoundingClientRect().width < innerWidth / 3 && `+tipClearOf(field))
	}

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Welcome", `document.getElementById('setup-title')?.textContent === 'Set up Sode'`)
	type_("setup-name", "Ada")
	type_("setup-pin", "2468")
	type_("setup-pin2", "2468")
	b.waitFor("Next", `!`+next+`.disabled`)
	b.eval(next + `.click(); true`)
	b.waitFor("Router", `!!document.getElementById('setup-router')`)
	b.waitFor("the help button sits after the heading", `document.getElementById('setup-fireMode-label').nextElementSibling?.querySelector('#setup-fireMode-help')`)
	helpOK("wizard", "setup-fireMode-help", `(() => { const h = document.getElementById('setup-fireMode-help'); return [...h.closest('.sode-setup__section').children].filter((c) => !c.contains(h)); })()`)
	b.shot("setup-firemode-help")

	b.waitFor("Router answers", `!`+next+`.disabled`)
	b.eval(next + `.click(); true`)
	b.waitFor("Access", next+`.textContent === 'Finish' && !`+next+`.disabled`)
	b.eval(next + `.click(); true`)
	b.waitFor("Done", `!!document.getElementById('setup-open')?.offsetParent`)
	b.eval(`document.querySelector('.sode-setup__next a[data-section="routers"]').click(); true`)
	b.waitFor("Settings > Routers", `document.documentElement.dataset.view === 'settings' && !!document.getElementById('cfg-rt-fireMode')?.offsetParent`)
	b.waitFor("the help button sits after the Multi destination label", `document.querySelector('label[for="cfg-rt-fireMode"]').nextElementSibling?.querySelector('#cfg-rt-fireMode-help')`)
	helpOK("Settings", "cfg-rt-fireMode-help", `[document.getElementById('cfg-rt-fireMode')]`)
	b.check()
}

// A new router address brings a hello with the saved config, which has no brand yet. The bar keeps the name and
// Theme color of the answers through it.
func TestChromeSetupKeepsBrand(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := setupApp(t, func(c *config.Config) { c.Routers[0].Address = sim })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	type_ := func(id, text string) {
		b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + text + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	}
	next := `document.getElementById('setup-next')`
	b.open(srv.URL + "/")
	b.waitFor("Welcome", `document.getElementById('setup-title')?.textContent === 'Set up Sode'`)
	b.eval(`sessionStorage.clear(); true`)
	b.eval(`document.querySelector('input[name="brandBorder"][value="teal"]').click(); true`)
	type_("setup-brandText", "Studio B")
	type_("setup-name", "Ada")
	type_("setup-pin", "2468")
	type_("setup-pin2", "2468")
	b.waitFor("Next", `!`+next+`.disabled`)
	b.eval(next + `.click(); true`)
	b.waitFor("Router", `!!document.getElementById('setup-router')`)
	brand := `(() => {
		const title = document.querySelector('#home-bar .sode-panels__title').textContent.trim();
		const accent = getComputedStyle(document.documentElement).getPropertyValue('--bl-accent').trim();
		return title + ' ' + accent + ' ' + document.querySelector('.sode__brandframe').dataset.brand;
	})()`
	want := b.eval(brand).(string)
	if !strings.HasPrefix(want, "Studio B ") || !strings.HasSuffix(want, " teal") {
		t.Fatalf("before the new address the bar shows %q", want)
	}
	b.eval(`import('./core.js').then((m) => { window.hellos = 0; m.on('hello', () => window.hellos++); return true; })`)
	type_("setup-router", "127.0.0.1:1")
	b.waitFor("the hello after the new address", `window.hellos > 0`)
	if got := b.eval(brand); got != want {
		t.Fatalf("after the hello the bar shows %q, want %q", got, want)
	}
	b.check()
}

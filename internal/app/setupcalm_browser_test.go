package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// Before a person gives a router address, the wizard shows no Router state and no offline frame.
func TestChromeSetupNoRouterYet(t *testing.T) {
	b := startBrowser(t)
	a := setupApp(t, func(c *config.Config) { c.Routers[0].Address = "" })
	srv := seamServer(t, a)
	b.open(srv.URL + "/")
	b.waitFor("Welcome", `document.getElementById('setup-title')?.textContent === 'Set up Sode'`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 500))`)
	if got := b.eval(`[document.documentElement.dataset.conn, document.querySelector('.sode__frame').classList.contains('bl-state-offline'),
		getComputedStyle(document.getElementById('conn-routers')).visibility, document.querySelectorAll('#conn .bl-conn--error').length].join()`); got != "up,false,hidden,0" {
		t.Errorf("with no address, the page shows %v", got)
	}
	if got := b.eval(`(() => { const a = document.querySelector('#setup-dialog a[data-docs]'), h = document.querySelector('#setup-dialog .bl-header').getBoundingClientRect(), r = a.getBoundingClientRect();
		return a.innerText + ',' + (Math.abs((r.top + r.bottom) / 2 - (h.top + h.bottom) / 2) <= 1 && h.right - r.right < 30); })()`); got != "Docs,true" {
		t.Errorf("the Docs link of the wizard (its words as shown, at the end of the header): %v", got)
	}
	b.shot("C22-after")
	b.check()
}

// The words about two PINs are under Repeat PIN. A Router step whose router does not answer gets no check, and Next asks
// before it goes on. None of it moves a field.
func TestChromeSetupAsksWithNoAnswer(t *testing.T) {
	b := startBrowser(t)
	a := setupApp(t, func(c *config.Config) { c.Routers[0].Address = "" })
	srv := seamServer(t, a)
	const next = `document.getElementById('setup-next')`
	const status = `document.getElementById('setup-router-status')`
	b.open(srv.URL + "/")
	b.waitFor("Welcome", `document.getElementById('setup-title')?.textContent === 'Set up Sode'`)
	b.setupType("setup-name", "Ada")
	b.setupType("setup-pin", "2468")

	at := b.eval(`document.getElementById('setup-body').scrollHeight`)
	b.setupType("setup-pin2", "24")
	b.waitFor("half of the PIN is no mistake", `document.getElementById('setup-pin2').getAttribute('aria-invalid') !== 'true'`)
	b.setupType("setup-pin2", "2469")
	b.waitFor("the words under Repeat PIN", `(() => {
		const box = document.getElementById('setup-pin2'), n = document.getElementById('setup-pin2-err');
		const p = box.getBoundingClientRect(), r = n.getBoundingClientRect();
		return box.getAttribute('aria-invalid') === 'true' && n.textContent === 'The PINs differ.' && n.matches('.bl-note--error')
			&& getComputedStyle(n).visibility === 'visible' && Math.abs(r.left - p.left) < 2 && r.top - p.bottom < 20 && document.getElementById('setup-err').textContent === '';
	})()`)
	if now := b.eval(`document.getElementById('setup-body').scrollHeight`); now != at {
		t.Errorf("the words made the step %v px high, was %v", now, at)
	}
	b.shot("C53-pin")
	b.setupType("setup-pin2", "2468")
	b.eval(next + `.click(); true`)
	b.waitFor("Router", `!!document.getElementById('setup-router')`)
	b.waitFor("the Levels hint", `/A take fails on a level that the router does not have/.test(document.getElementById('setup-levels').parentElement.parentElement.textContent)`)

	const levelsTop = `document.getElementById('setup-levels').getBoundingClientRect().top`
	was := b.eval(levelsTop)
	b.setupType("setup-router", "127.0.0.1:1")
	b.waitFor("no answer", status+`.textContent === 'No answer yet. Sode keeps trying.'`)
	if now := b.eval(levelsTop); now != was {
		t.Errorf("the answer under Address moved Levels from %v to %v", was, now)
	}
	b.waitFor("the header shows the Router state now", `getComputedStyle(document.getElementById('conn-routers')).visibility === 'visible'`)
	b.waitFor("Next is on", `!`+next+`.disabled`)
	b.eval(next + `.click(); true`)
	b.waitFor("Next asks", `!!document.getElementById('setup-router') && document.getElementById('setup-err').textContent === 'The router does not answer. Press Next again to go on without it.'`)
	b.shot("C53-ask")
	b.eval(`new Promise((r) => setTimeout(() => r(true), 450))`)
	b.eval(next + `.click(); true`)
	b.waitFor("Access", next+`.textContent === 'Finish'`)
	if got := b.eval(`!!document.querySelectorAll('#setup-steps li')[1].querySelector('.bl-icon')`); got != false {
		t.Error("the Router step has a check with no answer from the router")
	}
	b.check()
}

// The Router step's status line says that the router answers.
const routerAnswers = `/^Connected/.test(document.getElementById('setup-router-status')?.textContent || '')`

func (b *tab) setupType(id, text string) {
	b.t.Helper()
	b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.value = '` + text + `'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
}

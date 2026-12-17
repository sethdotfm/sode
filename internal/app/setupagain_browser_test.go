package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// Run setup again opens the wizard at the Router step with the current values, since it has no Add a first user.
// Finish stages only
// what changed into the one Save, which needs one recheck and deletes nothing.
func TestChromeRunSetupAgain(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
		c.Users = append(c.Users, mkUser(t, "Bo", "5678"))
		c.Users[1].Persistent = true
		c.Routers[0].LevelNumbering = "va"
		standard, _ := config.AccessPresetByName("standard")
		standard.Apply(c)
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	next := `document.getElementById('setup-next')`
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("Run setup again ready", `(() => { const x = document.getElementById('setup-again-open'); return !!x?.offsetParent && !x.disabled; })()`)
	b.eval(`document.getElementById('setup-again-open').click(); true`)

	b.waitFor("the wizard over Settings", `!document.getElementById('setup').hidden && document.documentElement.hasAttribute('data-sode-setup')`)
	b.waitFor("Router first, with the current values and no Add a first user", `document.getElementById('setup-router')?.value === '`+sim+`' &&
		document.getElementById('setup-levelNumbering-va').checked && !document.getElementById('setup-name') && document.getElementById('setup-restore').hidden &&
		document.getElementById('setup-back').textContent === 'Cancel' && document.getElementById('setup-back').matches('.bl-btn--outline') && !`+next+`.disabled && !document.getElementById('setup-body').textContent.includes('null')`)
	b.waitFor("the chips are Router and Access, numbered from 1", `[...document.querySelectorAll('#setup-steps .sode-setup__chip')].map((c) => c.textContent).join(' | ') === '1Router | 2Access'`)
	b.eval(`(() => { const i = document.getElementById('setup-routerTitle'); i.value = 'Studio C'; i.dispatchEvent(new Event('input', {bubbles: true})); return true; })()`)
	b.waitFor("Connection, with no first router", `[...document.querySelectorAll('#setup-body .sode-setup__h')].some((h) => h.textContent === 'Connection')`)
	b.eval(next + `.click(); true`)
	b.waitFor("Access with the matching preset picked", `document.querySelector('.sode-setup__sheet thead th.is-picked')?.dataset.preset === 'standard' && `+next+`.textContent === 'Finish'`)
	b.eval(`document.querySelector('.sode-setup__sheet thead th[data-preset="secured"] input').click(); true`)
	b.waitFor("Secured picked", `document.querySelector('.sode-setup__sheet thead th.is-picked')?.dataset.preset === 'secured'`)
	b.eval(next + `.click(); true`)

	rows := `[...document.querySelectorAll('#review tr')].filter((r) => r.querySelector('.sode__review-was'))`
	b.waitFor("Finish opens the review over Settings", `document.getElementById('setup').hidden && !document.documentElement.hasAttribute('data-sode-setup') &&
		!!document.getElementById('review')?.offsetParent`)
	b.waitFor("only the changed fields: the Router title and the preset's", `(() => {
		const rs = `+rows+`;
		const plain = rs.filter((r) => !r.textContent.includes('Secured access'));
		return rs.length >= 4 && plain.length === 1 && plain[0].textContent.includes('Studio C') && !rs.some((r) => r.textContent.includes('`+sim+`'));
	})()`)
	b.eval(`document.getElementById('review-save').click(); true`)
	b.waitFor("PIN recheck asked", `!!document.getElementById('recheck-pin')?.offsetParent`)
	b.eval(`document.getElementById('recheck-pin').value = '1234'; document.getElementById('recheck-go').click(); true`)
	b.waitFor("saved after one recheck", `!/Unsaved|Saving/.test(document.getElementById('settings-path').textContent) && document.getElementById('settings-err').hidden`)

	// The page can clear its unsaved mark before the server applies the save.
	waitFor(t, "the save applied", func() bool { return a.r().cfg.Routers[0].Title == "Studio C" })
	cfg := a.r().cfg
	bo, _ := cfg.FindUserByName("Bo")
	if r := cfg.Routers[0]; r.Title != "Studio C" || !cfg.Locks.Main || cfg.PublicPanels || r.Address != sim || r.LevelNumbering != "va" {
		t.Fatalf("after the save: router title %q, locks %+v, public panels %v, router %q, numbering %q", r.Title, cfg.Locks, cfg.PublicPanels, r.Address, r.LevelNumbering)
	}
	if len(cfg.Users) != 2 || !bo.Persistent {
		t.Fatalf("users %d, Bo persistent %v", len(cfg.Users), bo.Persistent)
	}
	b.check()
}

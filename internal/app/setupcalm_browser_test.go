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
	b.shot("C22-after")
	b.check()
}

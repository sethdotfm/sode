package app

import (
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// Link state with two routers (docs/tielines-design.md, Link state on the page). Router B's simulator stops: Sode is
// Degraded. The one Routers icon is red and says "1 of 2 down" in the kit's bl-conn--error chip. The note names
// router B's destinations, and the Lost link banner does not show. Take stays on for router A. /log has an uptime
// line and link rows for each router. Then router A's simulator stops too: Sode is Down, and the banner shows a node for each router.
func TestChromeDegradedRouter(t *testing.T) {
	b := startBrowser(t)
	simA, stopA := startSimStoppable(t)
	simB, stopB := startSimStoppable(t)
	a := simRoutersApp(t, []string{simA, simB})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "DSM1")

	b.open(srv.URL + "/")
	b.waitFor("Source box", `!!document.getElementById('src')`)
	const states = `[...document.querySelectorAll('#conn-routers .sode__state')].map((d) => d.dataset.state).join(',')`
	b.waitFor("one Routers icon, with no color", states+` === 'ok' && document.getElementById('conn-degraded').hidden`)

	stopB()
	b.waitFor("Degraded: the Routers icon is red and counts router B in the kit's error chip", states+` === 'error' && document.querySelector('#conn-routers .sode__conn-open').textContent === '1 of 2 down' && document.querySelector('#conn-routers .sode__conn-open').matches('.bl-conn.bl-conn--error')`)
	b.waitFor("one router lost is no window state", `document.querySelector('.sode__frame').className === 'sode__frame'`)
	b.waitFor("the note names router B and its destinations", `(() => {
		const n = document.getElementById('conn-degraded');
		return !n.hidden && n.classList.contains('bl-alert--error') && /Router B .*is down\. You cannot patch its \d+ destinations now: B\.1 /.test(n.textContent);
	})()`)
	if b.eval(`!document.getElementById('conn-down').hidden || document.documentElement.dataset.conn !== 'up'`).(bool) {
		t.Fatal("the Lost link banner shows while Sode is Degraded")
	}
	b.waitFor("the status is not marked ok", `!document.getElementById('conn').classList.contains('sode__conn--ok')`)
	if b.eval(`document.getElementById('patch').getAttribute('aria-disabled')`) != "false" {
		t.Fatal("Take is off while router A is up")
	}
	b.shot("degraded")

	b.open(srv.URL + "/log")
	b.waitFor("an uptime line for each router", `(() => {
		const bars = [...document.querySelectorAll('.sode-up__bars[data-router]')];
		const heads = [...document.querySelectorAll('.sode-log__up-router:not([hidden])')].map((h) => h.textContent);
		return bars.length === 2 && bars.every((x) => x.querySelector('.sode-up__bar')) && heads.length === 2 && heads[1].startsWith('Router B');
	})()`)
	b.waitFor("router B's link row names it", `[...document.querySelectorAll('#log-rows tr')].some((r) => r.textContent.includes('Router B down'))`)
	b.waitFor("a Routers chip for each router", `!document.getElementById('log-routers-line').hidden && document.querySelectorAll('#log-routers .sode-log__chip').length === 3`)
	b.eval(`[...document.querySelectorAll('#log-routers .sode-log__chip')].find((c) => c.textContent.startsWith('Router A')).click(); true`)
	b.waitFor("the Routers filter hides router B's link rows", `(() => {
		const rows = [...document.querySelectorAll('#log-rows tr')].map((r) => r.textContent);
		return rows.length > 0 && !rows.some((t) => t.includes('Router B down'));
	})()`)

	b.open(srv.URL + "/")
	stopA()
	b.waitFor("Down: the banner has a node for each router", `(() => {
		const box = document.getElementById('conn-down');
		const nodes = [...box.querySelectorAll('.sode__down-node--down')].map((n) => n.textContent);
		return !box.hidden && box.querySelector('.sode__down-title').textContent === 'Lost link: every Router link is down' &&
			nodes.length === 2 && nodes[0].startsWith('Router A') && nodes[1].startsWith('Router B') && !nodes.some((n) => /Router (.) Router \1/.test(n)) &&
			getComputedStyle(box.querySelector('.sode__down-why .bl-text-mono')).whiteSpace === 'pre-line' && document.getElementById('conn-degraded').hidden;
	})()`)

	for _, e := range b.problems() {
		if !strings.Contains(e, "net::ERR_CONNECTION_REFUSED") {
			t.Errorf("page error: %s", e)
		}
	}
}

// frozenSeen: the page says that a frozen router does not answer in 6 s. The rest is room for a busy machine.
const frozenSeen = 8 * time.Second

// A router that stops answering and keeps its connection open: a quiet page says so soon.
func TestChromeFrozenRouterShowsWhileIdle(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t, "SIM_STALL_DSTS=40:0")
	a := simApp(t, sim)
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.open(srv.URL + "/")
	b.waitFor("the link up", `document.documentElement.dataset.conn === 'up' && document.getElementById('conn-down')?.hidden`)
	from := time.Now()
	simConnect(t, sim, 40, 1, 0) // the simulator freezes on it
	b.waitFor("the Lost link banner", `!document.getElementById('conn-down').hidden`)
	took := time.Since(from)
	t.Logf("the page says it after %v", took)
	if took > frozenSeen {
		t.Errorf("the page says it after %v, want at most %v", took, frozenSeen)
	}
	b.check()
}

// The same in the middle of a take: the take ends with the link and not at its own limit.
func TestChromeFrozenRouterShowsInATake(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t, "SIM_STALL_DSTS=2:4"), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	stillPage{tab: b, url: srv.URL}.home(false)
	openConfirmOn(b)
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	from := time.Now()
	b.waitFor("the failure and the Lost link banner", `document.getElementById('result').textContent.includes('levels 5–17 no answer') && !document.getElementById('conn-down').hidden`)
	took := time.Since(from)
	t.Logf("the page says it after %v", took)
	if took > frozenSeen {
		t.Errorf("the page says it after %v, want at most %v", took, frozenSeen)
	}
	b.check()
}

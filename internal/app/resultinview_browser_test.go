package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// bannerSeen is JS: the banner of sel is whole in the window, and nothing covers it.
func bannerSeen(sel string) string {
	return `(() => {
		const n = document.querySelector('` + sel + `');
		if (!n || document.getAnimations().some((a) => a.animationName === 'sode-banner-in')) return false;
		const r = n.getBoundingClientRect();
		const at = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2);
		return r.height > 10 && r.top >= 0 && r.bottom <= innerHeight && !!at && n.contains(at);
	})()`
}

// A refusal for a protected destination is in view with no scroll, in a low window, with History hidden and far down in
// History. It moves no box. The phone says it over Go, which is off.
func TestChromeRefusalInView(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t, "SIM_PROTECTS=2:1:99"), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	names := `import('/core.js').then((m) => [...m.routerData('').dstBy.values()].some((i) => i.name === 'DSM1'))`
	page := stillPage{tab: b, url: srv.URL}
	for _, hide := range []string{"off", "on"} {
		page.home(false)
		b.eval(`localStorage.setItem('sode-hide-history', '` + hide + `'); true`)
		for _, size := range [][2]int{{1211, 908}, {1024, 640}} {
			what := fmt.Sprintf("%dx%d, Hide History %s", size[0], size[1], hide)
			page.home(false)
			sizeTo(b, size[0], size[1])
			b.waitFor("the names", names)
			popTyped(b, "src", "CAM 2")
			popTyped(b, "dst", "DSM 1")
			b.waitFor("the routes under the boxes", `!!document.querySelector('#dst-under .bl-badge[data-owner]')`)
			laidOut(b)
			spots := buttonSpots("#src", "#dst", "#patch", "#clear-all")
			was := b.eval(spots)
			b.eval(`document.getElementById('patch').click(); true`)
			b.waitFor(what+": the refusal in view", `document.getElementById('result').textContent.includes('Protected by another system') && `+bannerSeen("#result .sode__banner"))
			b.shot(strings.NewReplacer(" ", "-", ",", "").Replace(what))
			if got := b.eval(spots); got != was {
				t.Errorf("%s: the refusal moved the boxes from %v to %v", what, was, got)
			}
			if y := evalNum(b, `scrollY`); y != 0 {
				t.Errorf("%s: the refusal scrolled the page to %v", what, y)
			}
		}
	}

	// Far down in History, the banner is at the top edge.
	b.eval(`localStorage.setItem('sode-hide-history', 'off'); true`)
	page.home(false)
	b.eval(`document.querySelector('#patch-view > .sode__history').style.minHeight = '3000px'; scrollTo(0, 1500); true`)
	b.waitFor("the page scrolls", `scrollY === 1500`)
	b.eval(`import('/banner.js').then((m) => { m.showResult('error', 'Destination protected', '3 DSM1'); return true; })`)
	b.waitFor("the refusal in view far down in History", bannerSeen("#result .sode__banner"))

	page.home(true)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.waitFor("the names", names)
	phonePick(b)
	b.waitFor("the phone says it in view", `(() => {
		const n = document.getElementById('m-why'), r = n.getBoundingClientRect();
		return n.textContent.includes('Protected by') && r.height > 0 && r.top >= 0 && r.bottom <= innerHeight && document.getElementById('m-go').getAttribute('aria-disabled') === 'true';
	})()`)
	b.shot("phone")
	b.check()
}

// A router that freezes in the middle of a take: the banner says which levels changed and which gave no answer.
func TestChromeStalledTakeNamesLevels(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t, "SIM_STALL_DSTS=2:4"), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	stillPage{tab: b, url: srv.URL}.home(false)
	sizeTo(b, 1024, 640)
	openConfirmOn(b)
	b.eval(`document.getElementById('confirm-ok').click(); true`)
	b.patience = 3
	b.waitFor("the failure in view", `document.getElementById('result').textContent.includes('failed') && `+bannerSeen("#result .sode__banner"))
	b.shot("stalled")
	if got, want := b.eval(`document.querySelector('#result .sode__banner-body').textContent`), "Take partly failed3 DSM1: levels 1–4 changed; levels 5–17 no answer"; got != want {
		t.Errorf("the banner says %q, want %q", got, want)
	}
	b.check()
}

// After a sign-out the composer is empty for the next person: the boxes, the staged routes and the phone's picks. The
// Lock and a sign-in keep the picks.
func TestChromeSignOutEmptiesComposer(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	page := stillPage{tab: b, url: srv.URL}
	signIn := func() {
		b.eval(`import('/core.js').then((m) => { m.emit('login'); return true; })`)
		signInAs(b, "Ana", "1234")
	}
	signOut := func() { b.eval(`import('/core.js').then((m) => { m.emit('logout'); return true; })`) }

	page.home(false)
	popTyped(b, "src", "CAM 2")
	signIn()
	if got := b.eval(boxText("src")); got != "14 CAM 2" {
		t.Errorf("after a sign-in Source has %v, want the pick of the Guest", got)
	}
	popTyped(b, "dst", "DSM 1")
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("the popup", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	gridShow(b, 3, 5)
	b.eval(gridXp(3, 5) + `.click()`)
	b.eval(`document.querySelector('#grid-pop .sode-gridpop__close').click(); true`)
	b.waitFor("a staged route", `document.querySelectorAll('#grid-staged-list li').length === 1`)
	realKeyMods(b, "l", "KeyL", 76, modCtrl)
	b.waitFor("the Lock", `document.documentElement.hasAttribute('data-sode-lock')`)
	for _, d := range "1234" {
		b.eval(fmt.Sprintf(`document.querySelector('.sode-lock__key[data-key="%c"]').click()`, d))
	}
	b.waitFor("the Lock goes", `!document.documentElement.hasAttribute('data-sode-lock')`)
	if got := b.eval(boxText("src") + ` + ', ' + ` + boxText("dst")); got != "14 CAM 2, 3 DSM1" {
		t.Errorf("after the Lock the boxes have %v, want the picks", got)
	}
	signOut()
	b.waitFor("empty boxes and no staged route", `!document.getElementById('src').value && !document.getElementById('dst').value && document.getElementById('grid-staged').hidden && document.getElementById('clear-all').disabled`)

	page.home(true)
	signIn()
	phonePick(b)
	signOut()
	b.waitFor("the phone at an empty first step", `document.getElementById('m-bar').dataset.step === 'src' && !document.getElementById('m-src').value && document.getElementById('m-pin').hidden`)
	b.check()
}

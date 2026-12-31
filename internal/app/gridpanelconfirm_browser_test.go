package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// A keyed Grid panel's take confirm uses the configured lockout and Enter from the panel read. The page's socket is
// stubbed so that no hello comes, as when a proxy refuses the socket or the hello is still on its way.
func TestChromeGridPanelConfirmSettings(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleTrusted
		c.ConfirmLockoutMs, c.ConfirmEnter = 1500, true
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Hall grid","type":"grid","acts":"api","settings":{"mode":"take","levels":[1]}}`)
	waitNamesAndTally(t, a, ana)
	secret := instanceKey(t, a, id, ana, "Hall")

	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": `window.WebSocket = class { static OPEN = 1; readyState = 0; send() {} close() {} };`})
	b.open(srv.URL + "/panels/" + id + "?instance=Hall#key=" + strings.TrimPrefix(secret, keyPrefix))
	b.waitFor("the grid", gridXp(11, simDst)+` !== null && `+gridXp(5, 5)+`.dataset.on?.startsWith('1')`)
	b.eval(gridXp(11, simDst) + `.click()`)
	b.waitFor("staged", gridXp(11, simDst)+`.dataset.s === 'staged'`)
	held := b.eval(`new Promise((done) => {
		const at = performance.now();
		document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true }));
		const wait = () => (document.getElementById('confirm-ok').disabled ? requestAnimationFrame(wait) : done(performance.now() - at));
		wait();
	})`)
	if ms, _ := held.(float64); ms < 1400 {
		t.Errorf("the confirm unlocked after %v ms, want the configured 1500", held)
	}
	if b.eval(`document.getElementById('confirm-prompt').textContent.includes('or Enter')`) != true {
		t.Error("the prompt does not say Enter also confirms")
	}
	gridKey(b, "Enter")
	tallyHas(t, a, ana, simDst, 11)
	b.check()
}

// Another take reaches the open Confirm: Currently changes and the lockout starts again, so the letter answers what it shows.
func TestChromeGridPanelConfirmFollowsTheRouter(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Users[0].Role = config.RoleTrusted
		c.ConfirmLockoutMs, c.ConfirmEnter = 300, true
		c.Routers[0].ProtectDevice = 7
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Hall grid","type":"grid","acts":"api","settings":{"mode":"take","levels":[1]}}`)
	waitNamesAndTally(t, a, ana)
	secret := instanceKey(t, a, id, ana, "Hall")
	b.open(srv.URL + "/panels/" + id + "?instance=Hall#key=" + strings.TrimPrefix(secret, keyPrefix))
	b.waitFor("the grid", gridXp(11, simDst)+` !== null && `+gridXp(5, 5)+`.dataset.on?.startsWith('1')`)
	b.eval(gridXp(11, simDst) + `.click()`)
	b.waitFor("staged", gridXp(11, simDst)+`.dataset.s === 'staged'`)
	gridKey(b, "Enter")
	b.waitFor("unlocked", `!document.getElementById('confirm').hidden && !document.getElementById('confirm-ok').disabled`)
	was := strings.TrimPrefix(b.eval(confirmNow).(string), "Currently")
	b.eval(`(() => {
		window.wasBody = document.getElementById('confirm-body').textContent;
		window.wasTop = document.getElementById('confirm-ok').getBoundingClientRect().top;
		window.relocked = false;
		new MutationObserver(() => { window.relocked ||= document.getElementById('confirm-ok').disabled; })
			.observe(document.getElementById('confirm-ok'), { attributes: true });
	})()`)
	if rec := apiSend(a, "POST", "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":21,"dst":%d,"levels":[1]}]}`, simDst)); rec.Code != 200 {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}
	b.waitFor("the Confirm shows the new source and locks again", `document.getElementById('confirm-body').textContent !== wasBody && relocked`)
	b.waitFor("unlocked again", `!document.getElementById('confirm-ok').disabled`)
	if b.eval(`Math.abs(document.getElementById('confirm-ok').getBoundingClientRect().top - wasTop) < 1`) != true {
		t.Error("Take moved")
	}
	now := strings.TrimPrefix(b.eval(confirmNow).(string), "Currently")
	dst := b.eval(`document.querySelector('#confirm-body .sode-preview__name').textContent`).(string)
	wantChanged(b, "#confirm-body", dst, was, now)
	b.shot("live")
	protect := fmt.Sprintf("/api/v1/protected/%d", simDst)
	if rec := apiSend(a, "POST", protect, ana, `{}`); rec.Code != 200 {
		t.Fatalf("protect: %d %s", rec.Code, rec.Body)
	}
	b.waitFor("a Protect stops the take", `document.getElementById('confirm-body').textContent.includes('Nothing to take') && document.getElementById('confirm-ok').disabled`)
	b.shot("stopped")
	gridKey(b, "Enter")
	if b.eval(`document.getElementById('confirm').hidden`) != false {
		t.Error("Enter closed a Confirm with nothing to take")
	}
	if rec := apiSend(a, "DELETE", protect, ana, ""); rec.Code != 200 {
		t.Fatalf("free: %d %s", rec.Code, rec.Body)
	}
	b.waitFor("the take is back", `!document.getElementById('confirm-ok').disabled`)
	gridKey(b, "Enter")
	tallyHas(t, a, ana, simDst, 11)
	b.check()
}

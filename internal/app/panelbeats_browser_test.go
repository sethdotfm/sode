package app

import "testing"

// Gives the test the keepalive's timer (15 s), and counts the keepalives that go out (posts) and
// the good answers to them (answered).
const holdBeats = `(() => {
	window.beats = []; window.posts = 0; window.answered = 0;
	const timer = window.setInterval;
	window.setInterval = (fn, ms, ...rest) => (ms === 15000 ? (window.beats.push(fn), 0) : timer(fn, ms, ...rest));
	const real = window.fetch;
	window.fetch = (url, init) => {
		if (init?.method !== 'POST' || !String(url).endsWith('/instances')) return real(url, init);
		window.posts++;
		return real(url, init).then((r) => { if (r.ok) window.answered++; return r; });
	};
})();`

// A panel page under the Lock all night has no key. Its keepalives must not wait for the next sign-in and then go out
// together.
func TestChromePanelKeepalivesDoNotWaitUnderTheLock(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": holdBeats})
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Night","rows":1,"cols":1,"cells":[{"r":1,"c":1,"kind":"panelName"}],"settings":{"askInstanceName":false}}`)
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the first keepalive", `posts === 1 && beats.length > 0`)
	b.eval(`beats.at(-1)(); true`)
	// Answered too: Sode refuses one that is still on the way when the Lock lands, since the Lock ends its key.
	b.waitFor("a keepalive goes out while signed in, and is answered", `posts === 2 && answered === 2`)

	b.eval(`import('./core.js').then((m) => { m.emit('localLock'); return true; })`)
	b.waitFor("the page's key is gone", `import('./sessionkey.js').then((m) => m.sessionKey() === '')`)
	b.eval(`for (let i = 0; i < 40; i++) beats.at(-1)(); true`)
	signInOnPad(b)
	b.waitFor("signed in again", `import('./sessionkey.js').then((m) => m.sessionKey() !== '')`)
	b.eval(`new Promise((ok) => setTimeout(() => ok(true), 1000))`)
	if n := b.eval(`posts`); n != 2.0 {
		t.Errorf("%v keepalives went out at the sign-in", n.(float64)-2)
	}
	b.eval(`beats.at(-1)(); true`)
	b.waitFor("the next keepalive goes out", `posts === 3 && answered === 3`)
	b.check()
}

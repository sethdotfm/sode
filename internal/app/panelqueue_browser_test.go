package app

import (
	"fmt"
	"testing"
	"time"
)

// Holds a take while window.hold is a promise. window.answer, when set, answers a take in place of Sode. window.sent
// has the sources of each take. The small reads of a poll wait while window.holdReads is a promise, and window.readAt
// is when the first one did.
const holdTakes = `(() => {
	window.sent = []; window.hold = null; window.answer = null;
	window.holdReads = null; window.readAt = 0;
	const real = window.fetch;
	window.fetch = async (url, init) => {
		if (window.holdReads && /api\/v1\/(status|protected|tally)/.test(String(url))) {
			window.readAt ||= performance.now();
			await window.holdReads;
		}
		if (init?.method !== 'POST' || !String(url).endsWith('api/v1/takes')) return real(url, init);
		window.sent.push(JSON.parse(init.body).routes.map((r) => r.src).join());
		if (window.hold) await window.hold;
		return window.answer ? window.answer() : real(url, init);
	};
})();`

// Instant mode with a slow answer: a press while the take is out goes after a good answer and never after a refusal.
func TestChromePanelInstantPressWhileTakeIsOut(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": holdTakes})
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Instant","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"source","n":%d},{"r":1,"c":4,"kind":"clear"}],
		"settings":{"mode":"instant","askInstanceName":false}}`, simDst, simSrc, simSrc+1))
	// The pulse of a pending cell never ends here, and pressHoldsStill waits for motion to end.
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]any{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.eval(`window.cell = (kind, i = 0) => document.querySelectorAll('.sode-panel__cell--' + kind)[i];
		window.holdOn = () => (window.hold = new Promise((ok) => (window.release = () => { window.hold = null; ok(); }))); true`)
	b.waitFor("the tally", `cell('destination')?.textContent.includes('DSM1') && !cell('source').disabled && cell('destination').querySelectorAll('small')[0]?.textContent.length > 0`)

	// The Lock fades out over the page and takes a real press until then.
	b.waitFor("the Lock is gone from over the cells", `(() => { const r = cell('source', 1).getBoundingClientRect(); return document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)?.closest('.sode-panel__cell') === cell('source', 1); })()`)

	b.eval(`holdOn(); cell('destination').click(); cell('source').click(); true`)
	b.waitFor("the first take is out", `sent.length === 1`)
	b.pressHoldsStill("Buttons panel, a press while a take is out", "main", ".sode-panel__cell--source ~ .sode-panel__cell--source", `cell('source', 1).dataset.s === 'pending'`)
	if n := b.eval(`sent.length`); n != 1.0 {
		t.Fatalf("%v takes went out before the first answer", n)
	}
	b.shot("queued")
	b.eval(`release(); true`)
	b.waitFor("the waiting press goes after the answer", fmt.Sprintf(`sent.join(' ') === '%d %d'`, simSrc, simSrc+1))
	b.waitFor("its source is current", `cell('source', 1).dataset.s === 'current' && !document.querySelector('[data-state="next"], [data-state="sending"]')`)
	tallyHas(t, a, ana, simDst, simSrc+1)

	b.eval(`holdOn(); sent.length = 0; window.answer = () => new Response(JSON.stringify({ error: { code: 'locked', message: 'DSM1 is locked' } }), { status: 409 });
		cell('source').click(); cell('source', 1).click(); true`)
	b.waitFor("the press waits", `cell('source', 1).dataset.s === 'pending'`)
	b.eval(`release(); true`)
	b.waitFor("a refusal ends it, and the page says so", `document.getElementById('panel-status').textContent === 'DSM1 is locked. The last press was not sent.'`)
	b.shot("not-sent")
	b.eval(`new Promise((ok) => setTimeout(() => ok(true), 1500))`)
	if got := b.eval(`sent.join(' ')`); got != fmt.Sprint(simSrc) {
		t.Errorf("sent %v after a refusal, want only %d", got, simSrc)
	}
	tallyHas(t, a, ana, simDst, simSrc+1)
	b.check()
}

// Sode hangs while a take is out. The press that waits does not go when the take's answer comes before the poll's, and
// not after the cover showed.
func TestChromePanelQueuedPressEndsWhenSodeHangs(t *testing.T) {
	b := startBrowser(t)
	b.patience = 20 * time.Second
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": holdTakes})
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Instant","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"source","n":%d}],
		"settings":{"mode":"instant","askInstanceName":false}}`, simDst, simSrc, simSrc+1))
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.eval(`window.cell = (kind, i = 0) => document.querySelectorAll('.sode-panel__cell--' + kind)[i];
		window.hang = () => {
			sent.length = 0; readAt = 0;
			window.hold = new Promise((ok) => (window.release = () => { window.hold = null; ok(); }));
			window.holdReads = new Promise((ok) => (window.releaseReads = () => { window.holdReads = null; ok(); }));
		}; true`)
	b.waitFor("the tally", `cell('destination')?.textContent.includes('DSM1') && !cell('source').disabled && cell('destination').querySelectorAll('small')[0]?.textContent.length > 0`)
	b.eval(`cell('destination').click(); true`)
	unsent := `document.getElementById('panel-status').textContent.includes('The last press was not sent.')`
	// The queue is young at each check, so its own 5 s never ends it.
	press := func(first, second int) {
		t.Helper()
		b.eval(fmt.Sprintf(`hang(); cell('source', %d).click(); true`, first))
		b.waitFor("a poll has no answer for over 2 s", `readAt > 0 && performance.now() - readAt > 2300`)
		b.eval(fmt.Sprintf(`cell('source', %d).click(); true`, second))
		b.waitFor("the press waits", fmt.Sprintf(`cell('source', %d).dataset.s === 'pending'`, second))
	}
	stays := func(what string, src int) {
		t.Helper()
		b.eval(`new Promise((ok) => setTimeout(() => ok(true), 2500))`)
		if got := b.eval(`sent.join(' ')`); got != fmt.Sprint(src) {
			t.Errorf("%s: sent %v, want only %d", what, got, src)
		}
		tallyHas(t, a, ana, simDst, src)
	}

	press(0, 1)
	b.eval(`release(); true`)
	b.waitFor("the answer ends the queue, since the poll is late", unsent+` && document.getElementById('panel-offline').hidden`)
	b.eval(`releaseReads(); true`)
	stays("a late poll", simSrc)

	press(1, 0)
	b.waitFor("the cover ends the queue, with its note", `!document.getElementById('panel-offline').hidden && `+unsent)
	b.shot("cover")
	b.eval(`release(); releaseReads(); true`)
	b.waitFor("the cover goes", `document.getElementById('panel-offline').hidden`)
	stays("the cover", simSrc+1)
	b.check()
}

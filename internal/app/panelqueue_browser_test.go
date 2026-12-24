package app

import (
	"fmt"
	"testing"
)

// Holds a take while window.hold is a promise. window.answer, when set, answers a take in place of Sode. window.sent
// has the sources of each take.
const holdTakes = `(() => {
	window.sent = []; window.hold = null; window.answer = null;
	const real = window.fetch;
	window.fetch = async (url, init) => {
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
	b.waitFor("its source is current", `cell('source', 1).dataset.s === 'current' && !document.querySelector('.sode-panel__staged')`)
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

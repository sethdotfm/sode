package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// phoneView is a phone screen, a Scale and the height that the keyboard leaves.
type phoneView struct {
	w, h, kbd int
	scale     string
	matches   int // whole matches in view while the person types
}

// The audit's three hard screens and the usual one. The keyboard takes 40% of the height.
var phoneViews = []phoneView{
	{320, 568, 341, "150", 2},
	{360, 640, 384, "130", 3},
	{390, 844, 506, "150", 4},
	{390, 844, 506, "100", 5},
}

func (v phoneView) String() string { return fmt.Sprintf("%dx%d at Scale %s", v.w, v.h, v.scale) }

func (b *tab) phoneSize(w, h int) {
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w, "height": h, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
}

func (b *tab) phoneTap(sel string) {
	b.t.Helper()
	b.eval(fmt.Sprintf(`document.querySelector(%q).scrollIntoView({ block: 'nearest', behavior: 'instant' }); true`, sel))
	b.stillBoxes(sel)
	x, y := touchAt(b, fmt.Sprintf(`document.querySelector(%q)`, sel))
	b.phoneTapAt(x, y)
}

func (b *tab) phoneTapAt(x, y float64) {
	b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchStart", "touchPoints": []map[string]any{{"x": x, "y": y}}})
	b.call("Input.dispatchTouchEvent", map[string]any{"type": "touchEnd", "touchPoints": []map[string]any{}})
}

// phoneOpen shows the main page at v with the keyboard down.
func (b *tab) phoneOpen(v phoneView, url string) {
	b.t.Helper()
	b.phoneSize(v.w, v.h)
	b.open(url + "/")
	b.waitFor("the phone layout", `document.documentElement.dataset.blLayout === 'phone' && document.documentElement.dataset.conn === 'up' && document.fonts.status === 'loaded'`)
	b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); return true; })`, v.scale))
	b.waitFor("Scale "+v.scale, fmt.Sprintf(`document.documentElement.dataset.scale === '%s'`, v.scale))
}

// phoneType puts the focus in the field of step with a tap, brings the keyboard up and types.
func (b *tab) phoneType(v phoneView, step, text string) {
	b.t.Helper()
	b.waitFor("the "+step+" step", fmt.Sprintf(`document.getElementById('m-%s').offsetParent !== null`, step))
	b.phoneTap("#m-" + step)
	b.waitFor("focus in the field", fmt.Sprintf(`document.activeElement === document.getElementById('m-%s') && document.getElementById('mobile-view').classList.contains('sode-m--typing')`, step))
	b.phoneSize(v.w, v.kbd)
	if text != "" {
		b.call("Input.insertText", map[string]any{"text": text})
	}
}

// phoneInView: each control is whole in the window, and a tap at its centre finds it.
func phoneInView(sels ...string) string {
	js := `(() => { const bad = []; for (const s of [`
	for _, s := range sels {
		js += fmt.Sprintf("%q,", s)
	}
	return js + `]) {
		const e = document.querySelector(s), r = e?.getBoundingClientRect();
		if (!r || !r.width) { bad.push(s + ' is not shown'); continue; }
		const at = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
		if (r.left < -0.5 || r.top < -0.5 || r.right > innerWidth + 0.5 || r.bottom > innerHeight + 0.5) bad.push(s + ' is cut: ' + [r.left, r.top, r.right, r.bottom].map(Math.round) + ' in ' + innerWidth + 'x' + innerHeight);
		else if (!e.contains(at) && !at?.contains(e)) bad.push(s + ' is under ' + (at?.id || at?.className));
	} return bad.join('; '); })()`
}

// phoneMatches counts the matches that show whole in the match list and in the window.
const phoneMatches = `(() => {
	const box = document.getElementById('m-matches').getBoundingClientRect();
	return [...document.querySelectorAll('#m-matches [role="option"]')].filter((n) => { const r = n.getBoundingClientRect(); return r.height > 0 && r.top >= Math.max(0, box.top) - 0.5 && r.bottom <= Math.min(innerHeight, box.bottom) + 0.5; }).length;
})()`

// phoneTake makes one take through the sheet, so Last and Next hold it.
func (b *tab) phoneTake() {
	b.t.Helper()
	phonePick(b)
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the sheet, past its lockout", `!document.getElementById('m-sheet').hidden && !document.getElementById('m-slide').classList.contains('sode__slide--locked')`)
	b.eval(`document.getElementById('m-slide-handle').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true })); true`)
	b.waitFor("the take in History", `document.getElementById('m-sheet').hidden && !!document.querySelector('#m-last-chip:enabled') && !!document.querySelector('#m-recent-list li')`)
}

func phoneApp(t *testing.T, edit ...func(*config.Config)) (*tab, *App, string) {
	t.Helper()
	b := startBrowser(t)
	a := simApp(t, startSim(t), edit...)
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	return b, a, srv.URL
}

// With the keyboard up, the field, Next and Cancel are whole and matches show. The two links stay in words.
func TestChromePhoneTypingFits(t *testing.T) {
	b, _, url := phoneApp(t)
	b.phoneOpen(phoneViews[3], url)
	b.phoneTake()
	for _, v := range phoneViews {
		b.phoneOpen(v, url)
		b.waitFor("Last", `!!document.querySelector('#m-last-chip:enabled')`)
		b.phoneType(v, "src", "CAM")
		b.waitFor("the matches", `document.querySelectorAll('#m-matches [role="option"]').length > 5`)
		b.stillBoxes("#m-go")
		b.shot("typing-" + v.scale + fmt.Sprint(v.w))
		if bad := b.eval(phoneInView("#m-src", "#m-go", "#m-cancel", "#m-add", "#m-save", "#m-last-chip", "#m-next-chip")).(string); bad != "" {
			t.Errorf("%s: %s", v, bad)
		}
		if n := int(b.eval(phoneMatches).(float64)); n < v.matches {
			t.Errorf("%s: %d whole matches in view, want %d or more", v, n, v.matches)
		}
		if got := b.eval(`document.querySelector('.sode-m__head').innerText.replace(/\s+/g, ' ').trim()`).(string); got != "Server Router" {
			t.Errorf("%s: the header says %q while a field has the focus", v, got)
		}
	}
	b.check()
}

var _ = swp08.KindProtect

package app

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

const reviewRoutes = 24

// tieReviewApp has two routers and 24 tie lines from A to B. Preset Far stores one tie line for each of 24 routes.
func tieReviewApp(t *testing.T, sims ...string) (*tab, *App, string, string, []string) {
	t.Helper()
	b := startBrowser(t)
	for len(sims) < 2 {
		sims = append(sims, startSim(t))
	}
	a := simRoutersApp(t, sims)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "DSM1")
	lifeCommit(t, a, func(c *config.Config) {
		far := config.Preset{ID: "far", Name: "Far"}
		for i := range reviewRoutes {
			id := fmt.Sprintf("aaaaaaaaaaaaaa%02d", i+1)
			c.TieLines = append(c.TieLines, config.TieLine{ID: id, Name: fmt.Sprintf("TIE %d", i+1), From: config.Ref{Router: uids[0], N: 30 + i}, To: config.Ref{Router: uids[1], N: 40 + i}})
			far.Items = append(far.Items, config.PresetItem{Src: config.Ref{Router: uids[0], N: i + 1}, Dsts: []config.Ref{{Router: uids[1], N: i}}, Ties: []string{id}})
		}
		c.Presets = []config.Preset{far}
	})
	return b, a, srv.URL, ana, uids
}

// reviewSpot gives the middle of the box of sel.
func reviewSpot(b *tab, sel string) (float64, float64) {
	b.t.Helper()
	r := b.eval(`(() => { const r = document.querySelector('` + sel + `').getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`).([]any)
	return r[0].(float64), r[1].(float64)
}

const (
	reviewPicker  = `document.getElementById('tiepick')?.hidden === false && !document.getElementById('tiepick-take').disabled`
	reviewConfirm = `document.getElementById('tieconfirm')?.hidden === false`
	reviewChosen  = `document.querySelector('.sode-tiepick__choice[aria-selected="true"]')?.dataset.tie || ''`
)

// twice presses Review and then Back two times in one place, delay apart. The second press must do nothing.
func (b *tab) twice(what string, a *App, press func(x, y float64)) {
	b.t.Helper()
	// past waits longer than each lockout.
	past := func() { b.eval(`new Promise((r) => setTimeout(() => r(true), 700))`) }
	for _, ms := range []int{100, 450, 900} {
		b.waitFor("the picker", reviewPicker)
		x, y := reviewSpot(b, "#tiepick-take")
		press(x, y)
		time.Sleep(time.Duration(ms) * time.Millisecond)
		press(x, y)
		past()
		if es, _ := a.hist.Page(-1, 1); len(es) > 0 {
			b.t.Fatalf("%s: a second press after %d ms sent the take", what, ms)
		}
		if b.eval(reviewConfirm) != true {
			b.t.Fatalf("%s: a second press after %d ms closed the tie confirm", what, ms)
		}
		x, y = reviewSpot(b, "#tieconfirm-back")
		was := ""
		press(x, y)
		b.waitFor("the picker again", `document.getElementById('tiepick').hidden === false`)
		was = evalText(b, reviewChosen)
		time.Sleep(time.Duration(ms) * time.Millisecond)
		press(x, y)
		past()
		if b.eval(reviewConfirm) == true {
			b.t.Fatalf("%s: a second press on Back after %d ms pressed Review", what, ms)
		}
		if b.eval(`document.getElementById('tiepick').hidden`) == true {
			b.t.Fatalf("%s: a second press on Back after %d ms closed the picker", what, ms)
		}
		if now := evalText(b, reviewChosen); now != was {
			b.t.Fatalf("%s: a second press on Back after %d ms chose %s, not %s", what, ms, now, was)
		}
	}
}

// On a phone, a second tap where Review was meets no Take: the tie confirm has the slider.
func TestChromePhoneTieSecondTap(t *testing.T) {
	b, a, url, _, _ := tieReviewApp(t)
	for _, n := range []int{1, reviewRoutes} {
		stillPage{tab: b, url: url}.home(true)
		var dsts []string
		for i := range n {
			dsts = append(dsts, fmt.Sprintf("B%d", i+1))
		}
		b.phoneDialogType("src", "A12")
		b.phoneDialogType("dst", dsts...)
		b.eval(`document.getElementById('m-go').click(); true`)
		for _, v := range []phoneDialogView{phoneDialogViews[0], phoneDialogViews[5]} {
			b.waitFor("the picker", reviewPicker)
			b.phoneDialogSize(v)
			b.twice(fmt.Sprintf("%d routes at %s", n, v), a, b.phoneTapAt)
			b.waitFor("the picker", reviewPicker)
			b.eval(`document.getElementById('tiepick-take').click(); true`)
			b.waitFor("the tie confirm", reviewConfirm)
			b.shot(fmt.Sprintf("plan-%d-%s", n, v))
			t.Logf("%d routes at %s: %v px", n, v, b.eval(`document.querySelector('.sode-tieconfirm__body').scrollHeight`))
			b.eval(`document.getElementById('tieconfirm-back').click(); true`)
		}
	}
	// The slider sends: a short slide does nothing, a full one takes.
	b.waitFor("the picker", reviewPicker)
	b.eval(`document.getElementById('tiepick-take').click(); true`)
	b.waitFor("the slider unlocks", reviewConfirm+` && !document.getElementById('tieconfirm-slide').classList.contains('sode__slide--locked')`)
	b.shot("slider")
	x, y := reviewSpot(b, "#tieconfirm-handle")
	b.touchDrag(x, y, x+80, y)
	if b.eval(reviewConfirm) != true {
		t.Fatal("a short slide sent the take")
	}
	b.stillBoxes("#tieconfirm-handle")
	b.touchDrag(x, y, 319, y)
	b.waitFor("the take is in History", `!!document.querySelector('#m-recent-list li') && document.getElementById('tieconfirm').hidden`)
	b.check()
}

// On the desktop, the Take of the Confirm lies on no part of a button that opened it, and a second click does nothing.
func TestChromeTieSecondClick(t *testing.T) {
	b, a, url, _, _ := tieReviewApp(t)
	click := func(x, y float64) {
		for _, kind := range []string{"mousePressed", "mouseReleased"} {
			b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y, "button": "left", "clickCount": 1})
		}
	}
	for _, n := range []int{1, reviewRoutes} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
		b.open(url + "/")
		b.waitFor("Source box", `!!document.getElementById('src')`)
		b.waitFor("the source", `(() => { const t = document.getElementById('src'); t.focus(); t.value = 'A12'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('src-opt-0'); })()`)
		b.eval(`document.getElementById('src').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
		for i := range n {
			b.waitFor("a destination", fmt.Sprintf(`(() => { const t = document.getElementById('dst'); t.focus(); t.value = 'B%d'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('dst-opt-0'); })()`, i+1))
			b.eval(`document.getElementById('dst-add').click(); true`)
			b.waitFor("the destination is added", fmt.Sprintf(`document.querySelectorAll('#dst-chips .sode__dst-chip').length === %d`, i+1))
		}
		b.eval(`document.getElementById('patch').click(); true`)
		for _, v := range []struct{ w, h, scale int }{{1440, 900, 100}, {1280, 713, 100}, {1440, 900, 150}, {1280, 713, 150}, {1024, 768, 130}, {844, 390, 100}} {
			what := fmt.Sprintf("%d routes at %dx%d-%d", n, v.w, v.h, v.scale)
			b.waitFor("the picker", reviewPicker)
			b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": v.w, "height": v.h, "deviceScaleFactor": 1, "mobile": false})
			b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%d'); return new Promise((r) => setTimeout(() => r(true), 300)); })`, v.scale))
			b.eval(`window.wasAt = ['take', 'clear'].map((id) => document.getElementById('tiepick-' + id).getBoundingClientRect()).filter((r) => r.width); true`)
			b.eval(`document.getElementById('tiepick-take').click(); true`)
			b.waitFor("the tie confirm", reviewConfirm)
			b.shot(what)
			if b.eval(`(() => { const t = document.getElementById('tieconfirm-take').getBoundingClientRect(); return wasAt.some((r) => t.left < r.right && r.left < t.right && t.top < r.bottom && r.top < t.bottom); })()`) == true {
				t.Errorf("%s: Take lies on the place of Review or Clear", what)
			}
			if bad := evalText(b, `['back', 'cancel', 'take'].filter((id) => { const r = document.getElementById('tieconfirm-' + id).getBoundingClientRect(); return r.left < 0 || r.right > innerWidth || r.bottom > innerHeight; }).join(' ')`); bad != "" {
				t.Errorf("%s: out of view: %s", what, bad)
			}
			if v.h > 700 && v.scale == 100 && b.eval(`document.querySelector('.sode-tieconfirm__affected').getBoundingClientRect().bottom <= document.querySelector('.sode-tieconfirm__body').getBoundingClientRect().bottom`) != true {
				t.Errorf("%s: the Affected destinations are under the fold", what)
			}
			b.eval(`document.getElementById('tieconfirm-back').click(); true`)
			b.twice(what, a, click)
		}
	}
	// With a plain route in the take, the take Confirm comes after the picker. Its Take is not where Next was.
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', '100'); return true; })`)
	b.open(url + "/")
	b.waitFor("the source", `(() => { const t = document.getElementById('src'); if (!t) return false; t.focus(); t.value = 'A12'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('src-opt-0'); })()`)
	b.eval(`document.getElementById('src').dispatchEvent(new KeyboardEvent('keydown', {key: 'Tab', code: 'Tab', bubbles: true, cancelable: true})); true`)
	for i, d := range []string{"B1", "A2"} {
		b.waitFor("a destination", `(() => { const t = document.getElementById('dst'); t.focus(); t.value = '`+d+`'; t.dispatchEvent(new Event('input', {bubbles: true})); return !!document.getElementById('dst-opt-0'); })()`)
		b.eval(`document.getElementById('dst-add').click(); true`)
		b.waitFor("the destination is added", fmt.Sprintf(`document.querySelectorAll('#dst-chips .sode__dst-chip').length === %d`, i+1))
	}
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the picker", reviewPicker)
	x, y := reviewSpot(b, "#tiepick-take")
	b.eval(`window.wasAt = document.getElementById('tiepick-take').getBoundingClientRect(); true`)
	click(x, y)
	b.waitFor("the take Confirm", `!document.getElementById('confirm').hidden`)
	b.shot("mixed")
	if b.eval(`(() => { const t = document.getElementById('confirm-ok').getBoundingClientRect(), r = wasAt; return t.width > 0 && !(t.left < r.right && r.left < t.right && t.top < r.bottom && r.top < t.bottom); })()`) != true {
		t.Error("Take of the take Confirm lies on the place of Next")
	}
	b.eval(`new Promise((r) => setTimeout(() => r(true), 700))`)
	click(x, y)
	if es, _ := a.hist.Page(-1, 1); len(es) > 0 {
		t.Error("a second click on Next sent the take")
	}
	b.check()
}

// A preset whose stored tie lines can all be used goes to the Confirm at once. It names each tie line and what else
// changes. A tie line that cannot be used as it is, or that a panel Reserved, gets the one question of its route.
func TestChromePresetStoredTies(t *testing.T) {
	b, a, url, ana, uids := tieReviewApp(t)
	// Of the destinations of B that no route names, only 60 shows a tie line, TIE 3. So a take on TIE 3 changes it.
	var routes []string
	for i := range reviewRoutes {
		src := 5
		if i == 20 {
			src = 42
		}
		routes = append(routes, fmt.Sprintf(`{"src":{"router":%q,"n":%d},"dst":{"router":%q,"n":%d}}`, uids[1], src, uids[1], 40+i))
	}
	body := `{"routes":[` + strings.Join(routes, ",") + `]}`
	if rec := apiPost(a, "/api/v1/takes", ana, body, nil); rec.Code != http.StatusOK {
		t.Fatalf("route: %d %s", rec.Code, rec.Body)
	}
	routerTallyHas(t, a, ana, uids[1], 60, 42)
	fire := func(phone bool) {
		stillPage{tab: b, url: url}.home(phone)
		b.waitFor("the preset", `[...document.querySelectorAll('[data-presets] .sode__set')].some((c) => c.offsetParent && c.textContent.includes('Far'))`)
		b.eval(`[...document.querySelectorAll('[data-presets] .sode__set')].find((c) => c.offsetParent && c.textContent.includes('Far')).click(); true`)
	}
	const body2 = `document.querySelector('.sode-tieconfirm__body')`
	for _, phone := range []bool{false, true} {
		fire(phone)
		b.waitFor("the Confirm at once", reviewConfirm+` && !(document.getElementById('tiepick')?.hidden === false)`)
		if bad := evalText(b, `(() => {
			const t = `+body2+`.textContent.replace(/\s+/g, ' '), bad = [];
			for (let i = 1; i <= 24; i++) if (i !== 13 && !new RegExp('TIE ' + i + '(?!\\d)').test(t)) bad.push('TIE ' + i + ' is not named');
			if (!t.includes('Affected destinations: 1')) bad.push('the Affected destination of TIE 3 is not in the words');
			const h = `+body2+`.scrollHeight, table = document.querySelector('#tieconfirm .sode-preview__scroll').scrollHeight;
			window.sizes = h + ' px, table ' + table + ' px';
			if (h > `+map[bool]string{false: "1400", true: "2700"}[phone]+`) bad.push('the plan is ' + h + ' px high');
			return bad.join(', ');
		})()`); bad != "" {
			t.Errorf("phone %v: %s", phone, bad)
		}
		t.Logf("phone %v: %s", phone, evalText(b, `window.sizes`))
		b.shot(fmt.Sprintf("preset-phone-%v", phone))
		b.eval(body2 + `.scrollTop = 1e6; true`)
		b.shot(fmt.Sprintf("preset-end-phone-%v", phone))
		if phone {
			// The smallest phone at the largest Scale cuts no count and keeps the two buttons side by side.
			b.phoneDialogSize(phoneDialogViews[5])
			b.eval(body2 + `.scrollTop = 0; true`)
			b.stillBoxes("#tieconfirm-dialog")
			b.shot("preset-small")
			if bad := evalText(b, `(() => {
				const n = document.querySelector('.sode-tieconfirm__affected'), y = (id) => Math.round(document.getElementById(id).getBoundingClientRect().top), bad = [];
				if (n.scrollWidth > n.clientWidth + 1) bad.push('the count of Affected destinations is cut');
				if (y('tieconfirm-back') !== y('tieconfirm-cancel')) bad.push('Cancel is under Tie lines');
				if (`+body2+`.scrollWidth > `+body2+`.clientWidth + 1) bad.push('the plan scrolls sideways');
				return bad.join(', ');
			})()`); bad != "" {
				t.Error(bad)
			}
		}
		// The person can still choose other tie lines for this take.
		b.eval(`document.getElementById('tieconfirm-back').click(); true`)
		b.waitFor("the picker", reviewPicker)
	}

	// TIE 5 is Protected: only its route gets a question.
	holdLevel(a, uids[0], 34, 1, true)
	fire(false)
	b.waitFor("the question of TIE 5 only", `document.getElementById('tiepick')?.hidden === false && document.getElementById('tiepick').textContent.includes('for B.5') && document.querySelector('.sode-tiepick__stored').textContent.includes('is Protected') && document.getElementById('tiepick-take').disabled`)
	b.eval(`document.getElementById('tiepick-clear').click(); true`)
	b.waitFor("the Confirm of the other routes", reviewConfirm+` && document.querySelectorAll('#tieconfirm .sode-preview tbody tr').length === 23`)
	b.tieConfirm()
	routerTallyHas(t, a, ana, uids[1], 23, 63)
	b.check()
}

// A lost router of a tie line turns the slider off, and the first line says why. Router A has no destination of the take.
func TestChromeTieConfirmLostRouter(t *testing.T) {
	sim, stop := startSimStoppable(t)
	b, _, url, _, _ := tieReviewApp(t, sim)
	stillPage{tab: b, url: url}.home(true)
	b.waitFor("the preset", `[...document.querySelectorAll('[data-presets] .sode__set')].some((c) => c.offsetParent && c.textContent.includes('Far'))`)
	b.eval(`[...document.querySelectorAll('[data-presets] .sode__set')].find((c) => c.offsetParent && c.textContent.includes('Far')).click(); true`)
	const locked = `document.getElementById('tieconfirm-slide').classList.contains('sode__slide--locked')`
	b.waitFor("the slider unlocks", reviewConfirm+` && !`+locked)
	stop()
	b.waitFor("the slider is off with the reason", locked+` && document.querySelector('.sode-tieconfirm__body').innerText.startsWith('Sode is not connected to Router A')`)
	b.shot("lost")
	b.eval(`new Promise((r) => setTimeout(() => r(true), 900))`)
	if b.eval(locked) != true {
		t.Error("the slider came on again")
	}
	b.check()
}

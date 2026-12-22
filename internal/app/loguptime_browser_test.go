package app

import (
	"fmt"
	"math"
	"regexp"
	"testing"
)

func regexpMatch(pattern, s string) bool {
	ok, _ := regexp.MatchString(pattern, s)
	return ok
}

const (
	firstStrip = `document.getElementById('log-uptime-bars')`
	stripBars  = `[...document.getElementById('log-uptime-bars').querySelectorAll('.sode-up__bar')]`
	focusedBar = stripBars + `.indexOf(document.activeElement)`
)

// Each uptime strip is one Tab stop with the arrow keys inside it, and every bar has a name. The picked bar keeps its
// color and No data bars show. The words around the strip name one thing one way, and a bar's tip stays inside the strip.
// The record is new, so the strip picks 1 hour by itself. Its summary says how much time has a record. A time axis
// ends at now. A warn or error bar is filled higher than an ok or No data bar, so color is not the only cue.
func TestChromeLogUptimeStrip(t *testing.T) {
	b := logTablePage(t, mouseFlags...)
	b.waitFor("both strips", `document.querySelectorAll('.sode-up__bars[data-router]').length === 2 && [...document.querySelectorAll('.sode-up__bars[data-router]')].every((s) => s.childElementCount > 0)`)
	b.waitFor("the strip picks 1 hour, which the new record fills", `[...document.querySelectorAll('#log-uptime-presets [aria-pressed="true"]')].map((x) => x.textContent).join() === '1 hour'
		&& document.querySelectorAll('.sode-up__bars[data-router]').length === 2 && [...document.querySelectorAll('.sode-up__bars[data-router]')].every((s) => /^Router .*uptime, 1 hour: Recorded .+ of 1 h\. /.test(s.getAttribute('aria-label')))`)
	if bad := b.eval(`(() => {
		const out = [];
		for (const s of document.querySelectorAll('.sode-up__bars[data-router]')) {
			const axis = s.nextElementSibling;
			if (!axis?.matches('.sode-up__axis') || axis.children.length !== 3 || axis.children[2].textContent !== 'now' || axis.getAttribute('aria-hidden') !== 'true') out.push('no axis to now under ' + s.dataset.router);
		}
		// Each bar box is full height (its tip and target stay put); ok and No data paint only the lower part.
		const look = (c) => { const k = document.createElement('span'); k.className = 'sode-up__bar sode-up__bar--' + c; document.getElementById('log-uptime-bars').append(k); const s = getComputedStyle(k), v = [k.getBoundingClientRect().height, s.backgroundImage]; k.remove(); return v; };
		const [err, warn, ok, none] = ['error', 'warn', 'ok', 'none'].map(look);
		if (new Set([err[0], warn[0], ok[0], none[0]]).size !== 1) out.push('bar boxes not one height');
		if (err[1] !== 'none' || warn[1] !== 'none' || !/gradient.* 55%/.test(ok[1]) || !/gradient.* 55%/.test(none[1])) out.push('fills error ' + err[1] + ', warn ' + warn[1] + ', ok ' + ok[1] + ', none ' + none[1]);
		return out.join('; ');
	})()`).(string); bad != "" {
		t.Error(bad)
	}

	// Every bar has a name: its tip text.
	if bad := b.eval(`[...document.querySelectorAll('.sode-up__bars button')].filter((x) => !x.getAttribute('aria-label') || x.getAttribute('aria-label') !== x.dataset.sodeTip).length`).(float64); bad != 0 {
		t.Errorf("%v bars with no name", bad)
	}

	// Tab from the last range chip to the first Show chip: one stop for each strip.
	b.eval(`[...document.querySelectorAll('#log-uptime-presets button')].at(-1).focus(); true`)
	stops, strips := 0, map[string]bool{}
	for i := 0; i < 600; i++ {
		realKey(b, "Tab", "Tab", 9)
		at := b.eval(`(() => { const a = document.activeElement; return a.closest('#log-kinds') ? 'show' : a.classList.contains('sode-up__bar') ? 'bar ' + a.closest('.sode-up__bars').dataset.router : 'other ' + a.outerHTML.slice(0, 60); })()`).(string)
		if at == "show" {
			break
		}
		if at[:3] != "bar" {
			t.Fatalf("Tab stop %d is %s", i+1, at)
		}
		stops++
		strips[at] = true
	}
	if stops != 2 || len(strips) != 2 {
		t.Errorf("%d Tab stops on %d strips between the range chips and Show, want 2 on 2", stops, len(strips))
	}

	// The stop is the newest bar; the arrows, Home and End move in the strip and take the Tab stop with them.
	b.eval(`[...document.querySelectorAll('#log-uptime-presets button')].at(-1).focus(); true`)
	realKey(b, "Tab", "Tab", 9)
	n := int(b.eval(stripBars + `.length`).(float64))
	if got := int(b.eval(focusedBar).(float64)); got != n-1 {
		t.Errorf("Tab lands on bar %d of %d, want the newest", got, n)
	}
	moves := []struct {
		key, code string
		vk, want  int
	}{{"ArrowLeft", "ArrowLeft", 37, n - 2}, {"Home", "Home", 36, 0}, {"ArrowLeft", "ArrowLeft", 37, 0}, {"ArrowRight", "ArrowRight", 39, 1}, {"End", "End", 35, n - 1}}
	for _, m := range moves {
		realKey(b, m.key, m.code, m.vk)
		if got := int(b.eval(focusedBar).(float64)); got != m.want {
			t.Errorf("%s: focus on bar %d, want %d", m.key, got, m.want)
		}
		if got := b.eval(stripBars + `.filter((x) => x.tabIndex === 0).map((x) => ` + stripBars + `.indexOf(x)).join()`).(string); got != fmt.Sprint(m.want) {
			t.Errorf("%s: Tab stop on bars %q, want %d", m.key, got, m.want)
		}
	}

	// A refresh replaces the bars, and the focus and the Tab stop stay on the bar in the same place.
	realKey(b, "Home", "Home", 36)
	realKey(b, "ArrowRight", "ArrowRight", 39)
	b.eval(`window.oldBar = document.activeElement; document.getElementById('log-from').dispatchEvent(new Event('change')); true`)
	b.waitFor("the bars replaced, the focus on bar 1 of the new bars", `!window.oldBar.isConnected && `+focusedBar+` === 1 && `+stripBars+`.filter((x) => x.tabIndex === 0).length === 1 && `+stripBars+`[1].tabIndex === 0`)
	realKey(b, "End", "End", 35)

	if bad := b.eval(`(() => {
		const bs = ` + stripBars + `, n = bs.length;
		return bs.map((x) => (x.dataset.sodeTipPos || '').split(' ')).filter((p, i) => !p.includes('top') || p.includes('start') !== (i < n / 3) || p.includes('end') !== (i >= n - n / 3)).length;
	})()`).(float64); bad != 0 {
		t.Errorf("%v bars with the wrong tip side", bad)
	}
	b.eval(`document.activeElement.blur(); true`)
	for _, at := range []string{"0", "n - 1"} {
		r := b.eval(`(() => { const bs = ` + stripBars + `, n = bs.length, r = bs[` + at + `].getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`).([]any)
		b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": r[0], "y": r[1]})
		b.waitFor("the bar's tip", `!document.querySelector('.sode__tip').hidden`)
		if bad := b.eval(`(() => {
			const tip = document.querySelector('.sode__tip').getBoundingClientRect(), s = ` + firstStrip + `.getBoundingClientRect();
			const out = [];
			if (tip.left < s.left - 0.5 || tip.right > s.right + 0.5) out.push('x ' + tip.left.toFixed(1) + ' to ' + tip.right.toFixed(1) + ', strip ' + s.left.toFixed(1) + ' to ' + s.right.toFixed(1));
			if (tip.bottom > s.top + 0.5) out.push('tip bottom ' + tip.bottom.toFixed(1) + ' under the strip top ' + s.top.toFixed(1));
			return out.join('; ');
		})()`).(string); bad != "" {
			t.Errorf("bar %s tip: %s", at, bad)
		}
		if at == "n - 1" {
			b.shot("tip")
		}
	}
	if tip := b.eval(stripBars + `.at(-1).dataset.sodeTip`).(string); !regexpMatch(`^\d{4}-\d\d-\d\d \d\d:\d\d to \d\d:\d\d: `, tip) {
		t.Errorf("newest bar tip %q, want the date once and to", tip)
	}
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 5, "y": 1070})

	// The words: the chips name the range only, the chip tip says how long a bar is, the count says what it counts.
	if got := b.eval(`[...document.querySelectorAll('#log-uptime-presets button')].map((x) => x.textContent + '|' + x.dataset.sodeTip).join(', ')`).(string); got != "1 hour|Each bar is 1 min, 6 hours|Each bar is 5 min, 24 hours|Each bar is 15 min, 7 days|Each bar is 1 hour, 30 days|Each bar is 6 hours" {
		t.Errorf("range chips %q", got)
	}
	if got := b.eval(`document.getElementById('log-count').textContent`).(string); !regexpMatch(`^\d+ rows shown, [\d,]+ in the log$`, got) {
		t.Errorf("count %q", got)
	}
	if got := b.eval(`document.querySelector('.sode-log__legend .bl-dot--warn').closest('[data-sode-tip]').dataset.sodeTip`).(string); got != "Down for part of the bar's time, or messages failed or were slow" {
		t.Errorf("Partial tip %q", got)
	}

	// No data is the kit's idle lamp (purple), and not yet differs from it. The key's mark is the kit's idle dot.
	if bad := b.eval(`(() => {
		if (!document.querySelector('.sode-log__legend .bl-dot--idle')) return 'no idle dot in the key';
		const k = document.createElement('span');
		k.className = 'sode-up__bar sode-up__bar--none';
		document.body.append(k);
		const key = { backgroundImage: getComputedStyle(k).backgroundImage, boxShadow: getComputedStyle(k).boxShadow };
		k.remove();
		const f = document.createElement('span');
		f.className = 'sode-up__bar sode-up__bar--future';
		document.body.append(f);
		const fut = getComputedStyle(f).boxShadow;
		f.remove();
		const out = [];
		const idle = document.createElement('span');
		idle.style.color = 'var(--bl-lamp-idle)';
		document.body.append(idle);
		const purple = getComputedStyle(idle).color;
		idle.remove();
		if (!key.backgroundImage.includes(purple)) out.push('No data mark ' + key.backgroundImage + ', want ' + purple);
		if (fut === key.boxShadow && !key.backgroundImage.includes('gradient')) out.push('not yet looks like No data');
		return out.join('; ');
	})()`).(string); bad != "" {
		t.Error(bad)
	}

	// A picked bar keeps its whole color: the ring is outside it. The strip's range chip stays pressed.
	b.eval(stripBars + `.at(-2).click(); true`)
	b.waitFor("the One bar note", `!document.getElementById('log-slot').hidden && !!document.querySelector('#log-uptime-bars .sode-up__bar--sel')`)
	b.shot("picked")
	if bad := b.eval(`(() => {
		const sel = document.querySelector('#log-uptime-bars .sode-up__bar--sel'), s = getComputedStyle(sel);
		const twin = [...document.querySelectorAll('#log-uptime-bars .sode-up__bar')].find((x) => x !== sel && x.className === sel.className.replace(' sode-up__bar--sel', ''));
		const want = twin ? getComputedStyle(twin).boxShadow : 'no unpicked bar of its color';
		return s.boxShadow === want && s.outlineStyle === 'solid' && parseFloat(s.outlineWidth) > 0 ? '' : 'shadow ' + s.boxShadow + ' (unpicked ' + want + '), outline ' + s.outlineStyle + ' ' + s.outlineWidth;
	})()`).(string); bad != "" {
		t.Errorf("picked bar: %s", bad)
	}
	if got := b.eval(`[...document.querySelectorAll('#log-uptime-presets [aria-pressed="true"]')].map((x) => x.textContent).join()`).(string); got != "1 hour" {
		t.Errorf("pressed range chips in a bar's view %q, want 1 hour", got)
	}
	// A chip that is on is latched, as a pressed button: the accent is for focus, not for a filter that is on.
	if bad := b.eval(`(() => {
		const tone = (v) => { const d = document.createElement('i'); d.style.color = v; document.body.append(d); const c = getComputedStyle(d).color; d.remove(); return c; };
		const on = [...document.querySelectorAll('.sode-log__chip[aria-pressed="true"]')];
		const bad = on.filter((x) => getComputedStyle(x).backgroundColor !== tone('var(--bl-latch)')).map((x) => x.textContent);
		return on.length ? bad.join() : 'no chip is on';
	})()`).(string); bad != "" {
		t.Errorf("chips that are on without the latch fill: %s", bad)
	}
	if got := b.eval(`(() => { const n = document.getElementById('log-slot'); return n.querySelector('strong').textContent + '|' + n.querySelector('button').textContent; })()`).(string); got != "One bar|Show all bars" {
		t.Errorf("bar note %q", got)
	}
	// The note is the kit's banner (no color: info shows none), not loose text.
	pad := b.tokenPx("#log-slot", "--bl-space-3")
	if got := b.eval(`(() => { const n = document.getElementById('log-slot'), s = getComputedStyle(n); return [parseFloat(s.paddingTop), parseFloat(s.paddingLeft), n.matches('.bl-banner')]; })()`).([]any); math.Abs(got[0].(float64)-pad) > layoutTol || got[1].(float64) < pad || got[2] != true {
		t.Errorf("bar note padding and banner %v, want %.1f px padding and the kit's banner", got, pad)
	}
	b.check()
}

// /log on a phone: the page fits 375 px with one right edge, touch-sized controls, wider bars and native scroll bars.
func TestChromeLogPhoneLayout(t *testing.T) {
	b := startBrowser(t)
	url := logTableURL(t)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 375, "height": 812, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.call("Emulation.setScrollbarsHidden", map[string]any{"hidden": true})
	b.open(url + "/log")
	b.waitFor("the phone layout", `document.documentElement.dataset.layout === 'phone'`)
	waitLogRows(b)
	b.waitFor("the bars", `document.querySelectorAll('#log-uptime-bars .sode-up__bar').length > 0`)
	b.shot("phone")

	if w := b.eval(`document.documentElement.scrollWidth - innerWidth`).(float64); w > 0.5 {
		t.Errorf("the page scrolls sideways by %.1f px", w)
	}
	b.noClip("page title", ".sode-log__title")
	// One right edge for the time fields, the text filters and the downloads.
	if bad := b.eval(`(() => {
		const r = ['#log-from', '#log-to', '#log-src', '#log-dst', '#log-download-rows', '#log-download-full'].map((s) => [s, document.querySelector(s).getBoundingClientRect().right]);
		return r.some(([, x]) => Math.abs(x - r[0][1]) > 0.5) ? r.map(([s, x]) => s + ' ' + x.toFixed(1)).join(', ') : '';
	})()`).(string); bad != "" {
		t.Errorf("right edges: %s", bad)
	}
	b.sameLeft("time fields", "#log-from", "#log-to")
	b.sameLeft("download buttons", "#log-src", "#log-download-rows", "#log-download-full")
	h := b.tokenPx(".sode-log__filters", "--bl-control-h")
	if bad := b.eval(`[...document.querySelectorAll('.sode-log__chip, .sode-log__filters .bl-btn')].filter((x) => x.getClientRects().length && x.getBoundingClientRect().height < ` + fmt.Sprint(h) + ` - 0.5).map((x) => x.textContent + ' ' + x.getBoundingClientRect().height.toFixed(1)).join(', ')`).(string); bad != "" {
		t.Errorf("controls under %.1f px high: %s", h, bad)
	}
	if b.eval(`!!document.querySelector('#log-kinds .sode-log__sep').getClientRects().length`).(bool) {
		t.Error("the Show divider shows on the phone")
	}
	if b.eval(`!!document.querySelector('.sode-log__table th[data-sort="hex"]').getClientRects().length`).(bool) {
		t.Error("the Bytes column shows on the phone")
	}
	// Fewer, wider bars: each one can take a tap.
	if w := b.eval(`Math.min(...[...document.querySelectorAll('#log-uptime-bars .sode-up__bar')].map((x) => x.getBoundingClientRect().width))`).(float64); w < 7 {
		t.Errorf("bars %.1f px wide on the phone", w)
	}
	// The table keeps the native bar.
	if b.eval(`[...document.querySelectorAll('.sode-bigscroll')].some((x) => !x.hidden && x.getClientRects().length)`).(bool) {
		t.Error("a big scroll bar shows on the phone")
	}
	if s := b.eval(`getComputedStyle(document.querySelector('.sode-log__scroll')).overflowX`).(string); s != "auto" {
		t.Errorf("table scroller overflow-x %q", s)
	}
	b.check()
}

// The view is in the address (logurl.js). A saved address opens the same filters and range. Each change goes to the
// address, so a reload keeps it. A bare /log then uses this browser's saved filter and writes it to the address.
func TestChromeLogViewInAddress(t *testing.T) {
	b := startBrowser(t)
	url := logTableURL(t)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	b.open(url + "/log?show=link,api&problems=1&source=1-4&range=6h")
	b.waitFor("the saved address's view", `(() => {
		const on = [...document.querySelectorAll('#log-kinds [aria-pressed="true"], #log-uptime-presets [aria-pressed="true"]')].map((x) => x.textContent).join();
		return on === '6 hours,API,Router link,Problems only' && document.getElementById('log-src').value === '1-4' && !!document.getElementById('log-from').value
			&& /, 6 hours: Recorded /.test(document.getElementById('log-uptime-bars').getAttribute('aria-label') || '');
	})()`)
	b.eval(`[...document.querySelectorAll('#log-uptime-presets button')].find((x) => x.textContent === '24 hours').click(); [...document.querySelectorAll('#log-kinds button')].find((x) => x.textContent === 'Problems only').click(); true`)
	b.waitFor("each change in the address", `location.search === '?show=api%2Clink&source=1-4&range=24h'`)
	b.open(b.eval(`location.href`).(string))
	b.waitFor("a reload keeps it", `[...document.querySelectorAll('#log-kinds [aria-pressed="true"], #log-uptime-presets [aria-pressed="true"]')].map((x) => x.textContent).join() === '24 hours,API,Router link'`)
	b.open(url + "/log")
	b.waitFor("a bare /log uses the saved filter and writes it", `location.search === '?show=api%2Clink&source=1-4' && document.getElementById('log-src').value === '1-4'`)
	b.check()
}

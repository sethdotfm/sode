package app

import (
	"fmt"
	"io"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// simTap stands between Sode and a simulator. It keeps the number of each command that can change the router: a connect,
// a salvo or a protect. So a check can say that the router got none.
type simTap struct {
	mu   sync.Mutex
	sent []byte
}

func tapSim(t *testing.T, sim string) (string, *simTap) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	tap := &simTap{}
	go func() {
		for {
			in, err := l.Accept()
			if err != nil {
				return
			}
			out, err := net.Dial("tcp", sim)
			if err != nil {
				in.Close()
				continue
			}
			go func() {
				defer in.Close()
				io.Copy(in, out)
			}()
			go func() {
				defer out.Close()
				io.Copy(io.MultiWriter(out, &tapDecoder{tap: tap}), in)
			}()
		}
	}()
	return l.Addr().String(), tap
}

type tapDecoder struct {
	tap *simTap
	dec swp08.Decoder
}

func (d *tapDecoder) Write(p []byte) (int, error) {
	d.dec.Feed(p, func(f swp08.Frame) {
		if len(f.Msg) == 0 {
			return
		}
		switch f.Msg[0] {
		case swp08.CmdExtConnect, swp08.CmdConnectOnGo, swp08.CmdGoSalvo, swp08.CmdExtConnectOnGo,
			swp08.CmdExtProtectConnect, swp08.CmdExtProtectDisconnect:
			d.tap.mu.Lock()
			d.tap.sent = append(d.tap.sent, f.Msg[0])
			d.tap.mu.Unlock()
		}
	})
	return len(p), nil
}

func (p *simTap) commands() []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]byte(nil), p.sent...)
}

// Capture status in the Grid popup, with two routers. The picks decide what Save as preset saves, which is what they
// have now. Ten destinations with one split by level, a source with a destination that gets nothing, and a destination that a
// tie line feeds. The dialog keeps the routes it opened with. The bar's buttons stay in place, the routes staged before
// stay, and neither simulator gets a command. A take at the end shows that the taps do see one.
func TestChromeGridCaptureStatus(t *testing.T) {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 11 From A", "dst 11 Far Mon"))
	addrA, tapA := tapSim(t, simA)
	addrB, tapB := tapSim(t, simB)
	a := simRoutersApp(t, []string{addrA, addrB})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Far Mon")
	const tie = "aaaaaaaaaaaaaaa1"
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{{ID: tie, Name: "TIE 1", From: config.Ref{Router: uids[0], N: 50}, To: config.Ref{Router: uids[1], N: 11}}}
	})
	wire := map[int]int{}
	for _, l := range a.r().levelsOf(uids[0]).levels {
		wire[l.UI] = l.Wire
	}
	// Externals: destination 5 has source 9 on level 2 only.
	simConnect(t, simA, 5, 9, wire[2])

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("Sign in offered", `!document.getElementById('account-login').hidden`)
	b.eval(`document.getElementById('settings-open').click(); document.getElementById('account-login').click(); true`)
	signInAs(b, "Ana", "1234")
	b.eval(`document.getElementById('settings-back').click(); true`)
	b.waitFor("Home", `document.documentElement.dataset.view !== 'settings'`)
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("the grid draws", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	const words = `document.querySelector('#grid-pop .sode-gridpop__words').textContent`
	const saveOff = `document.querySelector('#grid-pop .sode-gridpop__save').disabled`
	tip := func(cls string) string {
		return b.eval(`document.querySelector('#grid-pop .sode-gridpop__` + cls + `').dataset.sodeTip`).(string)
	}
	b.eval(`(() => { const i = document.getElementById('panel-lvl'); i.focus(); i.value = '1-2'; i.dispatchEvent(new Event('input', { bubbles: true })); i.blur(); return true; })()`)
	gridShow(b, 1, 1)
	b.eval(gridXp(1, 1) + `.click(); true`)
	b.waitFor("one route staged before the mode", gridXp(1, 1)+`.dataset.s === 'staged'`)

	const boxes = `JSON.stringify(['clear', 'capture', 'save', 'take', 'close'].map((c) => { const r = document.querySelector('#grid-pop .sode-gridpop__' + c).getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round); }))`
	before := b.eval(boxes).(string)
	still := func(when string) {
		t.Helper()
		if got := b.eval(boxes).(string); got != before {
			t.Errorf("%s: the bar's buttons are at %s, want %s", when, got, before)
		}
	}
	realClick(b, "#grid-pop .sode-gridpop__capture")
	b.waitFor("the mode is on in words", `document.querySelector('#grid-pop .sode-gridpop__capture').getAttribute('aria-pressed') === 'true' && `+words+` === 'Pick destinations or sources to save'`)
	b.waitFor("Take and Save as preset are off", saveOff+` && document.querySelector('#grid-pop .sode-gridpop__take').disabled`)
	if s := tip("take"); !strings.Contains(s, "Capture status") {
		t.Errorf("the tip of Take is %q", s)
	}
	if s := tip("save"); s != "Nothing to save: pick destinations or sources first." {
		t.Errorf("the tip of Save as preset is %q", s)
	}
	still("the mode on")
	b.shot("on")
	b.eval(gridXp(4, 3) + `.click(); true`)
	b.waitFor("a crosspoint stages nothing and says so", `document.querySelector('#grid-pop .sode-panel__status').textContent.includes('stages nothing') && !document.querySelector('#grid-pop .sode-gridpanel__xp[data-src="4"][data-s="staged"]:not([hidden])')`)
	still("a crosspoint press")

	name := func(kind string, n int, mods string) {
		b.eval(fmt.Sprintf(`document.querySelector('#grid-pop .sode-gridpanel__%s[data-%s="%d"]:not([hidden])').dispatchEvent(new MouseEvent('click', { bubbles: true, %s })); true`, kind, kind, n, mods))
	}
	name("dst", 2, "")
	name("dst", 11, "shiftKey: true")
	b.waitFor("ten destinations in words", words+` === '10 destinations, 11 routes to save'`)
	b.waitFor("Save as preset is on", `!(`+saveOff+`)`)
	still("ten picks")
	b.shot("picks")
	// The words show in full and every button of the bar is in the popup, at each size.
	for _, z := range []struct {
		w              int
		scale, density string
	}{{1920, "100", ""}, {1440, "100", "3"}, {1280, "100", ""}, {1280, "130", ""}, {1440, "150", ""}, {1000, "100", ""}, {1000, "150", ""}} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": z.w, "height": 900, "deviceScaleFactor": 1, "mobile": false})
		b.eval(fmt.Sprintf(`import('./device.js').then((m) => { m.setPref('scale', '%s'); m.setPref('density', '%s'); return true; })`, z.scale, z.density))
		b.waitFor(fmt.Sprintf("the words are not cut at %d px, Scale %s", z.w, z.scale), `(() => {
			const w = document.querySelector('#grid-pop .sode-gridpop__words'), box = document.querySelector('.sode-gridpop__box').getBoundingClientRect();
			if (document.documentElement.dataset.scale !== '`+z.scale+`' && '`+z.scale+`' !== '100') return false;
			const parts = [...document.querySelectorAll('.sode-gridpop__band > *')];
			return !!w.offsetParent && w.scrollWidth <= w.clientWidth + 1 && parts.length > 5 && parts.every((n) => !n.offsetParent || n.getBoundingClientRect().right <= box.right + 1);
		})()`)
		b.shot(fmt.Sprintf("bar-%d-%s-%s", z.w, z.scale, z.density))
	}
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.eval(`import('./device.js').then((m) => { m.setPref('scale', ''); m.setPref('density', ''); return true; })`)
	b.waitFor("the bar is as before", boxes+` === '`+before+`'`)
	realKeyMods(b, "z", "KeyZ", 90, modCtrl)
	b.waitFor("undo is refused", `document.querySelector('#grid-pop .sode-panel__status').textContent.includes('Undo') && document.getElementById('confirm').hidden`)

	// saved gives the routes of Ana's preset k as text, after it lands.
	saved := func(k int) []string {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			if list := a.r().cfg.Users[0].Profile.Presets; len(list) > k {
				var out []string
				for _, it := range list[k].Items {
					for _, d := range it.Dsts {
						r := fmt.Sprintf("%d>%d %v", it.Src.N, d.N, it.Levels)
						if it.Across() {
							r += fmt.Sprintf(" %v", it.Ties)
						}
						out = append(out, r)
					}
				}
				return out
			}
		}
		t.Fatalf("preset %d was not saved", k)
		return nil
	}
	save := func() {
		t.Helper()
		b.eval(`document.querySelector('#grid-pop .sode-gridpop__save').click(); true`)
		b.waitFor("the dialog opens", `!!document.getElementById('preset-save-name')?.offsetParent`)
	}
	save()
	b.shot("dialog")
	if n := b.eval(`document.getElementById('preset-save-name').value`).(string); n != "10 sources to 10 destinations" {
		t.Errorf("the suggested name is %q", n)
	}
	// An External after the dialog opened changes the tally and not the dialog's routes.
	simConnect(t, simA, 2, 30, wire[1], wire[2])
	routerTallyHas(t, a, ana, uids[0], 2, 30)
	b.waitFor("the page has the new tally", `import('./core.js').then((m) => m.routerData('').tally.get(2)?.get(1) === 30)`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the dialog closes", `!document.getElementById('preset-save')`)
	want := []string{"2>2 [1 2]", "3>3 [1 2]", "4>4 [1 2]", "5>5 [1]", "9>5 [2]", "6>6 [1 2]", "7>7 [1 2]", "8>8 [1 2]", "9>9 [1 2]", "10>10 [1 2]", "11>11 [1 2]"}
	if got := saved(0); !reflect.DeepEqual(got, want) {
		t.Errorf("the preset holds %q, want %q", got, want)
	}
	b.waitFor("the mode stays on and the picks go", words+` === 'Pick destinations or sources to save' && `+saveOff+` && !document.querySelector('#grid-pop .sode-gridpanel__dst[data-picked]:not([hidden])')`)
	still("a save")

	// The External took source 2 off its one destination. Alone it gives nothing to save; with a destination it is left
	// out by name. Cancel keeps the picks and Clear drops them, and the staged route stays.
	name("src", 2, "")
	b.waitFor("nothing to save, with the reason", words+` === 'Nothing to save' && `+saveOff+` && document.querySelector('#grid-pop .sode-gridpop__save').dataset.sodeTip.includes('feeds no destination')`)
	name("dst", 3, "ctrlKey: true")
	b.waitFor("the left-out part in words", words+` === '1 destination, 1 route to save, 1 left out'`)
	// The kit changes the theme in a view transition, which takes the presses while it runs.
	theme := func(v string) {
		b.eval(`import('./device.js').then((m) => { m.setPref('theme', '` + v + `'); return true; })`)
		b.eval(`new Promise((r) => setTimeout(() => r(true), 100))`)
		b.waitFor("the theme change ends", `!document.getAnimations().some((x) => x.effect?.pseudoElement?.startsWith('::view-transition'))`)
	}
	theme("dark")
	save()
	if rows := b.eval(`[...document.querySelectorAll('#preset-save .sode-preview tbody tr')].map((r) => r.dataset.state).join()`).(string); rows != "out,there" {
		t.Errorf("the dialog's rows are %q, want the left-out source and one route", rows)
	}
	b.shot("dark")
	b.eval(`document.getElementById('preset-save-cancel').click(); true`)
	theme("")
	b.waitFor("Cancel keeps the picks", `!document.getElementById('preset-save') && `+words+` === '1 destination, 1 route to save, 1 left out'`)
	realClick(b, "#grid-pop .sode-gridpop__clear")
	b.waitFor("Clear drops the picks only", words+` === 'Pick destinations or sources to save' && document.getElementById('panel-staged').textContent === '1 staged'`)
	still("Clear")

	// Router B's items are 0x10000 + n (routerids.js). TIE 1 feeds B.12 Far Mon from A.51, which has source 50 now.
	b.eval(`(() => { const i = document.querySelector('#grid-pop .sode-gridpanel__find[data-kind="dsts"] input'); i.focus(); i.value = 'Far Mon'; i.dispatchEvent(new Event('input', { bubbles: true })); i.blur(); return true; })()`)
	far := fmt.Sprintf(`document.querySelector('#grid-pop .sode-gridpanel__dst[data-dst="%d"]:not([hidden])')`, 0x10000+11)
	// The grid draws names ahead of a moving view, and fewer as the glide slows. So a name outside the view can go away.
	b.waitFor("the search brings Far Mon into the view", `(() => {
		const n = `+far+`;
		if (!n) return false;
		const r = n.getBoundingClientRect(), v = document.querySelector('#grid-pop .sode-gridpanel__scroll').getBoundingClientRect();
		return r.height > 0 && r.top >= v.top && r.bottom <= v.bottom;
	})()`)
	name("dst", 0x10000+11, "")
	b.waitFor("the tie line's destination in words", words+` === '1 destination, 1 route to save'`)
	save()
	b.waitFor("the dialog says the tie line", `document.getElementById('preset-save').textContent.includes('Via TIE 1')`)
	b.shot("tie")
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the dialog closes", `!document.getElementById('preset-save')`)
	if got := saved(1); !reflect.DeepEqual(got, []string{"50>11 [1 2] [" + tie + "]"}) {
		t.Errorf("the preset of the tie line holds %q", got)
	}

	// Esc: the search, then the picks, then close, which ends the mode.
	name("dst", 0x10000+11, "")
	b.waitFor("a pick again", words+` === '1 destination, 1 route to save'`)
	b.eval(`document.querySelector('#grid-pop .sode-gridpanel__scroll').focus(); true`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc clears the search first", `!document.querySelector('#grid-pop .sode-gridpanel__find[data-kind="dsts"] input').value && `+words+` === '1 destination, 1 route to save'`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("then the picks", words+` === 'Pick destinations or sources to save'`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("then the popup closes", `document.getElementById('grid-pop').hidden`)
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("the mode is off, and the route from before is still staged", `document.querySelector('#grid-pop .sode-gridpop__capture').getAttribute('aria-pressed') === 'false' && document.getElementById('panel-staged').textContent === '1 staged' && !document.querySelector('#grid-pop .sode-gridpop__take').disabled`)
	still("the mode off")

	for _, r := range []struct {
		name string
		tap  *simTap
	}{{"A", tapA}, {"B", tapB}} {
		if got := r.tap.commands(); len(got) > 0 {
			t.Errorf("router %s got commands %x in Capture status", r.name, got)
		}
	}
	b.eval(`document.querySelector('#grid-pop .sode-gridpop__take').click(); true`)
	gridConfirm(b)
	for deadline := time.Now().Add(5 * time.Second); len(tapA.commands()) == 0; time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the tap did not see the take, so it proves nothing")
		}
	}
	routerTallyHas(t, a, ana, uids[0], 1, 1)

	// The saved preset of the tie line fires: the tie confirm page, then the real source is on the tie line again.
	simConnect(t, simB, 11, 40, wire[1], wire[2])
	routerTallyHas(t, a, ana, uids[1], 11, 40)
	b.waitFor("the page has the External", `import('./core.js').then((m) => m.routerData('`+uids[1]+`').tally.get(11)?.get(1) === 40)`)
	realKeyMods(b, "e", "KeyE", 69, modCtrl)
	b.waitFor("the popup closes", `document.getElementById('grid-pop').hidden`)
	const chip = `[...document.querySelectorAll('#patch-view [data-presets] .sode__set')].find((c) => c.textContent.includes('Far Mon'))`
	b.waitFor("the preset's chip", `!!`+chip)
	b.eval(chip + `.click(); true`)
	b.tieConfirm()
	routerTallyHas(t, a, ana, uids[1], 11, 11)
	b.check()
}

// Two routers of one level each: the popup has no Levels box, so the words of Capture status are on the bar's first line.
// With long words, in dark and at Scale 150, no button leaves the popup or is cut.
func TestChromeGridCaptureStatusOneLevel(t *testing.T) {
	b := startBrowser(t)
	one := func(c *config.Config) {
		for i := range c.Routers {
			c.Routers[i].Levels, c.Routers[i].DefaultLevels = 1, ""
		}
	}
	a := simRoutersApp(t, []string{startSim(t), startSim(t)}, one)
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	for _, uid := range routerUIDs(a) {
		waitRouterRead(t, a, ana, uid, "DSM1")
	}
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("the main page", `document.documentElement.dataset.conn === 'up' && document.fonts.status === 'loaded'`)
	b.eval(`import('./device.js').then((m) => { m.setPref('theme', 'dark'); return true; })`)
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("the grid draws", `!!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	b.waitFor("no Levels box", `!document.querySelector('#grid-pop #panel-levels').offsetParent`)
	const bar = `JSON.stringify([...document.querySelectorAll('.sode-gridpop__band .sode-gridpop__act, .sode-gridpop__band .sode-gridpop__close')].filter((n) => n.offsetParent).map((n) => { const r = n.getBoundingClientRect(); return [r.x, r.y, r.width].map(Math.round); }))`
	const words = `document.querySelector('#grid-pop .sode-gridpop__words')`
	pick := func(kind string, n int, mods string) {
		b.eval(fmt.Sprintf(`document.querySelector('#grid-pop .sode-gridpanel__%s[data-%s="%d"]:not([hidden])').dispatchEvent(new MouseEvent('click', { bubbles: true, %s })); true`, kind, kind, n, mods))
	}
	for _, z := range []struct {
		w     int
		scale string
	}{{1440, "100"}, {1920, "100"}, {1440, "150"}, {1000, "150"}} {
		what := fmt.Sprintf("%d px, Scale %s", z.w, z.scale)
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": z.w, "height": 900, "deviceScaleFactor": 1, "mobile": false})
		b.eval(`import('./device.js').then((m) => { m.setPref('scale', '` + z.scale + `'); return true; })`)
		b.waitFor("the Scale", `(document.documentElement.dataset.scale || '100') === '`+z.scale+`'`)
		b.stillBoxes(".sode-gridpop__capture")
		before := b.eval(bar).(string)
		b.eval(`document.querySelector('.sode-gridpop__capture').click(); true`)
		gridShow(b, 1, 1)
		pick("dst", 1, "")
		pick("dst", 3, "shiftKey: true")
		b.waitFor(what+": the words", words+`.textContent === '3 destinations, 3 routes to save'`)
		if cut := evalText(b, `(() => {
			const w = `+words+`;
			w.textContent = '10 destinations, 12 routes to save';
			const t = document.querySelector('.sode-gridpop__take').getBoundingClientRect(), x = document.querySelector('.sode-gridpop__close').getBoundingClientRect();
			const box = document.querySelector('.sode-gridpop__box').getBoundingClientRect();
			return [w.scrollWidth > w.clientWidth + 1 ? 'the usual words are cut' : '', box.right - x.right > 40 || x.left < t.right ? 'Take and Close are not at the right' : ''].filter(Boolean).join('; ');
		})()`); cut != "" {
			t.Errorf("%s: %s", what, cut)
		}
		// The longest words that a large router can give. The page writes them again at the next change only.
		b.eval(words + `.textContent = '1024 destinations, 1024 routes to save, 1024 left out'; true`)
		b.stillBoxes(".sode-gridpop__capture")
		b.shot(fmt.Sprintf("bar-%d-%s", z.w, z.scale))
		if after := b.eval(bar).(string); after != before {
			t.Errorf("%s: the bar's buttons are at %s, want %s", what, after, before)
		}
		if bad := evalText(b, `(() => {
			const box = document.querySelector('.sode-gridpop__box').getBoundingClientRect(), bad = [];
			for (const n of document.querySelectorAll('.sode-gridpop__band > *')) {
				const r = n.getBoundingClientRect();
				if (r.width && (r.right > box.right + 1 || r.left < box.left - 1)) bad.push(n.className + ' leaves the popup');
			}
			for (const n of document.querySelectorAll('.sode-gridpop__band .bl-btn')) if (n.offsetParent && n.scrollWidth > n.clientWidth + 1) bad.push(n.textContent + ' is cut');
			const w = `+words+`;
			if (w.clientWidth < 120) bad.push('the words have ' + w.clientWidth + ' px');
			return bad.join('; ');
		})()`); bad != "" {
			t.Errorf("%s: %s", what, bad)
		}
		b.eval(`document.querySelector('.sode-gridpop__capture').click(); true`)
	}
	b.check()
}

package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// boxPNG is a w by h image with one filled box in it, and clear pixels around the box.
func boxPNG(t *testing.T, w, h int, box image.Rectangle) []byte {
	t.Helper()
	m := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			m.Set(x, y, color.NRGBA{R: 60, G: uint8(120 + y%100), B: 200, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, m); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// mvArtJS holds each image back while window.holdArt is true. clash() names each pip and Back to Multiview whose artwork
// covers words, the state or a
// mark. It also names one whose artwork is cut, dim or off the middle. drawn() is how many of them show artwork.
const mvArtJS = mvStatesJS + `(() => {
	const real = window.fetch, held = [];
	window.fetch = async (u, i) => { if (window.holdArt && String(u).includes('/artwork/')) await new Promise((ok) => held.push(ok)); return real(u, i); };
	window.letArt = () => { window.holdArt = false; held.splice(0).forEach((ok) => ok()); return true; };
	const box = (n) => { const r = n.getBoundingClientRect(); return { l: r.left, t: r.top, r: r.right, b: r.bottom, on: r.width > 1 && r.height > 1 }; };
	const over = (a, b) => a.on && b.on && Math.min(a.r, b.r) - Math.max(a.l, b.l) > 0.5 && Math.min(a.b, b.b) - Math.max(a.t, b.t) > 0.5;
	const arts = (c) => [...c.querySelectorAll('.sode-panel__art > *')].map((n) => [n, box(n)]).filter(([, r]) => r.on);
	const tiles = () => [...document.querySelectorAll('.sode-pip, .sode-panel__cell--backToMultiview')];
	window.drawn = () => tiles().filter((c) => arts(c).length).length;
	window.imagesIn = () => [...document.querySelectorAll('img.sode-panel__art-a')].every((i) => i.complete && i.naturalWidth > 0 && !i.hidden);
	window.clash = () => {
		const bad = [];
		for (const c of tiles()) {
			const say = (s) => bad.push(c.getAttribute('aria-label') + ': ' + s);
			const cell = box(c), all = arts(c), main = all.filter(([n]) => !n.matches('.sode-panel__art-b--badge'));
			if (!all.length) continue;
			for (const [n, r] of all) {
				for (const w of c.querySelectorAll('.sode-tile__name, .sode-tile__cut, .sode-tile__state, .sode-panel__status-mark')) if (over(r, box(w))) say('the artwork covers ' + (w.textContent || w.className));
				if (r.t < cell.t - 0.5 || r.b > cell.b + 0.5 || r.l < cell.l - 0.5 || r.r > cell.r + 0.5) say('the artwork is cut');
				if (n.matches('img') && getComputedStyle(n).objectFit !== 'contain') say('the image does not keep its shape');
				if (r.b - r.t < 12) say('the artwork is only ' + (r.b - r.t).toFixed(1) + ' px high');
			}
			if (getComputedStyle(c.querySelector('.sode-panel__art')).opacity !== '1') say('the artwork is dim');
			const mid = (Math.min(...main.map(([, r]) => r.l)) + Math.max(...main.map(([, r]) => r.r))) / 2;
			if (Math.abs(mid - (cell.l + cell.r) / 2) > 0.5) say('the artwork is off the middle by ' + (mid - (cell.l + cell.r) / 2).toFixed(1));
		}
		return bad.join('\n');
	};
})();`

const mvArtCams = `{"id":"cams","cells":[
	{"r":1,"c":1,"kind":"source","n":2,"art":"icon:camera"},{"r":1,"c":2,"kind":"source","n":3,"artB":"7"},{"r":1,"c":3,"kind":"source","n":4,"art":"TALL"},{"r":1,"c":4,"kind":"source","n":5,"art":"WIDE"},
	{"r":2,"c":1,"kind":"source","n":8,"art":"CLEAR"},{"r":2,"c":2,"kind":"source","n":9,"art":"icon:tv","artB":"12"},{"r":2,"c":3,"kind":"source","n":10,"art":"WIDE","artB":"4"},{"r":2,"c":4,"kind":"backToMultiview"},
	{"r":3,"c":1,"kind":"backToMultiview","art":"icon:tv"},{"r":3,"c":2,"kind":"backToMultiview","art":"TALL"},{"r":3,"c":3,"kind":"backToMultiview","art":"WIDE","caption":"All the windows of the control room"},{"r":3,"c":4,"kind":"backToMultiview","artB":"B"},
	{"r":4,"c":1,"kind":"backToMultiview","art":"CLEAR","labelPos":"middle"},{"r":4,"c":2,"kind":"backToMultiview","art":"icon:tv","labelPos":"top"},{"r":4,"c":3,"kind":"backToMultiview","art":"icon:tv","hideText":true},{"r":4,"c":4,"kind":"take"}]}`

const mvArtPanel = `{"name":"Producer","rows":4,"cols":4,"settings":{"mode":"take","multiview":true,"askInstanceName":false,"cellShape":%q},"pages":[
	{"id":"wall","cells":[
		{"r":1,"c":1,"kind":"destination","n":2,"page":"cams","caption":"Window 1"},{"r":1,"c":2,"kind":"destination","n":3,"page":"cams"},{"r":1,"c":3,"kind":"destination","n":4,"page":"cams"},{"r":1,"c":4,"kind":"destination","n":5,"page":"cams"},
		{"r":2,"c":1,"kind":"destination","n":6,"page":"cams"},{"r":2,"c":2,"kind":"destination","n":7,"page":"cams"},{"r":2,"c":3,"kind":"destination","n":8,"page":"cams","showId":true},{"r":2,"c":4,"kind":"destination","n":9,"page":"cams"},
		{"r":3,"c":1,"kind":"destination","n":2,"page":"cams","hideText":true},{"r":3,"c":2,"kind":"destination","n":5,"page":"cams","hideText":true,"caption":"MV 3 bottom right, the long replay strip"},{"r":3,"c":3,"kind":"destination","n":8,"page":"cams","caption":"MV 3 bottom right, the long replay strip"},{"r":3,"c":4,"kind":"destination","n":5,"page":"gone"},
		{"r":4,"c":4,"kind":"take"}]},` + mvArtCams + `]}`

// The artwork of a pip and of Back to Multiview has its own row above the words. No word moves when an image or a state
// comes in, and in a low cell the artwork goes and the words stay.
func TestChromeMultiviewArtBesideWords(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": mvArtJS})
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	a := simApp(t, startSim(t, simNames(t, "src 2 CAM 1", "src 3 CAM 2", "src 8 STADIUM BEAUTY 1", "src 10 REPLAY B", "src 12 CLOCK")), func(c *config.Config) { c.Routers[0].NameLength = 16 })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	for src, dst := range map[int]int{2: 2, 3: 3, 4: 4, 5: 5, 8: 6, 9: 7, 10: 8, 12: 9} {
		if rec := apiSend(a, "POST", "/api/v1/takes", ana, fmt.Sprintf(`{"routes":[{"src":%d,"dst":%d}]}`, src, dst)); rec.Code != 200 {
			t.Fatalf("take: %d %s", rec.Code, rec.Body.String())
		}
		waitRouted(t, a, ana, dst, src)
	}
	images := map[string][]byte{
		"TALL":  boxPNG(t, 60, 600, image.Rect(0, 0, 60, 600)),
		"WIDE":  boxPNG(t, 600, 60, image.Rect(0, 0, 600, 60)),
		"CLEAR": boxPNG(t, 300, 300, image.Rect(100, 100, 200, 200)),
	}
	make := func(t *testing.T, body string) string {
		t.Helper()
		id := makePanel(t, a, ana, `{"name":"Empty","rows":1,"cols":1,"cells":[]}`)
		for word, img := range images {
			rec := apiSendRaw(a, "POST", "/api/v1/panels/"+id+"/artwork", ana, img)
			if rec.Code >= 300 {
				t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
			}
			body = strings.ReplaceAll(body, `"`+word+`"`, fmt.Sprintf("%q", apiBody(t, rec)["id"]))
		}
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, body); rec.Code != 200 {
			t.Fatalf("panel: %d %s", rec.Code, rec.Body.String())
		}
		return srv.URL + "/panels/" + id
	}
	signed := false
	open := func(url string, w, h int) {
		if w < 500 {
			b.phoneSize(w, h)
		} else {
			sizeTo(b, w, h)
		}
		b.open(url)
		if !signed {
			signInOnPad(b)
			signed = true
		}
		b.waitFor("the page", `document.readyState === 'complete' && document.fonts.status === 'loaded' && !document.documentElement.dataset.sodeLock && !!cells('destination')[0]?.textContent.includes('CAM 1')`)
	}
	for _, v := range []struct {
		name, shape string
		w, h        int
	}{
		{"wide", "16:9", 1440, 900},
		{"tv", "4:3", 1180, 820},
		{"square", "square", 1440, 900},
		{"phone", "16:9", 390, 844},
	} {
		t.Run(v.name, func(sub *testing.T) {
			b.t = sub
			defer func() { b.t = t }()
			open(make(sub, fmt.Sprintf(mvArtPanel, v.shape)), v.w, v.h)
			good := func(what string, least int) {
				sub.Helper()
				b.eval(`still()`)
				b.shot(what)
				if bad := evalText(b, `clash()`); bad != "" {
					sub.Errorf("%s:\n%s", what, bad)
				}
				if cut := evalText(b, mvCutLines); cut != "" {
					sub.Errorf("%s: these lines are not whole in their cells: %s", what, cut)
				}
				if n := int(b.eval(`drawn()`).(float64)); n < least {
					sub.Errorf("%s: %d cells show their artwork, want %d or more", what, n, least)
				}
			}
			b.waitFor("the images", `imagesIn()`)
			good("windows", 11)
			b.eval(`window.holdArt = true; press('destination'); true`)
			b.waitFor("the Source Page", `cells('backToMultiview').length === 8`)
			was := evalText(b, `still()`)
			b.eval(`letArt()`)
			b.waitFor("the images", `imagesIn()`)
			if now := evalText(b, `still()`); now != was {
				sub.Errorf("an image that came late moved a word:\n%s\nwas\n%s", now, was)
			}
			good("sources", 6)
			b.eval(`after(450).then(() => { press('source', 1); press('backToMultiview'); return true; })`)
			b.waitFor("Staged on a window", `stateOf('destination', 0) === 'next Staged: CAM 2'`)
			b.waitFor("the images", `imagesIn()`)
			good("next", 11)
			next := evalText(b, `still()`)
			b.eval(`press('destination'); true`)
			b.waitFor("the Source Page", `cells('source').length > 0`)
			b.eval(`after(450).then(() => { press('source', 1); press('backToMultiview'); return true; })`)
			b.waitFor("no state", `stateOf('destination', 0) === '- '`)
			if now := evalText(b, `still()`); now != next {
				sub.Errorf("Staged moved a word on a window with artwork:\n%s\nwas\n%s", next, now)
			}
		})
	}

	low := strings.Replace(fmt.Sprintf(mvArtPanel, "16:9"), `"rows":4`, `"rows":12`, 1)
	open(make(t, low), 1440, 900)
	b.eval(`still()`)
	b.shot("low")
	if n := b.eval(`cells('destination').filter((c) => !c.dataset.hideText && c.querySelector('.sode-panel__art')?.getClientRects().length).length`).(float64); n != 0 {
		t.Errorf("%v low windows show artwork beside their words, want none", n)
	}
	if n := b.eval(`cells('destination').filter((c) => c.dataset.hideText && c.querySelector('.sode-panel__art')?.getClientRects().length).length`).(float64); n != 2 {
		t.Errorf("%v low windows with Hide text show the artwork, want 2", n)
	}
	if bad := evalText(b, `clash()`); bad != "" {
		t.Errorf("low: %s", bad)
	}
	low = evalText(b, `still()`)
	b.eval(`cells('destination').filter((c) => !c.dataset.hideText).forEach((c) => { delete c.dataset.labelPos; c.querySelector('.sode-panel__art')?.remove(); }); true`)
	if now := evalText(b, `still()`); now != low {
		t.Errorf("the words of a low window are not where they are with no artwork:\n%s\nwant\n%s", low, now)
	}
	b.check()
}

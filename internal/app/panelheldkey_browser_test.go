package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/sethdotfm/sode/web"
)

// holdKey presses a key and repeats it for 600 ms, as a held key does. The caller sends the release.
func holdKey(b *tab, key, code, text string, vk int) {
	b.t.Helper()
	for i := range 13 {
		b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": key, "code": code, "windowsVirtualKeyCode": vk, "text": text, "autoRepeat": i > 0})
		time.Sleep(50 * time.Millisecond)
	}
}

func keyUp(b *tab, key, code string, vk int) {
	b.t.Helper()
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": key, "code": code, "windowsVirtualKeyCode": vk})
}

// takesJS counts the takes that the page sends. takesSent is the count.
const takesJS = `(() => {
	window.takesSent = 0;
	const real = window.fetch;
	window.fetch = (url, init) => {
		if (init?.method === 'POST' && String(url).endsWith('api/v1/takes')) window.takesSent++;
		if (window.cutPoll && String(url).endsWith('api/v1/status')) return window.cutPoll();
		return real(url, init);
	};
})();`

const openPanel = `document.querySelector('.sode-lock')?.hidden !== false && !document.documentElement.dataset.sodeLock`

// With Twice, a held Enter arms Take and sends nothing. On a Grid panel a held Space stages, and a second press would send.
func TestChromePanelHeldKeyIsOnePress(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": takesJS})
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	sent := func(what string, want float64) {
		t.Helper()
		if n := b.eval(`takesSent`); n != want {
			t.Errorf("%s: %v takes sent, want %v", what, n, want)
		}
	}

	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Twice","rows":1,"cols":3,"settings":{"mode":"take","guard":"double","askInstanceName":false},"cells":[
		{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"take"}]}`, simDst, simSrc))
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the Buttons panel", openPanel+` && cells('destination')[0]?.textContent.includes('DSM1')`)
	b.eval(`press('destination'); press('source'); true`)
	b.waitFor("Take is on", `!cells('take')[0].disabled`)
	b.eval(`cells('take')[0].focus(); true`)
	holdKey(b, "Enter", "Enter", "\r", 13)
	b.waitFor("a held Enter arms Take", `cells('take')[0].textContent.includes('Press again')`)
	sent("a held Enter with Twice", 0)
	keyUp(b, "Enter", "Enter", 13)
	realKeyMods(b, "Enter", "Enter", 13, 0)
	b.waitFor("the second Enter sends", `takesSent === 1`)
	waitRouted(t, a, ana, simDst, simSrc)

	grid := makePanel(t, a, ana, `{"name":"Held grid","type":"grid","settings":{"mode":"takeOnly","levels":[1],"askInstanceName":false}}`)
	b.open(srv.URL + "/panels/" + grid)
	b.waitFor("the Grid panel", openPanel+` && `+gridXp(3, 2)+` !== null`)
	for range 3 {
		realKey(b, "l", "KeyL", 76)
	}
	for range 3 {
		realKey(b, "j", "KeyJ", 74)
	}
	gridCursorOn(b, "a crosspoint", 2, 2)
	holdKey(b, " ", "Space", " ", 32)
	b.waitFor("a held Space stages", `document.getElementById('panel-staged').textContent === '1 staged'`)
	sent("a held Space on a crosspoint", 0)
	keyUp(b, " ", "Space", 32)
	holdKey(b, "ArrowRight", "ArrowRight", "", 39)
	keyUp(b, "ArrowRight", "ArrowRight", 39)
	gridCursorOn(b, "a held arrow goes on", 2, 15)
	realKeyMods(b, "Enter", "Enter", 13, 0)
	b.waitFor("Enter sends", `takesSent === 1`)
	b.check()
}

// The Offline cover takes the keys as it takes the mouse, on each kind of panel. A screen reader gets its message.
func TestChromePanelOfflineBlocksKeys(t *testing.T) {
	b := startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": sightJS})
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": takesJS})
	a := simApp(t, startSim(t))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	var down atomic.Bool
	h := a.Handler(web.FS)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() && strings.HasPrefix(r.URL.Path, "/api/v1/") {
			panic(http.ErrAbortHandler)
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)

	covered := func(name string) {
		t.Helper()
		b.waitFor(name+": the cover has the focus", `!document.getElementById('panel-offline').hidden && document.activeElement === document.querySelector('.sode-panel__offline-box')`)
		raw, err := json.Marshal(b.call("Accessibility.getFullAXTree", map[string]any{}))
		if err != nil {
			t.Fatal(err)
		}
		if s := string(raw); !strings.Contains(s, `"value":"alert"`) || !strings.Contains(s, "Sode does not answer. Presses send nothing") {
			t.Errorf("%s: the Offline message is not in the accessibility tree", name)
		}
		for range 6 {
			realKey(b, "Tab", "Tab", 9)
			if at := b.eval(`(() => { const n = document.activeElement, r = n.getBoundingClientRect(); return n === document.body || !!n.closest('#panel-offline') || n.contains(document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)); })()`); at != true {
				t.Errorf("%s: Tab went to a control that the mouse cannot press, %v", name, b.eval(`document.activeElement.outerHTML.slice(0, 160)`))
			}
			realKeyMods(b, "Enter", "Enter", 13, 0)
			realKey(b, " ", "Space", 32)
		}
	}
	back := func(name, focus string) {
		t.Helper()
		down.Store(false)
		b.waitFor(name+": online with the focus where it was", `document.getElementById('panel-offline').hidden && `+focus)
		if n := b.eval(`takesSent`); n != 0.0 {
			t.Errorf("%s: %v takes sent by keys under the cover", name, n)
		}
	}

	signed := false
	for _, kiosk := range []bool{false, true} {
		name := fmt.Sprintf("Buttons, kiosk %v", kiosk)
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Keys","rows":1,"cols":4,"settings":{"mode":"take","guard":"hold","kiosk":%v,"askInstanceName":false},"pages":[
			{"id":"one","cells":[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":1,"c":3,"kind":"nextPage"},{"r":1,"c":4,"kind":"take"}]},
			{"id":"two","cells":[{"r":1,"c":3,"kind":"nextPage"}]}]}`, kiosk, simDst, simSrc))
		b.open(srv.URL + "/panels/" + id)
		if !signed {
			signInOnPad(b)
			signed = true
		}
		b.waitFor(name, openPanel+` && cells('destination')[0]?.textContent.includes('DSM1')`)
		b.eval(`press('destination'); press('source'); cells('nextPage')[0].focus(); true`)
		b.waitFor(name+": staged", `!cells('take')[0].disabled`)
		down.Store(true)
		covered(name)
		b.shot(fmt.Sprintf("buttons-kiosk-%v", kiosk))
		back(name, `document.activeElement === cells('nextPage')[0] && cells('destination').length === 1`)

		// The cover comes in the middle of a hold: the poll fails 300 ms after Take goes down.
		b.waitFor(name+": staged still", `!cells('take')[0].disabled`)
		b.eval(`(() => { let cut = null; window.cutPoll = () => (cut ||= (cells('take')[0].dispatchEvent(new PointerEvent('pointerdown', { bubbles: true })), after(300).then(() => { throw new TypeError('cut'); }))); return true; })()`)
		b.waitFor(name+": the cover in a hold", `!document.getElementById('panel-offline').hidden`)
		b.eval(`after(900)`)
		b.eval(`window.cutPoll = null; true`)
		back(name+", hold", `!cells('take')[0].disabled`)
	}

	for _, kiosk := range []bool{false, true} {
		name := fmt.Sprintf("Grid, kiosk %v", kiosk)
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Grid keys","type":"grid","settings":{"mode":"take","levels":[1],"kiosk":%v,"askInstanceName":false}}`, kiosk))
		b.open(srv.URL + "/panels/" + id)
		b.waitFor(name, openPanel+` && `+gridXp(3, 2)+` !== null`)
		b.eval(`document.querySelector('.sode-gridpanel__scroll').focus(); true`)
		for range 2 {
			realKey(b, "l", "KeyL", 76)
			realKey(b, "j", "KeyJ", 74)
		}
		gridCursorOn(b, name+": a crosspoint", 1, 1)
		realKey(b, " ", "Space", 32)
		b.waitFor(name+": staged", `document.getElementById('panel-staged').textContent === '1 staged'`)
		realKeyMods(b, "Enter", "Enter", 13, 0)
		b.waitFor(name+": the Confirm", `!document.getElementById('confirm').hidden`)
		down.Store(true)
		b.waitFor(name+": the cover closes the Confirm", `!document.getElementById('panel-offline').hidden && document.getElementById('confirm').hidden`)
		covered(name)
		for _, k := range []struct {
			key, code string
			vk        int
		}{{"Escape", "Escape", 27}, {"Delete", "Delete", 46}, {"j", "KeyJ", 74}, {"u", "KeyU", 85}, {"v", "KeyV", 86}} {
			realKey(b, k.key, k.code, k.vk)
		}
		gridCursorOn(b, name+": the cursor stays", 1, 1)
		if open := b.eval(`!document.getElementById('confirm').hidden`); open != false {
			t.Errorf("%s: Enter opened the Confirm under the cover", name)
		}
		b.shot(fmt.Sprintf("grid-kiosk-%v", kiosk))
		back(name, `document.activeElement === document.querySelector('.sode-gridpanel__scroll') && document.getElementById('panel-staged').textContent === '1 staged'`)
	}
	for _, e := range b.problems() {
		if !strings.Contains(e, "net::ERR_EMPTY_RESPONSE") { // the reads that the server drops
			t.Errorf("page error: %s", e)
		}
	}
}

package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

const lockPin = `[...document.querySelectorAll('.sode-lock label')].find((l) => l.textContent === 'PIN')?.control`

// lockPinPage opens path with the pad up. window.__tries counts the sign-ins that the page sends.
func lockPinPage(b *tab, url string) {
	b.t.Helper()
	b.open(url)
	b.waitFor("the PIN pad", padShown)
	b.eval(`(() => {
		window.__tries = 0;
		const send = WebSocket.prototype.send;
		WebSocket.prototype.send = function (d) { if (String(d).includes('"t":"userSignIn"')) window.__tries++; return send.call(this, d); };
		return true;
	})()`)
}

func (b *tab) typePin(pin string) {
	b.t.Helper()
	for _, d := range pin {
		realKey(b, string(d), "Digit"+string(d), int(d))
	}
}

func (b *tab) oneTry(what string) {
	b.t.Helper()
	b.eval(`new Promise((r) => setTimeout(() => r(true), 150))`)
	if n := b.eval(`window.__tries`); n != float64(1) {
		b.t.Errorf("%s sent the PIN %v times, want 1", what, n)
	}
	b.eval(`window.__tries = 0; true`)
}

// The PIN is a real field with the label PIN on each page that has the pad. It takes a click, typing, a paste and a
// fill, and each one signs in with one message. A wrong PIN is announced and tied to the field.
func TestChromeLockPinField(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.Locks = config.Locks{Main: true, Log: true, Panel: true}
	})
	srv := seamServer(t, a)
	id := makePanel(t, a, userKey(t, a, "Ana"), `{"name":"Desk grid","type":"grid","settings":{"mode":"take","levels":[1]}}`)
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})

	lockPinPage(b, srv.URL+"/")
	b.waitFor("a field with the label PIN", `!!`+lockPin)
	if got := b.eval(`(() => { const i = ` + lockPin + `; return [i.type, i.autocomplete, i.inputMode, !!i.form].join(); })()`); got != "password,current-password,none,true" {
		t.Errorf("the field (type, autocomplete, inputmode, in a form) is %v", got)
	}
	b.padName("Ana")
	// A click on the dots is a click on the field, and the kit's focus ring shows there.
	x, y := touchAt(b, `document.querySelector('.sode-lock__dots').parentElement`)
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y, "button": "left", "clickCount": 1})
	}
	b.waitFor("a click on the dots gives the field the focus", `document.activeElement === `+lockPin+` && getComputedStyle(`+lockPin+`).outlineStyle === 'solid'`)

	// The keys on the screen type into the field and leave the focus there. Letters do not stay in it.
	x, y = touchAt(b, `document.querySelector('.sode-lock__key[data-key="9"]')`)
	for _, kind := range []string{"mousePressed", "mouseReleased"} {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": x, "y": y, "button": "left", "clickCount": 1})
	}
	realKey(b, "a", "KeyA", 65)
	b.waitFor("one digit in the field", lockPin+`.value === '9' && document.activeElement === `+lockPin+` && document.querySelector('.sode-lock__dots').textContent === '●'`)
	if got := b.eval(`document.querySelector('.sode-lock__state[role="status"]')?.textContent`); got != "1 digit entered" {
		t.Errorf("the count in its live region is %v", got)
	}

	// A wrong PIN. The words stay until the next digit.
	b.typePin("999")
	const said = `document.getElementById('lock-pin-msg').textContent`
	b.waitFor("the refusal is announced and tied to the field", said+` === 'Wrong PIN.' && `+lockPin+`.getAttribute('aria-describedby').includes('lock-pin-msg') && `+lockPin+`.getAttribute('aria-invalid') === 'true'`)
	b.oneTry("a wrong PIN")
	realKey(b, "Enter", "Enter", 13)
	if n := b.eval(`window.__tries`); n != float64(0) {
		t.Errorf("Enter on the empty field sent the PIN %v times", n)
	}
	if got := b.eval(said + ` + '|' + document.getElementById('lock-pin-msg').classList.contains('bl-note--error')`); got != "Wrong PIN.|true" {
		t.Errorf("after Enter on the empty field, the error is %v", got)
	}
	b.typePin("1")
	b.waitFor("the next digit ends the error", said+` === '' && `+lockPin+`.getAttribute('aria-invalid') === 'false'`)

	// A paste that is too long is refused and not cut to a PIN that nobody typed.
	b.eval(lockPin + `.select()`)
	b.call("Input.insertText", map[string]any{"text": "123456"})
	b.waitFor("a long paste is refused", `document.querySelector('.sode-lock__pad').previousElementSibling.textContent === 'Wrong number of digits.' && `+lockPin+`.getAttribute('aria-invalid') === 'true'`)
	if n := b.eval(`window.__tries`); n != float64(0) {
		t.Errorf("a PIN that is too long went %v times", n)
	}

	gone := func(how string) {
		t.Helper()
		b.waitFor(how+" signs in", `!document.documentElement.dataset.sodeLock`)
		b.oneTry(how)
	}
	b.eval(lockPin + `.select()`)
	b.typePin("1234")
	realKey(b, "Enter", "Enter", 13)
	gone("typing on the main page")

	signOut := func() {
		t.Helper()
		b.eval(`import('./core.js').then((m) => m.emit('logout'))`)
		b.waitFor("signed out", padShown+` && document.documentElement.dataset.sodeLockOn === 'on'`)
	}

	// Settings covers Home. A real paste.
	signOut()
	lockPinPage(b, srv.URL+"/?at=settings#settings")
	b.call("Browser.grantPermissions", map[string]any{"permissions": []string{"clipboardReadWrite", "clipboardSanitizedWrite"}})
	b.eval(`navigator.clipboard.writeText('1234').then(() => true)`)
	b.padName("Ana")
	b.eval(lockPin + `.focus()`)
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyDown", "key": "v", "code": "KeyV", "windowsVirtualKeyCode": 86, "modifiers": modCtrl, "commands": []string{"paste"}})
	b.call("Input.dispatchKeyEvent", map[string]any{"type": "keyUp", "key": "v", "code": "KeyV", "windowsVirtualKeyCode": 86, "modifiers": modCtrl})
	gone("a paste in Settings")

	// A password manager: it writes both fields, can tell of it more than once, and can submit the form.
	fill := func(pin string) {
		b.eval(`(() => {
			const put = (i, v) => { i.value = v; for (const k of ['input', 'change', 'input']) i.dispatchEvent(new Event(k, { bubbles: true })); };
			document.getElementById('lock-name').focus();
			const pin = ` + lockPin + `;
			put(pin, '` + pin + `');
			put(document.getElementById('lock-name'), 'Ana');
			pin.form.requestSubmit();
			return true;
		})()`)
	}
	for _, p := range [][2]string{{"the Log", "/log"}, {"a panel page", "/panels/" + id + "?instance=Desk"}} {
		signOut()
		lockPinPage(b, srv.URL+p[1])
		fill("9999")
		b.waitFor("a wrong fill is refused", said+` === 'Wrong PIN.'`)
		b.oneTry("a wrong fill on " + p[0])
		if b.eval(`document.getElementById('lock-name-list').hidden`) != true {
			t.Errorf("a fill on %s leaves the name list open over the pad", p[0])
		}
		fill("1234")
		gone(fmt.Sprintf("a fill on %s", p[0]))
	}
	b.check()
}

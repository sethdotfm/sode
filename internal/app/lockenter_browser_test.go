package app

import "testing"

// The pad sends a PIN of the longest length on its own, and a person can still press Enter. With a slow PIN check that
// Enter must not send the PIN a second time. The page would ignore the first answer and keep the pad up, and a wrong
// PIN would count as two tries.
func TestChromeEnterAfterLastDigitSendsOnce(t *testing.T) {
	b := startBrowser(t)
	srv := seamServer(t, simApp(t, startSim(t)))
	b.open(srv.URL + "/")
	b.waitFor("Home is open", `!!document.getElementById('lock-chip-signin')?.offsetParent`)
	b.eval(loadCore)
	// The answer to the first try comes after the Enter, and one to a second try after the welcome.
	b.eval(`(() => {
		const ws = window.__core.S.ws, send = ws.send.bind(ws), take = ws.onmessage;
		window.__tries = 0;
		ws.send = (d) => { if (JSON.parse(d).t === 'userSignIn') window.__tries++; send(d); };
		ws.onmessage = (e) => {
			const m = JSON.parse(e.data);
			if (!['lockState', 'userSignInResult'].includes(m.t)) return take(e);
			setTimeout(() => take(e), m.id && window.__first && m.id !== window.__first ? 2000 : 400);
			if (m.t === 'userSignInResult') window.__first ||= m.id;
		};
		return true;
	})()`)
	tryPin := func(pin string) {
		for _, d := range pin {
			realKey(b, string(d), "Digit"+string(d), int(d))
		}
		b.waitFor("the pad sent the PIN", `window.__tries === 1`)
		realKey(b, "Enter", "Enter", 13)
	}
	b.eval(`document.getElementById('lock-chip-signin').click(); true`)
	b.waitFor("the pad", `!!document.querySelector('.sode-lock.is-on')`)
	b.padName("Ana")
	tryPin("9999")
	b.waitFor("the refusal", `document.getElementById('lock-pin').getAttribute('aria-invalid') === 'true' && !!document.querySelector('.sode-lock__msg').textContent`)
	if n := b.eval(`window.__tries`).(float64); n != 1 {
		t.Errorf("one wrong PIN went %v times", n)
	}
	b.eval(`window.__tries = 0; window.__first = 0; true`)
	tryPin("1234")
	b.waitFor("the sign-in screen goes", `document.querySelector('.sode-lock').hidden`)
	if n := b.eval(`window.__tries`).(float64); n != 1 {
		t.Errorf("one PIN went %v times", n)
	}
	b.check()
}

package app

import "testing"

// Every source label of the Grid starts at the top, so the numbers are in one row however a name wraps. The check looks
// at the Grid popup, a Grid panel, and the phone, where a name has no number.
func TestChromeGridSourceLabelsStartAtTheTop(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t, simNames(t, "src 1 CAM", "src 2 Prod ISO 9")))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	id := makePanel(t, a, ana, `{"name":"Tops","type":"grid","acts":"public","settings":{"askInstanceName":false}}`)
	inRow := func(what, part string) {
		t.Helper()
		b.waitFor(what+": the long name shows", `[...document.querySelectorAll('.sode-gridpanel__src')].some((n) => n.getClientRects().length && n.firstChild.textContent.includes('ISO 9')) && document.fonts.status === 'loaded'`)
		settle(b)
		b.shot(what)
		if got := b.eval(`(() => {
			const names = [...document.querySelectorAll('.sode-gridpanel__src:not([hidden])')].filter((n) => n.getClientRects().length && n.firstChild.textContent);
			const top = (n) => { const r = document.createRange(); r.selectNodeContents(n.querySelector('` + part + `')); return r.getClientRects()[0].top - n.getBoundingClientRect().top; };
			const tops = names.map(top), lines = new Set(names.map((n) => n.firstChild.offsetHeight));
			if (names.length < 4 || lines.size < 2) return names.length + ' names of ' + lines.size + ' heights';
			return Math.max(...tops) - Math.min(...tops) > 0.5 || tops[0] > 16 ? 'tops at ' + tops.join() : '';
		})()`); got != "" {
			t.Errorf("%s: %v", what, got)
		}
	}
	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/")
	b.waitFor("the page", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	b.eval(`document.getElementById('grid-open').click(); true`)
	inRow("popup", ".sode-gridpanel__num")
	b.open(srv.URL + "/panels/" + id)
	inRow("panel", ".sode-gridpanel__num")
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/panels/" + id)
	b.waitFor("the phone layout", `document.documentElement.dataset.layout === 'phone'`)
	inRow("phone", ".sode-gridpanel__text")
	b.check()
}

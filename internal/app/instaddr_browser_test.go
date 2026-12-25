package app

import (
	"strings"
	"testing"
)

// The Open now list gives the address of a page with no key to an Administrator, and a stand-in to its Trusted user.
func TestChromeOpenNowAddressByRole(t *testing.T) {
	for name, pin := range map[string]string{"Ada": "2468", "Cy": "4321"} {
		t.Run(name, func(t *testing.T) {
			a := panelsApp(t)
			id := makePanel(t, a, userKey(t, a, "Cy"), `{"name":"Studio A"}`)
			for addr, device := range map[string]string{"10.7.7.8": "", "10.7.7.7": "Wall"} {
				drop, _, _, ok := a.mon.openKeyless(id, addr, device, false, func() {})
				if !ok {
					t.Fatal("no room for the page")
				}
				t.Cleanup(drop)
			}
			srv := seamServer(t, a)
			b := startBrowser(t)
			b.open(srv.URL + "/panels")
			b.waitFor("PIN pad", `!!document.querySelector('.sode-lock__key[data-key="1"]')?.offsetParent`)
			b.padName(name)
			for _, d := range pin {
				b.eval(`document.querySelector('.sode-lock__key[data-key="` + string(d) + `"]').click()`)
			}
			b.eval(`document.querySelector('.sode-lock__key[data-key="enter"]').click()`)
			b.waitFor("the panel", `!!document.querySelector('.sode-ov__item[data-id="`+id+`"]')`)
			b.eval(`document.querySelector('.sode-ov__item[data-id="` + id + `"]').click(); true`)
			b.waitFor("two pages", `document.querySelectorAll('#panels-open .sode-ov__inst').length === 2`)
			b.waitFor("the Lock gone", `!document.documentElement.hasAttribute('data-sode-lock') && document.getAnimations().every((x) => x.playState !== 'running' || x.effect.getTiming().iterations === Infinity)`)
			b.shot(name)
			text, _ := b.eval(`document.getElementById('panels-open').textContent`).(string)
			admin := name == "Ada"
			if strings.Contains(text, "from 10.7.7.7") != admin || strings.Contains(text, "10.7.7.8") != admin || strings.Contains(text, instAlias("10.7.7.8")) == admin {
				t.Errorf("Open now: %q", text)
			}
		})
	}
}

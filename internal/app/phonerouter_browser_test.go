package app

import (
	"fmt"
	"testing"
)

// The phone's router button gives a number with no prefix its router, for Source and Destination apart. Two routers: a
// press goes to the other one. Three: a press opens a list over the button, whole in the screen.
func TestChromePhoneRouterButton(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t, simNames(t, "src 11 Truck Cam", "dst 3 Truck Mon"))})
	srv := seamServer(t, a)
	key := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, key, uids[0], "CAM 2")
	waitRouterRead(t, a, key, uids[1], "Truck Mon")
	v := phoneViews[3]
	b.phoneOpen(v, srv.URL)
	b.waitFor("the button", `document.getElementById('m-src-router').innerText === 'Router A' && document.getElementById('m-src-router').offsetParent !== null`)
	b.shot("rest")
	b.phoneTap("#m-src-router")
	b.waitFor("router B", `document.getElementById('m-src-router').innerText === 'Router B' && document.querySelector('#m-dst-router .sode__allword > span').textContent === 'Router A'`)
	b.phoneType(v, "src", "12")
	b.waitFor("the number is on router B", `/Truck Cam/.test(document.querySelector('#m-matches [aria-selected="true"]')?.textContent)`)
	b.shot("typing")
	b.phoneTap("#m-src-router")
	b.waitFor("the typed number moves to router A", `document.getElementById('m-src').value === 'A.12' && !/Truck/.test(document.querySelector('#m-matches [aria-selected="true"]')?.textContent || 'Truck')`)
	if !b.eval(`document.activeElement === document.getElementById('m-src')`).(bool) {
		t.Error("the press took the focus from the field")
	}
	b.check()
}

func TestChromePhoneRouterList(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t), startSim(t)})
	srv := seamServer(t, a)
	key := userKey(t, a, "Ana")
	for _, u := range routerUIDs(a) {
		waitRouterRead(t, a, key, u, "CAM 2")
	}
	b.phoneOpen(phoneViews[3], srv.URL)
	b.phoneTake()
	for _, v := range phoneViews {
		b.phoneOpen(v, srv.URL)
		b.waitFor("Last", `!!document.querySelector('#m-last-chip:enabled')`)
		b.shot("rest-" + v.scale + fmt.Sprint(v.w))
		b.phoneType(v, "src", "CAM")
		b.waitFor("the matches", `document.querySelectorAll('#m-matches [role="option"]').length > 5`)
		b.stillBoxes("#m-go")
		b.shot("typing-" + v.scale + fmt.Sprint(v.w))
		b.phoneTap("#m-src-router")
		b.waitFor("the list", `!!document.querySelector('.sode-m__router--src .sode__router-menu:not([hidden])')`)
		b.shot("list-" + v.scale + fmt.Sprint(v.w))
		item := `.sode-m__router--src li:nth-child(%d) .bl-menu__item`
		if bad := b.eval(phoneInView(fmt.Sprintf(item, 1), fmt.Sprintf(item, 2), fmt.Sprintf(item, 3), "#m-src", "#m-go", "#m-cancel")).(string); bad != "" {
			t.Errorf("%s: %s", v, bad)
		}
		b.phoneTap(fmt.Sprintf(item, 3))
		b.waitFor("router C", `document.getElementById('m-src-router').innerText === 'Router C' && document.getElementById('m-src').value === 'C.CAM' && !!document.querySelector('.sode-m__router--src .sode__router-menu[hidden]')`)
		b.eval(`localStorage.removeItem('sode-box-routers'); document.getElementById('m-cancel').click(); document.activeElement.blur(); true`)
	}
	b.check()
}

// Cancel keeps its place and is off while there is nothing to cancel.
func TestChromePhoneCancelOffWithNothing(t *testing.T) {
	b, _, url := phoneApp(t)
	v := phoneViews[3]
	b.phoneOpen(v, url)
	off := `document.getElementById('m-cancel').disabled`
	b.waitFor("Cancel is off", off)
	b.phoneType(v, "src", "")
	b.waitFor("Cancel is on while a field has the focus", `!`+off)
	b.eval(`document.activeElement.blur(); true`)
	b.waitFor("Cancel is off again", off)
	b.phoneType(v, "src", "CAM 2")
	b.eval(`document.activeElement.blur(); true`)
	b.waitFor("the end of the typing", `!document.getElementById('mobile-view').classList.contains('sode-m--typing')`)
	if b.eval(off).(bool) {
		t.Error("Cancel is off with text in the field")
	}
	b.eval(`document.getElementById('m-cancel').click(); true`)
	b.waitFor("Cancel clears the field and goes off", off+` && document.getElementById('m-src').value === ''`)
	b.check()
}

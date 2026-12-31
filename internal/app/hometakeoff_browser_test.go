package app

import (
	"testing"
)

// Hard rule 8 (AGENTS.md) on the main page: Take is off when the destination is protected or its router is down. The reason is
// in its tip. What is under the boxes says that the router is down. A press still gives the reason in the banner.
func TestChromeHomeTakeOff(t *testing.T) {
	b := startBrowser(t)
	simA, _ := startSimStoppable(t, simNames(t, "src 2 CAM 1", "dst 1 PGM", "dst 7 RECORD"), "SIM_PROTECTS=7:1:112")
	simB, stopB := startSimStoppable(t, simNames(t, "src 2 VAN CAM", "dst 1 VAN RETURN"))
	a := simRoutersApp(t, []string{simA, simB})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uid := routerUIDs(a)
	waitRouterRead(t, a, ana, uid[0], "RECORD")
	waitRouterRead(t, a, ana, uid[1], "VAN CAM")
	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/")
	b.waitFor("the names", `import('/core.js').then((m) => [...m.S.routers].length === 2 && m.routerData(m.S.routers[1].uid).dstBy.size > 0)`)
	fill := func(k, router, n string) {
		popTyped(b, k, router+"."+n)
	}
	take := `document.getElementById('patch')`
	off := func(why string) string {
		return take + `.getAttribute('aria-disabled') === 'true' && ` + take + `.dataset.sodeTip.includes('` + why + `') && !` + take + `.classList.contains('bl-btn--commit')`
	}
	on := take + `.getAttribute('aria-disabled') === 'false' && ` + take + `.classList.contains('bl-btn--commit')`

	fill("src", "A", "3")
	fill("dst", "A", "2")
	b.waitFor("Take is on for a route that can go", on)
	b.eval(`document.getElementById('clear-all').click(); true`)
	fill("src", "A", "3")
	fill("dst", "A", "8")
	b.waitFor("a protected destination puts Take off, and says why", off("Protected"))
	b.shot("protected")
	b.eval(`document.getElementById('clear-all').click(); true`)
	fill("src", "B", "3")
	fill("dst", "B", "2")
	b.waitFor("Take is on for router B", on)
	stopB()
	b.waitFor("the router goes down, so Take is off and says why", off("Router B is down."))
	b.waitFor("the destination says that its router is down", `document.getElementById('dst-under').textContent.includes('Router B is down. You cannot patch it now.')`)
	b.shot("router-down")
	laidOut(b)
	spots := buttonSpots("#src", "#dst", "#patch", "#clear-all")
	was := b.eval(spots)
	b.eval(take + `.click(); true`)
	b.waitFor("a press gives the reason", `document.getElementById('result').textContent.includes('not connected to Router B')`)
	if got := b.eval(spots); got != was {
		t.Errorf("the boxes moved from %v to %v", was, got)
	}
	b.check()
}

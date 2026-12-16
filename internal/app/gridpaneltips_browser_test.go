package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// hoverAt moves the mouse to the middle of the element that the JS expression el gives, in two moves. The first move
// makes the Grid set the Via tip area. The tip shows for the area under the second move.
func hoverAt(b *tab, el string) {
	r := b.eval(`(() => { const r = ` + el + `.getBoundingClientRect(); return [r.left + r.width / 2, r.top + r.height / 2]; })()`).([]any)
	for i := 0; i < 2; i++ {
		b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": r[0], "y": r[1].(float64) + float64(i)})
	}
}

// The Grid's tip areas (gridpanelnodes.js) cover their node, so a tip is read from the shown .sode__tip. A crosspoint
// that a tie line feeds shows its Via chain, and a destination that the router holds protected shows who holds it.
func TestChromeGridPanelTipAreas(t *testing.T) {
	b := startBrowser(t, mouseFlags...)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 11 From A", "dst 3 Stage Mon", "dst 4 Stage Mon 2"))
	a := simRoutersApp(t, []string{simA, simB})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Stage Mon")
	const tie = "aaaaaaaaaaaaaaa2"
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{{ID: tie, Name: "TIE 2", From: config.Ref{Router: uids[0], N: 6}, To: config.Ref{Router: uids[1], N: 12}}}
	})
	grid := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Wall","type":"grid","settings":{"mode":"instant","levels":{%[1]q:[1]}},
		"sources":{"members":[{"router":%[1]q,"n":%[3]d},{"router":%[2]q,"n":12}]},
		"destinations":{"members":[{"router":%[2]q,"n":4}]},"tieLines":{"mode":"reserved","reserved":[%[4]q]}}`, uids[0], uids[1], simSrc, tie))

	b.open(srv.URL + "/panels/" + grid + "?instance=Desk")
	signInOnPad(b)
	b.waitFor("the lock screen goes", `!document.querySelector('.sode-lock.is-on')`)
	bDst := itemSpan + 4
	b.waitFor("the crosspoint across routers", gridXp(simSrc, bDst)+` !== null`)
	b.eval(gridXp(simSrc, bDst) + `.click(); true`)
	routerTallyHas(t, a, ana, uids[1], 4, 12)
	b.waitFor("the crosspoint shows the Via mark", gridXp(itemSpan+12, bDst)+`.dataset.tieVia !== undefined`)
	hoverAt(b, gridXp(itemSpan+12, bDst))
	b.waitFor("nothing covers the crosspoint", `(() => { const r = `+gridXp(itemSpan+12, bDst)+`.getBoundingClientRect(); return !!document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2)?.closest(".sode-gridpanel__xp"); })()`)
	hoverAt(b, gridXp(itemSpan+12, bDst))
	b.waitFor("the Via tip shows the chain", `(() => { const t = document.querySelector('body > .sode__tip'); return !t.hidden && t.textContent.includes('Via TIE 2'); })()`)
	// A paint that changes the Via words changes the tip text in place.
	b.waitFor("the tip area sits in the crosspoint", gridXp(itemSpan+12, bDst)+`.querySelector('.sode-gridpanel__tip') !== null`)
	b.waitFor("Select All has its tip", `document.getElementById('panel-lvl-all')?.closest('[data-bl-tip]')?.dataset.blTip === 'All levels, or none'`)

	// The main page's Grid popup: Rec B (12) is protected in the simulator, and its mark carries the holder's tip.
	sim := startSim(t)
	a2 := simApp(t, sim)
	srv2 := seamServer(t, a2)
	key := userKey(t, a2, "Ana")
	waitNamesAndTally(t, a2, key)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv2.URL + "/")
	b.waitFor("17 level picks", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	b.eval(`document.getElementById('grid-open').click(); true`)
	b.waitFor("the popup", `!document.getElementById('grid-pop').hidden`)
	gridShow(b, 12, 12)
	dst := `document.querySelector('#grid-pop .sode-gridpanel__dst[data-dst="12"]:not([hidden])')`
	b.waitFor("the popup shows Rec B protected", `!!`+dst+` && `+dst+`.classList.contains('bl-xpt--protected')`)
	hoverAt(b, dst+`.querySelector('.sode-gridpanel__prot')`)
	b.waitFor("the protected mark's tip names the hold", `(() => { const t = document.querySelector('body > .sode__tip'); return !t.hidden && t.textContent === 'Router lock by another system (device 9)'; })()`)
}

package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// typeOver puts text in the box with this id as a person does, over what it holds.
func typeOver(b *tab, id, text string) {
	b.t.Helper()
	b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.select(); return true; })()`)
	b.call("Input.insertText", map[string]any{"text": text})
}

// A router prefix and a dot lists the items of that router from number 1. This is for the main page, the Grid's Find
// boxes and the phone. Nothing is picked before a move or more text, so Enter, Tab and Next pick nothing.
func TestChromeRouterDotLists(t *testing.T) {
	b := startBrowser(t)
	simA, simB := startSim(t, "SIM_SOURCES=2690"), startSim(t, simNames(t, "src 0 Truck Bars", "src 1 Truck Cam", "dst 0 Truck Mon"))
	a := simRoutersApp(t, []string{simA}, func(c *config.Config) { c.Routers[0].Title = "Studio" })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	first := func(menu string) string {
		return `(document.querySelector('#` + menu + ` [role=option]')?.textContent || '').replace(/\s/g, '')`
	}
	lit := func(menu string) string {
		return `document.querySelectorAll('#` + menu + ` [aria-selected=true], #` + menu + ` .sode-cursor').length`
	}

	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/")
	b.waitFor("the names", `document.documentElement.dataset.conn === 'up' && !!document.getElementById('src').offsetParent`)
	b.waitFor("the one router's sources", loadCore+`.then(() => window.__core.routerData('').srcs.length === 2690)`)

	// One router: Sode hides the prefix, and A. lists the sources too.
	typeOver(b, "src", "A.")
	b.waitFor("one router: every source from number 1", first("src-menu")+`.startsWith('1') && document.getElementById('src-count').textContent.includes('2690')`)
	if n := b.eval(`document.querySelectorAll('#src-menu [role=option]').length`).(float64); n > 200 {
		t.Errorf("%v rows drawn at once", n)
	}
	realKeyMods(b, "e", "KeyE", 69, modCtrl)
	b.waitFor("Ctrl+e with nothing picked opens the Grid", `!!document.getElementById('grid-pop') && !document.getElementById('grid-pop').hidden && !!document.querySelector('#grid-pop .sode-gridpanel__xp:not([hidden])')`)
	b.waitFor("nothing is picked", `document.getElementById('src').value === 'A.'`)
	b.eval(gridFindBox("srcs") + `.focus(); true`)
	at := b.eval(gridCursor)
	b.call("Input.insertText", map[string]any{"text": "a."})
	count := `document.querySelector('#grid-pop .sode-gridpanel__find[data-kind="srcs"] .sode-gridpanel__find-count').textContent`
	b.waitFor("one router: Find matches every source", count+` === '2690 matches'`)
	if got := b.eval(gridCursor); got != at {
		t.Errorf("Find moved the cursor from %v to %v before a step", at, got)
	}
	b.shot("grid-one")
	b.noClip("the count is whole", ".sode-gridpanel__find-count")
	if got := b.eval(gridFound("srcs")); got != "" {
		t.Errorf("Find marks %v before a step", got)
	}
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter goes to the first source", count+` === '1 of 2690' && `+gridFound("srcs")+`.startsWith('0,1,2')`)
	realKeyMods(b, "e", "KeyE", 69, modCtrl)
	b.waitFor("the Grid closes", `document.getElementById('grid-pop').hidden`)

	if err := a.commit(func(c *config.Config) error {
		rc := c.DefaultRouter()
		rc.UID, rc.Prefix, rc.Title, rc.Address = "", "B", "Truck", simB
		c.Routers = append(c.Routers, rc)
		return nil
	}, commitOpts{}); err != nil {
		t.Fatal(err)
	}
	waitRouterRead(t, a, ana, routerUIDs(a)[1], "Truck Mon")
	b.open(srv.URL + "/")
	b.waitFor("two routers", `document.documentElement.dataset.conn === 'up' && !document.getElementById('src-router').hidden`)
	b.waitFor("the names of both", loadCore+`.then(() => window.__core.S.routers.every((r) => window.__core.routerData(r.uid).srcs.length > 0))`)

	for _, x := range [][3]string{{"src", "B.", "B.1TruckBars"}, {"src", "B ", "B.1TruckBars"}, {"src", "Truck ", "B.1TruckBars"}, {"dst", "B.", "B.1TruckMon"}} {
		k, text, want := x[0], x[1], x[2]
		b.eval(`document.getElementById('clear-all').click(); true`)
		if k == "dst" {
			popTyped(b, "src", "CAM 1") // else Enter goes to the empty Source box
		}
		typeOver(b, k, text)
		b.waitFor(fmt.Sprintf("%q lists router B", text), first(k+"-menu")+` === '`+want+`' && `+lit(k+"-menu")+` === 0`)
		for _, key := range [][2]any{{"Enter", 13}, {"Tab", 9}} {
			realKey(b, key[0].(string), key[0].(string), key[1].(int))
			if got := b.eval(`[document.activeElement.id, document.getElementById('` + k + `').value, document.getElementById('` + k + `-id').textContent.trim(), document.getElementById('confirm').hidden].join('|')`); got != k+"|"+text+"||true" {
				t.Errorf("%v after %q: focus, text, pick and Confirm are %v", key[0], text, got)
			}
		}
	}
	typeOver(b, "src", "B.")
	b.waitFor("the list again", first("src-menu")+` === 'B.1TruckBars'`)
	b.shot("home")
	b.call("Input.insertText", map[string]any{"text": "2"})
	b.waitFor("a number narrows it", first("src-menu")+` === 'B.2TruckCam' && `+lit("src-menu")+` === 1`)
	typeOver(b, "src", "B.")
	b.waitFor("the list to move in", first("src-menu")+` === 'B.1TruckBars' && `+lit("src-menu")+` === 0`)
	realKey(b, "ArrowDown", "ArrowDown", 40)
	b.waitFor("the first move marks number 1", lit("src-menu")+` === 1`)
	realKey(b, "Tab", "Tab", 9)
	b.waitFor("Tab picks the marked row", `document.getElementById('src-id').textContent.trim() === 'B.1' && document.getElementById('src').value === 'Truck Bars'`)

	v := phoneViews[3]
	b.phoneOpen(v, srv.URL)
	b.waitFor("the names on the phone", loadCore+`.then(() => window.__core.routerData('').srcs.length === 2690)`)
	b.phoneType(v, "src", "A.")
	b.waitFor("the phone lists router A", first("m-matches")+`.startsWith('A.1') && `+lit("m-matches")+` === 0`)
	laidOut(b)
	b.shot("phone")
	b.phoneTap("#m-go")
	b.waitFor("Next picks nothing and says so", `document.getElementById('m-nomatch').textContent === 'Choose one' && document.getElementById('m-bar').dataset.step === 'src'`)
	b.shot("phone-next")
	rows := `document.querySelectorAll('#m-matches [role=option]').length`
	was := b.eval(rows).(float64)
	b.eval(`(() => { const m = document.getElementById('m-matches'); m.scrollTop = -m.scrollHeight; return true; })()`)
	b.waitFor("more rows come as the list scrolls up", fmt.Sprintf(`%s > %v`, rows, was))
	b.eval(`document.querySelector('#m-matches [role=option]:nth-child(3)').click(); true`)
	b.waitFor("a tap on a row picks it", `document.getElementById('m-bar').dataset.step === 'dst' && document.querySelector('.sode-m__sum-row--src').textContent.includes('A.3')`)
	b.check()
}

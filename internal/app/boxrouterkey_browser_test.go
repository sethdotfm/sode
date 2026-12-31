package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// boxRouterPlace gives each fault in the place of the router buttons. The button is directly under its box, and its text
// starts at the left edge of the box. Show all is on the same line or on the next one.
const boxRouterPlace = `['src', 'dst'].flatMap((k) => {
	const out = [], r = (e) => e.getBoundingClientRect();
	const box = r(document.getElementById(k)), btn = document.getElementById(k + '-router'), all = r(document.querySelector('#' + k + '-all > button'));
	const text = document.createRange();
	text.selectNodeContents(btn);
	if (Math.abs(r(text).left - box.left) > 1) out.push(k + ': the text starts at ' + r(text).left.toFixed(1) + ', the box at ' + box.left.toFixed(1));
	if (r(btn).top < box.bottom || r(btn).top - box.bottom > 8) out.push(k + ': the button is ' + (r(btn).top - box.bottom).toFixed(1) + ' px under the box');
	if (Math.abs(all.top - r(btn).top) > 2 && Math.abs(all.top - r(btn).bottom) > 2) out.push(k + ': Show all is at ' + all.top.toFixed(1) + ', the button at ' + r(btn).top.toFixed(1));
	return out;
}).join('; ')`

// Alt+r in the Source or Destination box changes the router of that box. With one router it does nothing. With two it
// goes to the other one, also in an open list and with text in the box. With three it opens the list of the routers,
// which has its own keys. The button keeps its size with a long prefix, and nothing in the boxes row moves.
func TestChromeBoxRouterKey(t *testing.T) {
	b := startBrowser(t)
	simA := startSim(t)
	simB := startSim(t, simNames(t, "src 11 Truck Cam", "dst 3 Truck Mon"))
	simC := startSim(t, simNames(t, "src 11 Remote Cam", "dst 3 Remote Mon"))
	a := simRoutersApp(t, []string{simA}, func(c *config.Config) { c.Routers[0].Title = "Studio" })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	add := func(prefix, title, addr string) {
		t.Helper()
		if err := a.commit(func(c *config.Config) error {
			rc := c.DefaultRouter()
			rc.UID, rc.Prefix, rc.Title, rc.Address = "", prefix, title, addr
			c.Routers = append(c.Routers, rc)
			return nil
		}, commitOpts{}); err != nil {
			t.Fatal(err)
		}
	}
	key := func() { realKeyMods(b, "®", "KeyR", 82, modAlt) } // a Mac types ® for it
	shown := func(k string) string { return `document.getElementById('` + k + `-router').innerText.trim()` }
	menu := `document.querySelector('.sode__box--src .sode__router-menu')`
	first := `(document.getElementById('src-opt-0')?.textContent || '').replace(/\s/g, '')`
	still := func(what, until string) {
		t.Helper()
		b.stillStart(".sode__boxes", "#src-router")
		key()
		b.waitFor(what, until)
		for _, bad := range b.stillStop(`''`) {
			t.Errorf("%s: %s", what, bad)
		}
	}
	place := func(what string) {
		t.Helper()
		laidOut(b)
		if bad := b.eval(boxRouterPlace); bad != "" {
			t.Errorf("%s: %v", what, bad)
		}
	}

	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/")
	b.waitFor("the names", `document.documentElement.dataset.conn === 'up' && !!document.getElementById('src').offsetParent`)
	b.eval(`window.__got = []; window.addEventListener('keydown', (e) => window.__got.push(e.defaultPrevented)); document.getElementById('src').focus(); true`)
	key()
	if got := b.eval(`window.__got.join() + document.getElementById('src-router').hidden`); got != "falsetrue" {
		t.Errorf("one router: the key was used, or the button shows: %v", got)
	}

	add("WW", "Truck", simB)
	waitRouterRead(t, a, ana, routerUIDs(a)[1], "Truck Mon")
	b.waitFor("the buttons", shown("src")+` === 'Router A' && `+shown("dst")+` === 'Router A'`)
	place("two routers")
	b.eval(`document.getElementById('src').focus(); true`)
	still("the other router", shown("src")+` === 'Router WW'`)
	b.waitFor("only that box changes, and it keeps the focus", shown("dst")+` === 'Router A' && document.activeElement.id === 'src' && document.getElementById('src').value === ''`)
	b.waitFor("the change is said", `document.querySelector('.sode__box--src [role=status]').textContent === 'Router WW (Truck)'`)
	place("the longer prefix")
	b.eval(`document.querySelector('#src-all > button').click(); true`)
	b.waitFor("the list of router WW", first+`.startsWith('WW.')`)
	key()
	b.waitFor("the open list goes to router A", shown("src")+` === 'Router A' && `+first+`.startsWith('A.')`)
	b.call("Input.insertText", map[string]any{"text": "12"})
	b.waitFor("a match on router A", first+`.startsWith('A.12')`)
	still("the text goes to router WW", first+` === 'WW.12TruckCam' && `+shown("src")+` === 'Router WW'`)
	b.eval(`document.getElementById('dst').focus(); true`)
	key()
	b.waitFor("the Destination box", shown("dst")+` === 'Router WW' && `+shown("src")+` === 'Router WW'`)
	b.eval(`document.getElementById('lvl').focus(); true`)
	key()
	b.eval(`document.getElementById('clear-all').click(); document.getElementById('src').focus(); true`)
	for _, w := range []int{1920, 1100, 700} {
		sizeTo(b, w, 900)
		place(fmt.Sprint(w, " px"))
	}
	setComposerPrefs(b, "2", "130")
	place("Scale 130")
	setComposerPrefs(b, "2", "100")
	sizeTo(b, 1440, 900)

	add("C", "Remote", simC)
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[2], "Remote Mon")
	b.waitFor("three routers", `!!document.querySelector('#src-router .bl-icon')`)
	b.eval(`document.querySelector('#src-all > button').click(); true`)
	b.waitFor("the match list", `!document.getElementById('src-menu').hidden`)
	key()
	b.waitFor("the list of the routers, and not the match list under it", `!`+menu+`.hidden && document.getElementById('src-menu').hidden && document.activeElement.id === 'src'
		&& `+menu+`.querySelector('.active').textContent.includes('Truck')`)
	b.shot("router-list")
	key()
	b.waitFor("the key closes the list", menu+`.hidden`)
	key()
	b.waitFor("the list again", `!`+menu+`.hidden`)
	realKey(b, "ArrowDown", "ArrowDown", 40)
	b.waitFor("the marked router is said", `document.querySelector('.sode__box--src [role=status]').textContent === 'Router C (Remote), 3 of 3'`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("router C", menu+`.hidden && `+shown("src")+` === 'Router C' && document.activeElement.id === 'src'`)
	key()
	b.waitFor("the list for Esc", `!`+menu+`.hidden`)
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc closes the list only", menu+`.hidden && !document.documentElement.hasAttribute('data-keys-on')`)
	key()
	b.waitFor("the list for typing", `!`+menu+`.hidden`)
	realKey(b, "1", "Digit1", 49)
	b.waitFor("typing closes the list and searches", menu+`.hidden && document.getElementById('src').value === '1' && !document.getElementById('src-menu').hidden`)
	b.check()
}

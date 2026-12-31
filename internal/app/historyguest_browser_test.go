package app

import (
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// A take by a signed-out browser says Guest in its History row and in each line of a stacked row. An Administrator reads
// the same words. No row shows its address.
func TestChromeHistorySaysGuest(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	now := time.Now()
	take := func(client string, src, dst int) {
		a.record(&logstore.Entry{Time: now, Client: client, Src: src, SrcName: "CAM", Dst: dst, DstName: "MON", Levels: []int{1}, Prev: [][2]int{}, OK: true})
	}
	take("10.7.7.7", 3, 1)
	take("10.7.7.7", 4, 2)
	take("Ana", 5, 2)
	take("10.7.7.8", 6, 2)
	page := stillPage{tab: b, url: srv.URL}
	page.home(false)
	who := func(root string) string {
		return `[...document.querySelectorAll('` + root + ` .sode__hist-by')].filter((n) => n.offsetParent).map((n) => n.textContent).join()`
	}
	open := `(() => { const d = [...document.querySelectorAll('#history [aria-expanded]')].find((n) => n.offsetParent && /3 changes/.test(n.getAttribute('aria-label') || '')); d?.click(); return !!d; })()`
	noAddr := ` && !document.getElementById('history').textContent.includes('10.7.7.')`
	b.waitFor("Guest in a plain and a stacked row", who("#history")+` === 'by Guest,by Guest'`+noAddr)
	b.waitFor("the stacked row", open)
	b.waitFor("each change names who made it", who("#history .sode__step")+` === 'by Guest,by Ana,by Guest'`+noAddr)
	b.shot("guest")
	page.home(true)
	b.waitFor("the stacked row on the phone", strings.NewReplacer("#history", "#m-recent-list", "/3 changes/", "/^Changes/").Replace(open))
	b.waitFor("the phone names who made each change", who("#m-recent-list .sode__step")+` === 'by Guest,by Ana,by Guest'`)
	b.eval(`[...document.querySelectorAll('#m-recent-list .sode__step')].find((n) => n.offsetParent).scrollIntoView({ block: 'center' }); true`)
	b.shot("phone")
	page.home(false)
	b.waitFor("the stacked row again", open)
	realClick(b, "#lock-chip-signin")
	signInAs(b, "Ana", "1234")
	b.waitFor("an Administrator reads the same words", who("#history .sode__step")+` === 'by Guest,by Ana,by Guest'`+noAddr)
	b.check()
}

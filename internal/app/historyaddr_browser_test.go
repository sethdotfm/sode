package app

import (
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// The History rows of the main page follow the sign-in. Only an Administrator reads the address of a browser, and it goes
// from the page at Sign out.
func TestChromeHistoryAddressFollowsSignIn(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	for i := range 12 {
		a.record(&logstore.Entry{Time: time.Now(), Client: "Ana", BrowserOf: "10.7.7.7", Src: 3, SrcName: "CAM 4", Dst: i + 1, DstName: "MON", Levels: []int{1}, Prev: [][2]int{}, OK: true})
	}
	rows := `[...document.querySelectorAll('#history .sode__hist-by')].filter((n) => n.offsetParent)`
	all := func(text string) string {
		return `(() => { const r = ` + rows + `; return r.length >= 10 && r.every((n) => n.textContent.includes('` + text + `')); })()`
	}
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 1300, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("a Guest reads no address", all("by Ana (stepped in)"))
	b.shot("guest")
	realClick(b, "#lock-chip-signin")
	signInAs(b, "Ana", "1234")
	b.waitFor("an Administrator reads it", all("by Ana (browser of 10.7.7.7)"))
	b.shot("administrator")
	b.reload()
	b.waitFor("also after a reload", all("by Ana (browser of 10.7.7.7)"))
	realClick(b, "#lock-chip-more")
	b.waitFor("the chip menu", `[...document.querySelectorAll('[role=menuitem]')].some((n) => n.offsetParent && n.textContent.trim().startsWith('Sign out'))`)
	b.eval(`[...document.querySelectorAll('[role=menuitem]')].find((n) => n.offsetParent && n.textContent.trim().startsWith('Sign out')).click(); true`)
	b.waitFor("signed out, and no address is left", all("by Ana (stepped in)")+` && !document.body.textContent.includes('10.7.7.7')`)
	b.check()
}

package app

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// The History search with two routers of the same numbers (A.6 and B.6). The list offers the item of each router, and
// a pick finds the takes of its own router only.
func TestChromeHistorySearchOfEachRouter(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t)}, func(c *config.Config) {
		c.Users[0].Role = config.RoleAdministrator
	})
	srv := seamServer(t, a)
	key := userKey(t, a, "Ana")
	for _, uid := range routerUIDs(a) {
		waitRouterRead(t, a, key, uid, "DSM1")
		body := fmt.Sprintf(`{"routes":[{"src":{"router":%[1]q,"n":3},"dst":{"router":%[1]q,"n":5},"levels":[1]}]}`, uid)
		if rec := apiPost(a, "/api/v1/takes", key, body, nil); rec.Code != http.StatusOK {
			t.Fatalf("take: %d %s", rec.Code, rec.Body)
		}
	}
	const (
		rows  = `[...document.querySelectorAll('#history .sode__lbl-n')].map((x) => x.textContent)`
		menu  = `[...document.querySelectorAll('#history-search [data-search-dst] ~ .sode__menu [role="option"]')].filter((x) => x.offsetParent).map((x) => x.textContent)`
		chips = `[...document.querySelectorAll('#history-search .sode__search-chip .sode__lbl-n')].map((x) => x.textContent).join()`
	)
	typeDst := func(text string) {
		b.eval(fmt.Sprintf(`(() => { const i = document.querySelector('#history-search [data-search-dst]'); i.focus(); i.value = %q; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`, text))
	}
	b.open(srv.URL + "/")
	b.waitFor("both takes", `(() => { const n = `+rows+`; return n.includes('A.6') && n.includes('B.6'); })()`)
	typeDst("6")
	b.waitFor("a number offers both routers", `(() => { const m = `+menu+`; return m.some((x) => x.startsWith('A.6DSM')) && m.some((x) => x.startsWith('B.6DSM')); })()`)
	typeDst("B.6")
	b.waitFor("the item of router B first", menu+`[0]?.startsWith('B.6DSM')`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("only the take of router B", `(() => { const n = `+rows+`; return `+chips+` === 'B.6' && n.includes('B.6') && !n.includes('A.6'); })()`)
	typeDst("A.6")
	b.waitFor("the item of router A first", menu+`[0]?.startsWith('A.6DSM')`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("a second pick with the same number", `(() => { const n = `+rows+`; return `+chips+` === 'B.6,A.6' && n.includes('B.6') && n.includes('A.6'); })()`)
	b.check()
}

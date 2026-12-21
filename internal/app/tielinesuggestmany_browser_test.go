package app

import (
	"fmt"
	"math"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// Settings > Routers > Tie lines with 64 suggestions, 32 each way between two routers. They show in two groups by
// link direction. After one Accept or Dismiss the next suggestion takes the same place on the screen, with the focus
// on it. Select all with Accept selected, Dismiss selected and a group's Accept all act on many at once.
func TestChromeSettingsTieLineSuggestionsMany(t *testing.T) {
	b := startBrowser(t)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1920, "height": 1080, "deviceScaleFactor": 1, "mobile": false})
	var namesA, namesB []string
	for i := 1; i <= 32; i++ {
		namesA = append(namesA, fmt.Sprintf("dst %d TIE AB %d", i, i), fmt.Sprintf("src %d TIE BA %d", i, i))
		namesB = append(namesB, fmt.Sprintf("src %d TIE AB %d", i, i), fmt.Sprintf("dst %d TIE BA %d", i, i))
	}
	simA := startSim(t, simNames(t, namesA...))
	simB := startSim(t, simNames(t, namesB...))
	a := simRoutersApp(t, []string{simA, simB}, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "TIE BA 32")
	waitRouterRead(t, a, ana, uids[1], "TIE BA 32")

	b.open(srv.URL + "/")
	b.waitFor("names", `(() => { const t = document.getElementById('src'); t.value = 'TIE'; t.dispatchEvent(new Event('input', { bubbles: true })); return !!document.getElementById('src-opt-0'); })()`)
	b.eval(`document.getElementById('settings-open').click(); true`)
	b.waitFor("Sign in in Settings", `!!document.getElementById('account-login')?.offsetParent`)
	b.eval(`document.getElementById('account-login').click(); true`)
	signInAs(b, "Ana", "1234")
	group := func(i int) string { return fmt.Sprintf(`#tielines-suggest-list [data-pair]:nth-child(%d)`, i) }
	b.waitFor("two groups of 20", `document.querySelectorAll('#tielines-suggest-list [data-pair]').length === 2 && document.querySelectorAll('`+group(1)+` [data-ends]').length === 20 && document.querySelectorAll('`+group(2)+` [data-ends]').length === 20`)
	heads := b.eval(`[...document.querySelectorAll('#tielines-suggest-list [data-pair] .sode__pgroup-name')].map((e) => e.textContent).join('|')`)
	if heads != "A to B, 32 suggestions|B to A, 32 suggestions" {
		t.Errorf("group heads %q", heads)
	}
	b.eval(`document.querySelector('` + group(1) + `').scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
	b.shot("many")

	// One Accept, then one Dismiss, in the fourth row: the next suggestion comes into the same place.
	slot := group(1) + ` [data-ends]:nth-child(4)`
	for _, act := range []string{"Accept", "Dismiss"} {
		key := b.eval(`document.querySelector('` + slot + `').dataset.ends`).(string)
		others := `[...document.querySelectorAll('` + group(1) + ` [data-ends]')].filter((_, i) => i !== 3).map((r) => r.dataset.ends).join()`
		was := b.eval(others)
		top := b.eval(`document.querySelector('` + slot + ` [aria-label^="` + act + `"]').getBoundingClientRect().top`).(float64)
		b.eval(`document.querySelector('` + slot + ` [aria-label^="` + act + `"]').click(); true`)
		b.waitFor(act+" fills the place", `(() => { const r = document.querySelector('`+slot+`'); return r && r.dataset.ends !== '`+key+`' && document.querySelectorAll('`+group(1)+` [data-ends]').length === 20 && document.activeElement === r.querySelector('[aria-label^="`+act+`"]'); })()`)
		b.waitFor("the saved tie line", `document.querySelectorAll('#tielines-list [data-id]').length === 1`)
		if now := b.eval(others); now != was {
			t.Errorf("after %s other rows changed: %v, was %v", act, now, was)
		}
		if now := b.eval(`document.querySelector('` + slot + ` [aria-label^="` + act + `"]').getBoundingClientRect().top`).(float64); math.Abs(now-top) > 1 {
			b.layoutFail(fmt.Sprintf("after %s the row moved from %.1f to %.1f", act, top, now))
		}
	}
	if got := len(a.r().cfg.TieLines); got != 1 {
		t.Fatalf("saved %d tie lines, want 1", got)
	}

	// Select all, then Accept selected: one tie line for each row that shows.
	b.eval(`document.getElementById('tielines-suggest-all').click(); true`)
	if n := b.eval(`document.querySelectorAll('#tielines-suggest-list [data-ends] input[type=checkbox]:checked').length`); n != 40.0 {
		t.Fatalf("Select all checked %v rows, want 40", n)
	}
	b.eval(`document.getElementById('tielines-suggest-accept').click(); true`)
	b.waitFor("40 accepted", `document.querySelectorAll('#tielines-list [data-id]').length === 41 && document.querySelectorAll('`+group(1)+` [data-ends]').length === 10 && document.querySelectorAll('`+group(2)+` [data-ends]').length === 12`)
	if n := b.eval(`document.querySelectorAll('#tielines-suggest-list input:checked').length + (document.getElementById('tielines-suggest-all').checked ? 1 : 0)`); n != 0.0 {
		t.Errorf("%v boxes stay checked after Accept selected", n)
	}

	// Accept all of the second group (B to A).
	b.eval(`document.querySelector('` + group(2) + ` [aria-label^="Accept all"]').click(); true`)
	b.waitFor("the group accepted", `document.querySelectorAll('#tielines-list [data-id]').length === 53 && document.querySelectorAll('#tielines-suggest-list [data-pair]').length === 1`)

	// Check two rows, then Dismiss selected.
	b.eval(`[...document.querySelectorAll('#tielines-suggest-list [data-ends] input[type=checkbox]')].slice(0, 2).forEach((c) => c.click()); true`)
	b.eval(`document.getElementById('tielines-suggest-dismiss').click(); true`)
	b.waitFor("two dismissed", `document.querySelectorAll('#tielines-suggest-list [data-ends]').length === 8`)
	if got := len(a.r().cfg.TieLines); got != 53 {
		t.Errorf("saved %d tie lines, want 53", got)
	}
	b.check()
}

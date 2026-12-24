package app

import (
	"context"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

func seamServer(t *testing.T, a *App) *httptest.Server {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	return srv
}

func waitNamesAndTally(t *testing.T, a *App, key string) {
	t.Helper()
	for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if strings.Contains(apiDo(a, "GET", "/api/v1/names", key, nil).Body.String(), "DSM1") &&
			strings.Contains(apiDo(a, "GET", "/api/v1/tally", key, nil).Body.String(), `"routes":[{`) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the app never read names and tally from swp08sim")
		}
	}
}

// A keyless page assigned to a panel with fixed destinations patches them on the stored key.
// After a revoke of that key it shows the ended-key note and is keyless again.
func TestChromeSeamKeylessAssignRunsFixedDestsThenKeyEnds(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleTrusted })
	srv := seamServer(t, a)

	ana := userKey(t, a, "Ana")
	const other = 5
	from := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Studio A","acts":"api","slug":"studio-a","settings":{"mode":"take","fixedDests":[{"n":%d}]}}`, other))
	to := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Studio B","acts":"api","slug":"studio-b","rows":4,"cols":8,"cells":[
		{"r":1,"c":1,"kind":"source","n":%d},{"r":1,"c":2,"kind":"take"}],"settings":{"mode":"take","fixedDests":[{"n":%d},{"n":%d}]}}`, simSrc, simDst, other))
	secret := instanceKey(t, a, from, ana, "Lobby")
	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+from+"/key?instance=Lobby", ana, ""); rec.Code/100 != 2 {
		t.Fatalf("revoke: %d %s", rec.Code, rec.Body.String())
	}
	beforeFrom, beforeTo := unwritten(t, a, from, ana), unwritten(t, a, to, ana)
	waitNamesAndTally(t, a, ana)
	until := func(what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(15 * time.Second); !ok(); time.Sleep(50 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("timed out waiting for %s", what)
			}
		}
	}

	b.open(srv.URL + "/panels/studio-a?instance=Lobby#key=" + strings.TrimPrefix(secret, keyPrefix) + "&kiosk=1")
	b.waitFor("the ended-key note", `document.getElementById('panels-note')?.textContent.includes("Key rotated or revoked")`)
	fromPanel, _ := a.panels.Get(from)
	var kid string
	until("the page announces itself keyless", func() bool {
		rows := a.mon.keylessOf(fromPanel)
		if len(rows) == 1 && rows[0].Device == "Lobby" && rows[0].SignIn == "ended" {
			kid = rows[0].Keyless
		}
		return kid != ""
	})
	if code, m := keylessAssign(a, to, ana, kid, ""); code != 200 {
		t.Fatalf("assign: %d %v", code, m)
	}

	b.waitFor("the page runs the target by its short name", `location.pathname === '/panels/studio-b' && document.getElementById('panel-title')?.textContent === 'Studio B' && !!document.querySelector('.sode-panel__cell--source')`)
	if got := b.eval(`location.search + '|' + location.hash`).(string); !strings.Contains(got, "instance=Lobby") || !strings.Contains(got, "kiosk=1") || strings.Contains(got, "key=") {
		t.Fatalf("address %s", got)
	}
	if b.eval(`!!localStorage.getItem('sode-panel-key-studio-b')`) != true {
		t.Fatal("the key is not stored under the short name")
	}
	until("the target holds the instance", func() bool { _, ok := a.mon.streamDevice(to, "Lobby"); return ok })
	if got := unwritten(t, a, from, ana); got != beforeFrom {
		t.Errorf("the source panel changed: %s -> %s", beforeFrom, got)
	}
	if got := unwritten(t, a, to, ana); got != beforeTo {
		t.Errorf("the target changed: %s -> %s", beforeTo, got)
	}

	b.waitFor("no Destination cell is drawn", `!document.querySelector('.sode-panel__cell--destination')`)
	// A press before the first poll answers is dropped; the router's name comes with that poll.
	b.waitFor("the first poll answered", `document.querySelector('.sode-panel__cell--source .sode-panel__text')?.textContent === 'Zoom 1'`)
	b.eval(`document.querySelector('.sode-panel__cell--source').click()`)
	b.waitFor("Take armed", `!document.querySelector('.sode-panel__take').disabled`)
	b.eval(`document.querySelector('.sode-panel__take').click()`)
	for _, d := range []int{simDst, other} {
		waitRouted(t, a, ana, d, simSrc)
	}

	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+to+"/key?instance=Lobby", ana, ""); rec.Code/100 != 2 {
		t.Fatalf("revoke the assigned key: %d %s", rec.Code, rec.Body.String())
	}
	b.waitFor("the ended-key note on the target", `document.getElementById('panels-note')?.textContent.includes("Key rotated or revoked")`)
	toPanel, _ := a.panels.Get(to)
	until("the target's page announces itself keyless", func() bool {
		rows := a.mon.keylessOf(toPanel)
		return len(rows) == 1 && rows[0].Device == "Lobby" && rows[0].SignIn == "ended" && rows[0].Stream
	})
	for _, e := range b.problems() {
		if !strings.Contains(e, "status of 401") {
			t.Errorf("page error: %s", e)
		}
	}
}

// Seam probe: no standalone button keeps bl-btn--sm in the Settings Routers head or on the main page (Presets strip,
// Filters, Clear filters, Show all).
func TestChromeSeamNoSmallStandaloneButtons(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	sizeTo(b, 1920, 1080)

	b.open(srv.URL + "/")
	b.waitFor("the Presets strip and Filters", `!!document.querySelector('[data-presets] .sode__presets-all')?.offsetParent && !!document.querySelector('[data-filters]')?.offsetParent`)
	small := func(what, js string) {
		t.Helper()
		if got, _ := b.eval(js).(string); got != "" {
			t.Errorf("%s keep bl-btn--sm: %s", what, got)
		}
	}
	const list = `.filter((x) => x.classList.contains('bl-btn--sm') && !x.classList.contains('bl-btn--icon')).map((x) => x.textContent.trim()).join(', ')`
	small("Presets strip buttons", `[...document.querySelectorAll('[data-presets] .bl-btn')]`+list)
	small("Filters buttons", `[...document.querySelectorAll('[data-filters]')]`+list)
	small("Show all buttons", `[...document.querySelectorAll('#src-all .bl-btn, #dst-all .bl-btn')]`+list)
	// Clear filters shows under History when the filter sets hide every entry; emptyNote draws it.
	small("Clear filters", `Promise.all([import('./searchbox.js'), import('./core.js')]).then(([s, c]) => {
		c.S.hist.push({});
		try {
			const x = [...s.emptyNote([], false).querySelectorAll('.bl-btn')];
			if (!x.some((y) => y.textContent === 'Clear filters')) return 'no Clear filters button';
			return x`+list+`;
		} finally { c.S.hist.pop(); }
	})`)

	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("the Routers head", `[...document.querySelectorAll('#router-detail .sode__racts > .bl-btn')].some((x) => x.offsetParent)`)
	small("Settings Routers head buttons", `[...document.querySelectorAll('#router-detail .sode__racts .bl-btn')]`+list)
	b.sameMiddle("router name and its buttons", "#router-detail-name", "#router-detail .sode__racts > .bl-btn")
	b.check()
}

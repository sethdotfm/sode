package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/web"
)

// Two Public panels in two browsers with no sign-in, on two routers. One is a page in Take mode with a Preset cell
// across routers. The other is a kiosk in Instant mode. Both follow the tally and take. They do it again after Sode
// restarts, which forgets their keys, and after a save in the panel editor while they are open.
func TestChromePublicPagesThroughRestartAndSave(t *testing.T) {
	page, kiosk, ed := startBrowser(t), startBrowser(t), startBrowser(t)
	const ua, ub, tie = "aa11", "bb22", "aaaaaaaaaaaaaaa1"
	a := simRoutersApp(t, []string{startSim(t), startSim(t)}, func(c *config.Config) {
		c.Routers[0].UID, c.Routers[1].UID = ua, ub
		c.Users[0].Role = config.RoleTrusted
		c.Locks = config.Locks{Main: true, Panel: true}
	})
	// serve runs a at addr (blank: a new one) and gives the address and a stop.
	serve := func(a *App, addr string) (string, func()) {
		t.Helper()
		if addr == "" {
			addr = "127.0.0.1:0"
		}
		l, err := net.Listen("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { a.Run(ctx); close(done) }()
		srv := &httptest.Server{Listener: l, Config: &http.Server{Handler: a.Handler(web.FS)}}
		srv.Start()
		up := true
		stop := func() {
			if up {
				up = false
				cancel()
				srv.CloseClientConnections()
				srv.Close()
				<-done
			}
		}
		t.Cleanup(stop)
		return l.Addr().String(), stop
	}
	addr, stop := serve(a, "")
	ana := userKey(t, a, "Ana")
	ready := func() {
		t.Helper()
		waitRouterRead(t, a, ana, ua, "DSM1")
		waitRouterRead(t, a, ana, ub, "DSM1")
	}
	ready()
	lifeCommit(t, a, func(c *config.Config) {
		c.TieLines = []config.TieLine{{ID: tie, Name: "TIE 1", From: config.Ref{Router: ua, N: 5}, To: config.Ref{Router: ub, N: 11}}}
		c.Presets = []config.Preset{{ID: "far", Name: "Far", Items: []config.PresetItem{{
			Src: config.Ref{Router: ua, N: 14}, Dsts: []config.Ref{{Router: ub, N: 4}}, Ties: []string{tie}}}}}
	})
	lobby := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Lobby","acts":"public","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"kind":"destination","router":%[2]q,"n":3},
		{"r":1,"c":2,"kind":"source","router":%[2]q,"n":%[3]d},
		{"r":1,"c":3,"kind":"take"},
		{"r":1,"c":4,"kind":"preset","scope":"everyone","name":"Far"},
		{"r":2,"c":1,"kind":"destination","router":%[2]q,"n":4}],
		"settings":{"mode":"take","askInstanceName":false},"tieLines":{"mode":"reserved","reserved":[%[4]q]}}`, ua, ub, simSrc, tie))
	wall := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Wall","acts":"public","rows":1,"cols":3,"cells":[
		{"r":1,"c":1,"kind":"destination","router":%[1]q,"n":3},
		{"r":1,"c":2,"kind":"source","router":%[1]q,"n":%[2]d},
		{"r":1,"c":3,"kind":"source","router":%[1]q,"n":%[3]d}],
		"settings":{"mode":"instant","kiosk":true,"askInstanceName":false}}`, ua, simSrc, simSrc+1))

	url := "http://" + addr
	cell := func(r, c int) string {
		return fmt.Sprintf(`document.querySelector('.sode-panel__cell[style*="grid-area: %d / %d"]')`, r, c)
	}
	const noPad = `document.querySelector('.sode-lock') && !document.documentElement.dataset.sodeLock && !` + padShown
	apiTake := func(uid string, dst, src int) {
		t.Helper()
		body := fmt.Sprintf(`{"routes":[{"src":{"router":%[1]q,"n":%[2]d},"dst":{"router":%[1]q,"n":%[3]d}}]}`, uid, src, dst)
		if rec := apiPost(a, "/api/v1/takes", ana, body, nil); rec.Code != http.StatusOK {
			t.Fatalf("take: %d %s", rec.Code, rec.Body)
		}
	}
	shows := func(b *tab, what string, r, c int, text string) {
		t.Helper()
		b.waitFor(what, cell(r, c)+`?.querySelector('small')?.textContent === '`+text+`'`)
	}
	// work puts other sources on each destination, sees both pages follow, then takes on each page.
	work := func(when string) {
		t.Helper()
		defer func() {
			if t.Failed() {
				t.Logf("%s: the page said %v", when, page.eval(`JSON.stringify({row: document.getElementById('panel-status')?.textContent, note: document.getElementById('panels-note')?.textContent, offline: !document.getElementById('panel-offline')?.hidden, cells: [...document.querySelectorAll('.sode-panel__cell')].map((n) => [n.textContent, n.disabled, n.dataset.s, n.dataset.v].join('|'))})`))
			}
		}()
		apiTake(ua, 3, 20)
		apiTake(ub, 3, 21)
		apiTake(ub, 4, 22)
		routerTallyHas(t, a, ana, ua, 3, 20)
		routerTallyHas(t, a, ana, ub, 3, 21)
		names := map[int]string{20: "", 21: ""}
		for n, uid := range map[int]string{20: ua, 21: ub} {
			u, _ := a.unit(uid)
			a.mu.Lock()
			names[n] = u.router.srcNames[n]
			a.mu.Unlock()
		}
		shows(page, when+": the page follows the tally", 1, 1, names[21])
		shows(kiosk, when+": the kiosk follows the tally", 1, 1, names[20])

		page.eval(cell(1, 1) + `.click(); ` + cell(1, 2) + `.click(); true`)
		page.waitFor(when+": Take is armed", `!`+cell(1, 3)+`.disabled`)
		page.eval(cell(1, 3) + `.click(); true`)
		routerTallyHas(t, a, ana, ub, 3, simSrc)
		shows(page, when+": the page shows its take", 1, 1, simSrcName)

		kiosk.eval(cell(1, 1) + `.click(); ` + cell(1, 2) + `.click(); true`)
		routerTallyHas(t, a, ana, ua, 3, simSrc)
		shows(kiosk, when+": the kiosk shows its take", 1, 1, simSrcName)

		page.waitFor(when+": the Preset cell can go", `!`+cell(1, 4)+`.disabled`)
		page.eval(cell(1, 4) + `.click(); true`)
		page.waitFor(when+": the preset is staged", `!`+cell(1, 3)+`.disabled`)
		page.eval(cell(1, 3) + `.click(); true`)
		page.waitFor(when+": Take shows the preset's tie line", `document.getElementById('panel-status').textContent.includes('Via TIE 1')`)
		page.eval(cell(1, 3) + `.click(); true`)
		routerTallyHas(t, a, ana, ua, 5, 14)
		routerTallyHas(t, a, ana, ub, 4, 11)
		// A take with no answer stays staged, so a restart must not come before the answers.
		page.waitFor(when+": the page has the answer to its last take", cell(1, 3)+`.disabled && `+cell(1, 4)+`.dataset.s === 'idle' && `+cell(2, 1)+`.dataset.s !== 'staged'`)
		kiosk.waitFor(when+": the kiosk has the answer to its take", cell(1, 2)+`.dataset.s === 'current'`)
	}

	for _, b := range []*tab{page, kiosk} {
		b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": keepSockets})
	}
	page.open(url + "/panels/" + lobby)
	kiosk.open(url + "/panels/" + wall)
	page.waitFor("the page opens with no sign-in", `document.getElementById('panel-title')?.textContent === 'Lobby' && `+noPad)
	kiosk.waitFor("the kiosk opens with no sign-in", `document.documentElement.hasAttribute('data-sode-kiosk') && document.querySelectorAll('.sode-panel__cell').length === 3 && `+noPad)
	work("at the start")
	page.shot("page")
	kiosk.shot("kiosk")

	// The plan of a take across routers is a 409 (paneltierules.js). more: what else the pages can log.
	onlyErrors := func(more ...string) {
		t.Helper()
		for _, b := range []*tab{page, kiosk} {
			for _, e := range b.problems() {
				plan := strings.Contains(e, "status of 409") && strings.HasSuffix(e, "/api/v1/takes/plan")
				if !plan && !slices.ContainsFunc(more, func(m string) bool { return strings.Contains(e, m) && strings.Contains(e, "/api/v1/") }) {
					t.Errorf("page error: %s", e)
				}
			}
		}
	}
	onlyErrors()

	// A new process on the same files. It knows no Public key.
	cfgPath := a.cfgPath
	stop()
	// The end of a process ends its sockets. In a test they outlive the server.
	for _, b := range []*tab{page, kiosk} {
		b.eval(`sodeSockets.forEach((s) => s.close()); true`)
	}
	cfg, ok, err := config.Load(cfgPath)
	if err != nil || !ok {
		t.Fatalf("load: %v %v", ok, err)
	}
	hist, _ := logstore.OpenHistory("")
	sl, err := logstore.OpenSentLog(filepath.Join(t.TempDir(), "sent.jsonl"), 200_000)
	if err != nil {
		t.Fatal(err)
	}
	if a, err = New(cfg, cfgPath, hist, sl, false); err != nil {
		t.Fatal(err)
	}
	serve(a, addr)
	ready()
	work("after the restart")

	ed.open(url + "/panels/editor?panel=" + lobby)
	signInOnPad(ed)
	ed.waitFor("the panel in the editor", `document.getElementById('ed-name')?.value === 'Lobby' && document.getElementById('ed-state').textContent === 'Saved' && !document.documentElement.dataset.sodeLock`)
	ed.eval(`(() => { const n = document.getElementById('ed-name'); n.value = 'Lobby 2'; n.dispatchEvent(new Event('input', { bubbles: true })); document.getElementById('ed-save').click(); return true; })()`)
	ed.waitSaved("the editor saves")
	page.waitFor("the open page takes the save", `document.getElementById('panel-title').textContent === 'Lobby 2'`)
	work("after the save")

	ed.check()
	onlyErrors("net::ERR_", "status of 401")
}

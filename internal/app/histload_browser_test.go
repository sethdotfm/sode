package app

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/web"
)

// longScroll is one scroll at the end of the page with no pause, as a trackpad sends it.
const longScroll = `new Promise((r) => { const end = performance.now() + 1500; const f = () => {
	scrollTo({ top: 1e9, behavior: 'instant' });
	window.dispatchEvent(new WheelEvent('wheel', { deltaY: 200 }));
	performance.now() < end ? setTimeout(f, 40) : r(true); }; f(); })`

// oldTakes records n takes a minute apart, so none of them stack.
func oldTakes(a *App, n int) {
	uid := routerUIDs(a)[0]
	for i := range n {
		a.record(&logstore.Entry{Time: time.Now().Add(time.Duration(i-n) * time.Minute), Client: "Ana", Router: uid, Src: 7, Dst: i % 60, Levels: []int{1}, Prev: [][2]int{{1, 4}}, OK: true})
	}
}

// A long scroll past the end of History loads step after step, also with the pointer on a row. Slow wheel clicks add up.
// The Load more button is the same element after a load, and the rows that came enter.
func TestChromeHistoryLoadsWhileScrolled(t *testing.T) {
	b, a, url := phoneApp(t)
	oldTakes(a, 100)
	const rows = `document.querySelectorAll('#history .sode__hist-row').length`
	open := func() {
		sizeTo(b, 1280, 800)
		b.open(url + "/")
		b.waitFor("the first rows", rows+` === 10 && !!document.querySelector('#history-more button') && document.fonts.status === 'loaded'`)
		b.eval(`window.more = document.querySelector('#history-more button'); true`)
	}

	open()
	b.eval(longScroll)
	if got := b.eval(rows).(float64); got < 30 {
		t.Errorf("one long scroll: %v rows, want two or more steps", got)
	}
	if b.eval(`window.more === document.querySelector('#history-more button')`) != true {
		t.Error("the Load more button is a new element after a load")
	}

	open()
	b.eval(`scrollTo({ top: 1e9, behavior: 'instant' }); new Promise((r) => { let n = 0; const f = () => {
		window.dispatchEvent(new WheelEvent('wheel', { deltaY: 100 })); ++n < 7 ? setTimeout(f, 400) : r(true); }; f(); })`)
	b.waitFor("slow wheel clicks add up to a load", rows+` === 20`)
	b.waitFor("the loaded rows enter", `document.querySelectorAll('#history .sode__hist-row.bl-enter').length === 10`)

	open()
	b.eval(`scrollTo({ top: 1e9, behavior: 'instant' }); true`)
	x, y := touchAt(b, `[...document.querySelectorAll('#history .sode__hist-actions')].at(-2).querySelector('button')`)
	b.mouse("mouseMoved", x, y)
	b.eval(`window.dispatchEvent(new WheelEvent('wheel', { deltaY: 800 })); true`)
	idle(b, 1000)
	if got := b.eval(rows).(float64); got != 20 {
		t.Errorf("a load with the pointer on a row: %v rows after 1 s, want 20", got)
	}
	b.check()
}

// The Communication Log uses the same pull: one long scroll loads more than one page of older rows, and they enter.
func TestChromeLogLoadsWhileScrolled(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	// evq holds 256, so write in steps and wait for the file to catch up.
	for range 12 {
		want := a.sent.Total() + 100
		for range 100 {
			a.logEvent(event(kindCommand, "rereadNames", "Ana", "ok"))
		}
		for deadline := time.Now().Add(10 * time.Second); a.sent.Total() < want; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatalf("log stuck at %d, want %d", a.sent.Total(), want)
			}
		}
	}
	b.open(srv.URL + "/log")
	const rows = `document.querySelectorAll('#log-rows tr').length`
	b.waitFor("the first rows", rows+` >= 100 && !document.getElementById('log-older').disabled`)
	idle(b, 1000)
	first := int(b.eval(rows).(float64))
	b.eval(longScroll)
	idle(b, 1000)
	if got := int(b.eval(rows).(float64)); got < first+200 {
		t.Errorf("one long scroll: %d rows from %d, want two or more pages", got, first)
	}
	if b.eval(`!!document.querySelector('#log-rows tr:last-child.bl-enter')`) != true {
		t.Error("the loaded rows do not enter")
	}
	b.check()
}

// A History Group across two routers has a levels bar for each router, on both layouts.
func TestChromeHistoryGroupBarPerRouter(t *testing.T) {
	b := startBrowser(t)
	a := simRoutersApp(t, []string{startSim(t), startSim(t)})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	for _, u := range uids {
		waitRouterRead(t, a, ana, u, "DSM1")
	}
	body := fmt.Sprintf(`{"routes":[{"src":{"router":%[1]q,"n":8},"dst":{"router":%[1]q,"n":5},"levels":[1,2]},{"src":{"router":%[2]q,"n":7},"dst":{"router":%[2]q,"n":6},"levels":[3]}]}`, uids[0], uids[1])
	if rec := apiPost(a, "/api/v1/takes", ana, body, nil); rec.Code != http.StatusOK {
		t.Fatalf("take: %d %s", rec.Code, rec.Body)
	}

	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/")
	const bars = `[...document.querySelectorAll('%s .sode__bar')].map((x) => x.getAttribute('aria-label')).join('; ')`
	const want = "Levels A: 1–2; Levels B: 3"
	b.waitFor("the Group's row has a bar for each router", fmt.Sprintf(bars, `#history .sode__hist-group .sode__hist-bar`)+` === '`+want+`'`)
	b.waitFor("each bar has its router's prefix", `[...document.querySelectorAll('#history .sode__hist-group .sode__hist-bars > .sode__label')].map((x) => x.textContent).join() === 'A,B'`)
	b.shot("desktop")

	v := phoneViews[3]
	b.phoneOpen(v, srv.URL)
	b.waitFor("the Group on the phone", `!!document.querySelector('#m-recent-list .sode__hist-toggle')`)
	b.eval(`document.querySelector('#m-recent-list .sode__hist-toggle').click(); true`)
	b.waitFor("the open Group has a bar for each router", fmt.Sprintf(bars, `#m-recent-list .sode-m__detail`)+` === '`+want+`'`)
	b.waitFor("the row names the levels of each router", `/A: levels 1–2.*B: level 3/.test(document.querySelector('#m-recent-list > li').textContent)`)
	b.waitFor("the phone's bars are rows of levels and not one column", `[...document.querySelectorAll('#m-recent-list .sode-m__detail .sode__bar')].filter((x) => x.offsetWidth > 2 * x.offsetHeight).length === 2`)
	b.shot("phone")
	b.check()
}

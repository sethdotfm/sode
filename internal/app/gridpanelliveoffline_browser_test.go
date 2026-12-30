package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/sethdotfm/sode/web"
)

// The Offline cover is over a Grid panel's band, which holds Back to the editor, so the cover has its own.
func TestChromeGridLiveEditorOfflineWayBack(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	var down atomic.Bool
	h := a.Handler(web.FS)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down.Load() && strings.HasPrefix(r.URL.Path, "/api/v1/") {
			panic(http.ErrAbortHandler)
		}
		h.ServeHTTP(w, r)
	}))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	liveGridPanel(t, b, srv.URL)
	b.eval(`document.getElementById('ed-live').click(); true`)
	b.waitFor("the live grid shows", `!!document.querySelector('#ed-live-view .sode-gridpanel__xp:not([hidden])')`)
	const cover = `#ed-live-view .sode-panel__offline`
	const back = cover + ` .bl-empty__actions button`

	down.Store(true)
	b.waitFor("the Offline cover", `!document.querySelector('`+cover+`').hidden`)
	b.shot("cover")
	at := b.stillBoxes(back)[0]
	x, y := (at.Left+at.Right)/2, (at.Top+at.Bottom)/2

	b.eval(`window.xpClicks = 0; document.querySelector('#ed-live-view .sode-gridpanel__scroll').addEventListener('click', () => window.xpClicks++, true); true`)
	b.eval(`window.gone = new Promise((done) => { const c = document.querySelector('` + cover + `'); const o = new MutationObserver(() => c.hidden && (o.disconnect(), done(true))); o.observe(c, { attributes: true }); }); true`)
	down.Store(false)
	// The press comes in the frame after the cover goes.
	b.eval(`window.gone`)
	b.mouseAt(x, y)
	if n := b.eval(`window.xpClicks`); n != 0.0 {
		t.Errorf("a press meant for the cover reached the grid %v times", n)
	}

	down.Store(true)
	b.waitFor("the Offline cover again", `!document.querySelector('`+cover+`').hidden`)
	b.stillBoxes(back)
	b.mouseAt(x, y)
	b.waitFor("the editor is back", `document.getElementById('ed-live-view').hidden && !!document.querySelector('.sode-ed__bar').offsetParent`)
	b.leave.Store(true)
	for _, e := range b.problems() {
		if !strings.Contains(e, "net::ERR_EMPTY_RESPONSE") { // the reads that the server drops
			t.Errorf("page error: %s", e)
		}
	}
}

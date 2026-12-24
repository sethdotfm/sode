package app

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sethdotfm/sode/web"
)

// The /log page keeps at most 500 live rows (logpager.js LIVE_CAP). Older rows come back 100 at a time with
// Load older, and a live row after that does not drop them.
func TestChromeLogRowCap(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)

	a := simApp(t, sim)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })

	// evq holds 256, so write in steps and wait for the file to catch up.
	emit := func(n int) {
		for n > 0 {
			k := min(n, 100)
			want := a.sent.Total() + int64(k)
			for i := 0; i < k; i++ {
				a.logEvent(event(kindCommand, "rereadNames", "Ana", "ok"))
			}
			for deadline := time.Now().Add(10 * time.Second); a.sent.Total() < want; time.Sleep(10 * time.Millisecond) {
				if time.Now().After(deadline) {
					t.Fatalf("log stuck at %d, want %d", a.sent.Total(), want)
				}
			}
			n -= k
		}
	}
	emit(300)

	b.open(srv.URL + "/log")
	rows := `document.querySelectorAll('#log-rows tr').length`
	// all is true when the page has every row of the log up to now: its count line gives the size of the log it knows.
	all := func() string {
		return fmt.Sprintf(`Number(/, ([\d,.]+) in the log/.exec(document.getElementById('log-count').textContent)?.[1].replace(/\D/g, '')) >= %d`, a.sent.Total())
	}
	b.waitFor("the first rows", rows+` >= 100 && `+all())
	emit(600)
	b.waitFor("rows capped at 500", rows+` === 500 && `+all())
	b.eval(`document.getElementById('log-older').click(); true`)
	b.waitFor("Load older adds 100", rows+` === 600`)
	emit(20)
	b.waitFor("20 more live rows drop none that Load older added", all())
	if got := int(b.eval(rows).(float64)); got != 600 {
		t.Fatalf("rows after 20 more live = %d, want 600", got)
	}
	b.check()
}

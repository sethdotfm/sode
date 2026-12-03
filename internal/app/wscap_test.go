package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/sethdotfm/sode/internal/config"
)

func dialWS(t *testing.T, url string, from string) (*websocket.Conn, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	t.Cleanup(cancel)
	h := http.Header{}
	if from != "" {
		h.Set("X-Forwarded-For", from)
	}
	ws, res, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(url, "http")+"/ws", &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		if res == nil {
			t.Fatal(err)
		}
		return nil, res.StatusCode
	}
	t.Cleanup(func() { ws.CloseNow() })
	return ws, http.StatusSwitchingProtocols
}

// Open sockets cost memory before any sign-in, so one address, and all together, open only so many.
func TestWebSocketConnectionsAreCapped(t *testing.T) {
	a := newTestApp(t, withAdministrator, func(c *config.Config) { c.TrustedProxies = []string{"127.0.0.1"} })
	a.wsPerAddr, a.wsMax = 3, 5
	srv := httptest.NewServer(a.Handler(fstest.MapFS{}))
	t.Cleanup(srv.Close)

	var open []*websocket.Conn
	for i := 0; i < 3; i++ {
		ws, st := dialWS(t, srv.URL, "10.0.0.1")
		if ws == nil {
			t.Fatalf("socket %d from one address refused with %d", i+1, st)
		}
		open = append(open, ws)
	}
	if ws, st := dialWS(t, srv.URL, "10.0.0.1"); ws != nil || st != http.StatusServiceUnavailable {
		t.Fatalf("fourth socket from one address: %d, want 503", st)
	}
	for i := 0; i < 2; i++ {
		if ws, st := dialWS(t, srv.URL, "10.0.0.2"); ws == nil {
			t.Fatalf("socket from a second address refused with %d", st)
		}
	}
	if ws, st := dialWS(t, srv.URL, "10.0.0.3"); ws != nil || st != http.StatusServiceUnavailable {
		t.Fatalf("socket past the total: %d, want 503", st)
	}

	open[0].Close(websocket.StatusNormalClosure, "")
	deadline := time.Now().Add(5 * time.Second)
	for {
		if ws, _ := dialWS(t, srv.URL, "10.0.0.3"); ws != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("a closed socket did not free its place")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

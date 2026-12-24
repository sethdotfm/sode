package app

import (
	"io/fs"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/sethdotfm/sode/web"
)

// A panel page gives up on a take after takeLimitMs (web/fetchlimit.js). That is built from the parts of takeDeadline.
func TestTakeLimitIsLongerThanTheServers(t *testing.T) {
	raw, err := fs.ReadFile(web.FS, "fetchlimit.js")
	if err != nil {
		t.Fatal(err)
	}
	num := func(name string) int {
		t.Helper()
		m := regexp.MustCompile(`export const ` + name + ` = (\d+);`).FindSubmatch(raw)
		if m == nil {
			t.Fatalf("fetchlimit.js has no %s", name)
		}
		n, _ := strconv.Atoi(string(m[1]))
		return n
	}
	wave := defaultCheckTimeout + defaultQueueMax + defaultRouteTimeout + defaultRouteGrace
	for _, c := range []struct {
		name     string
		got, min int
	}{
		{"TAKE_WAVE_MS", num("TAKE_WAVE_MS"), int(wave / time.Millisecond)},
		{"TAKE_MARGIN_MS", num("TAKE_MARGIN_MS"), int(takeMargin / time.Millisecond)},
	} {
		if c.got < c.min {
			t.Errorf("%s is %d, and the server uses %d", c.name, c.got, c.min)
		}
	}
	if n := num("TAKE_WAVE_ROUTES"); n > routeLimit {
		t.Errorf("TAKE_WAVE_ROUTES is %d, and the server runs %d routes at one time", n, routeLimit)
	}
}

package app

import (
	"encoding/json"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// helloTops gives the newest entry id of each hello in msgs, -1 for an empty History.
func helloTops(t *testing.T, msgs []string) []int {
	t.Helper()
	var out []int
	for _, s := range msgs {
		var m struct {
			T       string
			History []logstore.Entry
		}
		if err := json.Unmarshal([]byte(s), &m); err != nil || m.T != "hello" {
			continue
		}
		top := -1
		if len(m.History) > 0 {
			top = m.History[0].ID
		}
		out = append(out, top)
	}
	return out
}

func oneEntry(a *App) *logstore.Entry {
	e := &logstore.Entry{Client: "Ana", Src: 1, Dst: 2, Levels: []int{1}, OK: true, Router: a.firstUnit().uid()}
	a.record(e)
	return e
}

// A hello replaces the History of a page. So the hello of a Settings save must have a take that ends during the save.
// Without it, the row goes away from each open page.
func TestSettingsHelloKeepsTheTakeThatEndsMeanwhile(t *testing.T) {
	a := userApp(t, false)
	c := &client{ip: "10.0.0.2", send: make(chan []byte, 64)}
	register(a, c)
	oneEntry(a)
	var during *logstore.Entry
	applyHeld(t, a, func(cfg *config.Config) error { cfg.ConfirmLockoutMs = 900; return nil }, func() { during = oneEntry(a) })
	var msgs []string
	for len(c.send) > 0 {
		msgs = append(msgs, string(<-c.send))
	}
	if tops := helloTops(t, msgs); len(tops) != 1 || tops[0] != during.ID {
		t.Fatalf("the hello of the save ends at entries %v, the last take is entry %d", tops, during.ID)
	}
}

// The same for a page that opens: the entry goes to the pages that are open, and this one is not yet.
func TestFirstHelloKeepsTheTakeThatEndsMeanwhile(t *testing.T) {
	a := userApp(t, false)
	oneEntry(a)
	page := a.readHello()
	during := oneEntry(a)
	a.mu.Lock()
	b := a.hello(page)
	a.mu.Unlock()
	if tops := helloTops(t, []string{string(b)}); len(tops) != 1 || tops[0] != during.ID {
		t.Fatalf("the hello ends at entries %v, the last take is entry %d", tops, during.ID)
	}
}

// A History that is cleared meanwhile must not come back with the hello.
func TestHelloHasNoClearedHistory(t *testing.T) {
	a := userApp(t, false)
	oneEntry(a)
	page := a.readHello()
	a.ClearHistory("Ana")
	a.mu.Lock()
	b := a.hello(page)
	a.mu.Unlock()
	if tops := helloTops(t, []string{string(b)}); len(tops) != 1 || tops[0] != -1 {
		t.Fatalf("the hello has entry %v after History was cleared", tops)
	}
}

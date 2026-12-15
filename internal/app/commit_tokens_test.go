package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// applyHeld runs a Settings save with during in the window between the file write and the
// runtime swap. Requests that are not saves read the old config there.
func applyHeld(t *testing.T, a *App, mutate func(*config.Config) error, during func()) {
	t.Helper()
	a.swapHook = func() {
		a.swapHook = nil
		during()
	}
	a.cfgMu.Lock()
	err := a.commit(mutate, commitOpts{})
	a.cfgMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
}

func setPin(name, hash string) func(*config.Config) error {
	return func(cfg *config.Config) error {
		for i := range cfg.Users {
			if cfg.Users[i].Name == name {
				cfg.Users[i].Pin = hash
			}
		}
		return nil
	}
}

// A sign-in that reads the old config while a PIN change saves writes a token for the old
// user record. The save must delete it, or an undo of the change makes it valid again.
func TestSaveDeletesTokenIssuedBeforeSwap(t *testing.T) {
	a := userApp(t, false)
	setFlags(t, a, "Ana", false, true)
	was, _ := a.r().cfg.FindUserByName("Ana")
	var stale string
	applyHeld(t, a, setPin("Ana", mkUser(t, "Ana", "9999").Pin), func() {
		d := &client{ip: "10.0.0.2"}
		register(a, d)
		if err := a.UserUnlock(d, "1234"); err != nil {
			t.Error(err)
			return
		}
		stale = a.issueSession(d)
	})
	if stale == "" {
		t.Fatal("the sign-in in the window got no token")
	}
	for _, r := range a.tokens.toks {
		if r.User == was.ID && r.Pin == was.Pin {
			t.Fatal("a token for the old PIN stayed in the token file after the save")
		}
	}
	applyHeld(t, a, setPin("Ana", was.Pin), func() {})
	if tokenAlive(a, stale) {
		t.Fatal("the undo made a token from before the PIN change valid again")
	}
}

// Ticking Never sign out ends no session, also when a request reads the old config while
// the save runs.
func TestNeverSignOutKeepsSessionThroughSwap(t *testing.T) {
	persist := func(cfg *config.Config) error {
		for i := range cfg.Users {
			if cfg.Users[i].Name == "Ana" {
				cfg.Users[i].Persistent = true
			}
		}
		return nil
	}
	open := func(t *testing.T) (*App, *client, string) {
		a := userApp(t, false)
		c := &client{ip: "10.0.0.1"}
		register(a, c)
		if err := a.UserUnlock(c, "1234"); err != nil {
			t.Fatal(err)
		}
		tok := a.issueSessionTab(c, true)
		if tok == "" {
			t.Fatal("no tab token")
		}
		return a, c, tok
	}
	t.Run("a sign-in on another connection", func(t *testing.T) {
		a, _, tok := open(t)
		applyHeld(t, a, persist, func() {
			d := &client{ip: "10.0.0.2"}
			register(a, d)
			if err := a.UserUnlock(d, "1234"); err != nil {
				t.Error(err)
				return
			}
			a.issueSessionTab(d, true)
		})
		if !tokenAlive(a, tok) {
			t.Fatal("a sign-in during the save deleted the open page's token")
		}
	})
	t.Run("a Hi with the open page's token", func(t *testing.T) {
		a, _, tok := open(t)
		fresh := &client{ip: "10.0.0.2"}
		applyHeld(t, a, persist, func() { a.Hi(fresh, "main", tok) })
		if fresh.who() != "Ana" {
			t.Fatal("a Hi during the save refused the open page's token")
		}
		if !tokenAlive(a, tok) {
			t.Fatal("the token did not survive the save")
		}
	})
}

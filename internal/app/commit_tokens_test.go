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

// issueWithCommit gives d a tab token with a commit of mutate between the first config read of the issue and the
// token write.
func issueWithCommit(t *testing.T, a *App, d *client, mutate func(*config.Config) error) string {
	t.Helper()
	a.issueHook = func() {
		a.issueHook = nil
		a.cfgMu.Lock()
		err := a.commit(mutate, commitOpts{})
		a.cfgMu.Unlock()
		if err != nil {
			t.Error(err)
		}
	}
	return a.issueSessionTab(d, true)
}

// A token write that read the config before a commit uses the live config. Thus it deletes no token that the
// commit promoted, and it keeps no token for the old user record after the prune.
func TestTokenIssueUsesLiveConfig(t *testing.T) {
	persist := func(cfg *config.Config) error {
		for i := range cfg.Users {
			if cfg.Users[i].Name == "Ana" {
				cfg.Users[i].Persistent = true
			}
		}
		return nil
	}
	open := func(t *testing.T, a *App, ip string) *client {
		c := &client{ip: ip}
		register(a, c)
		if err := a.UserUnlock(c, "1234"); err != nil {
			t.Fatal(err)
		}
		return c
	}
	t.Run("Never sign out ticked", func(t *testing.T) {
		a := userApp(t, false)
		tok := a.issueSessionTab(open(t, a, "10.0.0.1"), true)
		if tok == "" {
			t.Fatal("no tab token")
		}
		issueWithCommit(t, a, open(t, a, "10.0.0.2"), persist)
		if !tokenAlive(a, tok) {
			t.Fatal("a token write that read the old config deleted the promoted token")
		}
		for _, r := range a.tokens.toks {
			if _, ok := valid(r, a.r().cfg); !ok {
				t.Fatalf("a token that is not valid stayed after the commit: %+v", r)
			}
		}
	})
	t.Run("PIN changed", func(t *testing.T) {
		a := userApp(t, false)
		was, _ := a.r().cfg.FindUserByName("Ana")
		issueWithCommit(t, a, open(t, a, "10.0.0.2"), setPin("Ana", mkUser(t, "Ana", "9999").Pin))
		for _, r := range a.tokens.toks {
			if r.User == was.ID && r.Pin == was.Pin {
				t.Fatal("a token for the old PIN stayed after the commit")
			}
		}
	})
}

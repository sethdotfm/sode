package app

import (
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

func TestLocksNeedAnAdministrator(t *testing.T) {
	a := userApp(t, true)
	setFlags(t, a, "Ana", true, false)
	ana := &client{ip: "10.0.0.1"}
	if err := a.UserUnlock(ana, "1234"); err != nil {
		t.Fatal(err)
	}
	for name, mut := range map[string]func(*config.Config){
		"main off":  func(c *config.Config) { c.Locks.Main = false },
		"log off":   func(c *config.Config) { c.Locks.Log = false },
		"auto-lock": func(c *config.Config) { c.AutoLockMinutes = 3 },
	} {
		cfg := a.r().cfg
		mut(&cfg)
		r := mustRefuse(t, a, ana, map[string]any{"locks": cfg.Locks, "autoLockMinutes": cfg.AutoLockMinutes})
		if r.Reason != reasonRole {
			t.Errorf("%s: trusted user got %+v, want %q", name, r, reasonRole)
		}
	}
	if got := a.r().cfg; !got.Locks.Main || !got.Locks.Log || got.AutoLockMinutes != 0 {
		t.Fatalf("a refused save changed the locks: %+v", got)
	}
	admin := &client{ip: "10.0.0.9"}
	if err := a.UserUnlock(admin, "2468"); err != nil {
		t.Fatal(err)
	}
	locks := a.r().cfg.Locks
	locks.Log = false
	mustSave(t, a, admin, map[string]any{"locks": locks, "autoLockMinutes": 3})
	if got := a.r().cfg; got.Locks.Log || !got.Locks.Main || got.AutoLockMinutes != 3 {
		t.Fatalf("not saved: %+v", got)
	}
}

func TestLockNeedsAUser(t *testing.T) {
	a := pinApp(t)
	c := &client{ip: "10.0.0.9"}
	locks := a.r().cfg.Locks
	locks.Main = true
	if r := mustRefuse(t, a, c, map[string]any{"locks": locks}); r.Reason != reasonInvalid || !strings.Contains(r.Err, "user") {
		t.Fatalf("lock without users: %+v", r)
	}
	if a.r().cfg.Locks.Main {
		t.Fatal("lock saved without users")
	}
}

// The locks are Settings > Access fields, not part of the users save, so the refusal says what to do.
func TestRemoveLastUserWhileLockedSaysWhy(t *testing.T) {
	a := adaOnly(t, true)
	if r := mustRefuse(t, a, adminClient(t, a), map[string]any{ukey(a, "Ada", "remove"): true}); !strings.Contains(r.Err, "Settings > Access") {
		t.Fatalf("want a message pointing at Settings > Access, got %+v", r)
	}
	if len(a.r().cfg.Users) != 1 {
		t.Fatal("last user removed while a lock is on")
	}
}

// With no lock on, removing the last user is still refused, since it leaves no Administrator.
func TestRemoveLastUserGuardScope(t *testing.T) {
	a := adaOnly(t, false)
	if r := mustRefuse(t, a, adminClient(t, a), map[string]any{ukey(a, "Ada", "remove"): true}); r.Err != errNoAdministrator.Error() {
		t.Fatalf("removing every user with no lock on: %+v", r)
	}
}

func adaOnly(t *testing.T, locks bool) *App {
	return newTestApp(t, withAdministrator, func(c *config.Config) { c.Locks.Main = locks })
}

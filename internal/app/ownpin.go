package app

import (
	"errors"
	"fmt"

	"github.com/sethdotfm/sode/internal/config"
)

func (a *App) serveUserSetPin(c *client, m *inMsg) {
	set, note := a.UserSetPin, "set a PIN"
	if m.Remove {
		note = "remove the PIN"
		set = func(c *client, old, _ string) error { return a.RemoveOwnPin(c, old) }
	}
	err := set(c, m.Old, m.New)
	if err != nil {
		a.command(c, "userSetPin", "refused", note, err)
	} else {
		a.command(c, "userSetPin", "ok", note, nil)
	}
	a.reply(c, opResultFor("userSetPin", &m.ID, err))
}

// Other connections of the user relock; c stays signed in.
func (a *App) UserSetPin(c *client, oldPin, newPin string) error {
	return a.setOwnPin(c, oldPin, newPin, false)
}

// Personal keys end with the hash; own API clients go in the same commit (dropOwnerless).
func (a *App) RemoveOwnPin(c *client, oldPin string) error {
	return a.setOwnPin(c, oldPin, "", true)
}

// firstPinOpen: false for a user without a PIN while a page lock is on, on every page type. A PIN set on an open page
// would open the locked one. An Administrator then sets it in Manage users.
func firstPinOpen(cfg config.Config, u config.User) bool {
	return u.HasPin() || !cfg.Locks.Any()
}

func errFirstPinLocked(u config.User) error {
	return fmt.Errorf("%s has no PIN, and a page lock is on: an Administrator sets the first PIN in Manage users", u.Name)
}

func (a *App) setOwnPin(c *client, oldPin, newPin string, remove bool) error {
	who := c.u.user.Load()
	if who == nil {
		return errors.New("unlock with your PIN first")
	}
	a.mu.Lock()
	cur := a.r().cfg
	ok := a.userOwnMu(c, cur)
	a.mu.Unlock()
	if !ok {
		return errors.New("unlock with your PIN first")
	}
	u, _ := cur.FindUserByID(who.ID)
	switch {
	case u.AdminSetsFirstPin():
		return errAdminSetsFirstPin(u)
	case !remove && !firstPinOpen(cur, u):
		return errFirstPinLocked(u)
	case remove && !u.HasPin():
		return errors.New("you have no PIN to remove")
	case remove && u.Role != config.RoleStandard:
		return fmt.Errorf("only a Standard user can remove their PIN; you are %s", config.RoleLabel(u.Role))
	case !remove:
		if err := config.CheckUserPinRules(newPin, cur.MaxPinLen); err != nil {
			return err
		}
	}
	if u.HasPin() {
		if err := a.provePin(c, nil, &u, oldPin); err != nil {
			return err
		}
		if !remove && oldPin == newPin {
			return errors.New("the new PIN is the same as the old one")
		}
	}
	h := ""
	if !remove {
		var err error
		if h, err = config.HashPin(newPin); err != nil {
			return err
		}
	}
	// PBKDF2 runs before cfgMu, so other saves do not wait on it; the user must not have changed since.
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	if live, ok := a.r().cfg.FindUserByID(who.ID); !ok || live.Pin != u.Pin || live.Role != u.Role {
		return errors.New("your user changed meanwhile; try again")
	}
	if !remove && !firstPinOpen(a.r().cfg, u) { // the lock can go on while the PIN is hashed
		return errFirstPinLocked(u)
	}
	// actor: c stays signed in with the new hash. The commit sends a hello only when the PIN length changed, and its
	// access sync locks the user's other connections again.
	return a.commit(func(cfg *config.Config) error {
		for i := range cfg.Users {
			if cfg.Users[i].ID != who.ID {
				continue
			}
			if cfg.Users[i].Pin != u.Pin {
				return errors.New("your PIN changed; unlock again")
			}
			cfg.Users[i].Pin, cfg.Users[i].Len, cfg.Users[i].PinNeeded = h, len(newPin), false
			return config.NoPinRefusal(cfg.Users[i])
		}
		return errors.New("unlock with your PIN first")
	}, commitOpts{actor: c})
}

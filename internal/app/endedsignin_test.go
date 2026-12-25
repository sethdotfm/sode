package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// newPin gives name another PIN, as an Administrator does.
func newPin(t *testing.T, a *App, name, pin string) {
	t.Helper()
	nu := mkUser(t, name, pin)
	setUsers(t, a, func(c *config.Config) {
		for i := range c.Users {
			if c.Users[i].Name == name {
				c.Users[i].Pin, c.Users[i].Len = nu.Pin, nu.Len
			}
		}
	})
}

// A new PIN ends the sign-in of each open page, so what the page does next names its address.
func TestNewPinSignsOutOpenPages(t *testing.T) {
	a := userApp(t, false)
	c, _ := signedIn(t, a, "10.0.0.1", "1234")
	other, _ := signedIn(t, a, "10.0.0.2", "567890")
	newPin(t, a, "Ana", "9876")
	if c.who() != "10.0.0.1" || c.userID() != "" {
		t.Errorf("the page is still %q (%q)", c.who(), c.userID())
	}
	if other.who() != "Bo" {
		t.Errorf("another user's page became %q", other.who())
	}
	setUsers(t, a, func(c *config.Config) { c.Users = c.Users[:1:1]; withAdministrator(c) })
	if other.who() != "10.0.0.2" {
		t.Errorf("the page of a removed user is still %q", other.who())
	}
}

// The page that changes its own PIN stays signed in.
func TestOwnPinChangeKeepsThePage(t *testing.T) {
	a := userApp(t, false)
	c, _ := signedIn(t, a, "10.0.0.1", "1234")
	tab, _ := signedIn(t, a, "10.0.0.2", "1234")
	if err := a.UserSetPin(c, "1234", "9876"); err != nil {
		t.Fatal(err)
	}
	if c.who() != "Ana" || tab.who() != "10.0.0.2" {
		t.Errorf("own page %q, other page %q", c.who(), tab.who())
	}
}

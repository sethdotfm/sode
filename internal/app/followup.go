package app

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// A save writes config.yaml, then the stores that follow it. Before config.yaml, Sode notes in followup.json what must
// follow. So the next start completes a change that stopped between the two, or that a store did not take.
// A note says what to do only for a user or a router that config.yaml no longer has, so a second run changes nothing.

type followUp struct {
	Routers []string          `json:"routers,omitempty"` // removed
	Users   []followUser      `json:"users,omitempty"`   // removed or renamed, with the name from before
	Owners  map[string]string `json:"owners,omitempty"`  // panels of a removed user go to
}

type followUser struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// cfgMu guards it.
type followUps struct {
	path string // "" is memory only
	open []followUp
}

func loadFollowUps(cfgPath string) (*followUps, damagedFiles) {
	s, d := &followUps{}, damagedFiles{}
	if cfgPath == "" {
		return s, d
	}
	s.path = filepath.Join(filepath.Dir(cfgPath), "followup.json")
	d.read(s.path, "followups", "Changes to complete", func(b []byte) error { return json.Unmarshal(b, &s.open) })
	return s, d
}

func (s *followUps) write() error {
	if s.path == "" {
		return nil
	}
	b, err := json.MarshalIndent(s.open, "", "  ")
	if err != nil {
		return err
	}
	return config.AtomicWrite(s.path, b)
}

func usersFollowUp(before, after []config.User) []followUser {
	var out []followUser
	now := config.Config{Users: after}
	for _, u := range before {
		if nu, ok := now.FindUserByID(u.ID); !ok || nu.Name != u.Name {
			out = append(out, followUser{u.ID, u.Name})
		}
	}
	return out
}

func (f followUp) empty() bool { return len(f.Routers) == 0 && len(f.Users) == 0 && len(f.Owners) == 0 }

// begin notes f before the commit. end puts what is left in its place: nothing, for a commit that failed or a change
// that is complete.
func (s *followUps) begin(f followUp) (end func(left followUp)) {
	if f.empty() {
		return func(followUp) {}
	}
	s.open = append(s.open, f)
	if err := s.write(); err != nil {
		log.Printf("follow-up: not noted, so a stop of Sode now leaves the change half done: %v", err)
	}
	return func(left followUp) {
		s.open = s.open[:len(s.open)-1]
		if !left.empty() {
			s.open = append(s.open, left)
		}
		if err := s.write(); err != nil {
			log.Printf("follow-up: the note of the change was not brought up to date: %v", err)
		}
	}
}

// freeNames is for a name that next gives to another user. When an open note still has the old user, that user
// leaves the panel sharing first. Panels are shared by name. Caller holds cfgMu, before its own begin.
func (a *App) freeNames(live, next []config.User) error {
	now, then := config.Config{Users: live}, config.Config{Users: next}
	freed := false
	for i, f := range a.followUps.open {
		name := ""
		for _, u := range f.Users {
			x, ok := then.FindUserByName(u.Name)
			if had, was := now.FindUserByName(u.Name); ok && x.ID != u.ID && (!was || had.ID != x.ID) {
				name = x.Name
			}
		}
		if name == "" {
			continue
		}
		if err := a.panelsFollowUsers(f.before(), live); err != nil {
			return fmt.Errorf("a panel is still shared with the user who had the name %q before, and Sode cannot write that panel. Use another name, or try again later", name)
		}
		a.followUps.open[i].Users, freed = nil, true
	}
	if !freed {
		return nil
	}
	a.followUps.open = slices.DeleteFunc(a.followUps.open, followUp.empty)
	if err := a.followUps.write(); err != nil {
		return fmt.Errorf("Sode cannot write its data files: %w", err)
	}
	return nil
}

func (f followUp) before() []config.User {
	var out []config.User
	for _, u := range f.Users {
		out = append(out, config.User{ID: u.ID, Name: u.Name})
	}
	return out
}

// follow brings the stores in step with a saved config. It returns what was not all written, in the words of a
// person and as a note. Caller holds cfgMu.
func (a *App) follow(f followUp, before, after []config.User) (bad []string, left followUp) {
	if bad = a.routersGoneStores(f.Routers); len(bad) > 0 {
		left.Routers = f.Routers
	}
	if n, err := a.panels.moveOwners(f.Owners); err != nil {
		log.Printf("panels: new owner reached %d panels, then: %v", n, err)
		bad, left.Owners = append(bad, "panel owners"), f.Owners
	} else if n > 0 {
		log.Printf("panels: %d panels have a new owner", n)
	}
	if err := a.panelsFollowUsers(before, after); err != nil {
		bad, left.Users = append(bad, "panel sharing"), f.Users
	}
	return slices.Compact(bad), left
}

// completeFollowUps runs at start, before any page. Caller holds no lock.
func (a *App) completeFollowUps() {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	if len(a.followUps.open) == 0 {
		return
	}
	cfg := a.r().cfg
	var left []followUp
	for _, f := range a.followUps.open {
		now := followUp{Owners: maps.Clone(f.Owners)}
		for _, uid := range f.Routers {
			if _, ok := cfg.RouterByUID(uid); !ok {
				now.Routers = append(now.Routers, uid)
			}
		}
		admin := slices.IndexFunc(cfg.Users, func(u config.User) bool { return u.Role == config.RoleAdministrator })
		for from, to := range now.Owners {
			if _, ok := cfg.FindUserByID(from); ok {
				delete(now.Owners, from)
			} else if _, ok := cfg.FindUserByID(to); !ok && admin >= 0 {
				now.Owners[from] = cfg.Users[admin].ID
			}
		}
		// Two users who changed names in one save: a second run would change them back in the panels that are done.
		before := slices.DeleteFunc(f.before(), func(u config.User) bool {
			x, ok := cfg.FindUserByName(u.Name)
			return ok && x.ID != u.ID && slices.ContainsFunc(f.Users, func(o followUser) bool { return o.ID == x.ID })
		})
		for _, u := range before {
			now.Users = append(now.Users, followUser{u.ID, u.Name})
		}
		if bad, rest := a.follow(now, before, cfg.Users); len(bad) > 0 {
			log.Printf("follow-up: not completed: %s", strings.Join(bad, ", "))
			left = append(left, rest)
			continue
		}
		log.Printf("follow-up: completed a change that was saved before this start")
	}
	a.followUps.open = left
	if err := a.followUps.write(); err != nil {
		log.Printf("follow-up: %v", err)
	}
}

// unfinishedText tells the person what a save did not write; the server log has each error. swap: panels of a Swap,
// which no start completes.
func unfinishedText(bad []string, swap bool) string {
	var out []string
	if len(bad) > 0 {
		out = append(out, "Sode could not write all of this: "+strings.Join(bad, ", ")+". Its next start tries again")
	}
	if swap {
		out = append(out, "The Swap did not change all panels. Do it again for the panels that are left")
	}
	return strings.Join(out, ". ")
}

package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// User profiles: a user's This browser prefs, filter sets and presets, kept on config.User.
// Never in a hello. The server pushes a profile message only to connections signed in as that user:
// when access changes (pushAccessMu) and after a save. guardProfile repeats policy.go's rule under cfgMu.

var errNoSuchUser = errors.New("no such user")

// profileMsg: empty Name clears what the browser holds.
type profileMsg struct {
	T    string `json:"t"` // "profile"
	Name string `json:"name"`
	config.Profile
}

// profileReq: a nil part is kept; an empty list or {} clears it.
type profileReq struct {
	Name       string
	Prefs      map[string]string
	FilterSets []config.FilterSet
	Presets    []config.Preset
	Bookmarks  []config.Bookmark
	PresetKeys []config.PresetKey
	// PalettePicks: the Palette's last picks (config.Profile.PalettePicks).
	PalettePicks []string
	// PalettePins: the Palette pins in Me (config.Profile.PalettePins).
	PalettePins []string
}

type profileGetResult struct {
	T       string         `json:"t"` // "profileGetResult"
	ID      int            `json:"id"`
	OK      bool           `json:"ok"`
	Name    string         `json:"name"`
	Profile config.Profile `json:"profile"`
}

// Caller holds mu.
func (a *App) signedInAsMu(c *client, name string) bool {
	if name == "" || !a.userOwnMu(c, a.r().cfg) {
		return false
	}
	return strings.EqualFold(c.u.user.Load().Name, name)
}

// Caller holds cfgMu, so users cannot change between check and save.
func (a *App) guardProfile(c *client, name string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.signedInAsMu(c, name) {
		return nil
	}
	return a.needRoleMu(c, config.RoleTrusted)
}

// Caller holds mu.
func (a *App) pushProfileMu(c *client) {
	rt := a.r()
	cfg := rt.cfg
	var b []byte
	if a.userOwnMu(c, cfg) {
		u, _ := cfg.FindUserByID(c.u.user.Load().ID)
		if a.profMemoRT != rt || a.profMemo == nil {
			a.profMemoRT, a.profMemo = rt, map[string]string{}
		}
		msg, ok := a.profMemo[u.Name]
		if !ok {
			j, _ := json.Marshal(profileMsg{T: "profile", Name: u.Name, Profile: u.Profile.Normalized()})
			msg = string(j)
			a.profMemo[u.Name] = msg
		}
		if msg == c.u.profile {
			return
		}
		c.u.profile = msg
		b = []byte(msg)
	} else {
		if c.u.profile == "" {
			return // never sent one, nothing to clear
		}
		b, _ = json.Marshal(profileMsg{T: "profile", Profile: config.Profile{}.Normalized()})
		c.u.profile = ""
	}
	a.deliver(c, b)
}

func (a *App) ProfileSave(c *client, req profileReq) (int, error) {
	n := len(req.Prefs) + len(req.FilterSets) + len(req.Presets) + len(req.Bookmarks) + len(req.PresetKeys) + len(req.PalettePicks) + len(req.PalettePins)
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	if err := a.guardProfile(c, req.Name); err != nil {
		return n, err
	}
	err := a.commit(func(cfg *config.Config) error {
		for i := range cfg.Users {
			u := &cfg.Users[i]
			if !strings.EqualFold(u.Name, strings.TrimSpace(req.Name)) {
				continue
			}
			a.applyProfileReq(cfg, u, req)
			return nil
		}
		return errNoSuchUser
	}, commitOpts{})
	return n, err
}

// applyProfileReq: a nil part is kept. Prefs and items this release does not know stay.
func (a *App) applyProfileReq(cfg *config.Config, u *config.User, req profileReq) {
	if req.Prefs != nil {
		u.Profile.Prefs = config.WithUnknownPrefs(req.Prefs, u.Profile.Prefs)
	}
	if req.Bookmarks != nil {
		u.Profile.Bookmarks = config.CloneBookmarks(req.Bookmarks)
	}
	if req.PresetKeys != nil {
		u.Profile.PresetKeys = config.ClonePresetKeys(req.PresetKeys)
	}
	if req.FilterSets != nil {
		was := u.Profile.FilterSets
		u.Profile.FilterSets = config.WithFilterSetExtras(req.FilterSets, u.Profile.FilterSets)
		u.Profile.Bookmarks = config.RenamedSetBookmarks(u.Profile.Bookmarks, "user", was, u.Profile.FilterSets)
	}
	if req.Presets != nil {
		was := u.Profile.Presets
		u.Profile.Presets = a.namePresets(*cfg, cfg.DefaultRouter().UID, config.WithPresetExtras(req.Presets, u.Profile.Presets))
		u.Profile.Bookmarks = config.RenamedPresetBookmarks(u.Profile.Bookmarks, "user", was, u.Profile.Presets)
		cfg.PresetKeysAfterProfileSave(u, was)
	}
	if req.PalettePicks != nil {
		u.Profile.PalettePicks = slices.Clone(req.PalettePicks)
	}
	if req.PalettePins != nil {
		u.Profile.PalettePins = slices.Clone(req.PalettePins)
	}
}

// Logs whose profile and how many things, never a value.
func (a *App) serveProfileSave(c *client, m *inMsg) {
	n, err := a.ProfileSave(c, profileReq{Name: m.Name, Prefs: m.Prefs, FilterSets: m.FilterSets, Presets: m.Presets, Bookmarks: m.Bookmarks, PresetKeys: m.PresetKeys, PalettePicks: m.PalettePicks, PalettePins: m.PalettePins})
	note := fmt.Sprintf("%s: %d %s", cleanPresetName(m.Name), n, plural(n, "item", "items"))
	a.replyOpNote(c, "profileSave", m.ID, note, err)
}

func (a *App) serveProfileGet(c *client, m *inMsg) {
	u, ok := a.r().cfg.FindUserByName(strings.TrimSpace(m.Name))
	if !ok {
		a.replyOp(c, "profileGet", m.ID, 0, "", errNoSuchUser)
		return
	}
	a.reply(c, profileGetResult{T: "profileGetResult", ID: m.ID, OK: true, Name: u.Name, Profile: u.Profile.Normalized()})
}

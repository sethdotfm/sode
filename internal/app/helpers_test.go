package app

import (
	"encoding/json"
	"maps"

	"github.com/sethdotfm/sode/internal/config"
)

// liveNames gives the first router's names.
func (a *App) liveNames() (src, dst map[int]string) {
	first := a.firstUnit()
	a.mu.Lock()
	defer a.mu.Unlock()
	return maps.Clone(first.router.srcNames), maps.Clone(first.router.dstNames)
}

func decodeAndSave(a *App, c *client, b []byte) error {
	return a.saveSettings(c, b)
}

// Wrappers the tests call; the server itself goes through serveConfig and
// saveSettings.

// SaveSettings applies cfg from c as a message that carried every key.
func (a *App) SaveSettings(c *client, cfg config.Config) error {
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return a.saveSettings(c, b)
}

// ApplyConfig saves and applies new settings without the connection's checks. The settings stand in for a file, which
// names the router of each reference: a blank one names the first router.
func (a *App) ApplyConfig(c config.Config) error {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	return a.applyConfig(func(cur *config.Config) error { *cur = c.Clone(); nameFirstRouter(cur); return nil })
}

// nameFirstRouter gives each reference and Rights level list of c with no router the first router, as a test's
// settings mean.
func nameFirstRouter(c *config.Config) {
	if len(c.Routers) == 0 {
		return
	}
	one := config.Config{Routers: c.Routers[:1]}
	lists := []*[]config.Preset{&c.Presets}
	for i := range c.Users {
		lists = append(lists, &c.Users[i].Profile.Presets)
	}
	if err := fillBlankRouters(one, everyRights(c), lists); err != nil {
		panic(err)
	}
}

func (a *App) UserLock(c *client) { a.setHeld(c, true) }

func (a *App) issueSession(c *client) string { return a.issueToken(c, false) }

func (a *App) issueSessionTab(c *client, tab bool) string { return a.issueToken(c, tab) }

func (a *App) pageAllowed(c *client, g gate) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.pageAllowedMu(c, g)
}

func (h *History) Len() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.f == nil {
		return len(h.mem)
	}
	return len(h.offs)
}

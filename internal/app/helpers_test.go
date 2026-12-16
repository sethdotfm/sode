package app

import (
	"maps"
	"strconv"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// liveNames gives the first router's names.
func (a *App) liveNames() (src, dst map[int]string) {
	first := a.firstUnit()
	a.mu.Lock()
	defer a.mu.Unlock()
	return maps.Clone(first.router.srcNames), maps.Clone(first.router.dstNames)
}

// ApplyConfig saves and applies new settings without the connection's checks. The settings stand in for a file, which
// names the router of each reference: a blank one names the first router.
func (a *App) ApplyConfig(c config.Config) error {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	return a.commit(func(cur *config.Config) error { *cur = c.Clone(); nameFirstRouter(cur); return nil }, commitOpts{})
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

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func saveRow(by string) logstore.Sent {
	e := event(logstore.KindSettings, "save", by, "ok")
	e.Save = &logstore.SettingsSave{Fields: []logstore.SavedField{{Key: "hiddenDsts", Old: []byte(`"a"`), New: []byte(`"b"`)}}}
	return e
}

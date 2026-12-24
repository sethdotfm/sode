package app

import (
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

func everyRights(c *config.Config) []*config.Rights {
	out := []*config.Rights{&c.GuestRights}
	for i := range c.Users {
		out = append(out, &c.Users[i].Rights)
	}
	for i := range c.APIClients {
		out = append(out, &c.APIClients[i].Rights)
	}
	return out
}

// Browsers and API callers send {n} with no name. With no router name the stored name stays, so a save while the router is
// away keeps it. Each router fills the names of its own items. nextRuntime runs requestRouters first, so no reference of
// c is blank. Keep in step with namePresets.
func (a *App) nameRights(c *config.Config, old config.Config) {
	type item struct {
		kind string
		key  refKey
	}
	was := map[item]string{}
	note := config.RefWalk{Fn: func(kind string, f config.Ref) []config.Ref {
		if f.Name != "" {
			was[item{kind, keyOf(f)}] = f.Name
		}
		return nil
	}}
	for _, r := range everyRights(&old) {
		note.Rights(r)
	}
	units := map[string]*routerUnit{}
	for _, rc := range c.Routers {
		if u, ok := a.unitOfRouter(*c, rc.UID); ok {
			units[rc.UID] = u
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	fill := config.RefWalk{Fn: func(kind string, f config.Ref) []config.Ref {
		if f.Name != "" {
			return nil
		}
		if u := units[f.Router]; u != nil {
			f.Name = sideNames(kind, u.router.srcNames, u.router.dstNames)[f.N]
		}
		if strings.TrimSpace(f.Name) == "" {
			f.Name = was[item{kind, keyOf(f)}]
		}
		return []config.Ref{f}
	}}
	for _, r := range everyRights(c) {
		fill.Rights(r)
	}
}

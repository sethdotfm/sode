package app

import (
	"errors"
	"net/netip"
	"slices"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// lv holds every router's levels, by router UID (levelsOf).
type runtime struct {
	cfg     config.Config
	lv      map[string]*routerLevels
	proxies []netip.Prefix
}

// routerLevels is the level map of one router (docs/tielines-design.md, Levels), with its settings and the length
// code of its name requests.
type routerLevels struct {
	rc      config.Router
	levels  []config.Level
	byWire  map[int]config.Level
	byUI    map[int]config.Level
	lenCode byte
}

func newRouterLevels(c config.Config, rc config.Router) (*routerLevels, error) {
	code, err := swp08.NameLenCode(rc.NameLength)
	if err != nil {
		return nil, err
	}
	l := &routerLevels{rc: rc, levels: c.LevelMapOf(rc), byWire: map[int]config.Level{}, byUI: map[int]config.Level{}, lenCode: code}
	for _, x := range l.levels {
		l.byWire[x.Wire] = x
		l.byUI[x.UI] = x
	}
	return l, nil
}

// levelsOf gives the levels of the router with this UID. A UID that the settings do not have, blank too, gets no
// levels. Then typed refuses every level, and nothing goes to the default router in its place.
func (r *runtime) levelsOf(uid string) *routerLevels {
	if l, ok := r.lv[uid]; ok {
		return l
	}
	return &routerLevels{rc: r.routerOf(uid), byWire: map[int]config.Level{}, byUI: map[int]config.Level{}}
}

// label is the level's label in the router's Level numbering.
func (l *routerLevels) label(ui int) string { return l.rc.LevelLabel(ui) }

// typed maps the levels typed for a route to this router's levels. A router with one level cannot break away: any
// typed level means its one level, the whole signal. A router with more levels refuses a level past its count.
func (l *routerLevels) typed(uis []int) ([]int, error) {
	var out []int
	for _, ui := range uis {
		if ui < 1 {
			return nil, errors.New("unknown level " + l.label(ui))
		}
		if len(l.levels) == 1 {
			ui = 1
		}
		if _, ok := l.byUI[ui]; !ok {
			return nil, errors.New("unknown level " + l.label(ui))
		}
		if !slices.Contains(out, ui) {
			out = append(out, ui)
		}
	}
	return out, nil
}

func newRuntime(c config.Config) (*runtime, error) {
	proxies, err := c.Proxies()
	if err != nil {
		return nil, err
	}
	r := &runtime{cfg: c, lv: map[string]*routerLevels{}, proxies: proxies}
	for _, rc := range c.Routers {
		if r.lv[rc.UID], err = newRouterLevels(c, rc); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// probe is the keepalive message of router rc: an interrogate of its first level.
func probe(rc config.Router) []byte {
	return swp08.ExtInterrogate(rc.Matrix, 1+rc.LevelWireOffset, 0)
}

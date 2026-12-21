package app

import (
	"errors"
	"slices"

	"github.com/sethdotfm/sode/internal/config"
)

// Stored layouts (panels, templates, checkpoints, Checkpoint sets) never read a bare router number. A request can
// leave the router out while there is one router. refPages, refEdges, nameFixed and levelsByRouter fill it before the
// store writes.
// A file that leaves it out is skipped with a problem, not filled from the one router.
var errNoRouter = errors.New("a source, destination or level list has no router")

// blankLayoutRouter is errRouterNeeded for a request's layout that leaves a router out while Sode has two or more
// routers. With one router the fills (refPages, refEdges, nameFixed, levelsByRouter) name that router.
func (a *App) blankLayoutRouter(l panelLayout) error {
	if !errors.Is(l.noRouterProblem(), errNoRouter) {
		return nil
	}
	_, err := routerUIDOf(a.r().cfg, "")
	return err
}

// blankRouter is routerUIDOf's answer for a blank router: the one router, or "" with two or more routers.
func (a *App) blankRouter() string {
	uid, _ := routerUIDOf(a.r().cfg, "")
	return uid
}

func (l panelLayout) noRouterProblem() error {
	switch list := l.Settings[panelFixedKey].(type) {
	case nil, []config.Ref:
	case []any:
		if slices.ContainsFunc(list, func(x any) bool { m, _ := x.(map[string]any); r, _ := m["router"].(string); return r == "" }) {
			return errNoRouter
		}
	default:
		return errFixedDests
	}
	// A Source or Destination cell with no number is unassigned and needs no router.
	if slices.ContainsFunc(l.LegacyCells, func(c map[string]any) bool {
		r, ok := cellRef(c)
		return ok && cellKinds[c["kind"]] != "" && r.Router == ""
	}) {
		return errNoRouter
	}
	bare := false
	l.readRefs(func(_ refSlot, _ string, r config.Ref) { bare = bare || r.Router == "" })
	if bare || levelsNoRouter(l.Settings) {
		return errNoRouter
	}
	// A cell's levels are levels of its router.
	for c := range allCells(l.Pages) {
		if r, _ := c["router"].(string); r == "" && c[panelLevelsKey] != nil {
			return errNoRouter
		}
	}
	return nil
}

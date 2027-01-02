package app

import (
	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// caller is who a take, a Protect or the steps of a tie take run for, and where the result of each route goes.
//
// A page's name, Rights and step-in are read from its connection at each use, many times in one take. If the user
// signs out or an Administrator edits the Rights during a take, the next route sees the change. An API caller has a
// fixed Actor and fixed Rights, no Role and no step-in, and its entries carry its Actor.
type caller struct {
	// page: the page connection that the take runs for. nil for an API caller.
	page *client
	// apiCl: an API caller. nil for a page, also for a page's tieTake.
	apiCl *apiCtx
	// result gets one result for each route that the engine runs. The engine does not hold mu when it calls it.
	result func(routeResult)
}

// pageCaller is the caller of a take or a Protect from page c. Each result goes to the socket of the page.
func (a *App) pageCaller(c *client) *caller {
	return &caller{page: c, result: func(rr routeResult) { a.reply(c, rr) }}
}

// apiTakeCaller is the caller of an API take, or of a page's tieTake (apiCtx.page). A page's tieTake is the page's
// own caller, so its entries carry no API actor. Each result goes to result, never to a socket.
func apiTakeCaller(cl *apiCtx, result func(routeResult)) *caller {
	if cl.page != nil {
		return &caller{page: cl.page, result: result}
	}
	return &caller{apiCl: cl, result: result}
}

// who is the name for History and the Communication Log.
func (c *caller) who() string {
	if c.page != nil {
		return c.page.who()
	}
	return c.apiCl.Actor.String()
}

// whyOf is the Why of a router message that c causes: its name, and for an API caller its panel page and the assistant
// mark.
func (a *App) whyOf(c *caller, reason swp08.Reason) swp08.Why {
	why := swp08.Why{Reason: reason, By: c.who()}
	if c.apiCaller() {
		why.Note, why.Assistant = a.panelNote(c.apiCl.Actor), c.apiCl.Actor.Assistant
	}
	return why
}

// apiCaller: an API caller, whose Actor goes on its entries.
func (c *caller) apiCaller() bool { return c.apiCl != nil }

// actingOf is who c acts as: for a page what actingPage gives now, for an API caller its own Actor and Rights.
func (a *App) actingOf(c *caller) acting {
	if c.page != nil {
		return a.actingPage(c.page)
	}
	return acting{Actor: c.apiCl.Actor, rights: c.apiCl.Rights}
}

// rightsOf is actingOf with no Role.
func (a *App) rightsOf(c *caller) (Actor, config.Rights) {
	act := a.actingOf(c)
	return act.Actor, act.rights
}

// stepInOf is the BrowserOf of an entry of c: "" when c is not stepped in, and for an API caller.
func (a *App) stepInOf(c *caller) string {
	if c.page == nil {
		return ""
	}
	return a.browserOf(c.page)
}

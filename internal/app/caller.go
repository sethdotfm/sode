package app

import "github.com/sethdotfm/sode/internal/config"

// caller is who a take, a Protect or the steps of a tie take run for, and where the result of each route goes.
//
// A page's name, Rights and step-in are read from its connection at each use, many times in one take. If the user
// signs out or an Administrator edits the Rights during a take, the next route sees the change. An API caller has a
// fixed Actor and fixed Rights, no Role and no step-in, and its entries carry its Actor.
type caller struct {
	// page: the page connection that the take runs for. nil for an API caller.
	page *client
	// api: an API caller. nil for a page.
	api *apiCtx
	// result gets one result for each route that the engine runs. The engine does not hold mu when it calls it.
	result func(routeResult)
}

// pageCaller is the caller of a take or a Protect from page c. Each result goes to the socket of the page.
func (a *App) pageCaller(c *client) *caller {
	return &caller{page: c, result: func(rr routeResult) { a.reply(c, rr) }}
}

// inProcessCaller is the caller of the API path and of a page's tieTake, made from the in-process client of
// apiCtx.client(). A page's tieTake is the page's own caller (client.forPage). Each result goes through reply to the
// sink of the request.
//
// Temporary: the next step gives these paths a caller of their own and removes the in-process client.
func (a *App) inProcessCaller(c *client) *caller {
	if c.forPage != nil {
		return &caller{page: c.forPage, result: func(rr routeResult) { a.reply(c, rr) }}
	}
	return &caller{api: c.api, result: func(rr routeResult) { a.reply(c, rr) }}
}

// who is the name for History and the Communication Log.
func (c *caller) who() string {
	if c.page != nil {
		return c.page.who()
	}
	return c.api.Actor.String()
}

// apiCaller: an API caller, whose Actor goes on its entries.
func (c *caller) apiCaller() bool { return c.api != nil }

// actingOf is who c acts as: for a page what callerOf gives now, for an API caller its own Actor and Rights.
func (a *App) actingOf(c *caller) acting {
	if c.page != nil {
		return a.caller(c.page)
	}
	return acting{Actor: c.api.Actor, rights: c.api.Rights}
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

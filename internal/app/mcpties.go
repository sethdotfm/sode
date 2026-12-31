package app

import (
	"cmp"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/tieplan"
)

// A take through tie lines from an assistant has two steps (ADR 0016, second addendum). The first call sends nothing
// to a router. It gives each path and what the path changes downstream. The second call names the path and sends back
// `seen`, a seal on those effects. Sode plans again, and it sends only when the effects are the same. Then POST
// /takes compares the tie lines and the Affected destinations again, under the tie locks (tielock.go). No state
// stays in Sode between the two calls.
//
// A route on one router that feeds a tie line has the same two steps (mcpfeeds.go).
//
// The plan does not give the levels of an Affected destination or what feeds it now. GET /tally and GET /tielines
// give those to the same key. What they do not give is said to be unknown.

// mcpTieRoute is one route across routers and its paths.
type mcpTieRoute struct {
	Route  int          `json:"route"` // place in take.routes, from 0
	Src    string       `json:"src"`
	Dst    string       `json:"dst"`
	Levels []int        `json:"levels"`
	Now    []mcpFeed    `json:"dstNow,omitempty"`
	Paths  []mcpTiePath `json:"paths"`
	More   int          `json:"morePaths,omitempty"`
}

type mcpFeed struct {
	Levels []int  `json:"levels"`
	Src    string `json:"src"`
}

type mcpTiePath struct {
	TieLines  []string    `json:"tie_lines,omitempty"` // none for a route on one router
	Seen      string      `json:"seen,omitempty"`
	CannotUse string      `json:"cannotUse,omitempty"`
	Summary   string      `json:"summary"`
	Through   []mcpTieHop `json:"through,omitempty"`
	Feeds     []string    `json:"feeds,omitempty"` // a route on one router: the tie lines from its destination
	// Affected: every Affected destination that this key can see, by router, levels and what feeds it now.
	Affected []mcpAffected `json:"affected,omitempty"`
	Gets     string        `json:"affectedWillGet,omitempty"`
	Unknown  []string      `json:"unknown,omitempty"`
	Loop     bool          `json:"loop,omitempty"`
	Lately   bool          `json:"changedLately,omitempty"`

	total int              // Affected destinations, with the hidden ones
	ties  []map[string]any // ties of POST /takes
	ends  []apiTieEnd      // affected of POST /takes
}

type mcpTieHop struct {
	TieLine   string `json:"tieLine"`
	Now       string `json:"carriesNow"`
	Changes   bool   `json:"changes"`
	Reserved  string `json:"reservedByPanel,omitempty"`
	Protected string `json:"protectedBy,omitempty"`
}

type mcpAffected struct {
	Router string `json:"router"`
	// Levels: nil when Sode did not give them to this key. Now is blank then too.
	Levels       []int    `json:"levels,omitempty"`
	Now          string   `json:"now,omitempty"`
	Destinations []string `json:"destinations"`
}

// mcpSealKey is made new at each start. So an assistant cannot make a seal itself, and a restart asks for a new look.
var mcpSealKey = sync.OnceValue(func() []byte {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return b
})

func (x *mcpRun) seal(v ...any) string {
	h := hmac.New(sha256.New, mcpSealKey())
	h.Write(mcpJSON(append([]any{x.cl.Key.ID}, v...)))
	return hex.EncodeToString(h.Sum(nil))[:20]
}

// tieRead sends a request that answers with the routes of a 409 and sends nothing to a router.
func (x *mcpRun) tieRead(path string, body any) (apiTieBody, error) {
	rec := x.a.apiInner(x.r, http.MethodPost, path, nil, body)
	var b apiTieBody
	if rec.code == http.StatusConflict {
		if err := json.Unmarshal(rec.buf.Bytes(), &b); err != nil {
			return b, err
		}
		if slices.Contains([]string{"tie_line_needed", "no_path", "tie_confirm_needed"}, b.Error.Code) {
			return b, nil
		}
	}
	return b, x.refusalOf(rec)
}

// tieMoved is the refusal when the effects are not those that the assistant was shown. routes and seen are the
// effects as they are now.
func tieMoved(routes []mcpTieRoute, seen string) *mcpRefusal {
	return tieRefusal("tie_line_changed", "Nothing was sent. What this take changes is not what you were shown. A tie line, a destination or the preset changed, or Sode started again.", routes, seen)
}

func tieRefusal(code, why string, routes []mcpTieRoute, seen string) *mcpRefusal {
	r := toolRefuse(code, "%s", why)
	if len(routes) > 0 && fitTieRoutes(routes, mcpRefusalMax-2000) {
		r.Routes, r.Seen = routes, seen
		r.Message += " routes has the effects now. Explain all of them to the user again and wait for a new yes. Then call again with the new seen."
		return r
	}
	r.Message += " Call again with no seen and no tie_lines to read the effects now. Explain them to the user again and wait for a new yes."
	if len(routes) > 0 {
		r.Message += " They do not fit in this refusal. If they do not fit there, ask the user to take it on the Sode page."
	}
	return r
}

// tieRoutesOf turns the routes of a 409 body into what the assistant explains. Each path that can go gets its seal.
func (x *mcpRun) tieRoutesOf(body apiTieBody) ([]mcpTieRoute, error) {
	out := make([]mcpTieRoute, len(body.Routes))
	for i, r := range body.Routes {
		o := mcpTieRoute{Route: r.Route, Levels: r.Levels, Paths: make([]mcpTiePath, len(r.Paths)), More: r.More}
		var err error
		if o.Src, err = x.endText(mcpSource, r.Src); err != nil {
			return nil, err
		}
		if o.Dst, err = x.endText(mcpDestination, r.Dst); err != nil {
			return nil, err
		}
		by, err := x.tallyOfRouter(r.Dst.Router)
		if err != nil {
			return nil, err
		}
		if o.Now, err = x.feeds(r.Dst.Router, slices.DeleteFunc(slices.Clone(by.rows[r.Dst.N]), func(t apiRouteRow) bool { return !slices.Contains(r.Levels, t.Level) })); err != nil {
			return nil, err
		}
		for j, p := range r.Paths {
			if o.Paths[j], err = x.tiePathOf(r, p, o.Src, o.Dst); err != nil {
				return nil, err
			}
			op := &o.Paths[j]
			if op.CannotUse == "" {
				op.Seen = x.seal(r.Src, r.Dst, o.Levels, o.Now, *op, op.ties, op.ends)
			}
			// After the seal, since it goes off with time alone.
			op.Lately = p.ChangedLately
		}
		out[i] = o
	}
	return out, nil
}

func (x *mcpRun) tiePathOf(r apiTieRouteOut, p apiTiePath, src, dst string) (mcpTiePath, error) {
	o := mcpTiePath{TieLines: []string{}, Loop: p.Loop, total: len(p.Affected) + p.Others, ends: []apiTieEnd{}}
	lines, err := x.tieLines()
	if err != nil {
		return o, err
	}
	var starts []apiTieEnd
	carried := map[string]bool{}
	feedsOn := false
	for i, h := range p.Hops {
		if i == len(p.Hops)-1 {
			if h.Sends && h.Dst != nil {
				last := apiTieEnd{h.Router, h.Dst.N}
				starts, feedsOn = append(starts, last), len(fedBy(lines, last)) > 0
			}
			break
		}
		if h.Tie == nil {
			return o, toolRefuse("internal", "Sode could not read a path.")
		}
		if h.Sends {
			carried[h.Tie.ID] = true
			if h.Dst != nil {
				starts = append(starts, apiTieEnd{h.Router, h.Dst.N})
			}
		}
		now, err := x.chainText(h.Now)
		if err != nil {
			return o, err
		}
		o.TieLines = append(o.TieLines, h.Tie.ID)
		o.Through = append(o.Through, mcpTieHop{TieLine: h.Tie.Name, Now: now, Changes: h.Sends, Reserved: h.Reserve, Protected: h.Protect})
		o.ties = append(o.ties, map[string]any{"id": h.Tie.ID, "expect": expectOf(h.Now)})
		switch {
		case o.CannotUse != "":
		case h.Tie.OneOff:
			o.CannotUse = "It goes through an Other route. Only a person can choose that, on the Sode page."
		case h.Sends && h.Protect != "":
			o.CannotUse = fmt.Sprintf("%s holds a Protect on %s.", h.Protect, h.Tie.Name)
		case h.Now == nil || h.Now.Unknown != "" || h.Now.Loop:
			o.CannotUse = "Sode does not know what " + h.Tie.Name + " carries now."
		}
	}
	at, err := x.reach(starts...)
	if err != nil {
		return o, err
	}
	for id := range carried { // also when this key cannot see the upstream end
		at.ties[id] = true
	}
	for _, e := range p.Affected {
		o.ends = append(o.ends, apiTieEnd{e.Router, e.N})
		if err := x.addAffected(&o, at, e, &r); err != nil {
			return o, err
		}
	}
	for _, u := range p.Unknown {
		o.Unknown = append(o.Unknown, x.unknownText(u))
	}
	if p.Others > 0 {
		o.Unknown = append(o.Unknown, fmt.Sprintf("%d more %s that this key cannot see will change.", p.Others, plural(p.Others, "destination", "destinations")))
	}
	switch {
	case o.total > 0:
		o.Gets = src
		o.Summary = fmt.Sprintf("%d other %s will change to %s.", o.total, plural(o.total, "destination", "destinations"), src)
	case len(o.Unknown) == 0:
		o.Summary = "No other destination changes."
	default:
		o.Summary = "Sode knows of no other destination that changes, but it cannot see all of them."
	}
	if o.total > 0 && len(p.Unknown) > 0 {
		o.Summary += " It is possible that more change, since Sode cannot see all of them."
	}
	if feedsOn && o.total > 0 {
		o.Summary += " What is downstream of " + dst + " changes on " + levelText(r.Levels) + " of its tie lines only."
	}
	if o.Loop {
		o.Summary += " The path makes a loop of tie lines."
	}
	return o, nil
}

// addAffected puts Affected destination e in the group of its router, levels and source now. asked is the route across
// routers, whose destination counts only on the levels that the route does not switch.
func (x *mcpRun) addAffected(o *mcpTiePath, at *tieReach, e apiTieEndOut, asked *apiTieRouteOut) error {
	name, err := x.endText(mcpDestination, e)
	if err != nil {
		return err
	}
	by, err := x.tallyOfRouter(e.Router)
	if err != nil {
		return err
	}
	self := asked != nil && e.Router == asked.Dst.Router && e.N == asked.Dst.N
	feeds, err := x.feeds(e.Router, slices.DeleteFunc(slices.Clone(by.rows[e.N]), func(t apiRouteRow) bool {
		return !at.changes(e.Router, t) || self && slices.Contains(asked.Levels, t.Level)
	}))
	if err != nil {
		return err
	}
	if len(feeds) == 0 {
		feeds = []mcpFeed{{}}
		why := "Sode did not find the levels of some Affected destinations, or what they have now."
		if !x.cl.has(config.ScopeTally) {
			why = `This key does not have the "tally" scope, so the levels of the Affected destinations and their sources are unknown.`
		}
		if !slices.Contains(o.Unknown, why) {
			o.Unknown = append(o.Unknown, why)
		}
	}
	router := x.routerTitle(e.Router)
	for _, f := range feeds {
		i := slices.IndexFunc(o.Affected, func(a mcpAffected) bool {
			return a.Router == router && a.Now == f.Src && slices.Equal(a.Levels, f.Levels)
		})
		if i < 0 {
			i = len(o.Affected)
			o.Affected = append(o.Affected, mcpAffected{Router: router, Levels: f.Levels, Now: f.Src})
		}
		o.Affected[i].Destinations = append(o.Affected[i].Destinations, name)
	}
	return nil
}

// expectOf: keep in step with expectOf in web/tiepickrules.js.
func expectOf(c *apiTieChain) any {
	ref := func(e *apiTieEndOut) any {
		if e == nil {
			return nil
		}
		return apiTieEnd{e.Router, e.N}
	}
	switch {
	case c == nil || c.Nothing:
		return nil
	case c.Mixed:
		out := make([]any, len(c.Levels))
		for i, e := range c.Levels {
			out[i] = ref(e)
		}
		return out
	}
	return ref(c.Origin)
}

func (x *mcpRun) chainText(c *apiTieChain) (string, error) {
	switch {
	case c == nil || c.Unknown != "":
		return "unknown", nil
	case c.Loop:
		return "a loop", nil
	case c.Mixed:
		var names []string
		for _, e := range c.Levels {
			s := "nothing"
			if e != nil {
				var err error
				if s, err = x.endText(mcpSource, *e); err != nil {
					return "", err
				}
			}
			if !slices.Contains(names, s) {
				names = append(names, s)
			}
		}
		if len(names) > 4 {
			names = append(names[:4], fmt.Sprintf("%d more", len(names)-4))
		}
		return "different sources on its levels: " + strings.Join(names, ", "), nil
	case c.Nothing || c.Origin == nil:
		return "nothing", nil
	}
	return x.endText(mcpSource, *c.Origin)
}

func (x *mcpRun) unknownText(u tieplan.Unknown) string {
	switch u.Why {
	case "one_off":
		return "Sode does not know what is downstream of an Other route."
	case "down":
		return "Router " + x.routerTitle(u.Router) + " is down, so Sode does not know what changes there."
	}
	return "Sode has no state of router " + x.routerTitle(u.Router) + ", so it does not know what changes there."
}

func (x *mcpRun) routerOf(uid string) apiRouter {
	list, _ := x.routerList()
	if i := slices.IndexFunc(list, func(r apiRouter) bool { return r.UID == uid }); i >= 0 {
		return list[i]
	}
	return apiRouter{UID: uid, Prefix: uid}
}

func (x *mcpRun) routerTitle(uid string) string {
	r := x.routerOf(uid)
	return joinText(r.Prefix, cut(r.Title, 40))
}

// endText is an item as people read it on the Sode page: "B.21 MON 20". Without the names scope there is no offset,
// so it has n.
func (x *mcpRun) endText(kind string, e apiTieEndOut) (string, error) {
	name := e.Name
	num := fmt.Sprintf(" n %d", e.N)
	if x.canNames() {
		ref, err := x.refOf(e.Router, kind, e.N)
		if err != nil {
			return "", err
		}
		if ref.Shown != nil {
			num = fmt.Sprintf(".%d", *ref.Shown)
		}
		if ref.Name != "" {
			name = ref.Name
		}
	}
	return strings.TrimSpace(x.routerOf(e.Router).Prefix + num + " " + cut(strings.TrimSpace(name), 40)), nil
}

type tieRefOf = logstore.TieRef

type tallyBy struct {
	rows     map[int][]apiRouteRow // by destination
	levels   int
	defaults string // as GET /tally: "" is every level
	oneOff   bool   // an Other route feeds a destination
}

// levelsOf gives the levels that a route with levels ls switches. A router with one level cannot break away.
func (t *tallyBy) levelsOf(ls []int) []int {
	switch {
	case t.levels == 1:
		return []int{1}
	case len(ls) > 0 || t.levels == 0:
		return ls
	case t.defaults != "":
		if out, err := config.ParseLevels(t.defaults, t.levels); err == nil {
			return out
		}
	}
	out := make([]int, t.levels)
	for i := range out {
		out[i] = i + 1
	}
	return out
}

// tallyOfRouter reads the tally of a router one time. It is blank when the key cannot read the tally.
func (x *mcpRun) tallyOfRouter(uid string) (*tallyBy, error) {
	if by, ok := x.tallies[uid]; ok {
		return by, nil
	}
	by := &tallyBy{rows: map[int][]apiRouteRow{}}
	if x.cl.has(config.ScopeTally) {
		var t mcpTally
		if err := x.get("/tally", map[string][]string{"router": {uid}}, &t); err != nil {
			return nil, err
		}
		by.levels, by.defaults = len(t.Levels), t.DefaultLevels
		for _, r := range t.Routes {
			by.rows[r.Dst] = append(by.rows[r.Dst], r)
			by.oneOff = by.oneOff || slices.ContainsFunc(r.Via, func(v tieRefOf) bool { return v.OneOff })
		}
	}
	if x.tallies == nil {
		x.tallies = map[string]*tallyBy{}
	}
	x.tallies[uid] = by
	return by, nil
}

// feeds groups tally rows of router uid by the first source of each.
func (x *mcpRun) feeds(uid string, rows []apiRouteRow) ([]mcpFeed, error) {
	var out []mcpFeed
	for _, t := range rows {
		s := "nothing"
		var err error
		switch {
		case t.Src < 0 || t.Nothing:
		case t.Unknown != "":
			s = "unknown"
		case t.Loop:
			s = "a loop"
		case t.Origin != nil:
			s, err = x.endText(mcpSource, apiTieEndOut{Router: t.Origin.Router, N: t.Origin.N})
		case len(t.Via) > 0:
			s = "a source that this key cannot see"
		default:
			s, err = x.endText(mcpSource, apiTieEndOut{Router: uid, N: t.Src})
		}
		if err != nil {
			return nil, err
		}
		i := slices.IndexFunc(out, func(f mcpFeed) bool { return f.Src == s })
		if i < 0 {
			i = len(out)
			out = append(out, mcpFeed{Src: s})
		}
		out[i].Levels = append(out[i].Levels, t.Level)
	}
	return out, nil
}

// fitTieRoutes makes routes fit budget bytes, and is false when it cannot. It cuts whole paths only, and never the
// first path of a route. A path that is cut has no seal, so nobody can take a path whose effects were not shown.
func fitTieRoutes(routes []mcpTieRoute, budget int) bool {
	size := len(mcpJSON(routes))
	for i := len(routes) - 1; i >= 0 && size > budget; i-- {
		for j := len(routes[i].Paths) - 1; j > 0 && size > budget; j-- {
			p := &routes[i].Paths[j]
			short := mcpTiePath{TieLines: p.TieLines, Summary: p.Summary, total: p.total,
				CannotUse: cmp.Or(p.CannotUse, "Its effects do not fit in this answer. To read them, send this route alone with these tie_lines and no seen.")}
			if was, is := len(mcpJSON(*p)), len(mcpJSON(short)); is < was {
				size -= was - is
				*p = short
			}
		}
	}
	for i := len(routes) - 1; i >= 0 && size > budget; i-- {
		r := &routes[i]
		for len(r.Paths) > 1 && size > budget {
			size -= len(mcpJSON(r.Paths[len(r.Paths)-1])) + 1
			r.Paths = r.Paths[:len(r.Paths)-1]
			r.More++
		}
	}
	return len(mcpJSON(routes)) <= budget
}

// tooMany is the refusal when the effects do not fit one answer.
func tooMany(routes []mcpTieRoute, next string) *mcpRefusal {
	n := 0
	for _, r := range routes {
		if len(r.Paths) > 0 {
			n += r.Paths[0].total
		}
	}
	return toolRefuse("too_many_effects", "Nothing was sent. The effects of this take do not fit in one answer. It has %d %s through tie lines, and this answer leaves out %d Affected %s. %s",
		len(routes), plural(len(routes), "route", "routes"), n, plural(n, "destination", "destinations"), next)
}

// noPath says why routes across routers cannot go, in names.
func (x *mcpRun) noPath(body apiTieBody) error {
	var lines []string
	left := 0
	for _, r := range body.Routes {
		if slices.ContainsFunc(r.Paths, func(p apiTiePath) bool { return !p.Protected }) {
			continue
		}
		if len(lines) == 10 {
			left++
			continue
		}
		src, err := x.endText(mcpSource, r.Src)
		if err != nil {
			return err
		}
		dst, err := x.endText(mcpDestination, r.Dst)
		if err != nil {
			return err
		}
		var why []string
		for _, w := range r.Reasons {
			tie := w.TieName
			if tie == "" {
				tie = "a tie line"
			}
			s := "the tie lines do not make a path"
			switch w.Why {
			case "no_tie_line":
				s = "no tie line goes from router " + x.routerTitle(w.From) + " to router " + x.routerTitle(w.To)
			case "router_down":
				s = "router " + x.routerTitle(w.Router) + " is down"
			case "protected":
				s = w.By + " holds a Protect on " + tie
			case "taken":
				s = tie + " carries a different source in this take"
			}
			if !slices.Contains(why, s) && len(why) < 4 {
				why = append(why, s)
			}
		}
		if len(why) == 0 {
			why = []string{"no path is usable"}
		}
		lines = append(lines, fmt.Sprintf("%s to %s: %s.", src, dst, strings.Join(why, "; ")))
	}
	if left > 0 {
		lines = append(lines, fmt.Sprintf("%d more %s no path.", left, plural(left, "route has", "routes have")))
	}
	return toolRefuse("no_path", "Nothing was sent. A route from one router to another has no path that can go. %s", strings.Join(lines, " "))
}

package app

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// A route on one router can feed a tie line: its destination is the upstream end of one. Then everything downstream
// changes, and no REST route plans that. So the MCP layer works it out from GET /tielines and GET /tally of the same
// key. It asks for the same two calls as a route across routers (mcpties.go). POST /takes does not compare these
// effects. The MCP layer does, immediately before the send, so a small window stays.
//
// A tie line always counts, also when nothing downstream uses it now. Someone can route it in the next second, and one
// rule is easier to explain than two.

// feedPart is one source of the change and its levels. An Undo can have more than one.
type feedPart struct {
	src    apiTieEnd
	levels []int // nil: the Default levels of the router
}

// tieLines reads GET /tielines one time for each tool call.
func (x *mcpRun) tieLines() ([]apiTieLine, error) {
	if x.lines == nil {
		var b struct {
			TieLines []apiTieLine `json:"tieLines"`
		}
		if err := x.get("/tielines", nil, &b); err != nil {
			code, why := "internal", ""
			var r *mcpRefusal
			if errors.As(err, &r) {
				code, why = r.Code, r.Message
			}
			return nil, toolRefuse(code, "Sode could not read the tie lines, so it does not know what changes downstream. %s", why)
		}
		x.lines = append([]apiTieLine{}, b.TieLines...)
	}
	return x.lines, nil
}

// fedBy gives the tie lines whose upstream end is destination at.
func fedBy(lines []apiTieLine, at apiTieEnd) []apiTieLine {
	var out []apiTieLine
	for _, l := range lines {
		if l.From != nil && *l.From == at {
			out = append(out, l)
		}
	}
	return out
}

// tieReach is what is downstream of a change. ties and ends are the tie lines that change and their downstream ends.
type tieReach struct {
	ties    map[string]bool
	ends    map[apiTieEnd]bool
	dests   []apiTieEnd // in order of distance
	unknown []string
	loop    bool
}

// changes: the source of this row of router uid comes through a tie line that changes. Via alone is not enough: on a
// mixed tie line it has only the chain of the lowest level.
func (o *tieReach) changes(uid string, t apiRouteRow) bool {
	return t.Src >= 0 && o.ends[apiTieEnd{uid, t.Src}] || slices.ContainsFunc(t.Via, func(v tieRefOf) bool { return o.ties[v.ID] })
}

func (o *tieReach) say(format string, args ...any) {
	if s := fmt.Sprintf(format, args...); !slices.Contains(o.unknown, s) {
		o.unknown = append(o.unknown, s)
	}
}

// reach goes downstream from the destinations in starts, through each tie line one time. A tie line carries all levels
// and Sode does not map levels across it. So a change on one level changes the signal of everything downstream.
func (x *mcpRun) reach(starts ...apiTieEnd) (*tieReach, error) {
	lines, err := x.tieLines()
	if err != nil {
		return nil, err
	}
	o := &tieReach{ties: map[string]bool{}, ends: map[apiTieEnd]bool{}}
	done := map[apiTieEnd]bool{}
	for _, s := range starts {
		done[s] = true
	}
	for front := starts; len(front) > 0; {
		var next []apiTieEnd
		for _, at := range front {
			for _, l := range fedBy(lines, at) {
				if o.ties[l.ID] {
					continue
				}
				o.ties[l.ID] = true
				if l.To == nil {
					o.say("%s goes to a source that this key cannot see, so what it feeds is unknown.", cut(l.Name, 40))
					continue
				}
				o.ends[*l.To] = true
				if ok, err := x.knows(o, l.To.Router); err != nil {
					return nil, err
				} else if !ok {
					continue
				}
				by, err := x.tallyOfRouter(l.To.Router)
				if err != nil {
					return nil, err
				}
				var found []apiTieEnd
				for n, rows := range by.rows {
					e := apiTieEnd{l.To.Router, n}
					switch {
					case !slices.ContainsFunc(rows, func(t apiRouteRow) bool { return t.Src == l.To.N }):
					case done[e]:
						o.loop = o.loop || slices.Contains(starts, e)
					default:
						done[e] = true
						found = append(found, e)
					}
				}
				slices.SortFunc(found, func(p, q apiTieEnd) int { return cmp.Compare(p.N, q.N) })
				next = append(next, found...)
			}
		}
		o.dests = append(o.dests, next...)
		front = next
	}
	return o, nil
}

// knows is false when Sode has no live state of router uid for this key, and says why in o.
func (x *mcpRun) knows(o *tieReach, uid string) (bool, error) {
	if !x.cl.has(config.ScopeTally) {
		o.say(`This key does not have the "tally" scope, so it cannot see what is downstream.`)
		return false, nil
	}
	name := x.routerTitle(uid)
	if x.cl.has(config.ScopeStatus) {
		if x.links == nil {
			var b struct {
				Routers []struct {
					UID    string `json:"uid"`
					Router string `json:"router"`
				} `json:"routers"`
			}
			if err := x.get("/status", nil, &b); err != nil {
				return false, err
			}
			x.links = map[string]string{}
			for _, r := range b.Routers {
				x.links[r.UID] = r.Router
			}
		}
		if x.links[uid] != "up" {
			o.say("Router %s is down, so Sode does not know what changes there.", name)
			return false, nil
		}
	} else {
		o.say(`This key does not have the "status" scope, so it cannot see if router %s is up.`, name)
	}
	by, err := x.tallyOfRouter(uid)
	if err != nil {
		return false, err
	}
	if len(by.rows) == 0 {
		o.say("Sode gives this key no routes of router %s, so it does not know what changes there.", name)
		return false, nil
	}
	if by.oneOff {
		o.say("An Other route feeds a destination on router %s. Sode does not tell this key where it comes from, so it can change too.", name)
	}
	return true, nil
}

// feedRoute gives the effects of a change on one router, or nil when destination dst feeds no tie line.
func (x *mcpRun) feedRoute(route int, parts []feedPart, dst apiTieEnd) (*mcpTieRoute, error) {
	lines, err := x.tieLines()
	if err != nil {
		return nil, err
	}
	fed := fedBy(lines, dst)
	if len(fed) == 0 {
		return nil, nil
	}
	at, err := x.reach(dst)
	if err != nil {
		return nil, err
	}
	here, err := x.tallyOfRouter(dst.Router)
	if err != nil {
		return nil, err
	}
	o := &mcpTieRoute{Route: route, Levels: []int{}}
	p := mcpTiePath{Loop: at.loop, Unknown: at.unknown, total: len(at.dests)}
	for _, l := range fed {
		p.Feeds = append(p.Feeds, cut(l.Name, 40))
	}
	if o.Dst, err = x.endText(mcpDestination, apiTieEndOut{Router: dst.Router, N: dst.N}); err != nil {
		return nil, err
	}
	var srcs, gets []string
	changes := false
	for _, part := range parts {
		src, err := x.endText(mcpSource, apiTieEndOut{Router: part.src.Router, N: part.src.N})
		if err != nil {
			return nil, err
		}
		ls := here.levelsOf(part.levels)
		var moves []int
		for _, l := range ls {
			if !slices.ContainsFunc(here.rows[dst.N], func(t apiRouteRow) bool { return t.Level == l && t.Src == part.src.N }) {
				moves = append(moves, l)
			}
		}
		o.Levels = append(o.Levels, ls...)
		if len(ls) == 0 {
			p.Unknown = append(p.Unknown, "Sode does not know which levels the Default levels are, since this key cannot read the tally.")
		}
		switch {
		case len(ls) == 0:
			changes = true
			gets = append(gets, src)
		case len(moves) == 0:
		case len(moves) == here.levels:
			changes = true
			gets = append(gets, src)
		default:
			changes = true
			gets = append(gets, src+" on "+levelText(moves)+" of the tie line")
		}
		if len(parts) > 1 {
			src += " on " + levelText(ls)
		}
		srcs = append(srcs, src)
	}
	o.Src = strings.Join(srcs, "; ")
	if o.Now, err = x.feeds(dst.Router, slices.DeleteFunc(slices.Clone(here.rows[dst.N]), func(t apiRouteRow) bool { return !slices.Contains(o.Levels, t.Level) })); err != nil {
		return nil, err
	}
	if changes {
		for _, e := range at.dests {
			if err := x.addAffected(&p, at, apiTieEndOut{Router: e.Router, N: e.N}, nil); err != nil {
				return nil, err
			}
		}
	} else {
		p.total = 0
	}
	if x.cl.Rights.Hidden() {
		p.Unknown = append(p.Unknown, "Sode hides some items from this user, so it is possible that more destinations change.")
	}
	names := strings.Join(p.Feeds, ", ")
	switch {
	case !changes:
		p.Summary = fmt.Sprintf("The destination feeds %s, but it has this source on these levels already.", names)
	case p.total > 0:
		p.Gets = strings.Join(gets, "; ")
		p.Summary = fmt.Sprintf("The destination feeds %s. %d other %s will change to %s.", names, p.total, plural(p.total, "destination", "destinations"), p.Gets)
	case len(p.Unknown) > 0:
		p.Summary = fmt.Sprintf("The destination feeds %s, which changes. Sode cannot see all that is downstream.", names)
	default:
		p.Summary = fmt.Sprintf("The destination feeds %s, which changes. No destination uses it now.", names)
	}
	if p.total > 0 && len(p.Unknown) > 0 {
		p.Summary += " It is possible that more change, since Sode cannot see all of them."
	}
	if p.Loop {
		p.Summary += " The tie lines make a loop."
	}
	p.Seen = x.seal("feeds", dst, fmt.Sprint(parts), o.Src, o.Levels, o.Now, p, fed)
	o.Paths = []mcpTiePath{p}
	return o, nil
}

func levelText(ls []int) string {
	s := make([]string, len(ls))
	for i, l := range ls {
		s[i] = fmt.Sprint(l)
	}
	return plural(len(ls), "level ", "levels ") + strings.Join(s, ", ")
}

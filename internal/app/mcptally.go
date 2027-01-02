package app

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/tieplan"
)

type mcpTally struct {
	Levels []struct {
		Level int    `json:"level"`
		Label string `json:"label"`
	} `json:"levels"`
	DefaultLevels string        `json:"defaultLevels"`
	RouterUp      bool          `json:"routerUp"`
	RouterSince   time.Time     `json:"routerSince"`
	Routes        []apiRouteRow `json:"routes"`
}

// mcpRoute is the levels of one destination that one source feeds through the same tie lines.
type mcpRoute struct {
	Levels  []int             `json:"levels"`
	Src     *mcpRef           `json:"src"` // null: nothing routed
	Via     []logstore.TieRef `json:"via,omitempty"`
	Origin  *mcpRef           `json:"origin,omitempty"`
	Mixed   bool              `json:"mixed,omitempty"`
	Nothing bool              `json:"nothing,omitempty"`
	Unknown string            `json:"unknown,omitempty"`
	Loop    bool              `json:"loop,omitempty"`
}

type mcpDest struct {
	N      int        `json:"n"`
	Shown  *int       `json:"shown,omitempty"`
	Name   string     `json:"name,omitempty"`
	Routes []mcpRoute `json:"routes"`
	// FeedsTieLines: a change of this destination changes everything downstream of these tie lines.
	FeedsTieLines []string `json:"feedsTieLines,omitempty"`
	// OtherLevels: with a source filter, the levels that a different source feeds.
	OtherLevels []int `json:"otherLevels,omitempty"`
	MoreRoutes  int   `json:"moreRoutes,omitempty"`
}

type mcpTallyRouter struct {
	Router       string     `json:"router"`
	Title        string     `json:"title"`
	RouterUp     bool       `json:"routerUp"`
	RouterSince  time.Time  `json:"routerSince"`
	LevelRows    []mcpLevel `json:"levels"`
	MoreLevels   int        `json:"moreLevels,omitempty"`
	Total        int        `json:"total"`
	Destinations []mcpDest  `json:"destinations"`
	More         int        `json:"more,omitempty"`
}

type mcpLevel struct {
	Level int    `json:"level"`
	Label string `json:"label"`
}

// mcpPick is the items that a name or a number names, in match order. A nil *mcpPick is no filter.
type mcpPick struct {
	refs []refKey
	set  map[refKey]bool
	near int // more names that match, but not exactly
}

func (p *mcpPick) has(router string, n int) bool { return p.set[refKey{router, n}] }

// pick reads the name argument key and the number argument key_n. An exact name wins over names that only have its
// words. So an answer about MON 1 is not lost in MON 10 to MON 19.
func (x *mcpRun) pick(args map[string]any, key, kind string) (*mcpPick, error) {
	find, uid := argStr(args, key), argStr(args, "router")
	p := &mcpPick{set: map[refKey]bool{}}
	if args[key+"_n"] != nil {
		it, _, err := x.resolve(map[string]any{"n": args[key+"_n"], "name": args[key]}, kind, uid, key+"_n")
		if err != nil {
			return nil, err
		}
		p.refs = []refKey{{it.Router, it.N}}
	} else {
		if find == "" {
			return nil, nil
		}
		if !x.canNames() {
			return nil, x.scopeRefusal(config.ScopeNames)
		}
		list, err := x.routersFor(uid, "router")
		if err != nil {
			return nil, err
		}
		var near []refKey
		for _, r := range list {
			n, err := x.namesOf(r)
			if err != nil {
				return nil, err
			}
			all, _ := n.side(kind)
			for _, s := range searchNames(all, find) {
				if matchRank(find, s.Name) == 0 {
					p.refs = append(p.refs, refKey{r.UID, s.N})
				} else {
					near = append(near, refKey{r.UID, s.N})
				}
			}
		}
		if len(p.refs) == 0 {
			p.refs, near = near, nil
		}
		if p.near = len(near); len(p.refs) == 0 {
			return nil, toolRefuse("unknown_name", "%s: no %s name has all of these words: %s. Search with sode_names and fewer words.", key, kind, quote(find))
		}
	}
	for _, r := range p.refs {
		p.set[r] = true
	}
	return p, nil
}

const mcpLinkDown = "The link to a router is not up (routerUp false). Its routes are the last that Sode heard, and they can be wrong now. Tell the user."

func (x *mcpRun) toolTally(args map[string]any) (any, error) {
	dst, err := x.pick(args, "dst", mcpDestination)
	if err != nil {
		return nil, err
	}
	src, err := x.pick(args, "src", mcpSource)
	if err != nil {
		return nil, err
	}
	limit, uid := x.limitOf(args), argStr(args, "router")
	if src != nil && dst == nil {
		uid = "" // router names the source, and tie lines can carry it to any router
	}
	list, err := x.routersFor(uid, "router")
	if err != nil {
		return nil, err
	}
	blocks := []mcpTallyRouter{}
	down := ""
	for _, r := range list {
		b, err := x.tallyOf(r, dst, src)
		if err != nil {
			return nil, err
		}
		if !b.RouterUp {
			down = mcpLinkDown
		}
		if len(b.Destinations) > 0 || dst == nil && src == nil {
			blocks = append(blocks, b)
		}
	}
	_, noLines := x.tieLines()
	kept := min(len(blocks), mcpListMax/2/mcpHeadRoom)
	left := shares{left: mcpListMax - kept*mcpHeadRoom, lists: kept}
	short := kept < len(blocks)
	for i := range blocks[:kept] {
		b := &blocks[i]
		budget := left.next()
		forLevels := budget / 3
		had := forLevels
		b.LevelRows, b.MoreLevels = fit(b.LevelRows, len(b.LevelRows), &forLevels)
		budget -= had - forLevels
		b.Total = len(b.Destinations)
		if b.Destinations, err = x.cutDests(b, limit, &budget); err != nil {
			return nil, err
		}
		b.More = b.Total - len(b.Destinations)
		left.giveBack(budget)
		short = short || b.More > 0
	}
	out := struct {
		Routers []mcpTallyRouter `json:"routers"`
		More    int              `json:"moreRouters,omitempty"`
		Note    string           `json:"note,omitempty"`
	}{Routers: blocks[:kept], More: len(blocks) - kept}
	near := ""
	if noLines != nil {
		near = "Sode could not read the tie lines, so no destination here shows if it feeds one."
	}
	if dst != nil && dst.near > 0 || src != nil && src.near > 0 {
		near = joinText(near, "This is only the exact name. Longer names have these words too: sode_names lists them.")
	}
	switch {
	case dst == nil && src == nil:
		out.Note = joinText("These are only the first destinations. Send dst to see what feeds a destination, or src to see where a source goes.", near)
	case short:
		out.Note = joinText("The answer does not have every destination. Send a longer name, dst_n, router or a larger limit.", near)
	case len(blocks) == 0:
		out.Note = joinText("The source feeds no destination that this key can see.", near)
	default:
		out.Note = near
	}
	out.Note = joinText(down, out.Note)
	return out, nil
}

// tallyOf gives the destinations of router r that the filters keep, with no names yet: only the rows that fit get them.
func (x *mcpRun) tallyOf(r apiRouter, dst, src *mcpPick) (mcpTallyRouter, error) {
	b := mcpTallyRouter{Router: r.UID, Title: cut(r.Title, 60), Destinations: []mcpDest{}, LevelRows: []mcpLevel{}}
	var t mcpTally
	if err := x.get("/tally", url.Values{"router": {r.UID}}, &t); err != nil {
		return b, err
	}
	b.RouterUp, b.RouterSince = t.RouterUp, t.RouterSince
	for _, l := range t.Levels {
		b.LevelRows = append(b.LevelRows, mcpLevel{l.Level, l.Label})
	}
	at := map[int]int{}
	add := func(n int) *mcpDest {
		i, ok := at[n]
		if !ok {
			i = len(b.Destinations)
			at[n] = i
			b.Destinations = append(b.Destinations, mcpDest{N: n, Routes: []mcpRoute{}})
		}
		return &b.Destinations[i]
	}
	if dst != nil && src == nil {
		// A destination with no route that Sode knows still shows, with an empty list.
		for _, k := range dst.refs {
			if k.router == r.UID {
				add(k.n)
			}
		}
	}
	groups := map[int]map[string]int{}
	other := map[int][]int{}
	for _, row := range t.Routes {
		if dst != nil && !dst.has(r.UID, row.Dst) {
			continue
		}
		if src != nil && !(row.Src >= 0 && src.has(r.UID, row.Src)) && !(row.Origin != nil && src.has(row.Origin.Router, row.Origin.N)) {
			other[row.Dst] = append(other[row.Dst], row.Level)
			continue
		}
		d := add(row.Dst)
		key := routeKey(row)
		if groups[row.Dst] == nil {
			groups[row.Dst] = map[string]int{}
		}
		i, ok := groups[row.Dst][key]
		if !ok {
			i = len(d.Routes)
			groups[row.Dst][key] = i
			d.Routes = append(d.Routes, routeOf(row))
		}
		d.Routes[i].Levels = append(d.Routes[i].Levels, row.Level)
	}
	for i := range b.Destinations {
		b.Destinations[i].OtherLevels = other[b.Destinations[i].N]
	}
	if dst != nil {
		order := map[int]int{}
		for i, k := range dst.refs {
			if k.router == r.UID {
				order[k.n] = i
			}
		}
		slices.SortStableFunc(b.Destinations, func(p, q mcpDest) int { return cmp.Compare(order[p.N], order[q.N]) })
	}
	return b, nil
}

func routeKey(row apiRouteRow) string {
	row.Dst, row.Level = 0, 0
	return string(mcpJSON(row))
}

func endRef(e *tieplan.End) *mcpRef {
	if e == nil {
		return nil
	}
	return &mcpRef{Router: e.Router, N: e.N}
}

func routeOf(row apiRouteRow) mcpRoute {
	o := mcpRoute{Via: row.Via, Origin: endRef(row.Origin), Mixed: row.Mixed, Nothing: row.Nothing, Unknown: row.Unknown, Loop: row.Loop}
	if row.Src >= 0 {
		o.Src = &mcpRef{N: row.Src}
	}
	return o
}

// cutDests names the destinations of b in order until limit or budget. The first one always shows, with fewer routes
// if it must.
func (x *mcpRun) cutDests(b *mcpTallyRouter, limit int, budget *int) ([]mcpDest, error) {
	out := []mcpDest{}
	for _, d := range b.Destinations[:min(limit, len(b.Destinations))] {
		ref, err := x.refOf(b.Router, mcpDestination, d.N)
		if err != nil {
			return nil, err
		}
		d.Shown, d.Name = ref.Shown, strings.TrimSpace(ref.Name)
		for _, l := range fedBy(x.lines, apiTieEnd{b.Router, d.N}) {
			d.FeedsTieLines = append(d.FeedsTieLines, cut(l.Name, 40))
		}
		for i := range d.Routes {
			ro := &d.Routes[i]
			if ro.Src != nil {
				if *ro.Src, err = x.refOf(b.Router, mcpSource, ro.Src.N); err != nil {
					return nil, err
				}
				ro.Src.Router = "" // the router of the block
			}
			if ro.Origin != nil {
				if *ro.Origin, err = x.refOf(ro.Origin.Router, mcpSource, ro.Origin.N); err != nil {
					return nil, err
				}
			}
		}
		n := len(mcpJSON(d)) + 1
		if n > *budget {
			if len(out) > 0 {
				break
			}
			room := *budget - 200
			d.Routes, d.MoreRoutes = fit(d.Routes, len(d.Routes), &room)
			*budget = 0
			return append(out, d), nil
		}
		*budget -= n
		out = append(out, d)
	}
	return out, nil
}

var mcpTallyTools = []mcpTool{{
	Name: "sode_tally", Title: "What feeds what now", scope: config.ScopeTally, Annotations: mcpReads,
	Description: "The routes now. Send dst (words from a destination name) to see what feeds it. Send src to see where a source goes. " +
		"dst_n and src_n are router numbers, and need router when there are two or more routers. " +
		"Each destination has its routes, one for each source, with the levels that this source feeds. " +
		"routerUp false means that the link to the router is not up since routerSince, so its routes can be old. " +
		"src is on the router of the block. src null means nothing routed. " +
		"An empty routes list means that Sode has no route that this key can see. " +
		`"via" names the tie lines of a route that comes from another router, and origin is its first source. ` +
		"mixed means that the tie line carries different sources on different levels. " +
		"feedsTieLines names the tie lines that a destination feeds: a take there changes everything downstream. " +
		"levels gives the label that people see for each level. In other tools, send level, never label.",
	InputSchema: obj(map[string]any{
		"dst":    strArg("Words from a destination name"),
		"dst_n":  intArg(0, dstNumberMax, "Destination number n, from 0"),
		"src":    strArg("Words from a source name"),
		"src_n":  intArg(0, dstNumberMax, "Source number n, from 0"),
		"router": routerArg,
		"limit":  limitArg(100, 25),
	}),
	call: (*mcpRun).toolTally,
}}

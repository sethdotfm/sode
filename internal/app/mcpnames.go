package app

import (
	"cmp"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

const mcpSource, mcpDestination = "source", "destination"

// mcpNames is one router's GET /names answer for this key. An item outside a hidden key's Rights is not in it.
type mcpNames struct {
	apiNames
	router   apiRouter
	src, dst map[int]string
	// folded: the numbers of each foldName, by kind. A take of 50 routes looks up 100 names.
	folded map[string]map[string][]int
}

func (n *mcpNames) numbered(kind, name string) []int {
	if n.folded == nil {
		n.folded = map[string]map[string][]int{mcpSource: {}, mcpDestination: {}}
		for k, by := range n.folded {
			all, _ := n.side(k)
			for _, s := range all {
				by[foldName(s.Name)] = append(by[foldName(s.Name)], s.N)
			}
		}
	}
	return n.folded[kind][foldName(name)]
}

func (n *mcpNames) side(kind string) ([]apiName, map[int]string) {
	if kind == mcpDestination {
		return n.Destinations, n.dst
	}
	return n.Sources, n.src
}

// mcpRef is an item as a tool gives it. Shown is nil when the key cannot read the names, since they carry the offset.
type mcpRef struct {
	Router string `json:"router,omitempty"`
	N      int    `json:"n"`
	Shown  *int   `json:"shown,omitempty"`
	Name   string `json:"name,omitempty"`
}

// mcpItem is a candidate in a refusal.
type mcpItem struct {
	Router string `json:"router"`
	Title  string `json:"title"`
	N      int    `json:"n"`
	Shown  int    `json:"shown"`
	Name   string `json:"name"`
}

func (n *mcpNames) item(kind string, i int) mcpItem {
	_, by := n.side(kind)
	return mcpItem{n.router.UID, n.router.Title, i, i + n.NumberOffset, strings.TrimSpace(by[i])}
}

func (x *mcpRun) routerList() ([]apiRouter, error) {
	if x.routers == nil {
		var b struct{ Routers []apiRouter }
		if err := x.get("/routers", nil, &b); err != nil {
			return nil, err
		}
		x.routers = b.Routers
	}
	return x.routers, nil
}

// routersFor gives the router uid names, or every router when uid is blank. where names the argument.
func (x *mcpRun) routersFor(uid, where string) ([]apiRouter, error) {
	list, err := x.routerList()
	if err != nil || uid == "" {
		return list, err
	}
	i := slices.IndexFunc(list, func(r apiRouter) bool { return r.UID == uid })
	if i < 0 {
		return nil, x.routerRefusal("unknown_router", where+": "+quote(uid)+" is not a router UID. Send one of these UIDs.")
	}
	return list[i : i+1], nil
}

// oneRouter is routersFor for a number, which means nothing without its router.
func (x *mcpRun) oneRouter(uid, where string) (apiRouter, error) {
	list, err := x.routersFor(uid, where)
	if err != nil {
		return apiRouter{}, err
	}
	if len(list) != 1 {
		return apiRouter{}, x.routerRefusal("router_needed", where+": Sode has two or more routers, so a number needs its router. Send one of these UIDs.")
	}
	return list[0], nil
}

func quote(s string) string { return `"` + cut(s, 60) + `"` }

func (x *mcpRun) namesOf(r apiRouter) (*mcpNames, error) {
	if n := x.names[r.UID]; n != nil {
		return n, nil
	}
	n := &mcpNames{router: r, src: map[int]string{}, dst: map[int]string{}}
	if err := x.get("/names", url.Values{"router": {r.UID}}, &n.apiNames); err != nil {
		return nil, err
	}
	for _, s := range n.Sources {
		n.src[s.N] = s.Name
	}
	for _, d := range n.Destinations {
		n.dst[d.N] = d.Name
	}
	if x.names == nil {
		x.names = map[string]*mcpNames{}
	}
	x.names[r.UID] = n
	return n, nil
}

// refOf names item i of a router. Without the names scope it is a number only.
func (x *mcpRun) refOf(uid, kind string, i int) (mcpRef, error) {
	out := mcpRef{Router: uid, N: i}
	if !x.canNames() {
		return out, nil
	}
	list, err := x.routerList()
	if err != nil {
		return out, err
	}
	k := slices.IndexFunc(list, func(r apiRouter) bool { return r.UID == uid })
	if k < 0 {
		return out, nil
	}
	n, err := x.namesOf(list[k])
	if err != nil {
		return out, err
	}
	it := n.item(kind, i)
	out.Shown, out.Name = &it.Shown, it.Name
	return out, nil
}

// foldName is the form that names are compared in: lower case, no space at the ends, one space between words.
func foldName(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }

func squeeze(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), "") }

// matchRank: 0 exact, 1 prefix, 2 other match, -1 none. Every word must be in the name with its spaces removed, so
// "mon a001", "a001 mon" and "MON A 001" all find "MON A001".
func matchRank(find, name string) int {
	in := squeeze(name)
	for _, w := range strings.Fields(strings.ToLower(find)) {
		if !strings.Contains(in, w) {
			return -1
		}
	}
	switch q := squeeze(find); {
	case foldName(find) == foldName(name) || q == in:
		return 0
	case strings.HasPrefix(in, q):
		return 1
	}
	return 2
}

func searchNames(list []apiName, find string) []apiName {
	type hit struct {
		apiName
		rank int
	}
	var hits []hit
	for _, n := range list {
		if r := matchRank(find, n.Name); r >= 0 {
			hits = append(hits, hit{n, r})
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Or(cmp.Compare(a.rank, b.rank), cmp.Compare(a.N, b.N)) })
	out := make([]apiName, len(hits))
	for i, h := range hits {
		out[i] = h.apiName
	}
	return out
}

type mcpNameRow struct {
	N     int    `json:"n"`
	Shown int    `json:"shown"`
	Name  string `json:"name"`
}

type mcpNameList struct {
	Total int          `json:"total"`
	Found *int         `json:"found,omitempty"`
	Rows  []mcpNameRow `json:"rows"`
	More  int          `json:"more,omitempty"`
}

type mcpNamesRouter struct {
	Router       string       `json:"router"`
	Prefix       string       `json:"prefix"`
	Title        string       `json:"title"`
	NumberOffset int          `json:"numberOffset"`
	NamesAt      time.Time    `json:"namesAt"`
	Sources      *mcpNameList `json:"sources,omitempty"`
	Destinations *mcpNameList `json:"destinations,omitempty"`
}

const mcpHeadRoom = 220 // bytes of one router's fields beside its rows

func (x *mcpRun) toolNames(args map[string]any) (any, error) {
	find, limit := argStr(args, "find"), x.limitOf(args)
	kinds := []string{mcpSource, mcpDestination}
	if k := argStr(args, "kind"); k != "" {
		kinds = []string{k}
	}
	list, err := x.routersFor(argStr(args, "router"), "router")
	if err != nil {
		return nil, err
	}
	type found struct {
		n    *mcpNames
		rows map[string][]apiName
	}
	var hits []found
	none := 0
	for _, r := range list {
		n, err := x.namesOf(r)
		if err != nil {
			return nil, err
		}
		h, any := found{n, map[string][]apiName{}}, false
		for _, k := range kinds {
			all, _ := n.side(k)
			h.rows[k] = searchNames(all, find)
			any = any || len(h.rows[k]) > 0
		}
		if find != "" && !any && len(list) > 1 {
			none++
			continue
		}
		hits = append(hits, h)
	}
	kept := min(len(hits), mcpListMax/2/mcpHeadRoom)
	left := shares{left: mcpListMax - kept*mcpHeadRoom, lists: kept * len(kinds)}
	out := struct {
		Find    string           `json:"find,omitempty"`
		Routers []mcpNamesRouter `json:"routers"`
		NoMatch int              `json:"routersWithNoMatch,omitempty"`
		More    int              `json:"moreRouters,omitempty"`
		Note    string           `json:"note,omitempty"`
	}{Find: cut(find, 100), Routers: []mcpNamesRouter{}, NoMatch: none, More: len(hits) - kept}
	short := out.More > 0
	for _, h := range hits[:kept] {
		o := mcpNamesRouter{Router: h.n.router.UID, Prefix: h.n.router.Prefix, Title: cut(h.n.router.Title, 60), NumberOffset: h.n.NumberOffset, NamesAt: h.n.NamesAt.Truncate(time.Second)}
		for _, k := range kinds {
			all, _ := h.n.side(k)
			l := &mcpNameList{Total: len(all)}
			rows := make([]mcpNameRow, 0, min(limit, len(h.rows[k])))
			for _, r := range h.rows[k][:min(limit, len(h.rows[k]))] {
				rows = append(rows, mcpNameRow{r.N, r.N + h.n.NumberOffset, strings.TrimSpace(r.Name)})
			}
			budget := left.next()
			l.Rows, _ = fit(rows, limit, &budget)
			left.giveBack(budget)
			if l.More = len(h.rows[k]) - len(l.Rows); l.More > 0 {
				short = true
			}
			if find != "" {
				c := len(h.rows[k])
				l.Found = &c
			}
			if k == mcpSource {
				o.Sources = l
			} else {
				o.Destinations = l
			}
		}
		out.Routers = append(out.Routers, o)
	}
	switch {
	case find == "" && short:
		out.Note = "These are only the first items of each list. Send find with words from a name to search all of them."
	case short:
		out.Note = "The answer does not have every match. Add words to find, or send kind, router or a larger limit."
	case find != "" && len(hits) == 0, find != "" && len(hits) == 1 && len(list) == 1 && len(hits[0].rows[mcpSource])+len(hits[0].rows[mcpDestination]) == 0:
		out.Note = "No name has all of these words. Try fewer or shorter words."
	}
	return out, nil
}

// itemNamed gives the one item with this name on the routers. The match is exact but for case and spaces, since a near
// match can put the wrong signal on air. where names the argument in a refusal.
func (x *mcpRun) itemNamed(routers []apiRouter, kind, name, where string) (mcpItem, error) {
	if !x.canNames() {
		return mcpItem{}, x.scopeRefusal(config.ScopeNames)
	}
	var exact, near []mcpItem
	var lists []*mcpNames
	for _, r := range routers {
		n, err := x.namesOf(r)
		if err != nil {
			return mcpItem{}, err
		}
		lists = append(lists, n)
		for _, i := range n.numbered(kind, name) {
			exact = append(exact, n.item(kind, i))
		}
	}
	if len(exact) == 0 {
		for _, n := range lists {
			all, _ := n.side(kind)
			for _, s := range searchNames(all, name) {
				near = append(near, n.item(kind, s.N))
			}
		}
	}
	switch len(exact) {
	case 1:
		return exact[0], nil
	case 0:
		r := toolRefuse("unknown_name", "%s: no %s has the name %s. Search with sode_names. If an item here can be the one, ask the user which one.", where, kind, quote(name))
		if len(near) == 0 {
			r.Message = where + ": no " + kind + " has the name " + quote(name) + ". Search with sode_names and fewer words."
		}
		return mcpItem{}, r.with(near)
	}
	return mcpItem{}, toolRefuse("ambiguous_name", "%s: %d items have the name %s. Ask the user which one, then send its router and n.", where, len(exact), quote(name)).with(exact)
}

func (r *mcpRefusal) with(items []mcpItem) *mcpRefusal {
	n := min(len(items), mcpCandidates)
	r.Candidates, r.More = items[:n], len(items)-n
	return r
}

// resolve gives the item of a reference from an assistant: n, name or both, and a router. When both are sent they must
// agree, since the usual mistake is to send shown as n. live is false when the key cannot read names.
func (x *mcpRun) resolve(ref map[string]any, kind, router, where string) (it mcpItem, live bool, err error) {
	if v, has := ref["router"]; has && v != nil {
		s, ok := v.(string)
		if !ok {
			return it, false, badArg("%s: router is a router UID from sode_routers.", where)
		}
		if strings.TrimSpace(s) != "" {
			router = strings.TrimSpace(s)
		}
	}
	name, isStr := ref["name"].(string)
	if ref["name"] != nil && !isStr {
		return it, false, badArg("%s: name is text.", where)
	}
	name = strings.TrimSpace(name)
	if ref["n"] == nil {
		if name == "" {
			return it, false, badArg("%s: send the name of the %s, or its router and n.", where, kind)
		}
		list, err := x.routersFor(router, where)
		if err != nil {
			return it, false, err
		}
		it, err = x.itemNamed(list, kind, name, where)
		return it, true, err
	}
	n, ok := whole(ref["n"])
	if !ok || n < 0 || n > dstNumberMax {
		return it, false, badArg("%s: n is a router number from 0 to %d.", where, dstNumberMax)
	}
	r, err := x.oneRouter(router, where)
	if err != nil {
		return it, false, err
	}
	if !x.canNames() {
		if name != "" {
			return it, false, x.scopeRefusal(config.ScopeNames)
		}
		return mcpItem{Router: r.UID, Title: r.Title, N: n}, false, nil
	}
	names, err := x.namesOf(r)
	if err != nil {
		return it, false, err
	}
	all, by := names.side(kind)
	it = names.item(kind, n)
	if _, known := by[n]; !known && len(all) > 0 {
		return it, false, toolRefuse("unknown_item", "%s: router %s has no %s with n %d. Find it with sode_names.", where, quote(r.Title), kind, n)
	}
	if name != "" && foldName(name) != foldName(it.Name) {
		cands := []mcpItem{it}
		for _, i := range names.numbered(kind, name) {
			cands = append(cands, names.item(kind, i))
		}
		return it, false, toolRefuse("name_disagrees", "%s: n %d is %s, not %s. Send n as sode_names gives it, never shown. If you are not sure, ask the user which one.",
			where, n, quote(it.Name), quote(name)).with(cands)
	}
	return it, true, nil
}

var mcpNameTools = []mcpTool{{
	Name: "sode_names", Title: "Find sources and destinations", scope: config.ScopeNames, Annotations: mcpReads,
	Description: "Find sources (such as cameras) and destinations (such as monitors) by name. " +
		"Send find with one or more words: a name matches when it has all of them, in any case. " +
		"With no router, it searches every router. Each row has n (the router number, from 0) and shown (the number that people see). " +
		"With no find, it gives the totals and the first rows.",
	InputSchema: obj(map[string]any{
		"find":   strArg("Words from the name, for example: MON A00"),
		"kind":   map[string]any{"type": "string", "enum": []string{mcpSource, mcpDestination}, "description": "Leave it out for both"},
		"router": routerArg,
		"limit":  limitArg(200, 50),
	}),
	call: (*mcpRun).toolNames,
}}

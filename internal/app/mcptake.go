package app

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"github.com/sethdotfm/sode/internal/config"
)

const mcpTakeMax = 50

type mcpTakeRow struct {
	Src    mcpRef `json:"src"`
	Dst    mcpRef `json:"dst"`
	Levels []int  `json:"levels,omitempty"`
	Result string `json:"result"`
	Error  string `json:"error,omitempty"`
	Entry  *int   `json:"entry,omitempty"`
	// TieLines: the Result of each tie line. One can change when the route after it failed.
	TieLines []mcpHopResult `json:"tieLines,omitempty"`
}

type mcpHopResult struct {
	TieLine string `json:"tieLine"`
	Result  string `json:"result"`
}

// takeEnd reads one end: a reference, a name, {router, name} or, with one router, a number.
func (x *mcpRun) takeEnd(v any, kind, router, where string) (mcpItem, error) {
	ref := map[string]any{}
	switch e := v.(type) {
	case nil:
		return mcpItem{}, badArg("%s: send a name or {router, n}.", where)
	case string:
		ref["name"] = e
	case float64:
		ref["n"] = e
	case map[string]any:
		if err := onlyKeys(where, e, "router", "n", "name", "shown", "title"); err != nil {
			return mcpItem{}, err
		}
		ref = e
	default:
		return mcpItem{}, badArg("%s: send a name or {router, n}.", where)
	}
	it, _, err := x.resolve(ref, kind, router, where)
	return it, err
}

// takeRoute is one route of a request to /takes or /takes/plan.
type takeRoute struct {
	Src      apiTieEnd `json:"src"`
	Dst      apiTieEnd `json:"dst"`
	Levels   any       `json:"levels,omitempty"`
	Through  []string  `json:"through,omitempty"`
	Ties     any       `json:"ties,omitempty"`
	Affected any       `json:"affected,omitempty"`

	seen string
}

func (r takeRoute) across() bool { return r.Src.Router != r.Dst.Router }

func (x *mcpRun) toolTake(args map[string]any) (any, error) {
	take := args["take"].(map[string]any)
	if err := onlyKeys("take", take, "routes"); err != nil {
		return nil, err
	}
	routes, ok := take["routes"].([]any)
	if !ok || len(routes) == 0 || len(routes) > mcpTakeMax {
		return nil, badArg("Nothing was sent. take.routes has 1 to %d routes.", mcpTakeMax)
	}
	body := make([]takeRoute, len(routes))
	rows := make([]mcpTakeRow, len(routes))
	across := 0
	for i, v := range routes {
		where := fmt.Sprintf("take.routes[%d]", i)
		ro, ok := v.(map[string]any)
		if !ok {
			return nil, badArg("%s must be {src, dst, levels}.", where)
		}
		if err := onlyKeys(where, ro, "src", "dst", "levels", "tie_lines", "seen"); err != nil {
			return nil, err
		}
		if ls, isList := ro["levels"].([]any); ro["levels"] != nil && (!isList || !wholeList(ls)) {
			return nil, badArg("%s.levels is a list of level numbers, such as [1, 2]. Send level from sode_tally, never label.", where)
		}
		src, err := x.takeEnd(ro["src"], mcpSource, argStr(args, "router"), where+".src")
		if err != nil {
			return nil, err
		}
		dst, err := x.takeEnd(ro["dst"], mcpDestination, argStr(args, "router"), where+".dst")
		if err != nil {
			return nil, err
		}
		b := takeRoute{Src: apiTieEnd{src.Router, src.N}, Dst: apiTieEnd{dst.Router, dst.N}, Levels: ro["levels"]}
		if b.Through, b.seen, err = tieArgs(ro, where); err != nil {
			return nil, err
		}
		if b.across() {
			across++
			if b.seen != "" && len(b.Through) == 0 {
				return nil, badArg("%s: send tie_lines with seen, to name the path.", where)
			}
		} else if len(b.Through) > 0 {
			return nil, badArg("%s: tie_lines is only for a route from one router to another. Send seen alone.", where)
		}
		body[i] = b
		rows[i] = mcpTakeRow{Src: mcpRef{Router: src.Router, N: src.N, Name: src.Name}, Dst: mcpRef{Router: dst.Router, N: dst.N, Name: dst.Name}}
	}
	if look, err := x.takeLook(body, across); look != nil || err != nil {
		return look, err
	}
	b, err := x.send(http.MethodPost, "/takes", nil, map[string]any{"routes": body})
	if err != nil {
		return nil, err
	}
	var got apiTakeOut
	if err := json.Unmarshal(b, &got); err != nil {
		return nil, err
	}
	return takeAnswer(rows, got), nil
}

func tieArgs(ro map[string]any, where string) (ties []string, seen string, err error) {
	if v := ro["tie_lines"]; v != nil {
		list, ok := v.([]any)
		for _, t := range list {
			s := textOf(t)
			ok = ok && s != ""
			ties = append(ties, s)
		}
		if !ok || len(ties) == 0 {
			return nil, "", badArg("%s.tie_lines is the tie_lines list of one path, from the first answer.", where)
		}
	}
	if v := ro["seen"]; v != nil {
		if seen = textOf(v); seen == "" {
			return nil, "", badArg("%s.seen is the seen text of the same path, from the first answer.", where)
		}
	}
	return ties, seen, nil
}

type mcpLook struct {
	Sent   bool          `json:"sent"` // always false: a take answers mcpTakeAnswer
	Next   string        `json:"next"`
	Preset string        `json:"preset,omitempty"`
	UndoOf *int          `json:"undoOf,omitempty"`
	Routes []mcpTieRoute `json:"routes"`
	Others string        `json:"otherRoutes,omitempty"`
	Seen   string        `json:"seen,omitempty"`
}

// takeLook works out the effects of each route of body that changes a tie line. It gives the first answer, or a
// refusal. With nil for both, each of these routes has the effects that the assistant was shown. body then has them
// for POST /takes.
func (x *mcpRun) takeLook(body []takeRoute, across int) (any, error) {
	var routes []mcpTieRoute
	for i, b := range body {
		if b.across() {
			continue
		}
		ls, _ := b.Levels.([]any)
		levels := make([]int, len(ls))
		for j, l := range ls {
			levels[j], _ = whole(l)
		}
		slices.Sort(levels)
		r, err := x.feedRoute(i, []feedPart{{b.Src, slices.Compact(levels)}}, b.Dst)
		if err != nil {
			return nil, err
		}
		if r != nil {
			routes = append(routes, *r)
		} else if b.seen != "" {
			return nil, tieMoved(nil, "")
		}
	}
	named := slices.ContainsFunc(body, func(b takeRoute) bool { return b.seen != "" || len(b.Through) > 0 })
	if across > 0 {
		// With the chosen tie lines as `through`, the plan of each route counts the paths chosen for the routes before it.
		plan, err := x.tieRead("/takes/plan", map[string]any{"routes": body})
		if err != nil {
			return nil, err
		}
		for _, r := range plan.Routes {
			if len(r.Paths) == 0 && len(body[r.Route].Through) > 0 {
				return nil, tieRefusal("tie_line_changed", fmt.Sprintf("Nothing was sent. The tie_lines of take.routes[%d] are not a path for this route now.", r.Route), nil, "")
			}
		}
		if plan.Error.Code == "no_path" {
			return nil, x.noPath(plan)
		}
		more, err := x.tieRoutesOf(plan)
		if err != nil {
			return nil, err
		}
		routes = append(routes, more...)
		slices.SortStableFunc(routes, func(p, q mcpTieRoute) int { return cmp.Compare(p.Route, q.Route) })
	}
	if len(routes) == 0 {
		return nil, nil
	}
	if slices.ContainsFunc(routes, func(r mcpTieRoute) bool { return body[r.Route].seen == "" }) {
		if named && fitTieRoutes(routes, mcpRefusalMax-2000) {
			return nil, tieRefusal("tie_confirm_needed", "Nothing was sent. Each route here needs seen of the path that the user said yes to. A path with tie_lines needs those too.", routes, "")
		}
		// Also for a named path with no seen, when the effects are too long for a refusal.
		if !fitTieRoutes(routes, mcpAnswerMax-2000) {
			return nil, tooMany(routes, "Send fewer routes in one take. If this is one route, ask the user to take it on the Sode page.")
		}
		out := mcpLook{Routes: routes, Next: "Nothing was sent. For each route here, tell the user every Affected destination and all that is unknown. " +
			"When its paths have tie_lines, tell each path and ask which one to use, also when there is only one. Wait for the yes. " +
			"Then call sode_take again with the same routes. Add seen of the chosen path to each route here, and its tie_lines when it has them."}
		if n := len(body) - len(routes); n > 0 {
			out.Others = fmt.Sprintf("%d %s of this take that %s no tie line also did not go. Send all of them again in the second call.", n, plural(n, "route", "routes"), plural(n, "changes", "change"))
		}
		return out, nil
	}
	for _, r := range routes {
		b := &body[r.Route]
		i := slices.IndexFunc(r.Paths, func(p mcpTiePath) bool { return slices.Equal(p.TieLines, b.Through) })
		switch {
		case i < 0:
			return nil, tieMoved(routes, "")
		case r.Paths[i].CannotUse != "":
			return nil, toolRefuse("no_path", "Nothing was sent. The path of take.routes[%d] cannot go. %s", r.Route, r.Paths[i].CannotUse)
		case r.Paths[i].Seen != b.seen:
			return nil, tieMoved(routes, "")
		}
		if b.across() {
			b.Through, b.Ties, b.Affected = nil, r.Paths[i].ties, r.Paths[i].ends
		}
	}
	return nil, nil
}

func wholeList(ls []any) bool {
	for _, l := range ls {
		if n, ok := whole(l); !ok || n < 1 {
			return false
		}
	}
	return true
}

type mcpTakeAnswer struct {
	OK           bool         `json:"ok"`
	Preset       string       `json:"preset,omitempty"`
	UndoOf       *int         `json:"undoOf,omitempty"`
	Connected    int          `json:"connected"`
	Already      int          `json:"already,omitempty"`
	Failed       int          `json:"failed,omitempty"`
	CheckSkipped bool         `json:"checkSkipped,omitempty"`
	Results      []mcpTakeRow `json:"results"`
	More         int          `json:"moreResults,omitempty"`
	LeftOut      []string     `json:"leftOut,omitempty"`
	MoreLeftOut  int          `json:"moreLeftOut,omitempty"`
	Skipped      []int        `json:"skippedLevels,omitempty"`
	Untouched    []int        `json:"untouchedLevels,omitempty"`
	Note         string       `json:"note,omitempty"`
}

// takeAnswer gives every result, since the take already changed the router. When all of them do not fit, each row gets
// shorter. A preset can have more rows than fit even then: the failed ones come first, and the counts stay whole.
func takeAnswer(rows []mcpTakeRow, got apiTakeOut) mcpTakeAnswer {
	a := mcpTakeAnswer{OK: got.OK, CheckSkipped: got.CheckSkipped, Results: rows, Skipped: got.Skipped, Untouched: got.Untouched}
	room := 2000
	a.LeftOut, a.MoreLeftOut = fit(got.LeftOut, len(got.LeftOut), &room)
	for i, r := range got.Results {
		if i >= len(rows) {
			break
		}
		o := &rows[i]
		o.Levels, o.Result, o.Error, o.Entry = r.Levels, r.Result, cut(r.Error, 160), r.Entry
		for _, h := range r.Hops {
			o.TieLines = append(o.TieLines, mcpHopResult{cut(h.TieName, 40), h.Result})
		}
		switch r.Result {
		case "connected":
			a.Connected++
		case "already":
			a.Already++
		default:
			a.Failed++
		}
	}
	if a.Failed > 0 {
		a.Note = "Some routes failed. Tell the user which ones. Do not send them again unless the user asks."
		if slices.ContainsFunc(rows, func(r mcpTakeRow) bool {
			return r.Result == "failed" && slices.ContainsFunc(r.TieLines, func(h mcpHopResult) bool { return h.Result == "connected" })
		}) {
			a.Note += " A tie line changed although its route failed. The user can put it back on the Sode page."
		}
	}
	if len(got.LeftOut) > 0 {
		a.Note = joinText(a.Note, "leftOut is what the preset names and the routers do not have now. Tell the user.")
	}
	if len(mcpJSON(a)) > mcpAnswerMax {
		for i := range rows {
			r := &rows[i]
			r.Levels, r.Error, r.Src.Name, r.Dst.Name = nil, cut(r.Error, 40), cut(r.Src.Name, 24), cut(r.Dst.Name, 24)
			r.TieLines = slices.DeleteFunc(r.TieLines, func(mcpHopResult) bool { return r.Result != "failed" })
		}
	}
	if len(mcpJSON(a)) > mcpAnswerMax {
		slices.SortStableFunc(rows, func(p, q mcpTakeRow) int { return cmp.Compare(bit(p.Result != "failed"), bit(q.Result != "failed")) })
		room := mcpListMax
		a.Results, a.More = fit(rows, len(rows), &room)
		a.Note = joinText(a.Note, "All routes went, but this answer does not show every result. The counts are complete, and sode_history has every entry.")
	}
	return a
}

func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}

// mcpFeedsTie is for the three live tools: a route on one router has the two steps when it feeds a tie line.
const mcpFeedsTie = `When a destination feeds a tie line (feedsTieLines in sode_tally), everything downstream changes too. ` +
	`Then the first call sends nothing and gives these effects with seen. ` +
	`Tell the user all of them, wait for the yes, and call again with seen. `

const mcpTieSteps = `A route from one router to another goes through tie lines, and it needs two calls. ` +
	`The first call sends nothing. It gives the paths, and for each path every destination downstream that will change. ` +
	`Tell the user all of these effects and let the user choose the path, also when there is only one. ` +
	`After the yes, send the same routes again with tie_lines and seen of that path. ` +
	`If anything changed in between, Sode refuses. Then explain the new effects and ask again. `

var mcpTakeTools = []mcpTool{{
	Name: "sode_take", Title: "Take routes", scope: config.ScopeTake, Annotations: mcpHints{Destructive: true},
	Description: "Route sources to destinations now, on the live router. " + mcpAskFirst +
		`take is {"routes": [{"src": "CAM 1", "dst": "MON 1", "levels": [1, 2]}]}, with 1 to 50 routes. ` +
		"src and dst are each an exact name, {router, name} or {router, n}. Send names, so that Sode can check them. " +
		"With no levels, the Default levels of the router go. " + mcpTieSteps + mcpFeedsTie,
	InputSchema: obj(map[string]any{
		"take": map[string]any{"type": "object", "description": "The routes", "required": []string{"routes"}, "properties": map[string]any{
			"routes": arrArg(obj(map[string]any{
				"src":       map[string]any{"description": "A source name, {router, name} or {router, n}"},
				"dst":       map[string]any{"description": "A destination name, {router, name} or {router, n}"},
				"levels":    arrArg(map[string]any{"type": "integer", "minimum": 1}, "level numbers from sode_tally, never labels"),
				"tie_lines": arrArg(map[string]any{"type": "string"}, "Second call only: tie_lines of the path that the user chose"),
				"seen":      strArg("Second call only: seen of the path, as the first answer gave it. Also for a route on one router that feeds a tie line"),
			}, "src", "dst"), "1 to 50 routes"),
		}},
		"router": strArg("Router UID for every src and dst that has no router of its own"),
	}, "take"),
	call: (*mcpRun).toolTake,
}}

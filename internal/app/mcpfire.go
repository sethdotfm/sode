package app

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// sode_take_preset and sode_undo.

func (x *mcpRun) toolTakePreset(args map[string]any) (any, error) {
	name, seen := argStr(args, "name"), argStr(args, "seen")
	p, raw, err := x.presetNamed(name, argStr(args, "scope"), "name")
	if err != nil {
		return nil, err
	}
	var rec struct{ Items []config.PresetItem }
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, err
	}
	path := "/presets/" + url.PathEscape(p.Scope) + "/" + url.PathEscape(p.Name)
	routes, err := x.presetFeeds(rec.Items)
	if err != nil {
		return nil, err
	}
	var look apiTieBody
	if i := slices.IndexFunc(rec.Items, func(it config.PresetItem) bool { return len(it.Ties) > 0 }); i >= 0 {
		// A tie line with no expect asks for the state of the tie lines. Sode never takes on it, also when the
		// preset changed after the read above.
		look, err = x.tieRead(path, map[string]any{"ties": []any{map[string]any{"id": rec.Items[i].Ties[0]}}})
		// Bad request: the routers have none of its routes across routers now, so the rest goes and leftOut names them.
		if err != nil && !isBadRequest(err) {
			return nil, err
		}
	}
	body := map[string]any{}
	switch {
	case len(look.Routes)+len(routes) > 0:
		ties, out, err := x.presetLook(p, raw, look, routes, seen, len(rec.Items))
		if out != nil || err != nil {
			return out, err
		}
		if len(ties) > 0 {
			body["ties"] = ties
		}
	case seen != "":
		return nil, tieMoved(nil, "")
	}
	rc := x.a.apiInner(x.r, http.MethodPost, path, nil, body)
	if rc.code >= 300 {
		return nil, x.refusalOf(rc)
	}
	var got apiTakeOut
	if err := json.Unmarshal(rc.buf.Bytes(), &got); err != nil {
		return nil, err
	}
	rows, err := x.presetRows(rec.Items, got)
	if err != nil {
		return nil, err
	}
	a := takeAnswer(rows, got)
	a.Preset = p.Name
	return a, nil
}

// presetFeeds gives the effects of the routes on one router that feed a tie line. As planPreset, the levels of the same
// route merge.
func (x *mcpRun) presetFeeds(items []config.PresetItem) ([]mcpTieRoute, error) {
	type pair struct{ src, dst apiTieEnd }
	var order []pair
	parts := map[pair][]int{}
	for _, it := range items {
		for _, d := range it.Dsts {
			p := pair{apiTieEnd{it.Src.Router, it.Src.N}, apiTieEnd{d.Router, d.N}}
			if p.src.Router != p.dst.Router {
				continue
			}
			lines, err := x.tieLines()
			if err != nil {
				return nil, err
			}
			if len(fedBy(lines, p.dst)) == 0 {
				continue
			}
			by, err := x.tallyOfRouter(d.Router)
			if err != nil {
				return nil, err
			}
			if _, ok := parts[p]; !ok {
				order = append(order, p)
			}
			ls := append(parts[p], by.levelsOf(it.Levels)...)
			slices.Sort(ls)
			parts[p] = slices.Compact(ls)
		}
	}
	var out []mcpTieRoute
	for i, p := range order {
		r, err := x.feedRoute(i, []feedPart{{p.src, parts[p]}}, p.dst)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, nil
}

func isBadRequest(err error) bool {
	r, ok := err.(*mcpRefusal)
	return ok && r.Code == "bad_request"
}

// presetLook gives the ties for the preset when seen is the seal of what it changes now, else the first answer or a
// refusal. The seal has the whole preset, so an edit in between needs a new look.
func (x *mcpRun) presetLook(p mcpPresetHead, raw json.RawMessage, look apiTieBody, feeds []mcpTieRoute, seen string, items int) (ties []map[string]any, out any, err error) {
	for _, r := range look.Routes {
		if len(r.Paths) == 0 {
			return nil, nil, x.noPath(look)
		}
	}
	routes, err := x.tieRoutesOf(look)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range feeds {
		r.Route = len(routes)
		routes = append(routes, r)
	}
	for i := range routes {
		path := &routes[i].Paths[0]
		if path.CannotUse != "" {
			return nil, nil, toolRefuse("no_path", "Nothing was sent. The route %s to %s of this preset cannot go. %s Ask the user to take the preset on the Sode page.",
				routes[i].Src, routes[i].Dst, path.CannotUse)
		}
		path.Seen = "" // one seal for the whole preset
		for _, t := range path.ties {
			if !slices.ContainsFunc(ties, func(o map[string]any) bool { return o["id"] == t["id"] }) {
				ties = append(ties, t)
			}
		}
	}
	var ends []any
	for _, r := range routes {
		ends = append(ends, r.Paths[0].ends, r.Paths[0].ties)
	}
	now := x.seal("preset", raw, unlately(routes), ends)
	switch {
	case seen == now:
		return ties, nil, nil
	case seen != "":
		return nil, nil, tieMoved(routes, now)
	case !fitTieRoutes(routes, mcpAnswerMax-2000):
		return nil, nil, tooMany(routes, "Ask the user to take the preset on the Sode page.")
	}
	return nil, mcpLook{Preset: p.Name, Routes: routes, Seen: now,
		Others: fmt.Sprintf("The preset has %d %s. This answer has only the routes that change a tie line. Read the others with sode_presets.", items, plural(items, "source", "sources")),
		Next: "Nothing was sent. Tell the user every route of the preset. For each route here, tell every Affected destination and all that is unknown. " +
			"Wait for the yes. Then call sode_take_preset again with this seen."}, nil
}

// unlately leaves out the mark that goes off with time alone.
func unlately(routes []mcpTieRoute) []mcpTieRoute {
	out := slices.Clone(routes)
	for i := range out {
		out[i].Paths = slices.Clone(out[i].Paths)
		for j := range out[i].Paths {
			out[i].Paths[j].Lately = false
		}
	}
	return out
}

// presetRows names the ends of each result. A result has numbers only, so its routers come from the preset: routes on
// one router first, then the routes across routers (planPreset, presetTake). When parts are left out and two routes
// have the same numbers, a row gets no router and no name.
func (x *mcpRun) presetRows(items []config.PresetItem, got apiTakeOut) ([]mcpTakeRow, error) {
	type pair struct{ src, dst refKey }
	var here, across []pair
	for _, it := range items {
		for _, d := range it.Dsts {
			p := pair{refKey{it.Src.Router, it.Src.N}, refKey{d.Router, d.N}}
			into := &here
			if p.src.router != p.dst.router {
				into = &across
			}
			if !slices.Contains(*into, p) {
				*into = append(*into, p)
			}
		}
	}
	all := append(here, across...)
	used := make([]bool, len(all))
	rows := make([]mcpTakeRow, len(got.Results))
	for i, r := range got.Results {
		rows[i] = mcpTakeRow{Src: mcpRef{N: r.Src}, Dst: mcpRef{N: r.Dst}}
		var fits []int
		for j, p := range all {
			if !used[j] && p.src.n == r.Src && p.dst.n == r.Dst {
				fits = append(fits, j)
			}
		}
		if len(fits) == 0 || len(fits) > 1 && len(got.LeftOut) > 0 {
			continue
		}
		p := all[fits[0]]
		used[fits[0]] = true
		var err error
		if rows[i].Src, err = x.refOf(p.src.router, mcpSource, r.Src); err != nil {
			return nil, err
		}
		if rows[i].Dst, err = x.refOf(p.dst.router, mcpDestination, r.Dst); err != nil {
			return nil, err
		}
	}
	return rows, nil
}

func (x *mcpRun) toolUndo(args map[string]any) (any, error) {
	id, seen := argInt(args, "entry", 0), argStr(args, "seen")
	var b struct {
		Entries []logstore.Entry `json:"entries"`
	}
	if err := x.get("/history", url.Values{"n": {"1"}, "before": {fmt.Sprint(int64(id) + 1)}}, &b); err != nil {
		return nil, err
	}
	if len(b.Entries) == 0 || b.Entries[0].ID != id {
		return nil, toolRefuse("not_found", "No History entry %d that this key can see. Find the id with sode_history.", id)
	}
	e := b.Entries[0]
	switch {
	case e.Protect != "":
		return nil, toolRefuse("conflict", "Nothing was sent. Entry %d set or freed a Protect. You can never do that. A person does it on the Sode page.", id)
	case e.Tie != "":
		// The REST Undo of a hop would switch the tie line with no word on what is downstream.
		return nil, toolRefuse("conflict", "Nothing was sent. Entry %d changed a tie line for a route. Undo the entry of the destination of that route. A person can put the tie line back on the Sode page.", id)
	}
	if parts := undoParts(e); len(parts) > 0 {
		r, err := x.feedRoute(0, parts, apiTieEnd{e.Router, e.Dst})
		switch {
		case err != nil:
			return nil, err
		case r == nil && seen != "":
			return nil, tieMoved(nil, "")
		case r == nil:
		default:
			// The seal is for this entry: two entries can put back the same source.
			routes := []mcpTieRoute{*r}
			now := x.seal("undo", id, r.Paths[0].Seen)
			routes[0].Paths[0].Seen = ""
			switch {
			case seen == now:
			case seen != "":
				return nil, tieMoved(routes, now)
			case !fitTieRoutes(routes, mcpAnswerMax-2000):
				return nil, tooMany(routes, "Ask the user to undo it on the Sode page.")
			default:
				return mcpLook{UndoOf: &id, Routes: routes, Seen: now,
					Next: "Nothing was sent. Tell the user which source comes back, every Affected destination and all that is unknown. " +
						"Wait for the yes. Then call sode_undo again with the same entry and this seen."}, nil
			}
		}
	}
	rec := x.a.apiInner(x.r, http.MethodPost, fmt.Sprintf("/history/%d/undo", id), nil, nil)
	if rec.code >= 300 {
		var why apiErrBody
		json.Unmarshal(rec.buf.Bytes(), &why)
		switch why.Error.Code {
		case "nothing_to_do":
			return nil, toolRefuse("nothing_to_do", "Nothing was sent. Entry %d has nothing to undo: no level that it changed had a source before it.", id)
		case "tie_line_changed":
			text, _, _ := strings.Cut(why.Error.Message, ". Put it back first")
			text, _, _ = strings.Cut(text, ". Sode sent nothing")
			return nil, toolRefuse("tie_line_changed", "Nothing was sent. The Undo would not give the destination what it had, because of a tie line: %s. Tell the user. A person can put this right on the Sode page.", cut(text, 300))
		}
		return nil, x.refusalOf(rec)
	}
	var got apiTakeOut
	if err := json.Unmarshal(rec.buf.Bytes(), &got); err != nil {
		return nil, err
	}
	rows := make([]mcpTakeRow, len(got.Results))
	for i, r := range got.Results {
		var err error
		if rows[i].Src, err = x.refOf(e.Router, mcpSource, r.Src); err != nil {
			return nil, err
		}
		if rows[i].Dst, err = x.refOf(e.Router, mcpDestination, r.Dst); err != nil {
			return nil, err
		}
	}
	a := takeAnswer(rows, got)
	a.UndoOf = &id
	if len(a.Skipped) > 0 {
		a.Note = joinText(a.Note, "skippedLevels had no source before the entry, so they stay as they are.")
	}
	return a, nil
}

// undoParts is what an Undo of e puts back: a source for each level. Keep in step with planUndo.
func undoParts(e logstore.Entry) []feedPart {
	stays := map[int]bool{}
	if !e.OK {
		for _, p := range e.Now {
			stays[p[0]] = !slices.Contains(e.Late, p[0])
		}
	}
	by := map[int][]int{}
	for _, p := range e.Prev {
		if p[1] >= 0 && !stays[p[0]] {
			by[p[1]] = append(by[p[1]], p[0])
		}
	}
	var out []feedPart
	for _, s := range slices.Sorted(maps.Keys(by)) {
		slices.Sort(by[s])
		out = append(out, feedPart{apiTieEnd{e.Router, s}, by[s]})
	}
	return out
}

var mcpPresetTakeTools = []mcpTool{{
	Name: "sode_take_preset", Title: "Take a preset", scope: config.ScopeTake + " " + config.ScopePresets, Annotations: mcpHints{Destructive: true},
	Description: "Take a preset now, on the live router. It sends every route that the preset holds. " +
		"Read the routes first: sode_presets with the name in find gives them in full. " + mcpAskFirst + mcpFeedsTie +
		"A route through stored tie lines also needs two calls. The first call sends nothing. " +
		"It gives every destination downstream that will change, and seen. Tell the user all of these effects. " +
		"After the yes, call again with seen. If anything changed in between, Sode refuses. Then explain the new effects and ask again.",
	InputSchema: obj(map[string]any{
		"name":  strArg("Exact preset name from sode_presets"),
		"scope": map[string]any{"type": "string", "enum": []string{"everyone", "me"}, "description": "Only when two presets have the name"},
		"seen":  strArg("Second call only, for a preset that changes a tie line: seen as the first answer gave it"),
	}, "name"),
	call: (*mcpRun).toolTakePreset,
}}

var mcpUndoTools = []mcpTool{{
	Name: "sode_undo", Title: "Undo a take", scope: config.ScopeTake + " " + config.ScopeHistory, Annotations: mcpHints{Destructive: true},
	Description: "Undo one take now, on the live router. " +
		"The destination of a History entry gets back the source from before that entry (was in sode_history). " +
		mcpAskFirst + mcpFeedsTie + "Also say which source comes back, and if another person made the entry. " +
		"A take of two or more routes has one entry for each destination.",
	InputSchema: obj(map[string]any{"entry": intArg(0, 0, "Entry id from sode_history, or entry from the answer of a take"),
		"seen": strArg("Second call only, when the destination feeds a tie line: seen as the first answer gave it")}, "entry"),
	call: (*mcpRun).toolUndo,
}}

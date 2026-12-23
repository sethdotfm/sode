package app

import (
	"encoding/json"
	"fmt"
	"net/http"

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

func (x *mcpRun) toolTake(args map[string]any) (any, error) {
	take := args["take"].(map[string]any)
	if err := onlyKeys("take", take, "routes"); err != nil {
		return nil, err
	}
	routes, ok := take["routes"].([]any)
	if !ok || len(routes) == 0 || len(routes) > mcpTakeMax {
		return nil, badArg("Nothing was sent. take.routes has 1 to %d routes.", mcpTakeMax)
	}
	type out struct {
		Src    map[string]any `json:"src"`
		Dst    map[string]any `json:"dst"`
		Levels any            `json:"levels,omitempty"`
	}
	body := make([]out, len(routes))
	rows := make([]mcpTakeRow, len(routes))
	for i, v := range routes {
		where := fmt.Sprintf("take.routes[%d]", i)
		ro, ok := v.(map[string]any)
		if !ok {
			return nil, badArg("%s must be {src, dst, levels}.", where)
		}
		if err := onlyKeys(where, ro, "src", "dst", "levels"); err != nil {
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
		body[i] = out{map[string]any{"router": src.Router, "n": src.N}, map[string]any{"router": dst.Router, "n": dst.N}, ro["levels"]}
		rows[i] = mcpTakeRow{Src: mcpRef{Router: src.Router, N: src.N, Name: src.Name}, Dst: mcpRef{Router: dst.Router, N: dst.N, Name: dst.Name}}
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
	Connected    int          `json:"connected"`
	Already      int          `json:"already,omitempty"`
	Failed       int          `json:"failed,omitempty"`
	CheckSkipped bool         `json:"checkSkipped,omitempty"`
	Results      []mcpTakeRow `json:"results"`
	Note         string       `json:"note,omitempty"`
}

// takeAnswer gives every result, since the take already changed the router. When all of them do not fit, each row gets
// shorter; no row goes.
func takeAnswer(rows []mcpTakeRow, got apiTakeOut) mcpTakeAnswer {
	a := mcpTakeAnswer{OK: got.OK, CheckSkipped: got.CheckSkipped, Results: rows}
	for i, r := range got.Results {
		if i >= len(rows) {
			break
		}
		o := &rows[i]
		o.Levels, o.Result, o.Error, o.Entry = r.Levels, r.Result, cut(r.Error, 160), r.Entry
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
	}
	if len(mcpJSON(a)) > mcpAnswerMax {
		for i := range rows {
			rows[i].Levels, rows[i].Error, rows[i].Src.Name, rows[i].Dst.Name = nil, cut(rows[i].Error, 40), cut(rows[i].Src.Name, 24), cut(rows[i].Dst.Name, 24)
		}
	}
	return a
}

var mcpTakeTools = []mcpTool{{
	Name: "sode_take", Title: "Take routes", scope: config.ScopeTake, Annotations: mcpHints{Destructive: true},
	Description: "Route sources to destinations now, on the live router. Only when the user asks for these routes. " +
		`take is {"routes": [{"src": "CAM 1", "dst": "MON 1", "levels": [1, 2]}]}, with 1 to 50 routes. ` +
		"src and dst are each an exact name, {router, name} or {router, n}. Send names, so that Sode can check them. " +
		"With no levels, the Default levels of the router go. " +
		"A route from one router to another needs a person to choose tie lines, so this tool refuses it.",
	InputSchema: obj(map[string]any{
		"take": map[string]any{"type": "object", "description": "The routes", "required": []string{"routes"}, "properties": map[string]any{
			"routes": arrArg(obj(map[string]any{
				"src":    map[string]any{"description": "A source name, {router, name} or {router, n}"},
				"dst":    map[string]any{"description": "A destination name, {router, name} or {router, n}"},
				"levels": arrArg(map[string]any{"type": "integer", "minimum": 1}, "level numbers from sode_tally, never labels"),
			}, "src", "dst"), "1 to 50 routes"),
		}},
		"router": strArg("Router UID for every src and dst that has no router of its own"),
	}, "take"),
	call: (*mcpRun).toolTake,
}}

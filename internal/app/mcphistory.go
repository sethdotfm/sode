package app

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// mcpEntry is one History entry, short. N in Src, Dst and Was are numbers on the router of the entry.
type mcpEntry struct {
	ID        int       `json:"id"`
	Time      time.Time `json:"time"`
	Kind      string    `json:"kind"` // take, external, protect or unprotect
	By        string    `json:"by,omitempty"`
	Assistant bool      `json:"assistant,omitempty"`
	Router    string    `json:"router,omitempty"`
	Src       *mcpRef   `json:"src,omitempty"`
	Origin    *mcpRef   `json:"origin,omitempty"`
	Dst       mcpRef    `json:"dst"`
	Levels    []int     `json:"levels"`
	Was       []mcpWas  `json:"was,omitempty"`
	OK        bool      `json:"ok"`
	Failed    []int     `json:"failedLevels,omitempty"`
	Err       string    `json:"err,omitempty"`
	Preset    string    `json:"preset,omitempty"`
	Panel     string    `json:"panel,omitempty"`
	Undo      *int      `json:"undoOf,omitempty"`
	Retry     *int      `json:"retryOf,omitempty"`
}

// mcpWas is what the levels carried before: src null is nothing routed.
type mcpWas struct {
	Levels []int `json:"levels"`
	Src    *int  `json:"src"`
}

func entryRow(e logstore.Entry) mcpEntry {
	o := mcpEntry{ID: e.ID, Time: e.Time.UTC().Truncate(time.Second), Kind: "take", By: cut(e.Client, 60), Router: e.Router,
		Assistant: e.Actor != nil && e.Actor.Assistant, Dst: mcpRef{N: e.Dst, Name: strings.TrimSpace(e.DstName)}, Levels: e.Levels,
		OK: e.OK, Failed: e.Failed, Err: cut(e.Err, 160), Preset: e.Preset, Panel: e.Panel, Undo: e.Undo, Retry: e.Retry}
	switch {
	case e.Protect == "clear":
		o.Kind = "unprotect"
	case e.Protect != "":
		o.Kind = "protect"
	case e.Ext:
		o.Kind = "external"
	}
	if e.Src >= 0 {
		o.Src = &mcpRef{N: e.Src, Name: strings.TrimSpace(e.SrcName)}
	}
	if e.Origin != nil {
		o.Origin = &mcpRef{Router: e.Origin.Router, N: e.Origin.N, Name: strings.TrimSpace(e.Origin.Name)}
	}
	if e.Protect != "" {
		return o
	}
	at := map[int]int{}
	for _, p := range e.Prev {
		i, ok := at[p[1]]
		if !ok {
			i = len(o.Was)
			at[p[1]] = i
			w := mcpWas{}
			if p[1] >= 0 {
				n := p[1]
				w.Src = &n
			}
			o.Was = append(o.Was, w)
		}
		o.Was[i].Levels = append(o.Was[i].Levels, p[0])
	}
	return o
}

func (x *mcpRun) toolHistory(args map[string]any) (any, error) {
	find, limit := argStr(args, "find"), x.limitOf(args)
	n := limit
	if find != "" {
		n = historyMax
	}
	q := url.Values{"n": {fmt.Sprint(n)}}
	if args["before"] != nil {
		q.Set("before", fmt.Sprint(argInt(args, "before", 0)))
	}
	var b struct {
		Entries []logstore.Entry `json:"entries"`
		More    bool             `json:"more"`
	}
	if err := x.get("/history", q, &b); err != nil {
		return nil, err
	}
	rows := []mcpEntry{}
	for _, e := range b.Entries {
		// A separator that no word has keeps a word from matching across two fields.
		if o := entryRow(e); find == "" || matchRank(find, strings.Join([]string{e.SrcName, e.DstName, e.Client, e.Preset, e.Panel, originName(e), o.Kind}, "\x00")) >= 0 {
			rows = append(rows, o)
		}
	}
	budget := mcpListMax
	kept, left := fit(rows, limit, &budget)
	out := struct {
		Entries []mcpEntry `json:"entries"`
		More    bool       `json:"more"`
		Before  *int       `json:"before,omitempty"`
		Note    string     `json:"note,omitempty"`
	}{Entries: kept, More: left > 0 || b.More}
	last := 0
	switch {
	case left > 0 && len(kept) > 0:
		last = kept[len(kept)-1].ID
	case b.More && len(b.Entries) > 0:
		last = b.Entries[len(b.Entries)-1].ID
	}
	if last > 0 {
		out.Before = &last
		out.Note = fmt.Sprintf("For older entries, send before %d.", last)
	}
	if find != "" && left == 0 {
		out.Note = joinText(fmt.Sprintf("The search looked at %d %s.", len(b.Entries), plural(len(b.Entries), "entry", "entries")), out.Note)
	}
	return out, nil
}

func originName(e logstore.Entry) string {
	if e.Origin == nil {
		return ""
	}
	return e.Origin.Name
}

type mcpPreset struct {
	Scope        string `json:"scope"`
	ID           string `json:"id"`
	Name         string `json:"name"`
	Items        int    `json:"items"`
	Destinations int    `json:"destinations"`
	Broken       int    `json:"broken,omitempty"`
}

type mcpPresetHead struct {
	Scope  string            `json:"scope"`
	ID     string            `json:"id"`
	Name   string            `json:"name"`
	Items  []json.RawMessage `json:"items"`
	Broken []json.RawMessage `json:"broken"`
}

func (x *mcpRun) presets() ([]json.RawMessage, []mcpPresetHead, error) {
	var b struct{ Presets []json.RawMessage }
	if err := x.get("/presets", nil, &b); err != nil {
		return nil, nil, err
	}
	heads := make([]mcpPresetHead, len(b.Presets))
	for i, p := range b.Presets {
		if err := json.Unmarshal(p, &heads[i]); err != nil {
			return nil, nil, err
		}
	}
	return b.Presets, heads, nil
}

func (x *mcpRun) toolPresets(args map[string]any) (any, error) {
	find := argStr(args, "find")
	raw, heads, err := x.presets()
	if err != nil {
		return nil, err
	}
	rows, hits, exact := []mcpPreset{}, []int{}, []int{}
	for i, p := range heads {
		rank := matchRank(find, p.Name)
		if p.ID == find && find != "" {
			rank = 0
		}
		if rank < 0 {
			continue
		}
		o := mcpPreset{Scope: p.Scope, ID: p.ID, Name: p.Name, Items: len(p.Items), Broken: len(p.Broken)}
		for _, it := range p.Items {
			var d struct {
				Dsts []json.RawMessage `json:"dsts"`
			}
			json.Unmarshal(it, &d)
			o.Destinations += len(d.Dsts)
		}
		rows, hits = append(rows, o), append(hits, i)
		if rank == 0 {
			exact = append(exact, i)
		}
	}
	out := struct {
		Total   int             `json:"total"`
		Presets []mcpPreset     `json:"presets"`
		More    int             `json:"more,omitempty"`
		Full    json.RawMessage `json:"full,omitempty"`
		Note    string          `json:"note,omitempty"`
	}{Total: len(raw)}
	budget := mcpListMax
	one := -1
	switch {
	case find == "":
	case len(hits) == 1:
		one = hits[0]
	case len(exact) == 1:
		one = exact[0]
	}
	if one >= 0 {
		if n := len(mcpJSON(raw[one])); n < budget-1000 {
			out.Full = raw[one]
			budget -= n
		} else {
			out.Note = "This preset is too long to show in full."
		}
	}
	out.Presets, out.More = fit(rows, x.limitOf(args), &budget)
	if out.More > 0 {
		out.Note = joinText(out.Note, "The list is not complete. Send find with words from a preset name.")
	} else if find != "" && len(rows) == 0 {
		out.Note = "No preset name has all of these words."
	}
	return out, nil
}

// presetNamed gives the one preset with this name, and its whole record. scope "" looks in both.
func (x *mcpRun) presetNamed(name, scope, where string) (mcpPresetHead, json.RawMessage, error) {
	raw, heads, err := x.presets()
	if err != nil {
		return mcpPresetHead{}, nil, err
	}
	var hits []int
	for i, p := range heads {
		if foldName(p.Name) == foldName(name) && (scope == "" || p.Scope == scope) {
			hits = append(hits, i)
		}
	}
	switch len(hits) {
	case 1:
		return heads[hits[0]], raw[hits[0]], nil
	case 0:
		return mcpPresetHead{}, nil, toolRefuse("unknown_name", "%s: no preset has the name %s. Find it with sode_presets.", where, quote(name))
	}
	return mcpPresetHead{}, nil, toolRefuse("ambiguous_name", `%s: two presets have the name %s. Send scope too: "everyone" or "me".`, where, quote(name))
}

var mcpHistoryTools = []mcpTool{
	{
		Name: "sode_presets", Title: "Presets", scope: config.ScopePresets, Annotations: mcpReads,
		Description: "The presets this key can see, short. Send find with words from a name, or an id. When one preset fits, full has all its items.",
		InputSchema: obj(map[string]any{"find": strArg("Words from the preset name, or its id"), "limit": limitArg(200, 50)}),
		call:        (*mcpRun).toolPresets,
	},
	{
		Name: "sode_history", Title: "History", scope: config.ScopeHistory, Annotations: mcpReads,
		Description: "Recent History entries, newest first. kind is take, external (a change that Sode saw on the router), protect or unprotect. " +
			"assistant true means that an AI assistant made it. was gives the source number before the entry. " +
			"Send find to search the newest 500 entries for a source, destination, person, preset or panel. Send before (an entry id) for older entries.",
		InputSchema: obj(map[string]any{
			"find":   strArg("Words from a name in the entry"),
			"before": intArg(0, 0, "Only entries older than this entry id"),
			"limit":  limitArg(100, 20),
		}),
		call: (*mcpRun).toolHistory,
	},
}

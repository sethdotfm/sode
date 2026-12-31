package app

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// The panel tools. A change is a merge onto the raw GET answer. So what the assistant never saw goes back as it was
// (Rights, artwork, a field of a newer Sode).

// mcpCellKinds: keep in step with KINDS in web/panelrules.js.
var mcpCellKinds = []string{mcpSource, mcpDestination, "take", "preset", "clear", "undo", "current", "panelName", "instanceName", "pageName", "info",
	"goToPage", "nextPage", "previousPage", "backToMultiview"}

// mcpCellKeys: keep in step with CELL_FIELDS in web/gridclip.js (TestCellKeysMatchTheClipboard).
// toPage is this file's own: a Page number. A Go to Page cell or a pip stores the Page id in `page`.
var mcpCellKeys = []string{"r", "c", "rs", "cs", "kind", "router", "n", "name", "levels", "caption", "scope", "id", "toPage", "show", "art", "artB",
	"hideText", "labelPos", "showId", "fontSize", "color", "tone"}

// mcpCellEcho are the keys of a sode_names or sode_get_panel row that a cell does not store.
var mcpCellEcho = []string{"shown", "title", "pageGone"}

func decodeNumbers(b []byte) (map[string]any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var m map[string]any
	return m, d.Decode(&m)
}

func mapOf(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func textOf(v any) string {
	s, _ := v.(string)
	return s
}

// square is the cell's place: rows r to r2, columns c to c2.
type square struct{ r, c, r2, c2 int }

func squareOf(cell map[string]any) (square, bool) {
	r, okR := whole(cell["r"])
	c, okC := whole(cell["c"])
	rs, _ := whole(cell["rs"])
	cs, _ := whole(cell["cs"])
	return square{r, c, r + max(1, rs) - 1, c + max(1, cs) - 1}, okR && okC
}

func (s square) touches(o square) bool {
	return s.r <= o.r2 && o.r <= s.r2 && s.c <= o.c2 && o.c <= s.c2
}

func (s square) String() string { return fmt.Sprintf("r%d c%d", s.r, s.c) }

type mcpCell struct {
	Page    int    `json:"page,omitempty"`
	R       int    `json:"r"`
	C       int    `json:"c"`
	RS      int    `json:"rs,omitempty"`
	CS      int    `json:"cs,omitempty"`
	Kind    string `json:"kind,omitempty"`
	Router  string `json:"router,omitempty"`
	N       *int   `json:"n,omitempty"`
	Name    string `json:"name,omitempty"`
	Scope   string `json:"scope,omitempty"`
	Caption string `json:"caption,omitempty"`
	Show    any    `json:"show,omitempty"`
	Levels  any    `json:"levels,omitempty"`
	Art     bool   `json:"art,omitempty"`
	ToPage  int    `json:"toPage,omitempty"`
	// PageGone tells a greyed pip, or a Go to Page cell that lost its Page, from a cell that never had one.
	PageGone bool `json:"pageGone,omitempty"`
	Cleared  bool `json:"cleared,omitempty"`
}

func opensPage(kind string) bool { return kind == "goToPage" || kind == mcpDestination }

func compactCell(cell map[string]any, pageIDs []string) mcpCell {
	s, _ := squareOf(cell)
	o := mcpCell{R: s.r, C: s.c, Kind: cut(textOf(cell["kind"]), 30), Router: cut(textOf(cell["router"]), 40), Name: cut(textOf(cell["name"]), 60), Scope: cut(textOf(cell["scope"]), 10),
		Caption: cut(textOf(cell["caption"]), 60), Art: textOf(cell["art"]) != ""}
	if s.r2 > s.r {
		o.RS = s.r2 - s.r + 1
	}
	if s.c2 > s.c {
		o.CS = s.c2 - s.c + 1
	}
	if n, ok := whole(cell["n"]); ok {
		o.N = &n
	}
	if l, ok := cell["levels"].([]any); ok && len(l) > 0 {
		o.Levels = l
	}
	if _, ok := cellShowParts[o.Kind]; ok {
		o.Show = cell["show"]
	}
	if id := textOf(cell["page"]); id != "" && opensPage(o.Kind) {
		o.ToPage = slices.Index(pageIDs, id) + 1
		o.PageGone = o.ToPage == 0
	}
	return o
}

func pageMaps(p map[string]any) (pages []map[string]any, ids []string) {
	list, _ := p["pages"].([]any)
	for _, g := range list {
		m := mapOf(g)
		pages, ids = append(pages, m), append(ids, textOf(m["id"]))
	}
	return pages, ids
}

func cellMaps(page map[string]any) []map[string]any {
	list, _ := page["cells"].([]any)
	out := make([]map[string]any, 0, len(list))
	for _, c := range list {
		if m := mapOf(c); m != nil {
			out = append(out, m)
		}
	}
	return out
}

type mcpPageHead struct {
	Page    int    `json:"page"`
	Name    string `json:"name,omitempty"`
	Enabled bool   `json:"enabled"`
	Cells   int    `json:"cells"`
}

// panelHead is the part of an answer that names the panel. A write's answer starts with it too.
func panelHead(p map[string]any) map[string]any {
	o := map[string]any{}
	for _, k := range []string{"name", "slug", "type", "acts", "owner", "canEdit"} {
		if v, ok := p[k]; ok && v != "" {
			o[k] = v
		}
	}
	o["panel"] = p["id"]
	if p["type"] != panelTypeGrid {
		pages, _ := p["pages"].([]any)
		o["rows"], o["cols"], o["pages"] = p["rows"], p["cols"], len(pages)
	}
	if m := mapOf(p["settings"])[panelModeKey]; m != nil {
		o["mode"] = m
	}
	if mapOf(p["settings"])[panelMultiviewKey] == true {
		o["multiview"] = true
	}
	if v := mapOf(p["settings"])[panelCellShapeKey]; v != nil && p["type"] != panelTypeGrid {
		o["cellShape"] = v
	}
	return o
}

func (x *mcpRun) toolListPanels(args map[string]any) (any, error) {
	b, err := x.send(http.MethodGet, "/panels", nil, nil)
	if err != nil {
		return nil, err
	}
	all, err := decodeNumbers(b)
	if err != nil {
		return nil, err
	}
	find := argStr(args, "find")
	list, _ := all["panels"].([]any)
	rows := []map[string]any{}
	for _, v := range list {
		if p := mapOf(v); matchRank(find, textOf(p["name"])+"\x00"+textOf(p["slug"])+"\x00"+textOf(p["owner"])) >= 0 {
			rows = append(rows, panelHead(p))
		}
	}
	budget := mcpListMax
	out := map[string]any{"total": len(list)}
	kept, more := fit(rows, x.limitOf(args), &budget)
	if out["panels"] = kept; more > 0 {
		out["more"], out["note"] = more, "The list is not complete. Send find with words from a panel name, slug or owner."
	}
	return out, nil
}

func (x *mcpRun) toolGetPanel(args map[string]any) (any, error) {
	p, err := x.panelRead(argStr(args, "panel"))
	if err != nil {
		return nil, err
	}
	out := panelHead(p)
	out["rev"] = p["rev"]
	share := map[string]any{"mode": mapOf(p["share"])["mode"]}
	small := 1000
	if users, _ := mapOf(p["share"])["users"].([]any); len(users) > 0 {
		some, more := fit(users, len(users), &small)
		if share["users"] = some; more > 0 {
			share["moreUsers"] = more
		}
	}
	out["share"] = share
	settings := mapOf(p["settings"])
	if len(mcpJSON(settings)) > 2000 {
		out["settingNames"] = slices.Sorted(maps.Keys(settings))
	} else {
		out["settings"] = settings
	}
	budget := mcpListMax - 2000
	if p["type"] == panelTypeGrid {
		lists := shares{left: budget, lists: 2}
		for _, k := range []string{"sources", "destinations"} {
			e := mapOf(p[k])
			hide, _ := e["hide"].([]any)
			o := map[string]any{"members": e["members"], "hidden": len(hide)}
			if m, ok := e["members"].([]any); ok {
				room := lists.next()
				some, more := fit(m, len(m), &room)
				o["members"], o["total"] = some, len(m)
				if more > 0 {
					o["more"] = more
					out["note"] = "The lists are too long to show in full. Open the panel editor to see all of them."
				}
				lists.giveBack(room)
			}
			out[k] = o
		}
		return out, nil
	}
	pages, ids := pageMaps(p)
	heads := []mcpPageHead{}
	for i, g := range pages {
		on, _ := g["enabled"].(bool)
		heads = append(heads, mcpPageHead{i + 1, textOf(g["name"]), on, len(cellMaps(g))})
	}
	at, from := argInt(args, "page", 1), argInt(args, "from_row", 1)
	if at > len(pages) {
		return nil, badArg("page is 1 to %d on this panel.", len(pages))
	}
	rows := []mcpCell{}
	for _, c := range cellMaps(pages[at-1]) {
		if o := compactCell(c, ids); o.R+max(1, o.RS)-1 >= from {
			rows = append(rows, o)
		}
	}
	slices.SortStableFunc(rows, func(a, b mcpCell) int { return cmp.Or(cmp.Compare(a.R, b.R), cmp.Compare(a.C, b.C)) })
	some, more := fit(rows, len(rows), &budget)
	out["pages"], out["page"], out["cells"] = heads, at, some
	if more > 0 {
		next := rows[len(some)].R
		// from_row goes back over a row that this answer cut, so no cell is lost between two answers.
		out["more"], out["note"] = more, fmt.Sprintf("This Page has more cells. Send from_row %d to read them.", next)
	}
	return out, nil
}

// cellPatch checks one cell from an assistant and gives the keys to store. nil as a value removes a key. A source or
// destination gets the live name of its final number: the panel store only knows the names of the first router.
func (x *mcpRun) cellPatch(in map[string]any, router, where string, pageIDs []string) (map[string]any, error) {
	out := map[string]any{}
	for k, v := range in {
		if !slices.Contains(mcpCellEcho, k) {
			out[k] = v
		}
	}
	kind := textOf(in["kind"])
	if !slices.Contains(mcpCellKinds, kind) {
		return nil, badArg("%s: kind is one of %s.", where, strings.Join(mcpCellKinds, ", "))
	}
	if ls, isList := in["levels"].([]any); in["levels"] != nil && (!isList || !wholeList(ls)) {
		return nil, badArg("%s: levels is a list of level numbers, such as [1, 2]. Send level from sode_tally, never label.", where)
	}
	if _, isID := in["page"].(string); !isID && (kind == mcpSource || kind == mcpDestination) {
		delete(out, "page") // a Page number, where a pip stores a Page id
	}
	if v, sent := in["toPage"]; sent && opensPage(kind) {
		id, err := pageIDAt(v, where, pageIDs)
		if err != nil {
			return nil, err
		}
		out["page"] = id
	}
	delete(out, "toPage")
	switch kind {
	case mcpSource, mcpDestination:
		if in["n"] == nil && in["name"] == nil {
			if in["router"] != nil {
				return nil, badArg("%s: send name or n with router.", where)
			}
			break
		}
		it, _, err := x.resolve(in, kind, router, where)
		if err != nil {
			return nil, err
		}
		out["router"], out["n"], out["name"] = it.Router, it.N, nil
		if it.Name != "" {
			out["name"] = it.Name
		}
	case "preset":
		name := textOf(in["name"])
		if name == "" || in["id"] != nil {
			break
		}
		if !x.cl.has(config.ScopePresets) {
			return nil, x.scopeRefusal(config.ScopePresets)
		}
		p, _, err := x.presetNamed(name, textOf(in["scope"]), where)
		if err != nil {
			return nil, err
		}
		out["id"], out["scope"] = p.ID, p.Scope
	}
	return out, nil
}

// pageIDAt is the Page id for a toPage. null gives nil, which removes the target.
func pageIDAt(toPage any, where string, pageIDs []string) (any, error) {
	if toPage == nil {
		return nil, nil
	}
	n, ok := whole(toPage)
	if !ok || n < 1 || n > len(pageIDs) {
		return nil, badArg("%s: toPage is a Page number from 1 to %d.", where, len(pageIDs))
	}
	if pageIDs[n-1] == "" {
		return nil, badArg("%s: toPage is Page %d, and this call removes it.", where, n)
	}
	return pageIDs[n-1], nil
}

func inGrid(s square, rows, cols int, where string) error {
	if s.r < 1 || s.c < 1 || s.r2 > rows || s.c2 > cols {
		return badArg("%s: %s does not fit the panel. It has %d rows and %d columns, and r and c start at 1.", where, s, rows, cols)
	}
	return nil
}

var mcpCreateKeys = []string{"name", "slug", "type", "acts", "share", "rows", "cols", "settings", "pages", "cells", "sources", "destinations", "tieLines"}

func (x *mcpRun) toolCreatePanel(args map[string]any) (any, error) {
	body, router := maps.Clone(args["panel"].(map[string]any)), argStr(args, "router")
	if err := onlyKeys("panel", body, mcpCreateKeys...); err != nil {
		return nil, err
	}
	if body["cells"] != nil {
		if body["pages"] != nil {
			return nil, badArg("Send panel.pages, or panel.cells for one Page, not both.")
		}
		body["pages"] = []any{map[string]any{"cells": body["cells"]}}
		delete(body, "cells")
	}
	if body["type"] != panelTypeGrid && (body["settings"] == nil || mapOf(body["settings"]) != nil) {
		body["settings"] = newShape(mapOf(body["settings"]))
	}
	list, ok := body["pages"].([]any)
	if body["pages"] != nil && !ok {
		return nil, badArg("panel.pages is a list of {name, cells}.")
	}
	rows, cols := 4, 8
	for k, into := range map[string]*int{"rows": &rows, "cols": &cols} {
		if body[k] == nil {
			continue
		}
		if n, ok := whole(body[k]); ok {
			*into = n
		} else {
			return nil, badArg("panel.%s is a whole number.", k)
		}
	}
	pages := make([]any, len(list))
	ids := make([]string, len(list))
	for i, v := range list {
		g := maps.Clone(mapOf(v))
		where := fmt.Sprintf("panel.pages[%d]", i)
		if g == nil {
			return nil, badArg("%s must be {name, cells}.", where)
		}
		if err := onlyKeys(where, g, "id", "name", "enabled", "defaultArt", "cells"); err != nil {
			return nil, err
		}
		if ids[i] = textOf(g["id"]); ids[i] == "" {
			ids[i] = newPageID()
			g["id"] = ids[i]
		}
		pages[i] = g
	}
	for i := range pages {
		g := mapOf(pages[i])
		cells, ok := g["cells"].([]any)
		if g["cells"] != nil && !ok {
			return nil, badArg("panel.pages[%d].cells is a list of cells.", i)
		}
		done := make([]any, 0, len(cells))
		var taken []square
		for j, v := range cells {
			where := fmt.Sprintf("panel.pages[%d].cells[%d]", i, j)
			in := mapOf(v)
			if in == nil {
				return nil, badArg("%s must be {r, c, kind, name}.", where)
			}
			if err := onlyKeys(where, in, slices.Concat(mcpCellKeys, []string{"page"}, mcpCellEcho)...); err != nil {
				return nil, err
			}
			s, ok := squareOf(in)
			if !ok {
				return nil, badArg("%s: send r and c.", where)
			}
			where += " (" + s.String() + ")"
			if err := inGrid(s, rows, cols, where); err != nil {
				return nil, err
			}
			if slices.ContainsFunc(taken, s.touches) {
				return nil, badArg("%s: another cell is there already.", where)
			}
			taken = append(taken, s)
			c, err := x.cellPatch(in, router, where, ids)
			if err != nil {
				return nil, err
			}
			maps.DeleteFunc(c, func(_ string, v any) bool { return v == nil })
			done = append(done, c)
		}
		g["cells"] = done
	}
	if body["pages"] != nil {
		body["pages"] = pages
	}
	b, err := x.send(http.MethodPost, "/panels", nil, body)
	if err != nil {
		return nil, err
	}
	p, err := decodeNumbers(b)
	if err != nil {
		return nil, err
	}
	out := panelHead(p)
	made, madeIDs := pageMaps(p)
	rowsOut := []mcpCell{}
	for i, g := range made {
		for _, c := range cellMaps(g) {
			o := compactCell(c, madeIDs)
			o.Page = i + 1
			rowsOut = append(rowsOut, o)
		}
	}
	return withCells(out, rowsOut, "Sode made the panel. sode_panel_link gives its address."), nil
}

func withCells(out map[string]any, cells []mcpCell, note string) map[string]any {
	budget := min(mcpListMax, mcpAnswerMax-2000-len(mcpJSON(out)))
	some, more := fit(cells, len(cells), &budget)
	if out["cells"] = some; more > 0 {
		out["more"] = more
		note = joinText(note, "This answer does not show every cell, but Sode stored all of them. Read them with sode_get_panel.")
	}
	out["note"] = note
	return out
}

var mcpSetKeys = []string{"name", "slug", "acts", "rows", "cols", "share", "settings"}

func (x *mcpRun) toolUpdatePanel(args map[string]any) (any, error) {
	set, pages, cells := mapOf(args["set"]), mapOf(args["pages"]), []any(nil)
	if args["cells"] != nil {
		cells = args["cells"].([]any)
	}
	if len(set) == 0 && len(cells) == 0 && len(pages) == 0 {
		return nil, badArg("Send set, pages or cells. Without them there is nothing to change.")
	}
	if err := onlyKeys("set", set, mcpSetKeys...); err != nil {
		return nil, err
	}
	p, err := x.panelRead(argStr(args, "panel"))
	if err != nil {
		return nil, err
	}
	grid := p["type"] == panelTypeGrid
	if grid && (len(cells) > 0 || len(pages) > 0 || set["rows"] != nil || set["cols"] != nil) {
		return nil, badArg("This is a Grid panel. It has no Pages, cells, rows or cols. Its lists change in the panel editor only.")
	}
	id := textOf(p["id"])
	for k, v := range set {
		switch {
		case k == "settings":
			patch, ok := v.(map[string]any)
			if !ok {
				return nil, badArg("set.settings is an object. Its keys merge one by one, and null removes a key.")
			}
			merged := maps.Clone(mapOf(p["settings"]))
			if merged == nil {
				merged = map[string]any{}
			}
			mergeKeys(merged, patch)
			p["settings"] = merged
		case v == nil && k == "slug":
			delete(p, "slug")
		case v == nil:
			return nil, badArg("set.%s cannot be null.", k)
		default:
			p[k] = v
		}
	}
	// The stored Broken marks stay when a body has none, and Sode checks them again itself.
	delete(p, "broken")
	delete(p, "moved")
	changed := []mcpCell{}
	lost := 0
	edit := &pageEdit{}
	if !grid {
		if edit, err = editPages(p, pages); err != nil {
			return nil, err
		}
		if changed, lost, err = x.mergeCells(p, edit, cells, argStr(args, "router")); err != nil {
			return nil, err
		}
		if len(pages) > 0 {
			p["pages"] = edit.kept()
		}
	}
	b, err := x.send(http.MethodPut, "/panels/"+id, nil, p)
	if err != nil {
		return nil, err
	}
	after, err := decodeNumbers(b)
	if err != nil {
		return nil, err
	}
	out := panelHead(after)
	out["rev"] = after["rev"]
	if len(set) > 0 {
		out["set"] = slices.Sorted(maps.Keys(set))
	}
	note := "Sode changed the panel. Everything that you did not send is as it was."
	if lost > 0 {
		out["cellsRemoved"] = lost
		note = "Sode changed the panel. The new size removed the cells that do not fit it."
	}
	note = joinText(note, edit.report(out))
	return withCells(out, changed, note), nil
}

func mergeKeys(into, patch map[string]any) {
	for k, v := range patch {
		if v == nil {
			delete(into, k)
		} else {
			into[k] = v
		}
	}
}

// mergeCells changes only the named squares of p. A merged cell is stored one time, at its top left square. lost is
// how many other cells a smaller size drops. The numbers in cells are those of e, and changed has the new ones.
func (x *mcpRun) mergeCells(p map[string]any, e *pageEdit, cells []any, router string) (changed []mcpCell, lost int, err error) {
	pages, ids := e.slots, e.ids
	rows, okR := whole(p["rows"])
	cols, okC := whole(p["cols"])
	if !okR || !okC {
		return nil, 0, badArg("set.rows and set.cols are whole numbers.")
	}
	changed = []mcpCell{}
	type spot struct{ page, r, c int }
	seen := map[spot]bool{}
	for i, v := range cells {
		where := fmt.Sprintf("cells[%d]", i)
		in := maps.Clone(mapOf(v))
		if in == nil {
			return nil, 0, badArg("%s must be {r, c, kind, name}.", where)
		}
		if err := onlyKeys(where, in, slices.Concat(mcpCellKeys, []string{"page"}, mcpCellEcho)...); err != nil {
			return nil, 0, err
		}
		page := 1
		if in["page"] != nil {
			n, ok := whole(in["page"])
			if !ok || n < 1 || n > len(pages) {
				return nil, 0, badArg("%s: page is a Page number from 1 to %d.", where, len(pages))
			}
			if pages[n-1] == nil {
				return nil, 0, badArg("%s: this call removes Page %d. Every Page number is the number from before the call.", where, n)
			}
			page = n
		} else if pages[0] == nil {
			return nil, 0, badArg("%s: send page. This call removes Page 1.", where)
		}
		delete(in, "page")
		if in["kind"] == nil {
			delete(in, "kind")
		}
		s, ok := squareOf(in)
		if !ok {
			return nil, 0, badArg("%s: send r and c.", where)
		}
		where += " (" + s.String() + ")"
		if seen[spot{page, s.r, s.c}] {
			return nil, 0, badArg("%s: this square is in cells two times.", where)
		}
		seen[spot{page, s.r, s.c}] = true
		g := pages[page-1]
		list, _ := g["cells"].([]any)
		at := -1
		for j, c := range list {
			o, ok := squareOf(mapOf(c))
			switch {
			case !ok:
			case o.r == s.r && o.c == s.c:
				at = j
			case o.touches(square{s.r, s.c, s.r, s.c}):
				return nil, 0, badArg("%s: this square is part of the merged cell at %s. Change that cell.", where, o)
			}
		}
		if in["kind"] == nil {
			if len(in) > 2 {
				return nil, 0, badArg("%s: send kind too. A cell with only r and c clears the square.", where)
			}
			if at >= 0 {
				g["cells"] = slices.Delete(slices.Clone(list), at, at+1)
			}
			changed = append(changed, mcpCell{Page: page, R: s.r, C: s.c, Cleared: true})
			continue
		}
		patch, err := x.cellPatch(in, router, where, ids)
		if err != nil {
			return nil, 0, err
		}
		next := map[string]any{"rs": json.Number("1"), "cs": json.Number("1")}
		if at >= 0 {
			old := mapOf(list[at])
			if old["kind"] == in["kind"] {
				next = maps.Clone(old)
				if patch["name"] != nil && in["kind"] == "preset" && patch["id"] == nil {
					delete(next, "id") // the id wins over the name (presetCell)
				}
			} else {
				mergeKeys(next, map[string]any{"rs": cmp.Or[any](old["rs"], next["rs"]), "cs": cmp.Or[any](old["cs"], next["cs"])})
			}
		}
		mergeKeys(next, patch)
		full, _ := squareOf(next)
		if err := inGrid(full, rows, cols, where); err != nil {
			return nil, 0, err
		}
		for j, c := range list {
			if o, ok := squareOf(mapOf(c)); ok && j != at && o.touches(full) {
				return nil, 0, badArg("%s: the merged cell covers the cell at %s. Clear that cell first.", where, o)
			}
		}
		list = slices.Clone(list)
		if at >= 0 {
			list[at] = next
		} else {
			list = append(list, next)
		}
		g["cells"] = list
		o := compactCell(next, ids)
		o.Page = page
		changed = append(changed, o)
	}
	numbers := e.numbers()
	for i := range changed {
		o := &changed[i]
		o.Page = numbers[o.Page-1]
		if o.ToPage > 0 {
			o.ToPage = numbers[o.ToPage-1]
		}
	}
	for _, g := range e.kept() {
		for _, c := range cellMaps(g) {
			if s, ok := squareOf(c); ok && (s.r > rows || s.c > cols) {
				lost++
			}
		}
	}
	return changed, lost, nil
}

func cellSchema(more map[string]any) map[string]any {
	props := map[string]any{
		"r": intArg(1, panelRowsMax, "Row, from 1"), "c": intArg(1, panelColsMax, "Column, from 1"),
		"kind":    map[string]any{"type": "string", "enum": mcpCellKinds},
		"name":    strArg("Exact name of the source, destination or preset"),
		"router":  strArg("Router UID of a source or destination"),
		"n":       intArg(0, dstNumberMax, "Router number, from 0. The name is enough when it is unique"),
		"rs":      intArg(1, panelRowsMax, "Rows that the cell covers"),
		"cs":      intArg(1, panelColsMax, "Columns that the cell covers"),
		"caption": strArg("Text on the cell in place of the name"),
		"show": arrArg(map[string]any{"type": "string", "enum": []string{"heading", "panel", "number", "page", "instance", "name"}},
			"What an info or pageName cell shows. info: heading, panel, number, page, instance. pageName: number, name. "+
				"An info cell with only heading is a heading with no box. Its text is caption, such as Cameras. Put it at the left of a row of sources"),
		"levels": arrArg(map[string]any{"type": "integer", "minimum": 1}, "level numbers, never labels"),
		"scope":  strArg("For a preset: everyone or me"),
		"toPage": intArg(1, 2*panelPageMax, "For goToPage, and for a destination that is a pip: the Page number that a press opens. null removes it"),
	}
	props["toPage"].(map[string]any)["type"] = []string{"integer", "null"}
	maps.Copy(props, more)
	return obj(props, "r", "c")
}

const mcpModes = `settings.mode "instant" routes on one press with no confirmation. "take" needs a Take press. On a Grid panel "take" also asks for a confirm, and "takeOnly" does not. On a Buttons panel with "take", settings.guard "hold" is Hold to Take and "double" is Press Take twice. `

const mcpMultiview = `settings.multiview true turns on Multiview, for a panel that routes sources to the pips of a multiviewer. ` +
	`A destination cell with toPage is then a pip. A press on it opens that Page of sources, and a source press there acts on the pip. ` +
	`Many pips can open one Page. Put a backToMultiview cell on each Page of sources, and with mode "take" put a take cell on every Page. ` +
	`Multiview does nothing on a panel with a Fixed destination (settings.fixedDests). `

var mcpSettings = map[string]any{"type": "object", "properties": map[string]any{
	"mode":      map[string]any{"type": "string", "enum": panelModes[1:]},
	"multiview": map[string]any{"type": "boolean", "description": "Multiview, off when left out"},
	"cellShape": map[string]any{"type": "string", "enum": cellShapes, "description": "The shape of one square of a Buttons panel. A new panel is 16:9 when left out"},
}}

// mcpSetSettings has no mode, since null must stay possible there: a null removes a key.
var mcpSetSettings = map[string]any{"type": "object", "properties": map[string]any{
	"multiview": map[string]any{"type": []string{"boolean", "null"}, "description": "Multiview. false or null turns it off"},
	"cellShape": map[string]any{"enum": orNull(cellShapes), "description": "The shape of one square of a Buttons panel. With null the cells are square, or 16:9 with Multiview on"},
}}

func orNull(values []string) []any {
	out := make([]any, 0, len(values)+1)
	for _, v := range values {
		out = append(out, v)
	}
	return append(out, nil)
}

var mcpActs = map[string]any{"type": "string", "enum": []string{panelActsSession, panelActsAPI, panelActsBoth, panelActsPublic},
	"description": "session: people sign in. public: anyone with the link. api and both: a key in the link. " +
		"public, api and both need the take scope in use, since such a panel can take without its user"}

var mcpPanelTools = []mcpTool{
	{
		Name: "sode_list_panels", Title: "Panels", scope: config.ScopePanels, Annotations: mcpReads,
		Description: "The panels this key's user owns or can use, short: id, name, slug and size.",
		InputSchema: obj(map[string]any{"find": strArg("Words from a panel name, slug or owner"), "limit": limitArg(200, 50)}),
		call:        (*mcpRun).toolListPanels,
	},
	{
		Name: "sode_get_panel", Title: "One panel", scope: config.ScopePanels, Annotations: mcpReads,
		Description: "One panel: its settings, its Pages, and the cells of one Page. A merged cell has rs and cs. " +
			"art true means that the cell has artwork. toPage is the Page that a goToPage cell or a pip opens. pageGone means that this Page is no longer there. For a Grid panel it gives the source and destination lists.",
		InputSchema: obj(map[string]any{"panel": panelArg, "page": intArg(1, panelPageMax, "Page number, 1 when left out"),
			"from_row": intArg(1, panelRowsMax, "First row to show, for a Page that does not fit one answer")}, "panel"),
		call: (*mcpRun).toolGetPanel,
	},
	{
		Name: "sode_create_panel", Title: "Make a panel", scope: config.ScopePanelsManage, Annotations: mcpHints{},
		Description: "Make a panel owned by this key's user. " +
			`Each Page is {"name", "cells": [{"r", "c", "kind", "name"}]}. ` +
			"A source or destination cell needs its exact name. When the name is on two items, send router and n too. " + mcpModes + mcpMultiview +
			`acts "public" opens for anyone with the link and no sign-in, and needs the take scope.`,
		InputSchema: obj(map[string]any{
			"panel": obj(map[string]any{
				"name": strArg("Panel name"), "slug": strArg("Short name for the link: lower case letters, digits and hyphens"), "acts": mcpActs,
				"rows": intArg(1, panelRowsMax, "Rows, 4 when left out"), "cols": intArg(1, panelColsMax, "Columns, 8 when left out"),
				"settings": mcpSettings,
				"share":    map[string]any{"type": "object", "description": `{"mode": "me", "named" or "everyone", "users": [names]}`},
				"pages": arrArg(obj(map[string]any{"name": strArg("Page name"), "enabled": map[string]any{"type": "boolean"},
					"defaultArt": map[string]any{"type": "boolean", "description": "false: the Page shows no Default artwork"},
					"cells":      arrArg(cellSchema(nil), "One for each square in use")}), "1 to 16 Pages"),
			}, "name"),
			"router": strArg("Router UID for every cell that has no router of its own"),
		}, "panel"),
		call: (*mcpRun).toolCreatePanel,
	},
	{
		Name: "sode_update_panel", Title: "Change a panel", scope: config.ScopePanelsManage, Annotations: mcpHints{Destructive: true},
		Description: "Change parts of a panel. Send only what changes: the rest stays as it is. " +
			"set changes fields of the panel. The keys of set.settings merge one by one, and null removes a key. " +
			"pages adds, renames and removes Pages. An added Page goes at the end. " +
			"Every Page number in one call is the number from before the call. On a panel of 3 Pages, the first added Page is 4, also when the call removes a Page. " +
			"Before you remove a Page, tell the user which cells go with it. " +
			"cells changes squares by page, r and c. A cell that keeps its kind keeps its artwork, caption and size. " +
			"A cell with only r and c clears the square. " + mcpModes + mcpMultiview +
			"A smaller rows or cols removes the cells that do not fit. " +
			"You can keep or narrow who can open a panel, never widen it: not with acts, share, hideFromDirectory or settings.kiosk. " +
			"You cannot delete a panel. A person does these.",
		InputSchema: obj(map[string]any{
			"panel": panelArg,
			"set": map[string]any{"type": "object", "properties": map[string]any{
				"name": strArg("Panel name"), "slug": strArg("Short name for the link"), "acts": mcpActs,
				"rows": intArg(1, panelRowsMax, "Rows"), "cols": intArg(1, panelColsMax, "Columns"),
				"share": map[string]any{"type": "object"}, "settings": mcpSetSettings,
			}},
			"pages": map[string]any{"type": "object", "properties": map[string]any{
				"add":    arrArg(obj(map[string]any{"name": strArg("Page name")}), "New blank Pages, at the end"),
				"rename": arrArg(obj(map[string]any{"page": intArg(1, panelPageMax, "Page number"), "name": strArg("New name")}, "page", "name"), "Pages that get a new name"),
				"remove": arrArg(obj(map[string]any{"page": intArg(1, panelPageMax, "Page number"), "name": strArg("Name that the Page has now. Needed when it has one")}, "page"), "Pages to remove with all of their cells"),
			}},
			"cells":  arrArg(cellSchema(map[string]any{"page": intArg(1, 2*panelPageMax, "Page number, 1 when left out")}), "The squares to change"),
			"router": strArg("Router UID for every cell that has no router of its own"),
		}, "panel"),
		call: (*mcpRun).toolUpdatePanel,
	},
	{
		Name: "sode_panel_link", Title: "Panel link", scope: config.ScopePanels, Annotations: mcpReads,
		Description: "The address of a panel to give to a person. Pass base, the address that phones and tablets use to reach Sode, when Sode is opened here as localhost.",
		InputSchema: obj(map[string]any{"panel": panelArg, "base": strArg("For example https://sode.studio.lan")}, "panel"),
		call:        (*mcpRun).toolPanelLink,
	},
}

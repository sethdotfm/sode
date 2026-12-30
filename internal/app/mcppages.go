package app

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode/utf8"
)

// The Page changes of sode_update_panel. Every Page number in a call (pages, cells.page and toPage) is a number from
// before the call. So the order of the changes cannot move a cell to a different Page. An added Page goes at the end
// and takes the numbers after the last one. A Go to Page cell or a pip stores the id of its Page, so it follows a Page
// that moves. The answer has the new numbers.

type pageEdit struct {
	slots []map[string]any // by number before the call, then the added ones; nil for a removed Page
	ids   []string         // "" for a removed Page
	gone  map[string]bool  // ids
	added int
	did   map[string]any // the pages part of the answer
}

func (e *pageEdit) kept() []map[string]any {
	return slices.DeleteFunc(slices.Clone(e.slots), func(g map[string]any) bool { return g == nil })
}

// numbers gives the new number for each number of the call, 0 for a removed Page.
func (e *pageEdit) numbers() []int {
	out, n := make([]int, len(e.slots)), 0
	for i, g := range e.slots {
		if g != nil {
			n++
			out[i] = n
		}
	}
	return out
}

func pageRows(spec map[string]any, key string, keys ...string) ([]map[string]any, error) {
	if spec[key] == nil {
		return nil, nil
	}
	list, ok := spec[key].([]any)
	if !ok {
		return nil, badArg("pages.%s is a list of {%s}.", key, strings.Join(keys, ", "))
	}
	out := make([]map[string]any, len(list))
	for i, v := range list {
		where := fmt.Sprintf("pages.%s[%d]", key, i)
		if out[i] = mapOf(v); out[i] == nil {
			return nil, badArg("%s must be {%s}.", where, strings.Join(keys, ", "))
		}
		if err := onlyKeys(where, out[i], keys...); err != nil {
			return nil, err
		}
		if n, isText := out[i]["name"].(string); out[i]["name"] != nil && !isText {
			return nil, badArg("%s.name is text.", where)
		} else if utf8.RuneCountInString(strings.TrimSpace(n)) > panelPageNameMax {
			return nil, badArg("%s: a Page name is at most %d characters.", where, panelPageNameMax)
		}
	}
	return out, nil
}

// editPages reads spec and gives the Pages to change. It changes no stored map, since the cells of a removed Page are
// still to be reported.
func editPages(p map[string]any, spec map[string]any) (*pageEdit, error) {
	pages, ids := pageMaps(p)
	e := &pageEdit{slots: pages, ids: slices.Clone(ids), gone: map[string]bool{}, did: map[string]any{}}
	if len(spec) == 0 {
		return e, nil
	}
	if err := onlyKeys("pages", spec, "add", "rename", "remove"); err != nil {
		return nil, err
	}
	add, err := pageRows(spec, "add", "name")
	if err != nil {
		return nil, err
	}
	rename, err := pageRows(spec, "rename", "page", "name")
	if err != nil {
		return nil, err
	}
	remove, err := pageRows(spec, "remove", "page", "name")
	if err != nil {
		return nil, err
	}
	if len(add)+len(rename)+len(remove) == 0 {
		return nil, badArg("pages has nothing to do. Send add, rename or remove.")
	}
	used := map[int]bool{}
	pageAt := func(v any, where string) (int, error) {
		n, ok := whole(v)
		if !ok || n < 1 || n > len(pages) {
			return 0, badArg("%s: page is a Page number from 1 to %d, from sode_get_panel.", where, len(pages))
		}
		if used[n] {
			return 0, badArg("%s: Page %d is in pages two times. Rename it or remove it, not both.", where, n)
		}
		used[n] = true
		return n, nil
	}
	for i, in := range rename {
		where := fmt.Sprintf("pages.rename[%d]", i)
		n, err := pageAt(in["page"], where)
		if err != nil {
			return nil, err
		}
		if in["name"] == nil {
			return nil, badArg("%s: send the new name.", where)
		}
		g := maps.Clone(pages[n-1])
		g["name"] = textOf(in["name"])
		e.slots[n-1] = g
	}
	type removed struct {
		Page  int      `json:"page"`
		Name  string   `json:"name,omitempty"`
		Count int      `json:"cells"`
		Cells []string `json:"removedCells"`
		More  int      `json:"more,omitempty"`
	}
	var out []removed
	for i, in := range remove {
		where := fmt.Sprintf("pages.remove[%d]", i)
		n, err := pageAt(in["page"], where)
		if err != nil {
			return nil, err
		}
		g := pages[n-1]
		// The number alone is a hazard: numbers move after each removal, and a second call can be from an old read.
		if name := textOf(g["name"]); foldName(name) != foldName(textOf(in["name"])) {
			if name == "" {
				return nil, badArg("%s: Page %d has no name. Leave name out, or read the panel again with sode_get_panel.", where, n)
			}
			return nil, badArg("%s: the name of Page %d is %s. Send that name to remove it.", where, n, quote(name))
		}
		r := removed{Page: n, Name: cut(textOf(g["name"]), panelPageNameMax), Cells: []string{}}
		for _, c := range cellMaps(g) {
			o := compactCell(c, ids)
			what := joinText(fmt.Sprintf("r%d c%d", o.R, o.C), o.Kind)
			switch {
			case o.Name != "":
				what += " " + o.Name
			case o.Caption != "":
				what += " " + o.Caption
			case o.ToPage > 0:
				what += fmt.Sprintf(" to Page %d", o.ToPage)
			}
			r.Cells = append(r.Cells, what)
		}
		r.Count = len(r.Cells)
		out = append(out, r)
		e.gone[ids[n-1]] = true
		e.ids[n-1] = ""
	}
	for _, r := range out {
		e.slots[r.Page-1] = nil
	}
	for _, in := range add {
		id := newPageID()
		for slices.Contains(ids, id) {
			id = newPageID()
		}
		e.slots = append(e.slots, map[string]any{"id": id, "name": textOf(in["name"]), "enabled": true, "cells": []any{}})
		e.ids = append(e.ids, id)
	}
	e.added = len(add)
	kept := e.kept()
	switch {
	case len(kept) == 0:
		return nil, badArg("A panel keeps at least one Page. You cannot remove the last one.")
	case len(kept) > panelPageMax:
		return nil, badArg("A panel has at most %d Pages. This call makes %d.", panelPageMax, len(kept))
	case !slices.ContainsFunc(kept, func(g map[string]any) bool { on, _ := g["enabled"].(bool); return on }):
		return nil, badArg("A panel keeps at least one enabled Page. The Pages that stay are all off.")
	}
	if len(out) > 0 {
		lists := shares{left: 4000, lists: len(out)}
		for i := range out {
			room := lists.next()
			out[i].Cells, out[i].More = fit(out[i].Cells, len(out[i].Cells), &room)
			lists.giveBack(room)
		}
		e.did["pagesRemoved"] = out
	}
	if e.added > 0 {
		e.did["pagesAdded"] = e.added
	}
	if len(rename) > 0 {
		e.did["pagesRenamed"] = len(rename)
	}
	return e, nil
}

// report adds the new Page list to out, and the cells that lost the Page they open.
func (e *pageEdit) report(out map[string]any) (note string) {
	if len(e.did) == 0 {
		return ""
	}
	maps.Copy(out, e.did)
	type row struct {
		Page int    `json:"page"`
		Was  int    `json:"was,omitempty"`
		Name string `json:"name,omitempty"`
	}
	type spot struct {
		Page int `json:"page"`
		R    int `json:"r"`
		C    int `json:"c"`
	}
	var rows []row
	var dead, pips []spot
	for i, n := range e.numbers() {
		if n == 0 {
			continue
		}
		r := row{Page: n, Name: cut(textOf(e.slots[i]["name"]), panelPageNameMax)}
		if i < len(e.slots)-e.added {
			r.Was = i + 1
		}
		rows = append(rows, r)
		for _, c := range cellMaps(e.slots[i]) {
			if !e.gone[textOf(c["page"])] {
				continue
			}
			s, _ := squareOf(c)
			switch textOf(c["kind"]) {
			case "goToPage":
				dead = append(dead, spot{n, s.r, s.c})
			case mcpDestination:
				pips = append(pips, spot{n, s.r, s.c})
			}
		}
	}
	out["pageList"] = rows
	note = "The Page numbers in this answer are the new ones, but for pagesRemoved."
	if len(e.gone) > 0 {
		note += " Tell the user which cells went with each removed Page. There is no undo for this here."
	}
	if len(dead) > 0 {
		room := 1500
		some, more := fit(dead, len(dead), &room)
		if out["goToPageWithNoPage"] = some; more > 0 {
			out["moreGoToPageWithNoPage"] = more
		}
		note += " The cells in goToPageWithNoPage went to a removed Page, and now they do nothing. Change or clear them."
	}
	if len(pips) > 0 {
		room := 1500
		some, more := fit(pips, len(pips), &room)
		if out["pipsWithNoPage"] = some; more > 0 {
			out["morePipsWithNoPage"] = more
		}
		note += " The destination cells in pipsWithNoPage opened a removed Page, and with Multiview on they take no press. Send each one a new toPage, or null to remove it."
	}
	return note
}

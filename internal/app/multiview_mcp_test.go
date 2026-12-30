package app

import (
	"fmt"
	"strings"
	"testing"
)

func mcpPips(t *testing.T) (a *App, key, id string) {
	t.Helper()
	a, _, _ = mcpTwoRouters(t, nil)
	key = assistantKey(t, a, "Cy", nil)
	got := mcpDo(t, a, key, "sode_create_panel", map[string]any{"panel": map[string]any{
		"name": "Producer", "settings": map[string]any{"mode": "take", "multiview": true},
		"pages": []any{
			map[string]any{"name": "Wall", "cells": []any{
				map[string]any{"r": 1, "c": 1, "kind": "destination", "name": "MON A001", "toPage": 2},
				map[string]any{"r": 1, "c": 2, "kind": "destination", "name": "MON A002", "toPage": 2},
				map[string]any{"r": 1, "c": 3, "kind": "destination", "name": "MON A003"}}},
			map[string]any{"name": "Cams", "cells": []any{map[string]any{"r": 1, "c": 1, "kind": "backToMultiview"}}}}}})
	return a, key, textOf(got["panel"])
}

func TestMCPMakesAndReadsAMultiviewPanel(t *testing.T) {
	a, key, id := mcpPips(t)
	p := fullPanel(t, a, key, id)
	cams := dig(p, "pages", 1, "id")
	if dig(p, "settings", "multiview") != true || cams == nil {
		t.Fatalf("panel: %v", p)
	}
	for i, want := range []any{cams, cams, nil} {
		if got := dig(p, "pages", 0, "cells", i, "page"); got != want {
			t.Errorf("Destination cell %d opens %v, want %v", i, got, want)
		}
	}
	got := mcpDo(t, a, key, "sode_get_panel", map[string]any{"panel": id})
	if got["multiview"] != true || dig(got, "cells", 0, "toPage") != 2.0 || dig(got, "cells", 2, "toPage") != nil {
		t.Errorf("read: %v", got)
	}
	if got = mcpDo(t, a, key, "sode_get_panel", map[string]any{"panel": id, "page": 2}); dig(got, "cells", 0, "kind") != "backToMultiview" {
		t.Errorf("Page 2: %v", got["cells"])
	}
	got = mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": id, "set": map[string]any{"settings": map[string]any{"multiview": nil}}})
	if p = fullPanel(t, a, key, id); got["multiview"] != nil || dig(p, "settings", "multiview") != nil || dig(p, "settings", "mode") != "take" || dig(p, "pages", 0, "cells", 0, "page") != cams {
		t.Errorf("Multiview off: %v %v", got, p)
	}
}

func TestMCPChangesWhatAPipOpens(t *testing.T) {
	a, key, id := mcpPips(t)
	cams := dig(fullPanel(t, a, key, id), "pages", 1, "id")
	opens := func(what string, cell map[string]any, want any) {
		t.Helper()
		cell["r"], cell["c"], cell["kind"] = 1, 1, "destination"
		mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": id, "cells": []any{cell}})
		if c := dig(fullPanel(t, a, key, id), "pages", 0, "cells", 0).(map[string]any); c["page"] != want || c["n"] == nil {
			t.Errorf("%s: %v, want page %v", what, c, want)
		}
	}
	opens("a caption", map[string]any{"caption": "PGM"}, cams)
	opens("another destination", map[string]any{"name": "REC"}, cams)
	opens("null", map[string]any{"toPage": nil}, nil)
	opens("only toPage", map[string]any{"toPage": 2}, cams)
	for _, n := range []any{0, 3, "Cams"} {
		m := mcpRefused(t, a, key, "sode_update_panel", "bad_argument", map[string]any{"panel": id,
			"cells": []any{map[string]any{"r": 1, "c": 1, "kind": "destination", "toPage": n}}})
		if !strings.Contains(textOf(m["message"]), "from 1 to 2") {
			t.Errorf("toPage %v: %v", n, m)
		}
	}
}

func TestMCPRemovedPageNamesItsPips(t *testing.T) {
	a, key, id := mcpPips(t)
	got := mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": id,
		"pages": map[string]any{"add": []any{map[string]any{"name": "Graphics"}}, "remove": []any{map[string]any{"page": 2, "name": "Cams"}}},
		"cells": []any{
			map[string]any{"r": 1, "c": 1, "kind": "destination", "toPage": 3},
			map[string]any{"r": 1, "c": 2, "kind": "destination", "caption": "PVW"}}})
	if fmt.Sprint(got["pipsWithNoPage"]) != "[map[c:2 page:1 r:1]]" || got["goToPageWithNoPage"] != nil || !strings.Contains(textOf(got["note"]), "pipsWithNoPage") {
		t.Errorf("answer: %v", got)
	}
	if dig(got, "cells", 0, "toPage") != 2.0 || dig(got, "cells", 1, "toPage") != nil || dig(got, "cells", 1, "pageGone") != true {
		t.Errorf("changed cells: %v", got["cells"])
	}
	p := fullPanel(t, a, key, id)
	if dig(p, "pages", 0, "cells", 0, "page") != dig(p, "pages", 1, "id") {
		t.Errorf("the pip does not open the added Page: %v", p["pages"])
	}
	// A pip whose Page is gone does not read as a plain Destination cell, and an echo of the row is taken.
	row := mapOf(dig(mcpDo(t, a, key, "sode_get_panel", map[string]any{"panel": id}), "cells", 1))
	if row["pageGone"] != true {
		t.Errorf("read: %v", row)
	}
	mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": id, "cells": []any{row}})
	if c := mapOf(dig(fullPanel(t, a, key, id), "pages", 0, "cells", 1)); c["pageGone"] != nil || c["page"] == nil {
		t.Errorf("after an echo: %v", c)
	}
	mcpRefused(t, a, key, "sode_update_panel", "bad_argument", map[string]any{"panel": id,
		"pages": map[string]any{"remove": []any{map[string]any{"page": 2, "name": "Graphics"}}},
		"cells": []any{map[string]any{"r": 1, "c": 1, "kind": "destination", "toPage": 2}}})
}

// The words that an assistant needs before it can make such a panel.
func TestMCPHelpExplainsMultiview(t *testing.T) {
	a := panelsApp(t)
	key := assistantKey(t, a, "Cy", nil)
	seen := 0
	for _, v := range mcpSend(t, a, key, "tools/list", nil)["tools"].([]any) {
		tool := mapOf(v)
		name := textOf(tool["name"])
		if name != "sode_create_panel" && name != "sode_update_panel" {
			continue
		}
		seen++
		for _, want := range []string{"settings.multiview", "toPage", "backToMultiview", "Fixed destination"} {
			if !strings.Contains(textOf(tool["description"]), want) {
				t.Errorf("%s does not explain %s", name, want)
			}
		}
		at := []any{"inputSchema", "properties", "panel", "properties", "settings", "properties", "multiview", "type"}
		want := "boolean"
		cell := []any{"inputSchema", "properties", "panel", "properties", "pages", "items", "properties", "cells", "items", "properties", "toPage", "type"}
		if name == "sode_update_panel" {
			at[2], want = "set", "[boolean null]"
			cell = []any{"inputSchema", "properties", "cells", "items", "properties", "toPage", "type"}
		}
		if got := fmt.Sprint(dig(tool, at...)); got != want {
			t.Errorf("%s has multiview as %s in its schema, want %s", name, got, want)
		}
		// A client can check a call against the schema, so the null of the help text must fit it.
		if got := fmt.Sprint(dig(tool, cell...)); got != "[integer null]" {
			t.Errorf("%s has toPage as %s in its schema", name, got)
		}
	}
	if seen != 2 {
		t.Fatalf("%d panel tools", seen)
	}
}

package app

import (
	"maps"

	"github.com/sethdotfm/sode/internal/config"
)

// The stored references of a panel or a template carry names, and a save fills them from the router. An answer to a
// caller with hidden Rights leaves out the names that GET /names and GET /presets do not give it (apiView). The number
// stays, since the caller must be able to send the panel back. So a save fills the names that it left out again.

// sees: v can have the name of the source or the destination r. Any other kind names no router item.
func (v apiView) sees(kind string, r config.Ref) bool {
	switch kind {
	case config.MissingSource:
		return v.source(r)
	case config.MissingDestination:
		return v.destination(r)
	}
	return true
}

// cellPreset is the preset of a Preset cell that names one by id, or "".
func cellPreset(c map[string]any) string {
	if c["kind"] != "preset" {
		return ""
	}
	id, _ := c["id"].(string)
	return id
}

// renameHidden gives each reference and Preset cell that v cannot see the name that the two functions answer.
func (v apiView) renameHidden(l panelLayout, item func(kind string, r config.Ref) string, preset func(id string, c map[string]any) string) panelLayout {
	if !v.Hidden() {
		return l
	}
	l = l.walkRefs(func(_ refSlot, kind string, r config.Ref) []config.Ref {
		if v.sees(kind, r) {
			return nil
		}
		r.Name = item(kind, r)
		return []config.Ref{r}
	}, false)
	for _, g := range l.Pages {
		for j, c := range g.Cells { // walkRefs made these slices, the maps can be the stored ones
			if id := cellPreset(c); id != "" && !v.Preset(id) {
				g.Cells[j] = maps.Clone(c)
				g.Cells[j]["name"] = preset(id, c)
			}
		}
	}
	return l
}

func (v apiView) hideNames(l panelLayout) panelLayout {
	return v.renameHidden(l, func(string, config.Ref) string { return "" }, func(string, map[string]any) string { return "" })
}

// keepNames is l with the blank names that v cannot see taken from old, the stored layout.
func (v apiView) keepNames(l, old panelLayout) panelLayout {
	type key struct {
		kind string
		refKey
	}
	items, presets := map[key]string{}, map[string]string{}
	old.readRefs(func(_ refSlot, kind string, r config.Ref) {
		if r.Name != "" {
			items[key{kind, keyOf(r)}] = r.Name
		}
	})
	for c := range allCells(old.Pages) {
		if name, _ := c["name"].(string); cellPreset(c) != "" && name != "" {
			presets[cellPreset(c)] = name
		}
	}
	return v.renameHidden(l, func(kind string, r config.Ref) string {
		if r.Name != "" {
			return r.Name
		}
		return items[key{kind, keyOf(r)}]
	}, func(id string, c map[string]any) string {
		if name, _ := c["name"].(string); name != "" {
			return name
		}
		return presets[id]
	})
}

func (v apiView) hideMissing(l []config.Missing) []config.Missing {
	var out []config.Missing
	for _, m := range l {
		if !v.sees(m.Kind, m.Ref) {
			m.Ref.Name, m.Now = "", ""
		}
		out = append(out, m)
	}
	return out
}

// hideRightsNames changes r, which must be the caller's own copy.
func (v apiView) hideRightsNames(r *config.Rights) {
	config.RefWalk{Fn: func(kind string, f config.Ref) []config.Ref {
		if v.sees(kind, f) {
			return nil
		}
		f.Name = ""
		return []config.Ref{f}
	}}.Rights(r)
}

// keepRightsNames gives a blank name in r the name that old has, so Rights that come back as read are no change.
func keepRightsNames(r *config.Rights, old config.Rights) {
	was := map[string]map[refKey]string{config.MissingSource: {}, config.MissingDestination: {}}
	config.RefWalk{Fn: func(kind string, f config.Ref) []config.Ref {
		was[kind][keyOf(f)] = f.Name
		return nil
	}}.Rights(&old)
	config.RefWalk{Fn: func(kind string, f config.Ref) []config.Ref {
		if f.Name != "" {
			return nil
		}
		f.Name = was[kind][keyOf(f)]
		return []config.Ref{f}
	}}.Rights(r)
}

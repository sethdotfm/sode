package config

import (
	"fmt"
	"slices"
	"strings"
)

// PresetOrderEntry is one entry of a person's strip order (GLOSSARY.md, Presets strip order). A signed-in user's
// order is Profile.PresetOrder; a Guest's is in localStorage. A preset with no entry comes after the listed ones. The
// page holds the rules (web/striporder.js); the server checks only the shape, with the same words
// (web/test/presetorder_cases.json).
type PresetOrderEntry struct {
	// Preset is the preset's row key, preset:<scope>:<id>, with scope global, user or local. A rename keeps it.
	Preset string         `yaml:"preset" json:"preset"`
	Extra  map[string]any `yaml:",inline" json:"-"`
}

// retiredOrderKeys: strip put a preset on or off the strip. A saved list has the presets that were off at its end.
var retiredOrderKeys = []string{"strip"}

// MaxPresetOrder caps a strip order (ORDER_MAX in web/striporder.js). Three scopes of presets fit in it.
const MaxPresetOrder = 200

// presetOrderRef reports whether ref names a preset: preset:<scope>:<id>.
func presetOrderRef(ref string) bool {
	rest, ok := strings.CutPrefix(ref, "preset:")
	if !ok {
		return false
	}
	scope, id, ok := strings.Cut(rest, ":")
	return ok && id != "" && slices.Contains([]string{"global", "user", "local"}, scope)
}

// normalizePresetOrder: trimmed and never nil, so JSON says []. An entry on a gone preset stays. The page drops it at
// the next save of the order, so a move between scopes keeps its place.
func normalizePresetOrder(in []PresetOrderEntry) []PresetOrderEntry {
	out := make([]PresetOrderEntry, len(in))
	for i, e := range in {
		e.Preset = strings.TrimSpace(e.Preset)
		e.Extra = withoutRetired(e.Extra, retiredOrderKeys)
		out[i] = e
	}
	return out
}

// PresetOrderProblem says why Sode refuses a strip order, or "".
func PresetOrderProblem(list []PresetOrderEntry) string {
	if len(list) > MaxPresetOrder {
		return fmt.Sprintf("the strip order holds at most %d entries", MaxPresetOrder)
	}
	seen := map[string]bool{}
	for _, e := range list {
		if !presetOrderRef(e.Preset) {
			return "an entry in the strip order needs a preset"
		}
		if seen[e.Preset] {
			return "the strip order has a preset two times"
		}
		seen[e.Preset] = true
	}
	return ""
}

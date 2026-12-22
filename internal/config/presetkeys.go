package config

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

// A Preset key (GLOSSARY.md) links one of the keys 1 to 9 to a preset. Each owner has its own map: Everyone's is
// Config.PresetKeys, a user's Me map is Profile.PresetKeys, and This browser's is in localStorage. Sode resolves each
// key alone: the person's own entry, else Everyone's. A key changes only when a person sets it. Go twin of
// web/presetkeyrules.js (TestPresetKeyCases runs the shared cases in web/test/presetkey_cases.json).
type PresetKey struct {
	Key int `yaml:"key" json:"key"`
	// Preset is the preset's Palette row key, preset:<scope>:<id>, with scope global, user or local.
	Preset string         `yaml:"preset" json:"preset"`
	Extra  map[string]any `yaml:",inline" json:"-"`
}

const MaxPresetKeys = 9

// The scope words of a preset reference, and the ones that each owner's map can name.
var presetKeyScopes = map[string][]string{
	"global": {"global"},
	"user":   {"global", "user"},
	"local":  {"global", "user", "local"},
}

func presetKeyRef(scope, id string) string { return "preset:" + scope + ":" + id }

// presetKeyScope gives the scope word and id of ref, or ok false when ref names no preset.
func presetKeyScope(ref string) (scope, id string, ok bool) {
	rest, ok := strings.CutPrefix(ref, "preset:")
	if !ok {
		return "", "", false
	}
	scope, id, ok = strings.Cut(rest, ":")
	if !ok || id == "" || presetKeyScopes[scope] == nil {
		return "", "", false
	}
	return scope, id, true
}

func ClonePresetKeys(in []PresetKey) []PresetKey { return slices.Clone(in) }

// normalizePresetKeys: trimmed, in key order, and never nil, so JSON says [].
func normalizePresetKeys(in []PresetKey) []PresetKey {
	out := make([]PresetKey, len(in))
	for i, k := range in {
		k.Preset = strings.TrimSpace(k.Preset)
		out[i] = k
	}
	slices.SortStableFunc(out, func(a, b PresetKey) int { return cmp.Compare(a.Key, b.Key) })
	return out
}

// PresetKeysProblem says why Sode refuses owner's map, or "". owner is global, user or local. The page shows the
// same words (presetkeyrules.js presetKeysProblem).
func PresetKeysProblem(owner string, list []PresetKey) string {
	if len(list) > MaxPresetKeys {
		return fmt.Sprintf("at most %d preset keys", MaxPresetKeys)
	}
	seen := map[int]bool{}
	for _, k := range list {
		if k.Key < 1 || k.Key > MaxPresetKeys {
			return fmt.Sprintf("a preset key is a number from 1 to %d", MaxPresetKeys)
		}
		if seen[k.Key] {
			return fmt.Sprintf("key %d has two presets", k.Key)
		}
		seen[k.Key] = true
		scope, _, ok := presetKeyScope(k.Preset)
		if !ok {
			return "a preset key needs a preset"
		}
		if !slices.Contains(presetKeyScopes[owner], scope) {
			if owner == "global" {
				return "Everyone's keys can name only Everyone's presets"
			}
			return "Me keys cannot name This browser's presets"
		}
	}
	return ""
}

func validatePresetKeys(owner string, list []PresetKey) []error {
	if why := PresetKeysProblem(owner, list); why != "" {
		return []error{fmt.Errorf("preset keys: %s", why)}
	}
	return nil
}

// ResolvePresetKeys gives the preset of each key, [0] for key 1, or "" for none. own is the person's own map (Me
// when signed in, else This browser) and wins per key. live says if a reference resolves for the person: its preset
// is there and in their Rights. An entry that does not resolve does not hide Everyone's.
func ResolvePresetKeys(own, everyone []PresetKey, live func(string) bool) [MaxPresetKeys]string {
	var out [MaxPresetKeys]string
	for _, m := range [][]PresetKey{everyone, own} {
		for _, k := range m {
			if k.Key >= 1 && k.Key <= MaxPresetKeys && live(k.Preset) {
				out[k.Key-1] = k.Preset
			}
		}
	}
	return out
}

// WithNewPresetKey gives a new preset the lowest key that is free in resolved, in the map of the scope it is saved
// to. A key is not free while that map holds a preset there that exists, also one outside the person's Rights. A
// preset that already has a key in the map keeps it, and with no free key it gets none.
func WithNewPresetKey(list []PresetKey, resolved [MaxPresetKeys]string, exists func(string) bool, ref string) []PresetKey {
	if slices.ContainsFunc(list, func(k PresetKey) bool { return k.Preset == ref }) {
		return list
	}
	for n := 1; n <= MaxPresetKeys; n++ {
		at := slices.IndexFunc(list, func(k PresetKey) bool { return k.Key == n })
		if resolved[n-1] != "" || (at >= 0 && exists(list[at].Preset)) {
			continue
		}
		out := slices.Clone(list)
		if at >= 0 {
			out[at].Preset = ref
			return out
		}
		return normalizePresetKeys(append(out, PresetKey{Key: n, Preset: ref}))
	}
	return list
}

// FollowPresetMove: a preset moved from one scope to another (from and to are its references). The own map's
// entries on it follow it. Everyone's keys on it go into the own map, unless the own map holds a preset that exists
// on that key. No other key changes.
func FollowPresetMove(own, everyone []PresetKey, exists func(string) bool, from, to string) []PresetKey {
	out := slices.Clone(own)
	for i := range out {
		if out[i].Preset == from {
			out[i].Preset = to
		}
	}
	for _, e := range everyone {
		if e.Preset != from {
			continue
		}
		at := slices.IndexFunc(out, func(k PresetKey) bool { return k.Key == e.Key })
		switch {
		case at < 0:
			out = append(out, PresetKey{Key: e.Key, Preset: to})
		case out[at].Preset != to && !exists(out[at].Preset):
			out[at].Preset = to
		}
	}
	return normalizePresetKeys(out)
}

// DropPresetKeys takes away the entries on a deleted preset. No other key moves.
func DropPresetKeys(list []PresetKey, ref string) []PresetKey {
	return slices.DeleteFunc(slices.Clone(list), func(k PresetKey) bool { return k.Preset == ref })
}

// dropGonePresetKeys: Everyone's map keeps keys on Everyone's presets, and a Me map keeps keys on the user's own
// presets and Everyone's. So a delete in any save takes its keys away from every map, and moves no other key. The
// page does the same for This browser's map. Runs after the presets are normalized, so each has its id.
func (c *Config) dropGonePresetKeys() {
	global := presetIDs(c.Presets)
	// An entry that the map cannot hold stays, so Validate refuses it.
	keep := func(list []PresetKey, own map[string]bool) []PresetKey {
		return slices.DeleteFunc(normalizePresetKeys(list), func(k PresetKey) bool {
			scope, id, _ := presetKeyScope(k.Preset)
			return (scope == "global" && !global[id]) || (own != nil && scope == "user" && !own[id])
		})
	}
	c.PresetKeys = keep(c.PresetKeys, nil)
	for i := range c.Users {
		p := &c.Users[i].Profile
		if p.PresetKeys != nil {
			p.PresetKeys = keep(p.PresetKeys, presetIDs(p.Presets))
		}
	}
}

// givePresetIDs: a new preset gets its id before the key rules read it. Normalize keeps it.
func (c *Config) givePresetIDs(ps []Preset) []Preset { return normalizePresets(ps, c.oneRouter()) }

func presetIDs(ps []Preset) map[string]bool {
	out := map[string]bool{}
	for _, p := range ps {
		out[p.ID] = true
	}
	return out
}

// addedPresetIDs gives the ids in ps that was does not hold, in list order: the new presets of a save.
func addedPresetIDs(ps, was []Preset) []string {
	old := presetIDs(was)
	var out []string
	for _, p := range ps {
		if !old[p.ID] {
			out = append(out, p.ID)
		}
	}
	return out
}

// presetExists: is the preset a reference names there, for user u (nil for a Guest)?
func (c *Config) presetExists(u *User) func(string) bool {
	global := presetIDs(c.Presets)
	var own map[string]bool
	if u != nil {
		own = presetIDs(u.Profile.Presets)
	}
	return func(ref string) bool {
		scope, id, _ := presetKeyScope(ref)
		return (scope == "global" && global[id]) || (scope == "user" && own[id])
	}
}

// PresetKeysAfterEveryoneSave runs in the same save as a change to Everyone's presets (was is the list before it).
// userID is the user who saves, "" for a Guest. A preset that the user's Me list holds is a move from Me: the user's
// own keys follow it. Another new preset takes the lowest free key in Everyone's map. Normalize drops the keys of a
// deleted preset. A rename keeps the id, so no key changes.
func (c *Config) PresetKeysAfterEveryoneSave(was []Preset, userID string) {
	c.Presets = c.givePresetIDs(c.Presets)
	var u *User
	if i := slices.IndexFunc(c.Users, func(x User) bool { return userID != "" && x.ID == userID }); i >= 0 {
		u = &c.Users[i]
	}
	for _, id := range addedPresetIDs(c.Presets, was) {
		ref := presetKeyRef("global", id)
		if u != nil && presetIDs(u.Profile.Presets)[id] {
			u.Profile.PresetKeys = FollowPresetMove(u.Profile.PresetKeys, nil, c.presetExists(u), presetKeyRef("user", id), ref)
			continue
		}
		var own []PresetKey
		if u != nil {
			own = u.Profile.PresetKeys
		}
		exists := c.presetExists(u)
		c.PresetKeys = WithNewPresetKey(c.PresetKeys, ResolvePresetKeys(own, c.PresetKeys, exists), exists, ref)
	}
}

// PresetKeysAfterProfileSave runs in the same save as a change to u's Me presets (was is the list before it). A
// preset that Everyone's list holds is a move from Everyone: u's keys follow it and take Everyone's key on it.
// Another new preset takes the lowest free key in u's Me map, unless the map already names it.
func (c *Config) PresetKeysAfterProfileSave(u *User, was []Preset) {
	p := &u.Profile
	p.Presets = c.givePresetIDs(p.Presets)
	global := presetIDs(c.Presets)
	for _, id := range addedPresetIDs(p.Presets, was) {
		ref := presetKeyRef("user", id)
		exists := c.presetExists(u)
		if global[id] {
			p.PresetKeys = FollowPresetMove(p.PresetKeys, c.PresetKeys, exists, presetKeyRef("global", id), ref)
			continue
		}
		p.PresetKeys = WithNewPresetKey(p.PresetKeys, ResolvePresetKeys(p.PresetKeys, c.PresetKeys, exists), exists, ref)
	}
}

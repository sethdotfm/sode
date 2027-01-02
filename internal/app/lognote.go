package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// The notes of refused and failed command rows (docs/agents/comm-log.md): what was tried, and for whom.

// typedUser is the user that a typed name names. A name that no user has can be a PIN in the wrong box, so the text
// itself never goes in a row.
func typedUser(cfg config.Config, name string) string {
	if u, ok := cfg.FindUserByName(name); ok {
		return u.Name
	}
	if strings.TrimSpace(name) == "" {
		return "a blank name"
	}
	return "a name that no user has"
}

// signInNote is read before the sign-in, which changes the state it tells.
func (a *App) signInNote(c *client, name string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	if u := c.u.user.Load(); u != nil && c.u.lockedMu() {
		return "at the Lock of " + u.Name
	}
	return "as " + typedUser(a.r().cfg, name)
}

// triesLogged is how many refused sign-in and Step in tries of one address get a row of their own in a minute.
const triesLogged = 20

// refusedTry writes the row of a refused sign-in or Step in. Past triesLogged it only counts, and writeMoreTries gives
// the count when the minute ends.
// user is the typed name.
func (a *App) refusedTry(c *client, by, why, user, note string, err error) {
	now := time.Now()
	s := &a.apiS
	s.mu.Lock()
	if s.tries == nil {
		s.tries = map[string]*authFail{}
	}
	k := c.ip
	if _, ok := s.tries[k]; !ok && len(s.tries) >= apiTrackMax {
		k = "other"
	}
	f := s.tries[k]
	if f != nil && now.Sub(f.start) >= apiWindow {
		a.writeMoreTries(k, f)
		f = nil
	}
	if f == nil {
		f = &authFail{start: now}
		s.tries[k] = f
	}
	f.n++
	f.proxy = c.viaProxy
	f.code = why == "setupClaim"
	own := f.n <= triesLogged
	if u, ok := a.r().cfg.FindUserByName(user); ok && !own && !slices.Contains(f.users, u.Name) {
		f.users = append(f.users, u.Name)
	}
	s.mu.Unlock()
	switch {
	case !own:
	case why == "userSignIn":
		a.signInRow(by, "refused", note, err, c.ip, c.viaProxy)
	default:
		a.commandBy(by, why, "refused", note, err)
	}
}

// signInRow is a userSignIn row. addr is the address of the browser, which forReader keeps for an Administrator.
func (a *App) signInRow(by, result, note string, err error, addr string, proxy bool) {
	e := event(kindCommand, "userSignIn", by, result)
	e.Note, e.Addr, e.AddrProxy = note, addr, proxy
	if err != nil {
		e.Err = err.Error()
	}
	a.logEvent(e)
}

func (a *App) writeMoreTries(ip string, f *authFail) {
	if n := f.n - triesLogged; n > 0 {
		if f.code {
			a.commandBy(ip, "setupClaim", "refused", fmt.Sprintf("%d more refused setup %s in a minute", n, plural(n, "code", "codes")), nil)
			return
		}
		note := fmt.Sprintf("%d more refused sign-in %s in a minute", n, plural(n, "try", "tries"))
		if len(f.users) > 0 {
			note += ", for " + strings.Join(f.users, ", ")
		}
		if ip == "other" {
			a.commandBy(ip, "userSignIn", "refused", note, nil)
			return
		}
		a.signInRow(ip, "refused", note, nil, ip, f.proxy)
	}
}

// firstOf lists labels up to freeShown, then a count of the others.
func firstOf(labels []string) string {
	shown := labels[:min(len(labels), freeShown)]
	text := strings.Join(shown, ", ")
	if more := len(labels) - len(shown); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

// dstsNote counts the destinations of a refused request and names the first ones.
func (a *App) dstsNote(noun string, dsts []protectDst) string {
	n := len(dsts)
	var labels []string
	for _, d := range dsts[:min(n, freeShown)] {
		labels = append(labels, a.dstLabelsOn(d.Router, d.Dst)...)
	}
	text := firstOf(append(labels, make([]string, n-len(labels))...))
	return fmt.Sprintf("%d %s: %s", n, plural(n, noun, noun+"s"), text)
}

func (a *App) itemsNote(noun string, items []routeReq) string {
	var dsts []protectDst
	for _, it := range items {
		dsts = append(dsts, protectDst{Dst: it.Dst, Router: a.itemRouter(it)})
	}
	return a.dstsNote(noun, dsts)
}

// refusedNote is what a message that the policy refused asked for.
func (a *App) refusedNote(m *inMsg) string {
	var parts []string
	if len(m.Items) > 0 {
		parts = append(parts, a.itemsNote("take", m.Items))
	}
	if reqs, err := m.Protect.reqs(); err == nil {
		parts = append(parts, a.dstsNote("destination", reqs))
	}
	if m.Approval != nil {
		parts = append(parts, "Approval by "+typedUser(a.r().cfg, m.Approval.User))
	}
	return strings.Join(parts, "; ")
}

// listNote says which items of a shared list a save added, changed and removed, by the item's name now. key is what
// makes an item the same as before, so a new router name on an end is no change.
func listNote[T any](noun string, was, now []T, id func(T) (id, name string), key func(T) any) string {
	old := map[string]T{}
	var before, after []string
	for _, x := range was {
		k, _ := id(x)
		old[k] = x
		before = append(before, k)
	}
	var added, changed, removed []string
	for _, x := range now {
		k, name := id(x)
		after = append(after, k)
		o, ok := old[k]
		switch {
		case !ok:
			added = append(added, name)
		case !reflect.DeepEqual(key(o), key(x)):
			changed = append(changed, name)
		}
		delete(old, k)
	}
	for _, x := range was {
		if k, name := id(x); hasKey(old, k) {
			removed = append(removed, name)
		}
	}
	var parts []string
	for _, p := range []struct {
		word  string
		names []string
	}{{"added", added}, {"changed", changed}, {"removed", removed}} {
		if len(p.names) > 0 {
			parts = append(parts, p.word+" "+firstOf(p.names))
		}
	}
	if len(parts) == 0 {
		parts = []string{"no change"}
		if !slices.Equal(before, after) {
			parts = []string{"order changed"}
		}
	}
	return fmt.Sprintf("%d %s: %s", len(now), plural(len(now), noun, noun+"s"), strings.Join(parts, "; "))
}

func hasKey[V any](m map[string]V, k string) bool { _, ok := m[k]; return ok }

// noNames drops the stored name of each end: every save refreshes those from the router.
var noNames = config.RefWalk{Fn: func(_ string, r config.Ref) []config.Ref {
	return []config.Ref{{Router: r.Router, N: r.N}}
}}

func presetChanges(was, now config.Config) string {
	return listNote("preset", was.Presets, now.Presets, func(p config.Preset) (string, string) { return p.ID, p.Name },
		func(p config.Preset) any {
			noNames.Preset(&p)
			return []any{p.Name, p.Items}
		})
}

func filterSetChanges(was, now config.Config) string {
	return listNote("set", was.FilterSets, now.FilterSets, func(f config.FilterSet) (string, string) { return f.ID, f.Name },
		func(f config.FilterSet) any {
			f.Broken = nil
			return f
		})
}

func tieLineChanges(was, now config.Config) string {
	return listNote("tie line", was.TieLines, now.TieLines, func(l config.TieLine) (string, string) { return l.ID, l.Name },
		func(l config.TieLine) any {
			noNames.TieLine(&l)
			return []any{l.Name, l.From, l.To}
		})
}

// panelChanges names the parts of a panel that a save changed. Never the users it is shared with, nor a Right: a row
// has more readers than the panel's editor.
func panelChanges(was, now Panel, client bool) string {
	var parts []string
	add := func(changed bool, text string) {
		if changed {
			parts = append(parts, text)
		}
	}
	add(was.Name != now.Name, "renamed from "+was.Name)
	add(was.Acts != now.Acts, "sign-in "+was.Acts+" to "+now.Acts)
	add(client && was.Acts == now.Acts, "Rights")
	add(was.Share.Mode != now.Share.Mode || !sameSet(was.Share.Users, now.Share.Users), "sharing")
	add(was.Slug != now.Slug, "short name")
	// As JSON: the cells hold any value, and a stored number has another Go type than one from a body.
	wl, _ := json.Marshal(layoutOf(was))
	nl, _ := json.Marshal(layoutOf(now))
	add(!bytes.Equal(wl, nl), "layout")
	add(!reflect.DeepEqual(was.TieLines, now.TieLines), "tie lines")
	add(!reflect.DeepEqual(was.HideFromDirectory, now.HideFromDirectory), "directory")
	if len(parts) == 0 {
		return "no change"
	}
	return strings.Join(parts, ", ")
}

// unsavedNote names the fields that a save left out and why, never a value. A key that Sode does not know is the
// browser's own text, so it stays out.
func unsavedNote(res map[string]fieldResult, cfg config.Config) string {
	var out []string
	for _, key := range slices.Sorted(maps.Keys(res)) {
		r := res[key]
		if r.Reason == "" {
			continue
		}
		label := "unknown field"
		if f, ok := lookupField(key); ok {
			switch {
			case fieldLabels[key] != "":
				label = fieldLabels[key]
			case f.action: // it has no label: it is a press, not a field
				label = sectionNames[f.section]
			default:
				label = cleanText(itemLabel(key, cfg, cfg), 80)
			}
		}
		out = append(out, label+" ("+r.Reason+")")
	}
	if len(out) == 0 {
		return ""
	}
	return "; not saved: " + firstOf(out)
}

package app

import (
	"fmt"
	"strings"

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

// firstOf lists labels up to freeShown, then a count of the others.
func firstOf(labels []string) string {
	shown := labels[:min(len(labels), freeShown)]
	text := strings.Join(shown, ", ")
	if more := len(labels) - len(shown); more > 0 {
		text += fmt.Sprintf(" and %d more", more)
	}
	return text
}

// refusedNote is what a message that the policy refused asked for.
func (a *App) refusedNote(m *inMsg) string {
	var parts []string
	list := func(noun string, dsts []protectDst) {
		n := len(dsts)
		var labels []string
		for _, d := range dsts[:min(n, freeShown)] {
			labels = append(labels, a.dstLabelsOn(d.Router, d.Dst)...)
		}
		text := firstOf(append(labels, make([]string, n-len(labels))...))
		parts = append(parts, fmt.Sprintf("%d %s: %s", n, plural(n, noun, noun+"s"), text))
	}
	if len(m.Items) > 0 {
		var dsts []protectDst
		for _, it := range m.Items {
			dsts = append(dsts, protectDst{Dst: it.Dst, Router: a.itemRouter(it)})
		}
		list("take", dsts)
	}
	if reqs, err := m.Protect.reqs(); err == nil {
		list("destination", reqs)
	}
	if m.Approval != nil {
		parts = append(parts, "Approval by "+typedUser(a.r().cfg, m.Approval.User))
	}
	return strings.Join(parts, "; ")
}

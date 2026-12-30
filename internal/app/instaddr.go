package app

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// The rule of browseraddr.go for the instances of a panel (docs/agents/panels.md, Addresses). An instance with no name
// goes by its address, and the calls that act on an instance name it. So another reader gets a stand-in that these
// calls accept.

// seesAddrs: cl is a page of Sode with an Administrator signed in. Each other key is a program's.
func (a *App) seesAddrs(cl *apiCtx) bool {
	if cl.Key == nil || cl.Actor.Kind != actorUser || a.keys.sessionOf(cl.Key.ID) == "" {
		return false
	}
	cfg := a.r().cfg
	u, ok := cfg.FindUserByID(cl.Actor.User)
	if !ok {
		return false
	}
	role, _ := cfg.ActsAs(u)
	return role == config.RoleAdministrator
}

const instAliasPrefix = "browser "

// instAlias is device, or its stand-in when it holds an address. The case does not count, as in the monitor.
func instAlias(device string) string {
	if hideAddrs(device) == device {
		return device
	}
	m := hmac.New(sha256.New, whoKey)
	m.Write([]byte("instance\n" + strings.ToLower(device)))
	return instAliasPrefix + hex.EncodeToString(m.Sum(nil)[:5])
}

func instAliases(devices []string) []string {
	out := make([]string, len(devices))
	for i, d := range devices {
		out[i] = instAlias(d)
	}
	slices.Sort(out)
	return out
}

// instShown is device as cl gets it.
func (a *App) instShown(cl *apiCtx, device string) string {
	if a.seesAddrs(cl) {
		return device
	}
	return instAlias(device)
}

// textShown is a refusal as cl gets it.
func (a *App) textShown(cl *apiCtx, s string) string {
	if a.seesAddrs(cl) {
		return s
	}
	return hideAddrs(s)
}

// fromAlias gives the name in held that name stands for, else name.
func fromAlias(name string, held []string) string {
	if !strings.HasPrefix(strings.ToLower(name), instAliasPrefix) || slices.ContainsFunc(held, func(h string) bool { return strings.EqualFold(h, name) }) {
		return name
	}
	for _, h := range held {
		if strings.EqualFold(instAlias(h), name) {
			return h
		}
	}
	return name
}

var aliasShape = regexp.MustCompile(`(?i)^browser [0-9a-f]{10}$`)

// staleAlias answers 409 for a stand-in that names no instance, as after a restart, and says whether it did. A watch or
// a hidden row of it would do nothing.
func (m *panelMon) staleAlias(w http.ResponseWriter, id, name string) bool {
	if !aliasShape.MatchString(name) || slices.ContainsFunc(m.instNames(id), func(h string) bool { return strings.EqualFold(h, name) }) {
		return false
	}
	apiFail(w, http.StatusConflict, "conflict", "no instance has the name "+name+" now. Read the panel again")
	return true
}

// instNamed is fromAlias over each name that panel id has in the monitor. A watch or a hidden row can name an instance
// that the monitor does not hold.
func (m *panelMon) instNamed(id, name string) string { return fromAlias(name, m.instNames(id)) }

func (m *panelMon) instNames(id string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var held []string
	for _, in := range m.inst[id] {
		held = append(held, in.device)
	}
	for _, sets := range []map[string]map[string]bool{m.watch, m.leftOut, m.hide} {
		for _, set := range sets {
			for k := range set {
				if wid, inst := splitWatchKey(k); wid == id && inst != "" {
					held = append(held, inst)
				}
			}
		}
	}
	return held
}

// keyNamed is fromAlias over the keys and setup links of owner.
func (a *App) keyNamed(owner keyOwner, name string) string {
	var held []string
	for _, k := range a.keys.instanceKeys(owner) {
		held = append(held, k.Name)
	}
	return fromAlias(name, held)
}

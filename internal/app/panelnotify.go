package app

import (
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// offlineRow is one alert. Instance is the lost device (lowercased), and empty when the whole panel is offline. The page
// sends it back with panelAlarm.
type offlineRow struct {
	Panel    string    `json:"panel"`
	Name     string    `json:"name"`
	Device   string    `json:"device"`
	Instance string    `json:"instance,omitempty"`
	Since    time.Time `json:"since"`
	Secs     int       `json:"secs"` // since Since as it is sent, so the page needs no clock of the server
}

// offlineKeys turns a user's uncleared watch keys into rows, each outage one time. A watch of the whole panel gives one row
// with the latest lost device when no device counts. Else it gives each lost device that the user did not leave out.
// An instance watch is offline when that device was lost and does not count.
func (m *panelMon) offlineKeys(user string) []offlineRow {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, now := strings.ToLower(user), m.now()
	var rows []offlineRow
	one := func(id, inst string, in *monInst) {
		if in != nil && in.lost && !in.live(now) && !m.clear[u][watchKey(id, inst)] {
			rows = append(rows, offlineRow{Panel: id, Device: in.device, Instance: inst, Since: in.seen.UTC()})
		}
	}
	for k := range m.watch[u] {
		id, inst := splitWatchKey(k)
		switch {
		case inst != "" && !m.watch[u][id]:
			one(id, inst, m.inst[id][inst])
		case inst != "":
			// The watch of the whole panel has it.
		case m.onlineLocked(id, now):
			for d, in := range m.inst[id] {
				if !m.leftOut[u][watchKey(id, d)] {
					one(id, d, in)
				}
			}
		case !m.clear[u][k]:
			var last *monInst
			for _, in := range m.inst[id] {
				if in.lost && (last == nil || in.seen.After(last.seen)) {
					last = in
				}
			}
			if last != nil {
				rows = append(rows, offlineRow{Panel: id, Device: last.device, Since: last.seen.UTC()})
			}
		}
	}
	return rows
}

// mayWatch: the owner, or a Trusted user (read live), can watch a panel. user is an id.
func (a *App) mayWatch(user string, p Panel) bool {
	if user != "" && p.Owner == user {
		return true
	}
	return a.trusted(user)
}

// offlineFor is the alerts of user (an id), newest loss first.
func (a *App) offlineFor(user string) []offlineRow {
	rows := []offlineRow{}
	for _, r := range a.mon.offlineKeys(user) {
		if p, ok := a.panels.Get(r.Panel); ok && a.mayWatch(user, p) {
			r.Name = p.Name
			rows = append(rows, r)
		}
	}
	slices.SortFunc(rows, func(x, y offlineRow) int {
		if c := y.Since.Compare(x.Since); c != 0 {
			return c
		}
		return strings.Compare(x.Panel+x.Instance, y.Panel+y.Instance)
	})
	return rows
}

type panelsOfflineMsg struct {
	T       string       `json:"t"` // "panelsOffline"
	Offline []offlineRow `json:"offline"`
}

type panelNoticeMsg struct {
	T       string `json:"t"` // "panelNotice"
	State   string `json:"state"`
	Panel   string `json:"panel"`
	Name    string `json:"name"`
	Device  string `json:"device"`
	Secs    int    `json:"secs"`
	Offline bool   `json:"offline"`
}

// pushPanelsOfflineMu tells a signed-in connection which of its watched panels are offline, so a
// reload or a late sign-in still shows the badge. Never in the hello (the watch list is the user's
// own). Only a change is sent. Caller holds mu.
func (a *App) pushPanelsOfflineMu(c *client) {
	var msg string
	var rows []offlineRow
	if u := c.u.user.Load(); u != nil && a.userOKMu(c, a.r().cfg) {
		if rows = a.offlineFor(u.ID); len(rows) > 0 {
			if a.roleMu(c) != config.RoleAdministrator {
				for i := range rows {
					rows[i].Device, rows[i].Instance = instAlias(rows[i].Device), instAlias(rows[i].Instance)
				}
			}
			j, _ := json.Marshal(panelsOfflineMsg{T: "panelsOffline", Offline: rows})
			msg = string(j)
		}
	}
	if msg == c.u.offline {
		return
	}
	c.u.offline = msg // without the seconds, which are no change
	now := a.mon.now()
	for i := range rows {
		rows[i].Secs = int(now.Sub(rows[i].Since).Seconds())
	}
	if len(rows) == 0 {
		rows = []offlineRow{}
	}
	j, _ := json.Marshal(panelsOfflineMsg{T: "panelsOffline", Offline: rows})
	a.deliver(c, j)
}

// monNotify tells every watcher who can still watch the panel: a notice and an updated badge.
func (a *App) monNotify(ev monEvent) {
	p, ok := a.panels.Get(ev.panel)
	if !ok {
		a.mon.forget(ev.panel, true)
		return
	}
	a.mon.unclear(ev.panel, ev.device)
	why, result, note := "panelLost", "lost", fmt.Sprintf("%s: missed its keepalive for %ds", panelTag(p, ev.device), ev.secs)
	if ev.state == "back" {
		why, result, note = "panelBack", "ok", fmt.Sprintf("%s: is back after %ds", panelTag(p, ev.device), ev.secs)
	}
	if ev.offline && ev.state == "lost" {
		note += "; no device is online"
	}
	a.apiEvent(sodeActor, why, result, note, nil)
	// [0] is for the pages of an Administrator, [1] for the others.
	notice := func(offline bool) (forms [2][]byte) {
		for i, device := range []string{ev.device, instAlias(ev.device)} {
			forms[i], _ = json.Marshal(panelNoticeMsg{T: "panelNotice", State: ev.state, Panel: p.ID, Name: p.Name, Device: device, Secs: ev.secs, Offline: offline})
		}
		return forms
	}
	// Someone who watches only this device is told about the device, never that the panel is offline.
	whole, one := notice(ev.offline), notice(false)
	allowed := map[string][2][]byte{}
	for w, all := range a.mon.watchersOf(p.ID, ev.device, ev.offline) {
		if u, ok := a.r().cfg.FindUserByID(w); ok && a.mayWatch(u.ID, p) {
			allowed[u.ID] = one
			if all {
				allowed[u.ID] = whole
			}
		}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	cfg := a.r().cfg
	for c := range a.clients {
		if u := c.u.user.Load(); u != nil && a.userOKMu(c, cfg) {
			if b, ok := allowed[u.ID]; ok {
				i := 1
				if a.roleMu(c) == config.RoleAdministrator {
					i = 0
				}
				a.deliver(c, b[i])
			}
		}
	}
	a.pushOfflineAllMu()
}

func (a *App) pushOfflineAllMu() {
	for c := range a.clients {
		a.pushPanelsOfflineMu(c)
	}
}

// serveAlarm is an action of an alert: {"t":"panelAlarm","panel":id,"instance":device,"action":"clear"|"stop"}.
// instance is empty for the whole panel. clear hides that outage from the user's alerts until the panel's next notice;
// stop ends those notices. A signed-in user, not under the Lock, and only a panel they can watch and do watch.
func (a *App) serveAlarm(c *client, m *inMsg) {
	u, err := a.ownUser(c)
	if err != nil {
		return
	}
	p, ok := a.panels.Get(m.Panel)
	m.Instance = a.mon.instNamed(m.Panel, m.Instance)
	if !ok || !a.mayWatch(u.ID, p) || !a.mon.toldOf(u.ID, p.ID, m.Instance) {
		return
	}
	switch m.Action {
	case "clear":
		a.mon.clearAlarm(u.ID, p.ID, m.Instance)
	case "stop":
		stop := func() error { return a.mon.stopPanel(u.ID, p.ID) }
		if m.Instance != "" {
			stop = func() error { return a.mon.setWatchInst(u.ID, p.ID, m.Instance, false) }
		}
		if err := stop(); err != nil {
			log.Printf("panels: watches not saved: %v", err)
			return
		}
		if m.Instance != "" && a.mon.watching(u.ID, p.ID) && !a.mon.online(p.ID) {
			// The press was on the alert of the whole panel. That alert goes, and the next outage of the panel still shows.
			a.mon.clearAlarm(u.ID, p.ID, "")
		}
	default:
		return
	}
	a.command(c, "panelAlarm", "ok", m.Action+" "+panelTag(p, m.Instance), nil)
	a.mu.Lock()
	a.pushOfflineAllMu()
	a.mu.Unlock()
}

// toldOf: user gets notices about the panel, or about this instance of it. With a watch of the whole panel, the
// instance must be one that Sode knows, so the stored list holds no made-up names.
func (m *panelMon) toldOf(user, id, inst string) bool {
	names := m.instNames(id)
	m.mu.Lock()
	defer m.mu.Unlock()
	set := m.watch[strings.ToLower(user)]
	if inst == "" {
		return slices.ContainsFunc(slices.Collect(maps.Keys(set)), func(k string) bool { wid, _ := splitWatchKey(k); return wid == id })
	}
	return set[watchKey(id, inst)] || set[id] && slices.ContainsFunc(names, func(h string) bool { return strings.EqualFold(h, inst) })
}

package app

import (
	"log"
	"maps"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
	"gopkg.in/yaml.v3"
)

// Watches live in panelwatch.yaml, never in a panel file, so a panel save cannot drop another user's watch.

// saveWatches runs change under mu. When change says that a watch is new or gone, it writes the file after it releases
// mu. App.mu is taken before mu in some places, so mu is never held for the disk.
func (m *panelMon) saveWatches(change func() bool) error {
	m.fileMu.Lock()
	defer m.fileMu.Unlock()
	m.mu.Lock()
	changed := change()
	by := map[string][]string{}
	for u, set := range m.watch {
		if len(set) == 0 {
			continue
		}
		by[u] = slices.Sorted(maps.Keys(set))
		for _, k := range slices.Sorted(maps.Keys(m.leftOut[u])) {
			by[u] = append(by[u], leftOutMark+k)
		}
	}
	m.mu.Unlock()
	if !changed || m.path == "" {
		return nil
	}
	b, err := yaml.Marshal(by)
	if err != nil {
		return err
	}
	return config.AtomicWrite(m.path, b)
}

// logWatches is saveWatches for a caller with no one to tell.
func (m *panelMon) logWatches(change func() bool) {
	if err := m.saveWatches(change); err != nil {
		log.Printf("panels: watches not saved: %v", err)
	}
}

// watchKey names one watch: a panel id alone for the whole panel, or "<id>/<device lowercased>" for
// one instance. A panel id has no slash, so the first one splits them. Stored as is in panelwatch.yaml,
// which is why an older file of plain ids still loads.
func watchKey(id, inst string) string {
	if inst = strings.ToLower(strings.TrimSpace(inst)); inst != "" {
		return id + "/" + inst
	}
	return id
}

// leftOutMark is before the watch key of a left-out instance in panelwatch.yaml. No panel id has a space, so an older
// Sode skips such a line.
const leftOutMark = "except "

func splitWatchKey(k string) (id, inst string) {
	id, inst, _ = strings.Cut(k, "/")
	return id, inst
}

func (m *panelMon) watching(user, id string) bool { return m.watchingInst(user, id, "") }

func (m *panelMon) watchingInst(user, id, inst string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.watch[strings.ToLower(user)][watchKey(id, inst)]
}

func (m *panelMon) watchedInstances(user, id string) []string { return m.instKeys(m.watch, user, id) }

func (m *panelMon) leftOutInstances(user, id string) []string {
	return m.instKeys(m.leftOut, user, id)
}

func (m *panelMon) instKeys(sets map[string]map[string]bool, user, id string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []string{}
	for k := range sets[strings.ToLower(user)] {
		if wid, inst := splitWatchKey(k); wid == id && inst != "" {
			out = append(out, inst)
		}
	}
	slices.Sort(out)
	return out
}

// setWatchInst with a watch of the whole panel leaves the instance out when off, and takes it in again when on. The end
// of the panel's watch forgets which ones it left out.
func (m *panelMon) setWatchInst(user, id, inst string, on bool) error {
	return m.saveWatches(func() bool {
		u, k := strings.ToLower(user), watchKey(id, inst)
		switch {
		case on && m.leftOut[u][k]:
			delete(m.leftOut[u], k)
		case on:
			put(m.watch, u, k)
		default:
			delete(m.watch[u], k)
			if inst == "" {
				dropPanelKeys(m.leftOut[u], id)
			} else if m.watch[u][id] {
				put(m.leftOut, u, k)
			}
		}
		return true
	})
}

// stopPanel ends each watch that user has of the panel and its instances.
func (m *panelMon) stopPanel(user, id string) error {
	return m.saveWatches(func() bool {
		u := strings.ToLower(user)
		dropPanelKeys(m.watch[u], id)
		dropPanelKeys(m.leftOut[u], id)
		return true
	})
}

func put(sets map[string]map[string]bool, u, k string) {
	if sets[u] == nil {
		sets[u] = map[string]bool{}
	}
	sets[u][k] = true
}

// dropPanelKeys deletes each key of the panel from set, and says whether there was one.
func dropPanelKeys(set map[string]bool, id string) (changed bool) {
	for k := range set {
		if wid, _ := splitWatchKey(k); wid == id {
			delete(set, k)
			changed = true
		}
	}
	return changed
}

// watchersOf maps, by lowercased name, who is told about a device of panel id. The value is true for
// a whole-panel watch and false for one that names only this device. whole: the notice is about the whole panel, so a
// left-out device counts too.
func (m *panelMon) watchersOf(id, device string, whole bool) map[string]bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string]bool{}
	for u, set := range m.watch {
		if set[id] {
			if whole || !m.leftOut[u][watchKey(id, device)] {
				out[u] = true
			}
		} else if set[watchKey(id, device)] {
			out[u] = false
		}
	}
	return out
}

// clearAlarm hides one watch's current outage from the user's banner and badge until the next
// notice about that panel. The whole panel's outage hides its instances with it.
func (m *panelMon) clearAlarm(user, id, inst string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u := strings.ToLower(user)
	put(m.clear, u, watchKey(id, inst))
	if inst != "" {
		return
	}
	for d, in := range m.inst[id] {
		if in.lost {
			put(m.clear, u, watchKey(id, d))
		}
	}
}

// unclear makes a new notice show again: the panel's own outage, and the device's when it has one.
func (m *panelMon) unclear(id, device string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.unclearLocked(id, device)
}

// unclearLocked with no device drops every clear of the panel.
func (m *panelMon) unclearLocked(id, device string) {
	for _, set := range m.clear {
		if device == "" {
			for k := range set {
				if wid, _ := splitWatchKey(k); wid == id {
					delete(set, k)
				}
			}
			continue
		}
		delete(set, id)
		delete(set, watchKey(id, device))
	}
}

// Watches are keyed by user id, so a rename keeps them.
func (m *panelMon) dropUsers(removed map[string]bool) {
	m.logWatches(func() (changed bool) {
		for id := range m.watch {
			if removed[id] {
				delete(m.watch, id)
				delete(m.leftOut, id)
				changed = true
			}
		}
		return changed
	})
}

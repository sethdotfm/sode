package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// record writes e. Every caller names the router of e in Router, from the unit of the entry. This is so for a take, a
// Protect, an External change and a found change. record never gives a blank Router the default router. An entry
// of a router that a save removed keeps its UID, so a Redo of it cannot go to the first router.
func (a *App) record(e *logstore.Entry) {
	r := a.r()
	rc := r.routerOf(e.Router)
	e.Router, e.RouterTitle = rc.UID, rc.Title
	a.hist.Append(e) // an entry that the file does not take stays in memory with its id: tellUnsaved
	name := r.cfg.RouterName(rc)
	if _, ok := r.cfg.RouterByUID(rc.UID); !ok && rc.UID != "" {
		name = "removed router"
	}
	log.Printf("%s: %s", name, e.LogLine(rc.NumberOffset))
	a.mu.Lock()
	a.histChangedMu(recentMsg{T: "entry", E: e})
	a.mu.Unlock()
	a.tellUnsaved()
}

// tellUnsaved tells each page when the History file does not take entries, how many wait, and when it works again.
// Takes go on all that time. The tick calls it too, for a disk that does not answer and for a write that Retry did.
func (a *App) tellUnsaved() {
	a.mu.Lock()
	defer a.mu.Unlock()
	was := a.unsaved
	n, why := a.hist.Unsaved()
	if a.unsaved = (historyUnsaved{n, why}); a.unsaved == was {
		return
	}
	a.broadcast(historyUnsavedMsg{T: "historyUnsaved", historyUnsaved: a.unsaved})
	switch {
	case was.N == 0:
		e := event(kindServer, "historyNotSaved", "", "error")
		e.Err = why
		a.logEvent(e)
	case n == 0:
		a.logEvent(event(kindServer, "historySaved", "", "ok"))
	}
}

// historyDropped writes the row that says what the size cap of History took out. lost: these entries waited for the
// disk, and too many did.
func (a *App) historyDropped(n int, last time.Time, lost bool) {
	e := event(kindServer, "historyCap", "", "ok")
	if lost {
		e = event(kindServer, "historyLost", "", "error")
	}
	e.Note = fmt.Sprintf("%d %s, up to %s", n, plural(n, "entry", "entries"), last.UTC().Format("2006-01-02 15:04 UTC"))
	a.logEvent(e)
}

// histChangedMu tells each page of a change in History, after the store has the change. Caller holds mu.
func (a *App) histChangedMu(m any) {
	a.histGen.Add(1)
	var narrow any
	if r, ok := m.(recentMsg); ok && r.E != nil {
		if e, had := pageEntry(*r.E); had {
			narrow = recentMsg{T: r.T, E: &e, Update: r.Update}
		}
	}
	a.sendForms(m, narrow)
	a.streamFan(m)
}

const historyPage = 10

func (a *App) ClearHistory(who string) (int, error) {
	n, err := a.hist.Clear()
	if err != nil {
		log.Printf("history: clear: %v", err)
		return 0, errors.New("the History file cannot be written, so nothing was cleared")
	}
	log.Printf("history: cleared by %s", who)
	a.mu.Lock()
	for _, u := range a.units() {
		u.ext.lateRoute, u.ext.lateHits = map[ownKey][]lateRoute{}, nil // their entries are gone
	}
	a.histChangedMu(simpleMsg{T: "historyCleared"})
	a.mu.Unlock()
	return n, nil
}

const historyMax = 500

// A search on the page asks up to 40 pages of 500 at once (web/history.js SEARCH_PAGES), so the burst covers one.
const (
	historyBurst = 20000
	historyRate  = 5000 // entries a second
)

// histPace: owned by the one history call that holds busy.
type histPace struct {
	busy   atomic.Bool
	tokens float64
	at     time.Time
}

// historyPaced: the wait before a page of n entries. It charges n now, so a wait also slows the next page.
func (a *App) historyPaced(p *histPace, n int, now time.Time) time.Duration {
	if p.at.IsZero() {
		p.tokens = float64(a.histBurst)
	} else {
		p.tokens = min(float64(a.histBurst), p.tokens+now.Sub(p.at).Seconds()*float64(a.histRate))
	}
	p.at = now
	p.tokens -= float64(n)
	if p.tokens >= 0 {
		return 0
	}
	return time.Duration(-p.tokens / float64(a.histRate) * float64(time.Second))
}

// history is open on a locked page. So one connection gets one page at a time, and a page asked during another is
// dropped: the page itself never asks two (histLoading).
func (a *App) history(c *client, before, n int) {
	if !c.hist.busy.CompareAndSwap(false, true) {
		return
	}
	defer c.hist.busy.Store(false)
	if n <= 0 {
		n = historyPage
	}
	n = min(n, historyMax)
	if d := a.historyPaced(&c.hist, n, time.Now()); d > 0 {
		time.Sleep(d)
	}
	entries, err := a.hist.Page(before, n)
	if err != nil {
		log.Printf("history: %v", err)
	}
	admin := a.role(c) == config.RoleAdministrator
	if !admin {
		entries, _ = pageEntries(entries)
	}
	b, _ := json.Marshal(historyMsg{T: "history", Before: before, Entries: entries, More: a.morePages(entries)})
	a.mu.Lock()
	defer a.mu.Unlock()
	// After a change of the Role in the meantime, syncHistoryMu has replaced the page's History.
	if (a.roleMu(c) == config.RoleAdministrator) == admin {
		a.deliver(c, b)
	}
}

func (a *App) morePages(page []logstore.Entry) bool {
	return len(page) > 0 && page[len(page)-1].ID > a.hist.First()
}

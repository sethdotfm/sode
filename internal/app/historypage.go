package app

import (
	"errors"
	"log"
	"sync/atomic"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

// record writes e. Every caller names the router of e in Router, from the unit of the entry. This is so for a take, a
// Protect, an External change and a found change. record never gives a blank Router the default router. An entry
// of a router that a save removed keeps its UID, so a Redo of it cannot go to the first router.
func (a *App) record(e *logstore.Entry) {
	r := a.r()
	rc := r.routerOf(e.Router)
	e.Router, e.RouterTitle = rc.UID, rc.Title
	if err := a.hist.Append(e); err != nil {
		log.Printf("history: %v", err)
	}
	name := r.cfg.RouterName(rc)
	if _, ok := r.cfg.RouterByUID(rc.UID); !ok && rc.UID != "" {
		name = "removed router"
	}
	log.Printf("%s: %s", name, e.LogLine(rc.NumberOffset))
	a.mu.Lock()
	a.histChangedMu(recentMsg{T: "entry", E: e})
	a.mu.Unlock()
}

// histChangedMu tells each page of a change in History, after the change is in the file. Caller holds mu.
func (a *App) histChangedMu(m any) {
	a.histGen.Add(1)
	a.broadcast(m)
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
	a.reply(c, historyMsg{T: "history", Before: before, Entries: entries, More: morePages(entries)})
}

func morePages(page []logstore.Entry) bool { return len(page) > 0 && page[len(page)-1].ID > 0 }

package app

import (
	"slices"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

type ownKey struct{ dst, wire, src int }

// ownership: connects our takes sent (own) and routes of takes that gave up. If a late
// answer arrives for such a route, it claims it (late, lateRoute, lateHits). Guarded by App.mu.
type ownership struct {
	own       map[ownKey]time.Time   // our takes' connects → when to stop treating them as ours
	late      map[ownKey]time.Time   // finished takes' unconfirmed routes → until when a tally of one is ours
	lateRoute map[ownKey][]lateRoute // finished takes' unconfirmed routes, with the history entry to amend if one turns up
	lateHits  []lateHit              // late answers awaiting their entry's amendment (flushLate)
}

func (o *ownership) ownAnswer(k ownKey, now time.Time) bool {
	if until, ok := o.own[k]; ok {
		delete(o.own, k)
		if now.Before(until) {
			return true
		}
	}
	return false
}

// flushExt writes the External burst of each router that is quiet or has gone on too long. Each router has its own
// burst, own keys and causes, so an External follow never crosses routers.
func (a *App) flushExt() {
	a.flushLate()
	var es []*logstore.Entry
	a.mu.Lock()
	now := time.Now()
	for _, u := range a.units() {
		burst, first, ok := u.ext.flush(now)
		if !ok {
			continue
		}
		ue := u.extEntries(burst, first)
		a.noteAlso(u, ue)
		es = append(es, ue...)
	}
	a.mu.Unlock()
	for _, e := range es {
		a.record(e)
	}
}

func (o *ownership) expire(now time.Time) {
	for k, lts := range o.lateRoute {
		lts = slices.DeleteFunc(lts, func(lt lateRoute) bool { return now.After(lt.until) })
		if len(lts) == 0 {
			delete(o.lateRoute, k)
		} else {
			o.lateRoute[k] = lts
		}
	}
	for k, until := range o.own {
		if now.After(until) {
			delete(o.own, k)
		}
	}
	for k, until := range o.late {
		if now.After(until) {
			delete(o.late, k)
		}
	}
}

package app

import (
	"slices"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

type ownKey struct{ dst, wire, src int }

// sharedKeyFor: how long a key waits when the takes that made it are over and the router confirmed them. Routers
// announce only changes, so the answer to a second take of one route comes at once or never.
const sharedKeyFor = time.Second

// ownership: connects our takes sent (own) and routes of takes that gave up. If a late
// answer arrives for such a route, it claims it (late, lateRoute, lateHits). Guarded by App.mu.
type ownership struct {
	own       map[ownKey]time.Time   // our takes' connects → when to stop treating them as ours
	shared    map[ownKey]int         // the other takes in flight that wait for the same answer: a key is used up one time for each
	late      map[ownKey]time.Time   // finished takes' unconfirmed routes → until when a tally of one is ours
	lateRoute map[ownKey][]lateRoute // finished takes' unconfirmed routes, with the history entry to amend if one turns up
	lateHits  []lateHit              // late answers awaiting their entry's amendment (flushLate)
}

func (o *ownership) ownAnswer(k ownKey, now time.Time) bool {
	until, ok := o.own[k]
	if !ok {
		return false
	}
	if !now.Before(until) {
		o.dropAll(k)
		return false
	}
	o.drop(k)
	return true
}

// share makes the key of one take, or adds the take to a key that waits.
func (o *ownership) share(k ownKey, until, now time.Time) {
	if was, ok := o.own[k]; ok && now.Before(was) {
		o.shared[k]++
	} else {
		delete(o.shared, k)
	}
	o.own[k] = until
}

// drop takes one take from a key. The last one takes the key away.
func (o *ownership) drop(k ownKey) {
	if o.shared[k] > 0 {
		o.shared[k]--
		return
	}
	o.dropAll(k)
}

func (o *ownership) dropAll(k ownKey) {
	delete(o.own, k)
	delete(o.shared, k)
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
			o.dropAll(k)
		}
	}
	for k, until := range o.late {
		if now.After(until) {
			delete(o.late, k)
		}
	}
}

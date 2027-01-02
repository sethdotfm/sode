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
	own       map[ownKey]time.Time     // our takes' connects → when to stop treating them as ours
	askers    map[ownKey][]*routeLevel // the levels that wait for the answer of an own key, in the order that their takes registered
	turn      int                      // the last take that registered
	late      map[ownKey]time.Time     // finished takes' unconfirmed routes → until when a tally of one is ours
	lateRoute map[ownKey][]lateRoute   // finished takes' unconfirmed routes, with the history entry to amend if one turns up
	lateHits  []lateHit                // late answers awaiting their entry's amendment (flushLate)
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
	// The router answers in the order of the connects, so this is the answer to the first one.
	if ls := o.askers[k]; len(ls) > 1 {
		o.askers[k] = ls[1:]
	} else {
		o.dropAll(k)
	}
	return true
}

// share makes the key of level l, or adds l to a key that waits. Two takes of one route each get an answer when another
// take comes between them.
func (o *ownership) share(k ownKey, l *routeLevel, until, now time.Time) {
	if was, ok := o.own[k]; ok && !now.Before(was) {
		o.dropAll(k)
	}
	o.own[k] = until
	ls := o.askers[k]
	if slices.Contains(ls, l) {
		return
	}
	i := len(ls)
	for i > 0 && ls[i-1].turn > l.turn {
		i--
	}
	o.askers[k] = slices.Insert(slices.Clone(ls), i, l)
}

// drop takes l from the key. The key goes when no other level waits. A level that got its answer has no part in it.
func (o *ownership) drop(k ownKey, l *routeLevel) {
	i := slices.Index(o.askers[k], l)
	if i < 0 {
		return
	}
	if len(o.askers[k]) == 1 {
		o.dropAll(k)
		return
	}
	o.askers[k] = slices.Delete(slices.Clone(o.askers[k]), i, i+1)
}

// endSoon shortens a key when each take that waits for it is over. A level of a native salvo keeps its own time
// (unregister).
func (o *ownership) endSoon(k ownKey) {
	ls := o.askers[k]
	if len(ls) == 0 || slices.ContainsFunc(ls, func(l *routeLevel) bool { return !l.over || l.native }) {
		return
	}
	if soon := time.Now().Add(sharedKeyFor); soon.Before(o.own[k]) {
		o.own[k] = soon
	}
}

func (o *ownership) dropAll(k ownKey) {
	delete(o.own, k)
	delete(o.askers, k)
}

// flushExt writes the External burst of each router that is quiet or has gone on too long. Each router has its own
// burst, own keys and causes, so an External follow never crosses routers.
func (a *App) flushExt() {
	a.flushLate()
	a.recordExt(false)
}

// recordExt writes the bursts that are over, or with last every burst.
func (a *App) recordExt(last bool) {
	var es []*logstore.Entry
	a.mu.Lock()
	now := time.Now()
	for _, u := range a.units() {
		burst, first, ok := u.ext.flush(now)
		if last && !ok {
			burst, first, ok = u.ext.end()
		}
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

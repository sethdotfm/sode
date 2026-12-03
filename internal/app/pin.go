package app

import (
	"cmp"
	"errors"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

type pinState struct {
	n     int
	until time.Time // no tries before this
	last  time.Time // the last wrong PIN
	busy  bool      // a PIN is being checked
}

// pinPool: wrong-PIN count and rules for one user name's PINs. tryPin is the only mutator.
type pinPool struct {
	pinState
	wait   func(tries int) time.Duration // the wait after this many wrong PINs in a row; nil = no waits
	forget time.Duration                 // 0 = never
	what   string                        // names the pool in the log
}

const (
	pinFreeTries   = 4 // wrong PINs before waits start
	pinFirstWait   = 30 * time.Second
	pinMaxWait     = time.Hour
	userPinMaxWait = 5 * time.Minute
)

// userPinWait: first is App.pinFirstWait, which tests shorten.
func userPinWait(first time.Duration, n int) time.Duration {
	return doubling(first, min(userPinMaxWait, first<<10), n)
}

func doubling(first, most time.Duration, n int) time.Duration {
	if n <= pinFreeTries {
		return 0
	}
	w := first
	for i := pinFreeTries + 1; i < n && w < most; i++ {
		w *= 2
	}
	return min(w, most)
}

// The name pool is the outer limit. It waits only after nameExtraTries more wrong PINs than the address pool does.
// So the tries of a stranger at one address do not keep the user out.
const (
	nameExtraTries = 16
	addrPinsMax    = 4096 // address pools kept at once; past it, clean ones are dropped
)

// pinWaitMu: the waits of u's pools, or nil when the Wait after wrong PINs switch is off for u.
func (a *App) pinWaitMu(u *config.User, extra int) func(int) time.Duration {
	if u != nil {
		cfg := a.r().cfg
		live, ok := cfg.FindUserByID(u.ID) // u can be a sign-in copy with an old Role
		if !cfg.PinWaits && ok && live.Role != config.RoleAdministrator {
			return nil
		}
	}
	first := a.pinFirstWait
	return func(n int) time.Duration { return userPinWait(first, n-extra) }
}

// Keyed by user id, so a rename keeps the count. nil u is the shared pool for unknown names, which always waits.
func (a *App) userPoolMu(u *config.User) *pinPool {
	key := ""
	if u != nil {
		key = u.ID
	}
	p := a.userPins[key]
	if p == nil {
		p = &pinPool{what: "users", forget: pinMaxWait}
		a.userPins[key] = p
	}
	if u != nil {
		p.what = "user " + u.Name
	}
	p.wait = a.pinWaitMu(u, nameExtraTries)
	return p
}

// addrPoolMu: the tries at u's name from one address.
func (a *App) addrPoolMu(u *config.User, ip string) *pinPool {
	key := ip + " "
	if u != nil {
		key += u.ID
	}
	p := a.addrPins[key]
	if p == nil {
		if len(a.addrPins) >= addrPinsMax {
			for k, q := range a.addrPins {
				if !q.busy && time.Since(q.last) > q.forget {
					delete(a.addrPins, k)
				}
			}
		}
		p = &pinPool{forget: pinMaxWait}
		a.addrPins[key] = p
	}
	p.wait = a.pinWaitMu(u, 0)
	return p
}

// pinPoolsMu: the pools a try of u's PIN from c counts in, narrowest first. A connection signed in as u, or holding
// u's Lock, uses the own pool and not the name pool. So wrong tries from other browsers never keep u out of a Lock.
func (a *App) pinPoolsMu(c *client, u *config.User) []*pinPool {
	if s := c.u.user.Load(); u != nil && s != nil && s.ID == u.ID {
		p := a.ownPins[u.ID]
		if p == nil {
			p = &pinPool{forget: pinMaxWait}
			a.ownPins[u.ID] = p
		}
		p.wait, p.what = a.pinWaitMu(u, 0), "user "+u.Name
		return []*pinPool{p}
	}
	return []*pinPool{a.addrPoolMu(u, c.ip), a.userPoolMu(u)}
}

// provePin checks pin against hit in the pools of counts (hit when nil). It runs with mu free; the
// caller re-reads the user under its own lock (livePinMu), since the check can wait.
func (a *App) provePin(c *client, counts, hit *config.User, pin string) error {
	a.mu.Lock()
	ps := a.pinPoolsMu(c, cmp.Or(counts, hit))
	a.mu.Unlock()
	return a.tryPins(ps, c.ip, func() bool { return pinMatches(hit, pin) })
}

// livePinMu: hit as it is now; false when it is gone or has a new PIN.
func (a *App) livePinMu(hit *config.User) (config.User, bool) {
	live, ok := a.r().cfg.FindUserByID(hit.ID)
	return live, ok && live.Pin == hit.Pin
}

// waitWords gives a wait in words, rounded up to whole seconds so it never reads 0. Past 60 seconds it counts minutes
// ("5 minutes", "1 minute 30 seconds"). The lock shows the error as it is (wrongFeedback in web/lockrules.js), so a Go
// duration such as "1m30s" would reach the user.
func waitWords(d time.Duration) string {
	n := int(math.Ceil(d.Seconds()))
	if n <= 1 {
		return "1 second"
	}
	if n <= 60 {
		return fmt.Sprintf("%d seconds", n)
	}
	words := func(n int, unit string) string {
		if n == 1 {
			return "1 " + unit
		}
		return fmt.Sprintf("%d %ss", n, unit)
	}
	if n%60 == 0 {
		return words(n/60, "minute")
	}
	return words(n/60, "minute") + " " + words(n%60, "second")
}

func (a *App) tryPin(p *pinPool, from string, check func() bool) error {
	return a.tryPins([]*pinPool{p}, from, check)
}

// tryPins: a try must clear the wait of every pool, and counts in each. Only the first, narrowest pool holds one
// check at a time, so a stranger's tries never refuse the user's with "being checked". check runs with mu free, since
// hashing is slow; a caller that needs a stable state checks again under its own lock.
func (a *App) tryPins(ps []*pinPool, from string, check func() bool) error {
	a.mu.Lock()
	var left time.Duration
	for _, p := range ps {
		if p.forget > 0 && p.n > 0 && time.Since(p.last) > p.forget {
			p.n, p.until = 0, time.Time{}
		}
		if l := time.Until(p.until); p.wait != nil && l > left {
			left = l
		}
	}
	switch {
	case left > 0:
		a.mu.Unlock()
		return fmt.Errorf("too many wrong PINs; try again in %s", waitWords(left))
	case ps[0].busy:
		a.mu.Unlock()
		return errors.New("another PIN is being checked; try again")
	}
	ps[0].busy = true
	a.mu.Unlock()

	ok := check()

	a.mu.Lock()
	defer a.mu.Unlock()
	ps[0].busy = false
	if ok {
		for _, p := range ps {
			p.pinState = pinState{}
		}
		return nil
	}
	var wait time.Duration
	for _, p := range ps {
		p.n++
		p.last = time.Now()
		if p.wait == nil {
			p.until = time.Time{}
		} else if w := p.wait(p.n); w > 0 {
			p.until = time.Now().Add(w)
			wait = max(wait, w)
		}
	}
	last := ps[len(ps)-1]
	log.Printf("%s: wrong PIN from %s (%d in a row)", cmp.Or(last.what, "PIN"), from, last.n)
	if wait > 0 {
		return fmt.Errorf("wrong PIN; try again in %s", waitWords(wait))
	}
	return errors.New("wrong PIN")
}

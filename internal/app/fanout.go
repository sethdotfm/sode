package app

import (
	"encoding/json"
	"log"
	"strconv"
)

func (a *App) flush() {
	var save, check []func()
	defer func() { // runs after mu is released: no disk work under mu
		// In a queue, so a disk that does not answer does not stop the tick.
		for _, s := range save {
			a.disk.Do(s)
		}
		if len(check) == 0 {
			return
		}
		// Off the tick: the check waits for cfgMu, which a save holds across a PBKDF2 hash.
		run := func() {
			a.checkMu.Lock()
			defer a.checkMu.Unlock()
			for _, c := range check {
				c()
			}
		}
		if done, ok := a.writes.start("brokenCheck"); ok {
			go func() { defer done(); run() }()
		} else {
			run()
		}
	}()
	a.mu.Lock()
	defer a.mu.Unlock()
	tallied := false
	for _, u := range a.unitsInOrder(a.r()) {
		if len(u.router.pend) > 0 {
			a.broadcast(deltaMsg{T: "tally", U: u.router.pend, RouterUID: u.uid(), from: u})
			u.router.pend = nil
			tallied = true
		}
	}
	a.flushVia()
	a.flushPageVia(tallied)
	// Each router's protected message has Sode's record of that router; the message of a router after the first has
	// its UID.
	for _, u := range a.unitsInOrder(a.r()) {
		if len(u.router.pendProt) == 0 {
			continue
		}
		a.broadcast(a.protectMsgOf(u, u.router.pendProt))
		u.router.pendProt = nil
	}
	if len(a.pendSent) > 0 {
		a.broadcastSent(a.pendSent)
		a.pendSent = nil
	}
	save, check = a.namesTickMu()
	if ties := a.r().cfg.TieLines; a.tieChanges.due() {
		save = append(save, func() { a.tieChanges.write(ties) })
	}
}

// [[dst, level, value], ...]. A hello on a 2500 by 750 router holds 12750 of them.
// One marshal call for each cost more than all other parts of the hello.
func routeTriples(m map[int]map[int]int) json.RawMessage {
	b := make([]byte, 0, 2+16*len(m))
	b = append(b, '[')
	for d, t := range m {
		for l, v := range t {
			if len(b) > 1 {
				b = append(b, ',')
			}
			b = append(b, '[')
			b = strconv.AppendInt(b, int64(d), 10)
			b = append(b, ',')
			b = strconv.AppendInt(b, int64(l), 10)
			b = append(b, ',')
			b = strconv.AppendInt(b, int64(v), 10)
			b = append(b, ']')
		}
	}
	return append(b, ']')
}

// Caller holds mu.
func (a *App) broadcast(v any) {
	b, err := json.Marshal(v)
	if err != nil {
		log.Printf("marshal: %v", err)
		return
	}
	for c := range a.clients {
		a.deliver(c, b)
	}
	a.streamFan(v)
}

// Drops b if the browser cannot keep up. Caller holds mu.
func (a *App) deliver(c *client, b []byte) {
	if _, ok := a.clients[c]; !ok {
		return
	}
	select {
	case c.send <- b:
	default:
		log.Printf("ws %s: too slow, dropping", c.ip)
		delete(a.clients, c)
		close(c.send)
	}
}

func (a *App) reply(c *client, v any) {
	b, _ := json.Marshal(v)
	a.mu.Lock()
	a.deliver(c, b)
	a.mu.Unlock()
}

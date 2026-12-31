package app

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

// The Router link drops while a take waits for its confirms. The take ends then, and not at its own limit. After the
// link is back, the router's tally still amends the entry.
func TestLinkDropEndsATake(t *testing.T) {
	a := newTestApp(t)
	f := newFakeRouter(t, a)
	f.seed(5, 1, 0, 1, 2)
	f.ignore[5] = true
	u := a.firstUnit()
	u.routeTimeout = time.Minute
	done := runTake(a, routeReq{ID: 1, Src: 7, Dst: 5, Levels: []int{1, 2}})
	waitFor(t, "both connects", func() bool { return f.cmds(swp08.CmdExtConnect) >= 2 })
	f.drop(errors.New("no reply from router"))
	waitDone(t, done, 5*time.Second)
	es, _ := a.hist.Page(-1, 1)
	if len(es) != 1 || es[0].OK || es[0].Cut || !slices.Equal(es[0].Failed, []int{1, 2}) {
		t.Fatalf("take %+v", es)
	}
	a.onUnitState(u, swp08.StateUp, nil)
	for l := range 2 {
		a.onUnitMsg(u, swp08.ExtTally(0, l, 5, 7))
	}
	a.flushLate()
	es, _ = a.hist.Page(-1, 2)
	if len(es) != 1 || !es[0].OK || !slices.Equal(es[0].Late, []int{1, 2}) {
		t.Fatalf("after the link came back: %+v", es)
	}
}

func TestLinkDropEndsAProtect(t *testing.T) {
	a, f := protectApp(t)
	f.prot.deafSet[1] = true
	u := a.firstUnit()
	u.routeTimeout = time.Minute
	ana := signedClient(t, a, "Ana", "1234")
	out := make(chan protectOutcome, 1)
	go func() { out <- a.protectSet(ana, 4, nil) }()
	waitFor(t, "the Protect on levels 1 and 3", func() bool {
		a.mu.Lock()
		defer a.mu.Unlock()
		return len(u.router.protect[4]) == 2
	})
	f.drop(errors.New("no reply from router"))
	if e := protEntry(t, wait(t, "the Protect", out)); e.OK || !slices.Equal(e.Failed, []int{2}) {
		t.Errorf("entry %+v", e)
	}
}

// The link is checked each 2 s, but the Communication Log and the uptime graph get one good check each 10 s. A check
// with no answer always gets its row.
func TestKeepaliveRowsAreThin(t *testing.T) {
	a := newTestApp(t)
	u := a.firstUnit()
	t0 := time.Now()
	send := func(at time.Duration, reason swp08.Reason, result string) {
		u.sw.OnTx(swp08.TxEvent{Msg: swp08.ExtInterrogate(0, 0, 0), Why: swp08.Why{Reason: reason}, At: t0.Add(at), Tries: 1, Result: result})
	}
	for s := time.Duration(0); s < time.Minute; s += 2 * time.Second {
		send(s, swp08.ReasonKeepalive, swp08.TxAck)
	}
	if n := len(a.txq); n != 6 {
		t.Errorf("%d rows for a minute of good checks, want 6", n)
	}
	send(time.Minute, swp08.ReasonKeepalive, swp08.TxAck)
	n := len(a.txq)
	send(61*time.Second, swp08.ReasonKeepalive, swp08.TxNoAck)
	send(62*time.Second, swp08.ReasonConfirm, swp08.TxAck)
	if got := len(a.txq) - n; got != 2 {
		t.Errorf("%d rows for a check with no answer and a message, want 2", got)
	}
	// One slow answer shows also right after a good one, and a slow router gets no row for each check.
	n = len(a.txq)
	for s := 72 * time.Second; s < 82*time.Second; s += 2 * time.Second {
		u.sw.OnTx(swp08.TxEvent{Msg: swp08.ExtInterrogate(0, 0, 0), Why: swp08.Why{Reason: swp08.ReasonKeepalive}, At: t0.Add(s), Tries: 1, Ack: 900 * time.Millisecond, Result: swp08.TxAck})
		send(s+time.Second, swp08.ReasonKeepalive, swp08.TxAck)
	}
	if got := len(a.txq) - n; got != 2 {
		t.Errorf("%d rows for 10 s of slow and good checks, want one of each", got)
	}
}

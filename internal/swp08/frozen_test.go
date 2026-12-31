package swp08

import (
	"context"
	"net"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// These tests run the client with its real times, on the fake clock of synctest.

// frozenIn is the longest time from the router's last byte to the dropped link. It is 2 s of quiet, a check that can
// be 250 ms late, and three tries of 1 s.
const frozenIn = 5250 * time.Millisecond

// ignored is a command that the router says nothing to.
const ignored = 0x7E

// clockRouter answers one message after the other: an ACK, and a tally for an interrogate. work is how long it takes
// for each message.
type clockRouter struct {
	work   func(msg []byte) time.Duration
	frozen atomic.Bool
	lastTx atomic.Pointer[time.Time]
}

func (r *clockRouter) dial(context.Context, string) (net.Conn, error) {
	ours, theirs := net.Pipe()
	in := make(chan []byte, 4096) // as the TCP buffer: the router takes the bytes, also while it is busy or frozen
	go func() {
		defer close(in)
		var d Decoder
		buf := make([]byte, 4096)
		for {
			n, err := theirs.Read(buf)
			if err != nil {
				return
			}
			d.Feed(buf[:n], func(f Frame) {
				if f.Kind == KindMsg {
					in <- append([]byte(nil), f.Msg...)
				}
			})
		}
	}()
	go func() {
		for m := range in {
			if r.work != nil {
				time.Sleep(r.work(m))
			}
			if r.frozen.Load() || m[0] == ignored {
				continue
			}
			b := AckFrame
			if m[0] == CmdExtInterrogate {
				b = append(append([]byte(nil), AckFrame...), Encode(ExtTally(0, 0, 0, 1))...)
			}
			now := time.Now()
			r.lastTx.Store(&now)
			theirs.Write(b)
		}
		theirs.Close()
	}()
	return ours, nil
}

// clockLink runs a client on r and returns when the link is up. down gets the time of each drop.
func clockLink(t *testing.T, r *clockRouter) (c *Client, tx *txLog, down chan time.Time) {
	t.Helper()
	c = NewClient("router:8910", ExtInterrogate(0, 0, 0))
	c.dial = r.dial
	tx, down = &txLog{}, make(chan time.Time, 1000)
	up := make(chan struct{}, 1000)
	c.OnTx = tx.add
	c.OnState = func(s State, _ error) {
		switch s {
		case StateUp:
			up <- struct{}{}
		case StateDown:
			down <- time.Now()
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { c.Run(ctx); close(done) }()
	t.Cleanup(func() {
		cancel()
		<-done
		time.Sleep(time.Minute) // a router that is still busy ends
	})
	select {
	case <-up:
	case <-time.After(time.Minute):
		t.Fatal("the link never came up")
	}
	return c, tx, down
}

func frozenAfter(t *testing.T, r *clockRouter, down chan time.Time) time.Duration {
	t.Helper()
	select {
	case at := <-down:
		return at.Sub(*r.lastTx.Load())
	case <-time.After(time.Minute):
		t.Fatal("the frozen router was never dropped")
		return 0
	}
}

func TestFrozenRouterDropsWhileIdle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &clockRouter{}
		_, _, down := clockLink(t, r)
		time.Sleep(time.Minute)
		r.frozen.Store(true)
		if got := frozenAfter(t, r, down); got > frozenIn {
			t.Errorf("dropped %v after the last answer, want at most %v", got, frozenIn)
		}
	})
}

// The take can come at each moment after the last answer, also before or during the check of a quiet link.
func TestFrozenRouterDropsInATake(t *testing.T) {
	for wait := time.Duration(0); wait < 5*time.Second; wait += 130 * time.Millisecond {
		synctest.Test(t, func(t *testing.T) {
			r := &clockRouter{}
			c, tx, down := clockLink(t, r)
			c.Send([]byte{0x7F, 1}, Why{Reason: ReasonTake})
			synctest.Wait()
			r.frozen.Store(true)
			time.Sleep(wait)
			for range 17 {
				c.Send([]byte{0x7F, 2}, Why{Reason: ReasonTake})
			}
			if got := frozenAfter(t, r, down); got > frozenIn {
				t.Errorf("a take %v after the last answer: dropped after %v, want at most %v", wait, got, frozenIn)
			}
			synctest.Wait()
			tx.mu.Lock()
			defer tx.mu.Unlock()
			n := 0
			for _, e := range tx.got {
				if e.Msg[0] == 0x7F && e.Msg[1] == 2 {
					n++
					if (e.Tries == 0) != (e.Result == TxDropped) {
						t.Errorf("a message with %d writes is %q", e.Tries, e.Result)
					}
				}
			}
			if n != 17 {
				t.Errorf("%d of 17 messages reported", n)
			}
		})
	}
}

// Ten minutes on a router that needs 900 ms for each message and 2.5 s for a read of its names or its tally.
func TestSlowRouterStaysUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &clockRouter{work: func(m []byte) time.Duration {
			if m[0] == CmdExtTallyDumpReq {
				return 2500 * time.Millisecond
			}
			return 900 * time.Millisecond
		}}
		c, _, down := clockLink(t, r)
		for i := range 60 {
			c.Send(ExtTallyDumpReq(0, 0), Why{Reason: ReasonResync})
			for range i % 5 {
				c.Send([]byte{0x7F}, Why{Reason: ReasonTake})
			}
			time.Sleep(10 * time.Second)
		}
		if len(down) > 0 {
			t.Errorf("the link of a slow router dropped %d times in 10 minutes", len(down))
		}
	})
}

// A command that the router ignores costs checks of the link and never the link.
func TestIgnoredCommandsKeepTheLinkUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &clockRouter{}
		c, tx, down := clockLink(t, r)
		for range 20 {
			c.Send([]byte{ignored}, Why{Reason: ReasonTake})
		}
		time.Sleep(5 * time.Minute)
		if e, ok := tx.find(ignored); !ok || e.Result != TxNoAck || e.Tries != sendTries {
			t.Errorf("the ignored command = %+v, want no ACK after %d tries", e, sendTries)
		}
		if len(down) > 0 {
			t.Errorf("the link dropped %d times over ignored commands", len(down))
		}
	})
}

// After two ignored commands, one late answer to a check is no frozen router.
func TestLateCheckAfterIgnoredCommandsKeepsTheLinkUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var late atomic.Bool
		r := &clockRouter{work: func(m []byte) time.Duration {
			if m[0] == CmdExtInterrogate && late.CompareAndSwap(true, false) {
				return 1200 * time.Millisecond
			}
			return 0
		}}
		c, _, down := clockLink(t, r)
		for range 2 {
			c.Send([]byte{ignored}, Why{Reason: ReasonTake})
		}
		time.Sleep(5300 * time.Millisecond) // both have ended, and the next message is a check
		late.Store(true)
		time.Sleep(20 * time.Second)
		if late.Load() {
			t.Fatal("no check came, so none was late")
		}
		if len(down) > 0 {
			t.Errorf("the link dropped %d times over one late answer", len(down))
		}
	})
}

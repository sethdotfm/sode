package swp08

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"
)

// The router sends a frame with a bad checksum and then a good message. Sode must answer DLE NAK to the first and
// DLE ACK to the second.
func TestCorruptFrameGetsNak(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	replies := make(chan Kind, 8)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		bad := Encode(ExtConnected(0, 0, 1, 2))
		bad[len(bad)-3]++ // CHK
		sent := false
		var d Decoder
		buf := make([]byte, 1024)
		for {
			n, err := conn.Read(buf)
			if err != nil {
				return
			}
			d.Feed(buf[:n], func(f Frame) {
				switch f.Kind {
				case KindMsg:
					conn.Write(AckFrame)
					if !sent {
						sent = true
						conn.Write(append(bad, Encode(ExtConnected(0, 0, 3, 4))...))
					}
				case KindAck, KindNak:
					replies <- f.Kind
				}
			})
		}
	}()
	_, _, start := fastClient(t, ln.Addr().String())
	start()
	for i, want := range []Kind{KindNak, KindAck} {
		select {
		case got := <-replies:
			if got != want {
				t.Fatalf("reply %d: kind %d, want %d (KindNak %d, KindAck %d)", i, got, want, KindNak, KindAck)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("reply %d: none from Sode", i)
		}
	}
}

// dialLog records when the client dials and when it goes down.
type dialLog struct {
	mu   sync.Mutex
	at   []time.Time
	down []time.Time
}

func (l *dialLog) times() ([]time.Time, []time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]time.Time(nil), l.at...), append([]time.Time(nil), l.down...)
}

// backoffClient fails dial n when fail(n) is true. Other dials connect, and wrap can change the connection.
func backoffClient(t *testing.T, addr string, fail func(n int) bool, wrap func(net.Conn) net.Conn) (*dialLog, func()) {
	t.Helper()
	c, _, start := fastClient(t, addr)
	c.minBackoff, c.maxBackoff, c.stableAfter = 20*time.Millisecond, time.Minute, 80*time.Millisecond
	var l dialLog
	c.OnState = func(s State, _ error) {
		if s == StateDown {
			l.mu.Lock()
			l.down = append(l.down, time.Now())
			l.mu.Unlock()
		}
	}
	real := c.dial
	c.dial = func(ctx context.Context, addr string) (net.Conn, error) {
		l.mu.Lock()
		l.at = append(l.at, time.Now())
		n := len(l.at)
		l.mu.Unlock()
		if fail(n) {
			return nil, errors.New("refused")
		}
		conn, err := real(ctx, addr)
		if err == nil && wrap != nil {
			conn = wrap(conn)
		}
		return conn, err
	}
	return &l, start
}

// Each failed dial doubles the wait before the next: 20, 40, 80, 160 ms. A timer never fires early, so only lower
// bounds are checked.
func TestBackoffGrows(t *testing.T) {
	l, start := backoffClient(t, "127.0.0.1:1", func(int) bool { return true }, nil)
	start()
	if !eventually(func() bool { at, _ := l.times(); return len(at) >= 5 }) {
		t.Fatal("fewer than 5 dials")
	}
	at, _ := l.times()
	if gap := at[4].Sub(at[3]); gap < 160*time.Millisecond {
		t.Errorf("wait before the 5th dial = %v, want at least 160ms", gap)
	}
	if total := at[4].Sub(at[0]); total < 300*time.Millisecond {
		t.Errorf("first to 5th dial = %v, want at least 20+40+80+160 = 300ms", total)
	}
}

// After a session that lasts longer than stableAfter, the next wait starts again at minBackoff, however long it was
// before that session.
func TestBackoffResetsAfterStableSession(t *testing.T) {
	addr := fakeRouter(t, func([]byte) bool { return true })
	// Four failed dials take the wait to 320ms. The fifth dial connects, and the connection closes after 120ms.
	l, start := backoffClient(t, addr, func(n int) bool { return n <= 4 }, func(conn net.Conn) net.Conn {
		time.AfterFunc(120*time.Millisecond, func() { conn.Close() })
		return conn
	})
	start()
	if !eventually(func() bool { at, _ := l.times(); return len(at) >= 6 }) {
		t.Fatal("no dial after the session ended")
	}
	at, down := l.times()
	if len(down) < 5 {
		t.Fatalf("%d down states, want 5", len(down))
	}
	// down[4] is the end of the session; at[5] is the dial after it.
	if gap := at[5].Sub(down[4]); gap > 200*time.Millisecond {
		t.Errorf("wait after a stable session = %v, want about 20ms (the backoff was 320ms)", gap)
	}
}

// With no traffic, the writer sends the probe again when the link is quiet for longer than probeIdle.
func TestIdleProbe(t *testing.T) {
	var mu sync.Mutex
	probes := 0
	addr := fakeRouter(t, func(m []byte) bool {
		if m[0] == CmdExtInterrogate {
			mu.Lock()
			probes++
			mu.Unlock()
		}
		return true
	})
	c, _, start := fastClient(t, addr)
	c.probeIdle, c.probeTick = 100*time.Millisecond, 20*time.Millisecond
	start()
	if !eventually(func() bool { mu.Lock(); defer mu.Unlock(); return probes >= 3 }) {
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("%d probes on a quiet link, want the first and then one each probeIdle", probes)
	}
}

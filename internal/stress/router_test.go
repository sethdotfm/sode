package stress

import (
	"errors"
	"net"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

// wireMsg is one message that Sode sent to a router, in the order that the router got it.
type wireMsg struct {
	at  time.Time
	req swp08.Request
}

// span is a time in which the link of a router was cut, until Sode said that it was up again.
type span struct{ from, to time.Time }

// router is one simulator with a tap in front. Sode connects to the tap. The tap keeps what Sode sent, answers at the
// pace of a real router, and cuts the link. The simulator behind it keeps its routes, as a router does when only the
// network drops.
type router struct {
	uid, prefix string
	idx         int
	levels      int
	dsts        int
	sim         string // the address of the simulator
	addr        string // the address of the tap, for Sode
	paced       bool

	mu    sync.Mutex
	wire  []wireMsg
	conns map[net.Conn]net.Conn // Sode's side to the simulator's side
	down  bool
	cuts  []span
}

// The measured pace of a real Ultrix (docs/agents/router-verified.md): about 16 ms for a connect. The answers to
// other messages came in 5 to 7 ms.
const (
	connectPace = 16 * time.Millisecond
	otherPace   = 5 * time.Millisecond
)

func (r *router) listen(t *testing.T) {
	ln, err := net.Listen("tcp", r.addr)
	if err != nil {
		t.Fatal(err)
	}
	r.conns = map[net.Conn]net.Conn{}
	t.Cleanup(func() { ln.Close(); r.cut() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go r.pipe(c)
		}
	}()
}

func (r *router) pipe(c net.Conn) {
	defer c.Close()
	s, err := net.Dial("tcp", r.sim)
	if err != nil {
		return
	}
	r.mu.Lock()
	if r.down {
		r.mu.Unlock()
		s.Close()
		return
	}
	r.conns[c] = s
	r.mu.Unlock()
	var pm sync.Mutex
	var due time.Time
	go func() {
		buf := make([]byte, 32<<10)
		for {
			n, err := s.Read(buf)
			if err != nil {
				c.Close()
				s.Close()
				return
			}
			if r.paced {
				pm.Lock()
				d := time.Until(due)
				pm.Unlock()
				time.Sleep(d)
			}
			// After a cut this write fails. The loop goes on, so the simulator reads all that came before the cut.
			_, _ = c.Write(buf[:n])
		}
	}()
	var dec swp08.Decoder
	buf := make([]byte, 32<<10)
	for {
		n, err := c.Read(buf)
		if err != nil {
			break
		}
		if !r.forward(c, s, buf[:n], &dec, func(d time.Duration) {
			pm.Lock()
			due = time.Now().Add(d)
			pm.Unlock()
		}) {
			break
		}
	}
	r.mu.Lock()
	delete(r.conns, c)
	r.mu.Unlock()
	_ = s.(*net.TCPConn).CloseWrite()
}

// forward keeps and sends in one step under mu, so a message is in wire only when the simulator gets it.
func (r *router) forward(c, s net.Conn, b []byte, dec *swp08.Decoder, pace func(time.Duration)) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.conns[c]; !ok {
		return false
	}
	dec.Feed(b, func(f swp08.Frame) {
		if f.Kind != swp08.KindMsg {
			return
		}
		q := swp08.DescribeTx(f.Msg)
		d := otherPace
		if q.Kind == "connect" {
			d = connectPace
		}
		pace(d)
		r.wire = append(r.wire, wireMsg{time.Now(), q})
	})
	_, err := s.Write(b)
	return err == nil
}

func (r *router) cutSpans() []span {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.cuts)
}

func (r *router) cut() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.down = true
	for c := range r.conns {
		delete(r.conns, c)
		c.Close()
	}
}

func (r *router) back() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.down = false
}

func (r *router) sent() []wireMsg {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.wire)
}

// cell is one level of one destination. Levels are UI levels: the simulator's level is one less (LevelWireOffset -1).
type cell struct{ router, dst, level int }

// dump asks the simulator itself for its routes, past the tap and past Sode.
func (r *router) dump() (map[cell]int, error) {
	c, err := net.DialTimeout("tcp", r.sim, 5*time.Second)
	if err != nil {
		return nil, err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(20 * time.Second))
	for l := range r.levels {
		if _, err := c.Write(swp08.Encode(swp08.ExtTallyDumpReq(0, l))); err != nil {
			return nil, err
		}
	}
	out := map[cell]int{}
	var dec swp08.Decoder
	var bad error
	buf := make([]byte, 32<<10)
	for len(out) < r.levels*r.dsts {
		n, err := c.Read(buf)
		if err != nil {
			return nil, errors.Join(err, bad)
		}
		dec.Feed(buf[:n], func(f swp08.Frame) {
			if f.Kind != swp08.KindMsg {
				return
			}
			ev, err := swp08.Parse(f.Msg)
			if err != nil {
				bad = err
				return
			}
			for _, x := range ev.Crosspoints {
				out[cell{r.idx, x.Dst, x.Level + 1}] = x.Src
			}
		})
	}
	return out, bad
}

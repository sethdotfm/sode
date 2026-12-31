package main

import (
	"bytes"
	"errors"
	"net"
	"os"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

type simConn struct {
	t   *testing.T
	c   net.Conn
	dec swp08.Decoder
	got [][]byte
}

func startSim(t *testing.T) (dial func() *simConn) { return serveSim(t, newSim(20, 30, 16)) }

func serveSim(t *testing.T, s *sim) (dial func() *simConn) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	return func() *simConn {
		c, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return &simConn{t: t, c: c}
	}
}

func (sc *simConn) send(msg []byte) {
	sc.t.Helper()
	if _, err := sc.c.Write(swp08.Encode(msg)); err != nil {
		sc.t.Fatal(err)
	}
}

// next returns the next message, skipping ACKs, or nil if none comes within wait.
func (sc *simConn) next(wait time.Duration) []byte {
	sc.t.Helper()
	deadline := time.Now().Add(wait)
	buf := make([]byte, 1024)
	for len(sc.got) == 0 {
		sc.c.SetReadDeadline(deadline)
		n, err := sc.c.Read(buf)
		if errors.Is(err, os.ErrDeadlineExceeded) {
			return nil
		}
		if err != nil {
			sc.t.Fatal(err)
		}
		sc.dec.Feed(buf[:n], func(f swp08.Frame) {
			if f.Kind == swp08.KindMsg {
				sc.got = append(sc.got, f.Msg)
			}
		})
	}
	m := sc.got[0]
	sc.got = sc.got[1:]
	return m
}

func (sc *simConn) quiet(desc string, wait time.Duration) {
	sc.t.Helper()
	if m := sc.next(wait); m != nil {
		sc.t.Fatalf("%s: got % X, want no message", desc, m)
	}
}

func (sc *simConn) want(desc string, msg []byte) {
	sc.t.Helper()
	if got := sc.next(time.Second); !bytes.Equal(got, msg) {
		sc.t.Fatalf("%s: got % X, want % X", desc, got, msg)
	}
}

// The sim answers protect messages in the Ultrix's 7-byte order and sends 0x8D and 0x8F only to clients that have
// sent a message.
func TestSimProtectMessagesLikeUltrix(t *testing.T) {
	dial := startSim(t)
	a, quiet, other := dial(), dial(), dial()

	a.send([]byte{0x8A, 0x00, 0x00, 0x00, 0x0C})
	a.want("0x8B for dst 12", []byte{0x8B, 0x00, 0x00, 0x02, 0x00, 0x0C, 0x00, 0x09})
	other.send([]byte{0x8A, 0x00, 0x10, 0x00, 0x1A})
	other.want("0x8B for dst 26 level 16", []byte{0x8B, 0x00, 0x10, 0x00, 0x00, 0x1A, 0x00, 0x00})

	a.send([]byte{0x8C, 0x00, 0x00, 0x00, 0x1A, 0x00, 0x7E})
	set := []byte{0x8D, 0x00, 0x00, 0x01, 0x00, 0x1A, 0x00, 0x7E}
	a.want("0x8D to the sender", set)
	other.want("0x8D to a client that has sent", set)
	if m := quiet.next(200 * time.Millisecond); m != nil {
		t.Fatalf("a client that sent nothing got % X", m)
	}

	// Only the device that protected the level can clear it.
	a.send([]byte{0x8E, 0x00, 0x00, 0x00, 0x1A, 0x00, 0x05})
	a.send([]byte{0x8A, 0x00, 0x00, 0x00, 0x1A})
	a.want("0x8B after a clear from another device", []byte{0x8B, 0x00, 0x00, 0x01, 0x00, 0x1A, 0x00, 0x7E})
	if m := other.next(100 * time.Millisecond); m != nil {
		t.Fatalf("a clear from another device sent % X", m)
	}

	a.send([]byte{0x93, 0x00, 0x00, 0x00, 0x00})
	dump, err := swp08.Parse(a.next(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if p := dump.Protects[26]; !p.Protected || p.Device != 126 {
		t.Fatalf("dump dst 26: %+v", p)
	}

	a.send([]byte{0x8E, 0x00, 0x00, 0x00, 0x1A, 0x00, 0x7E})
	cleared := []byte{0x8F, 0x00, 0x00, 0x00, 0x00, 0x1A, 0x00, 0x00}
	a.want("0x8F to the sender", cleared)
	other.want("0x8F to a client that has sent", cleared)
	if m := quiet.next(100 * time.Millisecond); m != nil {
		t.Fatalf("a client that sent nothing got % X", m)
	}
}

// A connect to a Protected level gets an ACK and no other reply, also from the session that set the Protect; the
// route stays. The other levels connect.
func TestSimRefusesConnectToProtectedLevel(t *testing.T) {
	dial := startSim(t)
	a := dial()
	a.send(swp08.ExtProtectConnect(0, 0, 3, 126))
	a.want("0x8D", swp08.ExtProtectChange(swp08.CmdExtProtectConnected, 0, 0, 1, 3, 126))
	a.send(swp08.ExtConnect(0, 0, 3, 7))
	if m := a.next(150 * time.Millisecond); m != nil {
		t.Fatalf("a connect to a Protected level got % X", m)
	}
	a.send(swp08.ExtInterrogate(0, 0, 3))
	a.want("the old route", swp08.ExtTally(0, 0, 3, 3))
	a.send(swp08.ExtConnect(0, 1, 3, 7))
	a.want("level 1 is free", swp08.ExtConnected(0, 1, 3, 7))
}

func TestSimProtectsFromEnv(t *testing.T) {
	s := newSim(20, 30, 2)
	for _, f := range []string{"20:1:112", "12:0:0", "bad", "5:4:1"} {
		if dst, kind, dev, ok := protectSpec(f); ok {
			s.holdAll(dst, kind, dev)
		}
	}
	if h := s.protect[[2]int{2, 20}]; h != (hold{details: 1, device: 112}) {
		t.Fatalf("dst 20 level 2: %+v", h)
	}
	if s.held(0, 12) || s.held(0, 5) {
		t.Fatal("kind 0 must clear dst 12, and kind 4 is not a kind")
	}
}

// Not proved on the Ultrix: the sim's Go sets the free crosspoints and leaves the Protected ones.
func TestSimGoLeavesProtectedCrosspoints(t *testing.T) {
	dial := startSim(t)
	a := dial()
	a.send(swp08.ExtProtectConnect(0, 0, 4, 126))
	a.next(time.Second)
	a.send(swp08.ConnectOnGo(0, 0, 4, 9, 127))
	a.next(time.Second)
	a.send(swp08.ConnectOnGo(0, 0, 5, 9, 127))
	a.next(time.Second)
	a.send(swp08.GoSalvo(false, 127))
	a.want("Go done", swp08.GoDoneAck(swp08.GoSet, 127))
	a.send(swp08.ExtInterrogate(0, 0, 4))
	a.want("dst 4 kept", swp08.ExtTally(0, 0, 4, 4))
	a.send(swp08.ExtInterrogate(0, 0, 5))
	a.want("dst 5 set", swp08.ExtTally(0, 0, 5, 9))
}

// dst and device go out as 16 bits, so a bigger number must not wrap to another one.
func TestSimProtectSpecRefusesPast16Bits(t *testing.T) {
	for _, f := range []string{"65536:1:1", "1:1:65536", "1:4:1"} {
		if _, _, _, ok := protectSpec(f); ok {
			t.Errorf("protectSpec(%q) took it", f)
		}
	}
	if dst, kind, dev, ok := protectSpec("65535:3:65535"); !ok || dst != 65535 || kind != 3 || dev != 65535 {
		t.Errorf("protectSpec at the limit = %d %d %d %v", dst, kind, dev, ok)
	}
}

// The behavior that the app's own tests depend on is in docs/agents/router-verified.md. These tests hold the simulator to it.

func TestSimConnectAnnouncesOnlyAChange(t *testing.T) {
	dial := startSim(t)
	a, b := dial(), dial()
	b.send(swp08.ExtInterrogate(0, 2, 3))
	b.want("the start route", swp08.ExtTally(0, 2, 3, 3))
	a.send(swp08.ExtConnect(0, 2, 3, 7))
	a.want("Connected to the sender", swp08.ExtConnected(0, 2, 3, 7))
	b.want("Connected to the other client", swp08.ExtConnected(0, 2, 3, 7))
	a.send(swp08.ExtConnect(0, 2, 3, 7))
	a.quiet("a connect that changes nothing", 150*time.Millisecond)
	a.send(swp08.ExtInterrogate(0, 2, 3))
	a.want("the tally", swp08.ExtTally(0, 2, 3, 7))
	a.send(swp08.ExtConnect(0, 2, 3, 20))
	a.send(swp08.ExtConnect(0, 2, 30, 1))
	a.send(swp08.ExtInterrogate(0, 2, 30))
	a.quiet("a source and a destination past the end", 150*time.Millisecond)
}

func TestSimDumpHas64ForEachMessage(t *testing.T) {
	a := serveSim(t, newSim(200, 130, 16))()
	a.send(swp08.ExtTallyDumpReq(0, 16))
	for _, want := range [][2]int{{0, 64}, {64, 64}, {128, 2}} {
		ev, err := swp08.Parse(a.next(time.Second))
		if err != nil {
			t.Fatal(err)
		}
		xs := ev.Crosspoints
		if len(xs) != want[1] || xs[0].Dst != want[0] || xs[0].Src != want[0] || xs[0].Level != 16 {
			t.Fatalf("got %d from %+v, want %d from %d on level 16", len(xs), xs[0], want[1], want[0])
		}
	}
	a.quiet("after the last block", 100*time.Millisecond)
}

func TestSimEmptyDestinations(t *testing.T) {
	s := newSim(20, 30, 2)
	s.empty("4, 6,99,-1,bad,")
	dial := serveSim(t, s)
	a := dial()
	for l := range 3 {
		a.send(swp08.ExtInterrogate(0, l, 4))
		a.want("nothing routed", swp08.ExtTally(0, l, 4, 0xFFFF))
	}
	a.send(swp08.ExtTallyDumpReq(0, 1))
	ev, err := swp08.Parse(a.next(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range ev.Crosspoints {
		if want := x.Dst != 4 && x.Dst != 6; (x.Src == x.Dst%20) != want || (x.Src == 0xFFFF) == want {
			t.Errorf("dump dst %d has source %d", x.Dst, x.Src)
		}
	}
	a.send(swp08.ExtConnect(0, 1, 4, 9))
	a.want("a connect routes it", swp08.ExtConnected(0, 1, 4, 9))
	a.send(swp08.ExtConnect(0, 1, 4, 0xFFFF))
	a.quiet("65535 is not a source to connect", 100*time.Millisecond)
}

func TestSimGoAnswers(t *testing.T) {
	for _, announce := range []bool{false, true} {
		s := newSim(20, 30, 16)
		s.announceGo = announce
		a := serveSim(t, s)()
		a.send(swp08.GoSalvo(false, 5))
		a.want("a Go with nothing staged", []byte{0x7B, swp08.GoNothing, 5})
		a.send(swp08.GoSalvo(true, 5))
		a.want("a clear with nothing staged", []byte{0x7B, swp08.GoNothing, 5})

		std, ext := swp08.ConnectOnGo(0, 1, 3, 7, 5), swp08.ExtConnectOnGo(0, 16, 3, 7, 5)
		a.send(std)
		a.want("122 echoes 120", append([]byte{0x7A}, std[1:]...))
		a.send(ext)
		a.want("250 echoes 248", append([]byte{0xFA}, ext[1:]...))
		a.send(swp08.ExtInterrogate(0, 1, 3))
		a.want("staged is not routed", swp08.ExtTally(0, 1, 3, 3))
		a.send(swp08.GoSalvo(false, 5))
		a.want("Go done", []byte{0x7B, swp08.GoSet, 5})
		if announce {
			a.want("Connected for level 1", swp08.ExtConnected(0, 1, 3, 7))
			a.want("Connected for level 16", swp08.ExtConnected(0, 16, 3, 7))
		}
		a.quiet("after the Go", 200*time.Millisecond)
		a.send(swp08.ExtInterrogate(0, 16, 3))
		a.want("the Go set both kinds", swp08.ExtTally(0, 16, 3, 7))

		a.send(std)
		a.next(time.Second)
		a.send(swp08.GoSalvo(true, 5))
		a.want("a clear", []byte{0x7B, swp08.GoCleared, 5})
	}
}

func TestSimStallsAfterSomeConnects(t *testing.T) {
	s := newSim(20, 30, 16)
	s.stall[1] = 1
	dial := serveSim(t, s)
	a := dial()
	a.send(swp08.ExtConnect(0, 0, 1, 7))
	a.want("the first connect", swp08.ExtConnected(0, 0, 1, 7))
	a.send(swp08.ExtConnect(0, 1, 1, 7))
	a.send(swp08.ExtInterrogate(0, 0, 1))
	a.quiet("a frozen simulator", 100*time.Millisecond)
	b := dial()
	b.send(swp08.ExtInterrogate(0, 0, 1))
	b.quiet("a frozen simulator with a new client", 100*time.Millisecond)
}

func TestSimDeafSilentAndSlowDestinations(t *testing.T) {
	s := newSim(20, 30, 16)
	s.deaf[1], s.silent[2], s.slow[3] = true, true, 300*time.Millisecond
	a := serveSim(t, s)()
	a.send(swp08.ExtConnect(0, 0, 1, 7))
	a.quiet("a deaf destination", 100*time.Millisecond)
	a.send(swp08.ExtInterrogate(0, 0, 1))
	a.want("a deaf destination keeps its route", swp08.ExtTally(0, 0, 1, 1))
	a.send(swp08.ExtConnect(0, 0, 2, 7))
	a.quiet("a silent destination", 100*time.Millisecond)
	a.send(swp08.ExtInterrogate(0, 0, 2))
	a.want("a silent destination has the route", swp08.ExtTally(0, 0, 2, 7))
	a.send(swp08.ExtConnect(0, 0, 3, 7))
	a.send(swp08.ExtInterrogate(0, 0, 3))
	a.want("a slow destination has the route at once", swp08.ExtTally(0, 0, 3, 7))
	a.want("then the late Connected", swp08.ExtConnected(0, 0, 3, 7))
}

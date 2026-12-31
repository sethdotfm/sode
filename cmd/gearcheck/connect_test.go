package main

import (
	"bytes"
	"io"
	"net"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/sethdotfm/sode/internal/swp08"
)

// bridge is a router with one destination that matters. It keeps each message that it gets.
type bridge struct {
	addr string

	mu       sync.Mutex
	got      [][]byte
	src      int
	announce bool // a connect that changes nothing gets a Connected
	deaf     bool // no answer to an interrogate
	mute     bool // no ACK to a connect
	onRead   func(n int, b *bridge)
	reads    int
	dials    int
}

func newBridge(t *testing.T, b *bridge) *bridge {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	b.addr = ln.Addr().String()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			b.mu.Lock()
			b.dials++
			b.mu.Unlock()
			go b.serve(c)
		}
	}()
	return b
}

func (b *bridge) serve(c net.Conn) {
	defer c.Close()
	var dec swp08.Decoder
	buf := make([]byte, 1024)
	for {
		n, err := c.Read(buf)
		if err != nil {
			return
		}
		dec.Feed(buf[:n], func(f swp08.Frame) {
			if f.Kind != swp08.KindMsg {
				return
			}
			b.mu.Lock()
			defer b.mu.Unlock()
			b.got = append(b.got, f.Msg)
			switch f.Msg[0] {
			case swp08.CmdExtInterrogate:
				c.Write(swp08.AckFrame)
				b.reads++
				if b.onRead != nil {
					b.onRead(b.reads, b)
				}
				if !b.deaf {
					// Another destination first: its source is not the answer.
					c.Write(swp08.Encode(swp08.ExtTally(0, int(f.Msg[2]), 99, 77)))
					c.Write(swp08.Encode(swp08.ExtTally(0, int(f.Msg[2]), int(f.Msg[4]), b.src)))
				}
			case swp08.CmdExtConnect:
				if b.mute {
					return
				}
				c.Write(swp08.AckFrame)
				if b.announce {
					c.Write(swp08.Encode(append([]byte{swp08.CmdExtConnected}, f.Msg[1:]...)))
				}
			}
		})
	}
}

func (b *bridge) kinds() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []string
	for _, m := range b.got {
		out = append(out, swp08.DescribeTx(m).Kind)
	}
	return out
}

func (b *bridge) check(t *testing.T, answers string, terminal bool, extra ...string) (int, string) {
	t.Helper()
	var out bytes.Buffer
	args := append([]string{"-router", b.addr, "-dst", "5", "-level", "2"}, extra...)
	code := runConnect(args, strings.NewReader(answers), terminal, &out, &out)
	return code, out.String()
}

func TestConnectSendsNothingWithoutAnAnswer(t *testing.T) {
	for name, c := range map[string]struct {
		answers  string
		terminal bool
	}{
		"no terminal":   {"read\nconnect\n", false},
		"no answer":     {"", true},
		"an empty line": {"\n", true},
		"yes":           {"yes\nconnect\n", true},
		"half a line":   {"read", true},
	} {
		b := newBridge(t, &bridge{src: 7})
		code, out := b.check(t, c.answers, c.terminal)
		if code != exitStop || b.dials != 0 || !strings.Contains(out, "Nothing was sent.") {
			t.Errorf("%s: exit %d, %d links\n%s", name, code, b.dials, out)
		}
	}
}

func TestConnectNeedsEachValue(t *testing.T) {
	for _, args := range [][]string{
		{}, {"-dst", "1", "-level", "0"}, {"-router", "127.0.0.1", "-dst", "1", "-level", "0"}, {"-router", ":9", "-dst", "1", "-level", "0"},
		{"-router", "127.0.0.1:9", "-level", "0"}, {"-router", "127.0.0.1:9", "-dst", "1"},
		{"-router", "127.0.0.1:9", "-dst", "65535", "-level", "0"}, {"-router", "127.0.0.1:9", "-dst", "1", "-level", "0", "2"},
	} {
		if code := runConnect(args, strings.NewReader("read\nconnect\n"), true, io.Discard, io.Discard); code != exitStop {
			t.Errorf("%q: exit %d", args, code)
		}
	}
}

// Each way that ends before the connect: the router never gets one.
func TestConnectStopsBeforeTheConnect(t *testing.T) {
	for name, c := range map[string]struct {
		b       *bridge
		answers string
		want    string
		reads   int
	}{
		"no second answer":  {&bridge{src: 7}, "read\n", "No connect was sent.", 1},
		"another answer":    {&bridge{src: 7}, "read\nread\n", "No connect was sent.", 1},
		"nothing routed":    {&bridge{src: noSource}, "read\nconnect\n", "has no source", 1},
		"the source moved":  {&bridge{src: 7, onRead: func(n int, b *bridge) { b.src = 6 + n }}, "read\nconnect\n", "was 7 and is 8 now", 2},
		"no answer to read": {&bridge{src: 7, deaf: true}, "read\nconnect\n", "did not say which source", 1},
	} {
		b := newBridge(t, c.b)
		if name == "no answer to read" && testing.Short() {
			continue // it waits 3 s
		}
		code, out := b.check(t, c.answers, true)
		if k := b.kinds(); code != exitStop || !strings.Contains(out, c.want) || len(k) != c.reads || slices.Contains(k, "connect") {
			t.Errorf("%s: exit %d, the router got %v\n%s", name, code, k, out)
		}
	}
}

func TestConnectReportsWhatCameBack(t *testing.T) {
	if testing.Short() {
		t.Skip("each case watches 3 s")
	}
	for name, c := range map[string]struct {
		b    *bridge
		code int
		want []string
	}{
		"only an ACK": {&bridge{src: 0x10, announce: false}, exitOK, []string{"no, only an ACK came", "16 before and 16 after. It stayed."}},
		"Connected":   {&bridge{src: 7, announce: true}, exitOK, []string{"Connected (0x84) with source 7", "yes, it came back", "It stayed."}},
		"no ACK":      {&bridge{src: 7, mute: true}, exitResult, []string{"not known", "It stayed."}},
		"it changed": {&bridge{src: 7, onRead: func(n int, b *bridge) {
			if n == 3 {
				b.src = 9
			}
		}}, exitResult, []string{"7 before and 9 after. IT CHANGED."}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, src := newBridge(t, c.b), c.b.src
			code, out := b.check(t, "read\nconnect\n", true)
			for _, w := range c.want {
				if !strings.Contains(out, w) {
					t.Errorf("no %q", w)
				}
			}
			if code != c.code {
				t.Errorf("exit %d", code)
			}
			// What went out is what it showed: three reads and one connect of the source that was there.
			want := [][]byte{swp08.ExtInterrogate(0, 2, 5), swp08.ExtInterrogate(0, 2, 5), swp08.ExtConnect(0, 2, 5, src), swp08.ExtInterrogate(0, 2, 5)}
			if !slices.EqualFunc(b.got, want, bytes.Equal) {
				t.Errorf("the router got % X", b.got)
			}
			for _, m := range want {
				if !strings.Contains(out, hexOf(m)) {
					t.Errorf("the text does not show % X", m)
				}
			}
			if t.Failed() {
				t.Log(out)
			}
		})
	}
}

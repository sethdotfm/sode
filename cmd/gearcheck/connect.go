package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

const noSource = 0xFFFF // the tally of a destination with nothing routed (docs/agents/router-verified.md)

// probe is one level of one destination, by the numbers of the protocol.
type probe struct {
	addr               string
	matrix, level, dst int
	watch              time.Duration // how long to wait for a Connected
	wait               time.Duration // how long to wait for the answer to an interrogate
}

func runConnect(args []string, in io.Reader, terminal bool, out, errOut io.Writer) int {
	p := probe{watch: 3 * time.Second, wait: 3 * time.Second}
	fs := newFlags("connect", errOut)
	fs.StringVar(&p.addr, "router", "", "the address and port of the router")
	fs.IntVar(&p.dst, "dst", -1, "the destination, from 0")
	fs.IntVar(&p.level, "level", -1, "the level, from 0")
	fs.IntVar(&p.matrix, "matrix", 0, "the matrix, from 0")
	if fs.Parse(args) != nil {
		return exitStop
	}
	host, port, err := net.SplitHostPort(p.addr)
	switch {
	case fs.NArg() > 0:
		return stopf(errOut, "%q is not a flag. Nothing was sent.", fs.Arg(0))
	case err != nil || host == "" || port == "":
		return stopf(errOut, "Give the router as -router <address>:<port>. Nothing was sent.")
	case p.dst < 0 || p.dst >= noSource:
		return stopf(errOut, "Give one destination with -dst, from 0 to 65534. Nothing was sent.")
	case p.level < 0 || p.level > 255 || p.matrix < 0 || p.matrix > 255:
		return stopf(errOut, "Give the level with -level, from 0 to 255. A matrix is also from 0 to 255. Nothing was sent.")
	case !terminal:
		return stopf(errOut, "This check asks a person, so it runs only in a terminal. Nothing was sent.")
	}
	return p.run(bufio.NewReader(in), out)
}

func hexOf(msg []byte) string { return fmt.Sprintf("% X", swp08.Encode(msg)) }

// ask is true only for the word itself on a whole line.
func ask(in *bufio.Reader, out io.Writer, word, does string) bool {
	fmt.Fprintf(out, "\nType %s and press Enter to %s. Any other answer stops: ", word, does)
	line, err := in.ReadString('\n')
	if err != nil {
		fmt.Fprintln(out)
		return false
	}
	return strings.TrimSpace(line) == word
}

func (p probe) run(in *bufio.Reader, out io.Writer) int {
	say := func(format string, args ...any) { fmt.Fprintf(out, format+"\n", args...) }
	read := swp08.ExtInterrogate(p.matrix, p.level, p.dst)
	say("Router:      %s, matrix %d", p.addr, p.matrix)
	say("Destination: %d in the protocol. Sode shows it as %d when the Number offset is 1.", p.dst, p.dst+1)
	say("Level:       %d in the protocol. This is level %d in Sode with the default levels.", p.level, p.level+1)
	say("")
	say("Step 1 connects to %s and reads the source of this destination. It sends:", p.addr)
	say("  interrogate  %s", hexOf(read))
	say("It also sends an ACK (10 06) for each message that the router sends. It changes nothing.")
	if !ask(in, out, "read", "send this to "+p.addr) {
		say("Stopped. Nothing was sent.")
		return exitStop
	}
	first, err := p.source()
	if err != nil {
		say("Stopped: %v. No connect was sent.", err)
		return exitStop
	}
	connect := swp08.ExtConnect(p.matrix, p.level, p.dst, first)
	say("")
	say("The destination has source %d. Sode shows it as %d when the Number offset is 1.", first, first+1)
	say("Step 2 connects to %s again and sends these messages, each one time:", p.addr)
	say("  interrogate  %s   if the source is not %d now, it stops here", hexOf(read), first)
	say("  connect      %s   source %d to destination %d, level %d", hexOf(connect), first, p.dst, p.level)
	say("  interrogate  %s   after %v", hexOf(read), p.watch)
	say("It also sends an ACK (10 06) for each message that the router sends.")
	if !ask(in, out, "connect", "send this to "+p.addr) {
		say("Stopped. No connect was sent.")
		return exitStop
	}
	return p.connect(first, say)
}

// source reads the source on a link of its own, so no link waits while the person thinks.
func (p probe) source() (int, error) {
	l, err := dial(p.addr)
	if err != nil {
		return 0, err
	}
	defer l.conn.Close()
	return p.interrogate(l)
}

func (p probe) connect(first int, say func(string, ...any)) int {
	l, err := dial(p.addr)
	if err != nil {
		say("Stopped: %v. No connect was sent.", err)
		return exitStop
	}
	defer l.conn.Close()
	now, err := p.interrogate(l)
	if err == nil && now != first {
		err = fmt.Errorf("the source was %d and is %d now", first, now)
	}
	if err != nil {
		say("Stopped: %v. No connect was sent.", err)
		return exitStop
	}
	start := time.Now()
	if err := l.send(swp08.ExtConnect(p.matrix, p.level, p.dst, first)); err != nil {
		say("The connect did not go out whole: %v.", err)
		return exitResult
	}
	say("")
	say("The connect went out. The check now watches for %v.", p.watch)
	acked, connected, other, moved := false, false, 0, -1
	err = l.each(p.watch, func(f swp08.Frame) bool {
		switch f.Kind {
		case swp08.KindAck:
			acked = true
			say("  %4d ms  ACK", time.Since(start).Milliseconds())
		case swp08.KindNak:
			say("  %4d ms  NAK: the router did not accept the connect", time.Since(start).Milliseconds())
		case swp08.KindMsg:
			ev, _ := swp08.Parse(f.Msg)
			for _, x := range ev.Crosspoints {
				if !x.Changed() {
					continue
				}
				if !p.is(x) {
					other++
					continue
				}
				say("  %4d ms  Connected (0x%02X) with source %d", time.Since(start).Milliseconds(), x.Cmd, x.Src)
				if x.Src == first {
					connected = true
				} else {
					moved = x.Src
				}
			}
		}
		return false
	})
	lost := err != nil && !errors.Is(err, errQuiet)
	last := 0
	if !lost {
		last, err = p.interrogate(l)
	}

	say("")
	say("RESULT")
	switch {
	case connected:
		say("Connected (0x84):  yes, it came back. Issue 788 asks for a follow-up ticket.")
	case !acked || lost:
		say("Connected (0x84):  not known. The router did not ACK the connect, or the link dropped.")
	default:
		say("Connected (0x84):  no, only an ACK came.")
	}
	stayed := !lost && err == nil && last == first && moved < 0
	switch {
	case stayed:
		say("Source:            %d before and %d after. It stayed.", first, last)
	case lost || err != nil:
		say("Source:            %d before and not known after: %v. Look at the destination now.", first, err)
	case moved >= 0:
		say("Source:            %d before, %d reported in between, %d after. Look at the destination now.", first, moved, last)
	default:
		say("Source:            %d before and %d after. IT CHANGED. Look at the destination now.", first, last)
	}
	if other > 0 {
		say("Others:            Connected messages for other destinations or levels: %d.", other)
	}
	if !stayed || (!acked && !connected) {
		return exitResult
	}
	return exitOK
}

func (p probe) is(x swp08.Crosspoint) bool {
	return x.Matrix == p.matrix && x.Level == p.level && x.Dst == p.dst
}

func (p probe) interrogate(l *link) (int, error) {
	if err := l.send(swp08.ExtInterrogate(p.matrix, p.level, p.dst)); err != nil {
		return 0, err
	}
	// It waits for the ACK too, so that nobody counts this ACK as the one of the connect.
	src, acked := -1, false
	err := l.each(p.wait, func(f swp08.Frame) bool {
		acked = acked || f.Kind == swp08.KindAck
		if f.Kind == swp08.KindMsg {
			ev, _ := swp08.Parse(f.Msg)
			for _, x := range ev.Crosspoints {
				if p.is(x) && (x.Cmd == swp08.CmdExtTally || x.Changed() && src >= 0) {
					src = x.Src
				}
			}
		}
		return acked && src >= 0
	})
	switch {
	case errors.Is(err, errQuiet) && src >= 0:
	case errors.Is(err, errQuiet):
		return 0, errors.New("the router did not say which source the destination has")
	case err != nil:
		return 0, err
	}
	if src == noSource {
		return 0, errors.New("the destination has no source")
	}
	return src, nil
}

// link is one plain connection. swp08.Client sends probes and sends again when no ACK comes. This check sends only what
// it showed, each message one time.
type link struct {
	conn net.Conn
	dec  swp08.Decoder
	got  []swp08.Frame
}

var errQuiet = errors.New("no more messages")

func dial(addr string) (*link, error) {
	c, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	return &link{conn: c}, nil
}

func (l *link) send(msg []byte) error {
	l.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err := l.conn.Write(swp08.Encode(msg))
	return err
}

// each gives fn the frames that come in the time limit, until fn says true. It gives errQuiet at the time limit.
func (l *link) each(limit time.Duration, fn func(swp08.Frame) bool) error {
	l.conn.SetReadDeadline(time.Now().Add(limit))
	buf := make([]byte, 4096)
	for {
		for len(l.got) > 0 {
			f := l.got[0]
			l.got = l.got[1:]
			if fn(f) {
				return nil
			}
		}
		n, err := l.conn.Read(buf)
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			return errQuiet
		}
		if err != nil {
			return fmt.Errorf("the router closed the link: %w", err)
		}
		l.dec.Feed(buf[:n], func(f swp08.Frame) {
			if f.Kind == swp08.KindMsg {
				l.conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
				l.conn.Write(swp08.AckFrame) // a failed write shows at the next read
			}
			l.got = append(l.got, f)
		})
	}
}

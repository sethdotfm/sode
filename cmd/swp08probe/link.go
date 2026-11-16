package main

import (
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/sethdotfm/sode/internal/swp08"
)

// logger writes every line to the hex log file; say() also prints it.
type logger struct {
	mu sync.Mutex
	f  io.Writer
	t0 time.Time
}

func (l *logger) line(who, kind, format string, a ...any) {
	now := time.Now()
	s := fmt.Sprintf("%s +%10.3fms %s %-5s %s\n", now.Format("15:04:05.000"),
		float64(now.Sub(l.t0).Microseconds())/1000, who, kind, fmt.Sprintf(format, a...))
	l.mu.Lock()
	defer l.mu.Unlock()
	fmt.Fprint(l.f, s)
}

func (l *logger) say(format string, a ...any) {
	l.line("--", "note", format, a...)
	fmt.Printf(format+"\n", a...)
}

func hexs(b []byte) string {
	var sb strings.Builder
	for i, c := range b {
		if i > 0 {
			sb.WriteByte(' ')
		}
		fmt.Fprintf(&sb, "%02X", c)
	}
	return sb.String()
}

type rxMsg struct {
	at  time.Time
	msg []byte
}

// link is one raw TCP session. It does not use swp08.Client, which sends
// its own keepalive interrogates and would put unlogged traffic on the router.
type link struct {
	name  string
	c     net.Conn
	log   *logger
	allow map[byte]bool
	guard func([]byte) error // nil in phase 1
	wmu   sync.Mutex
	acks  chan swp08.Kind
	rx    chan rxMsg
	done  chan struct{}
	err   error
}

func dial(name, addr string, lg *logger, allow map[byte]bool) (*link, error) {
	c, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	if tc, ok := c.(*net.TCPConn); ok {
		_ = tc.SetNoDelay(true)
	}
	l := &link{name: name, c: c, log: lg, allow: allow, acks: make(chan swp08.Kind, 16),
		rx: make(chan rxMsg, 8192), done: make(chan struct{})}
	lg.line(name, "open", "%s -> %s", c.LocalAddr(), c.RemoteAddr())
	go l.read()
	return l, nil
}

func (l *link) write(b []byte) error {
	l.wmu.Lock()
	defer l.wmu.Unlock()
	_ = l.c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err := l.c.Write(b)
	return err
}

// read sends the DLE ACK before anything else, so the router sees it well inside 10 ms.
func (l *link) read() {
	defer close(l.done)
	var d swp08.Decoder
	buf := make([]byte, 4096)
	for {
		n, err := l.c.Read(buf)
		if n > 0 {
			at := time.Now()
			d.Feed(buf[:n], func(f swp08.Frame) {
				switch f.Kind {
				case swp08.KindMsg:
					werr := l.write(swp08.AckFrame)
					ackIn := time.Since(at)
					note := ""
					if f.Err != nil {
						note = " (" + f.Err.Error() + ")"
					}
					l.log.line(l.name, "rx", "%s%s", hexs(f.Msg), note)
					if werr != nil {
						l.log.line(l.name, "error", "ACK write: %v", werr)
					} else {
						l.log.line(l.name, "txACK", "10 06 (%.3f ms after rx)", float64(ackIn.Microseconds())/1000)
					}
					select {
					case l.rx <- rxMsg{at: at, msg: f.Msg}:
					default:
						l.log.line(l.name, "error", "rx queue full, message not kept")
					}
				case swp08.KindAck:
					l.log.line(l.name, "rxACK", "10 06")
					l.acks <- f.Kind
				case swp08.KindNak:
					l.log.line(l.name, "rxNAK", "10 15")
					l.acks <- f.Kind
				default:
					l.log.line(l.name, "rxBAD", "%v", f.Err)
				}
			})
		}
		if err != nil {
			l.err = err
			l.log.line(l.name, "close", "read: %v", err)
			return
		}
	}
}

var errStop = fmt.Errorf("stop")

// send writes one message and waits for the router's ACK. A NAK, no ACK or a
// dropped link returns an error; the caller must stop.
func (l *link) send(msg []byte) (time.Time, error) {
	if !l.allow[msg[0]] {
		return time.Time{}, fmt.Errorf("%w: command 0x%02X is not allowed in this phase", errStop, msg[0])
	}
	if l.guard != nil {
		if err := l.guard(msg); err != nil {
			return time.Time{}, fmt.Errorf("%w: %v", errStop, err)
		}
	}
	for len(l.acks) > 0 {
		<-l.acks
	}
	frame := swp08.Encode(msg)
	at := time.Now()
	if err := l.write(frame); err != nil {
		return at, fmt.Errorf("%w: write: %v", errStop, err)
	}
	l.log.line(l.name, "tx", "%s  [wire %s]", hexs(msg), hexs(frame))
	select {
	case k := <-l.acks:
		if k == swp08.KindNak {
			return at, fmt.Errorf("%w: NAK for %s", errStop, hexs(msg))
		}
		l.log.line(l.name, "ack", "in %.3f ms", float64(time.Since(at).Microseconds())/1000)
		return at, nil
	case <-l.done:
		return at, fmt.Errorf("%w: link dropped: %v", errStop, l.err)
	case <-time.After(time.Second):
		return at, fmt.Errorf("%w: no ACK in 1s for %s", errStop, hexs(msg))
	}
}

// collect returns the messages that match, until full() says so, no matching
// message for quiet, or max. Messages that do not match stay in the log only.
func (l *link) collect(match func([]byte) bool, full func([]rxMsg) bool, quiet, max time.Duration) ([]rxMsg, error) {
	var got []rxMsg
	end := time.After(max)
	q := time.NewTimer(quiet)
	defer q.Stop()
	for {
		select {
		case m := <-l.rx:
			if !match(m.msg) {
				continue
			}
			got = append(got, m)
			if full != nil && full(got) {
				return got, nil
			}
			q.Reset(quiet)
		case <-q.C:
			return got, nil
		case <-end:
			return got, nil
		case <-l.done:
			return got, fmt.Errorf("%w: link dropped: %v", errStop, l.err)
		}
	}
}

func (l *link) close() {
	_ = l.c.Close()
	<-l.done
}

func fail(lg *logger, err error) {
	lg.say("STOPPED: %v", err)
	os.Exit(1)
}

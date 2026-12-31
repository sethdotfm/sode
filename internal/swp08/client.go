package swp08

import (
	"context"
	"errors"
	"log"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrDown = errors.New("router not connected")
	ErrBusy = errors.New("router send queue full")
)

const (
	// A router that stops answering is dropped after probeIdle + probeTick + sendTries × ackTimeout, 5.25 s.
	ackTimeout  = time.Second
	probeIdle   = 2 * time.Second        // send the probe after this long without rx
	probeTick   = 250 * time.Millisecond // how often the writer looks at probeIdle
	sendTries   = 3
	minBackoff  = time.Second
	maxBackoff  = 10 * time.Second
	stableAfter = 30 * time.Second // a session this long resets the backoff
)

type State string

const (
	StateConnecting State = "connecting"
	StateUp         State = "up"
	StateDown       State = "down"
)

type Reason string

const (
	ReasonTake      Reason = "take"
	ReasonUndo      Reason = "undo"
	ReasonRetry     Reason = "retry"
	ReasonCheck     Reason = "check"
	ReasonConfirm   Reason = "confirm"
	ReasonResync    Reason = "resync"
	ReasonNames     Reason = "names"
	ReasonKeepalive Reason = "keepalive"
)

type Why struct {
	Reason Reason
	By     string
	// Note goes in the Communication Log row's Note, after any of its own (a panel page's tag).
	Note string
	// Assistant marks the Communication Log row: an assistant key caused the message (ADR 0016).
	Assistant bool
	// Router: the UID of the router that the message went to, for the Communication Log row. The app sets it; the
	// client does not read it.
	Router string
	// Done, if set, closes when the fate of the message is known. Callers count timeouts from when the router could
	// have seen it.
	Done chan struct{}
}

const (
	TxAck     = "ack"
	TxNak     = "nak"
	TxNoAck   = "noack" // written, nothing back; gave up
	TxWrite   = "write"
	TxDropped = "dropped" // queued, but the connection ended before it was written
)

type TxEvent struct {
	Msg    []byte
	Why    Why
	At     time.Time // first write (when queued, for dropped)
	Tries  int
	Result string
	Err    string
	Ack    time.Duration // from the last write to its ACK; 0 when there was none
}

type out struct {
	msg []byte
	why Why
	at  time.Time
}

type Client struct {
	Debug bool
	OnUp  func()
	// OnMsg runs on the reader goroutine for each valid message; keep it quick.
	OnMsg   func(msg []byte)
	OnState func(s State, err error)
	// OnTx runs on the writer goroutine, which waits for ACKs: it must not block.
	OnTx func(TxEvent)
	// Name gives the router's name for log lines (config.Router.DisplayName). It is read at each line, so a new title
	// or router count shows at once. Nil logs no name.
	Name func() string

	ackTimeout, probeIdle time.Duration
	// NewClient sets the constants of the same names. Tests make them short, so that the backoff and the probe
	// show in less than one second.
	probeTick, minBackoff, maxBackoff, stableAfter time.Duration
	dial                                           func(ctx context.Context, addr string) (net.Conn, error)

	mu     sync.Mutex
	addr   string
	probe  []byte   // sent on connect and when the link is quiet; must provoke a reply
	q      chan out // nil until the router has answered
	cancel context.CancelFunc
	kick   chan struct{}

	wmu sync.Mutex
}

var (
	errNoRouter = errors.New("no router configured")
	errRetarget = errors.New("reconnecting with new settings")
	ErrSilent   = errors.New("no reply from router")
)

func NewClient(addr string, probe []byte) *Client {
	d := net.Dialer{Timeout: 5 * time.Second, KeepAlive: 10 * time.Second}
	return &Client{addr: addr, probe: probe, kick: make(chan struct{}, 1),
		ackTimeout: ackTimeout, probeIdle: probeIdle,
		probeTick: probeTick, minBackoff: minBackoff, maxBackoff: maxBackoff, stableAfter: stableAfter,
		dial: func(ctx context.Context, addr string) (net.Conn, error) { return d.DialContext(ctx, "tcp", addr) }}
}

// logf writes a log line that names the router: "swp08: B Studio B: ...".
func (c *Client) logf(format string, args ...any) {
	if c.Name != nil {
		format = "swp08: " + c.Name() + ": " + format
	} else {
		format = "swp08: " + format
	}
	log.Printf(format, args...)
}

func (c *Client) SetTarget(addr string, probe []byte) {
	c.mu.Lock()
	c.addr, c.probe = addr, probe
	cancel := c.cancel
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	select {
	case c.kick <- struct{}{}:
	default:
	}
}

func (c *Client) target() (string, []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.addr, c.probe
}

// Messages queued on a connection that drops are discarded, never replayed: a stale take must not fire later.
// The push happens under mu, so after a session has cleared c.q nothing more lands in its queue.
func (c *Client) Send(msg []byte, why Why) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.q == nil {
		return ErrDown
	}
	select {
	case c.q <- out{msg, why, time.Now()}:
		return nil
	default:
		return ErrBusy
	}
}

func (c *Client) Run(ctx context.Context) {
	backoff := c.minBackoff
	for ctx.Err() == nil {
		select { // a kick from before this attempt is already honored
		case <-c.kick:
		default:
		}
		addr, _ := c.target()
		if addr == "" {
			c.state(StateDown, errNoRouter)
			select {
			case <-ctx.Done():
				return
			case <-c.kick:
			}
			continue
		}
		c.state(StateConnecting, nil)
		start := time.Now()
		err := c.session(ctx, addr)
		if ctx.Err() != nil {
			return
		}
		if errors.Is(err, errRetarget) {
			// New settings, not a failure: straight back to connecting.
			c.logf("%s: %v", addr, err)
			backoff = c.minBackoff
			continue
		}
		c.state(StateDown, err)
		if time.Since(start) > c.stableAfter {
			backoff = c.minBackoff
		}
		c.logf("%s: %v (retry in %s)", addr, err, backoff)
		select {
		case <-ctx.Done():
			return
		case <-c.kick:
			backoff = c.minBackoff
			continue
		case <-time.After(backoff):
		}
		backoff = min(backoff*2, c.maxBackoff)
	}
}

func (c *Client) state(s State, err error) {
	if c.OnState != nil {
		c.OnState(s, err)
	}
}

// A SetTarget at any point (mid-dial too) returns errRetarget whatever error surfaced: a reconnect, not a failure.
func (c *Client) session(ctx context.Context, addr string) (err error) {
	sctx, cancel := context.WithCancel(ctx)
	var q chan out
	var wdone chan struct{}
	defer func() {
		// A retarget is told by sctx ending first, so before cancel.
		if ctx.Err() == nil && sctx.Err() != nil {
			err = errRetarget
		}
		c.mu.Lock()
		c.q = nil
		c.cancel = nil
		c.mu.Unlock()
		cancel()
		if wdone != nil {
			<-wdone
		}
		// Whatever the writer did not get to is never sent.
		for q != nil {
			select {
			case m := <-q:
				c.tx(TxEvent{Msg: m.msg, Why: m.why, At: m.at, Result: TxDropped})
			default:
				q = nil
			}
		}
	}()
	c.mu.Lock()
	c.cancel = cancel
	stale := c.addr != addr // SetTarget ran before this session could be cancelled
	c.mu.Unlock()
	if stale {
		return errRetarget
	}

	conn, err := c.dial(sctx, addr)
	if err != nil {
		return err
	}
	c.logf("connected to %s", addr)
	go func() {
		<-sctx.Done()
		conn.Close()
	}()

	q = make(chan out, 4096)
	l := &link{conn: conn, acks: make(chan bool, 1), rx: newLastRx()}

	errc := make(chan error, 2)
	go func() { errc <- c.reader(conn, l.acks, l.rx) }()
	wdone = make(chan struct{})
	go func() { errc <- c.writer(sctx, q, l); close(wdone) }()

	wait := func(ch <-chan struct{}) error {
		select {
		case <-ch:
			return nil
		case err := <-errc:
			return err
		case <-sctx.Done():
			if ctx.Err() == nil {
				return errRetarget
			}
			return ctx.Err()
		}
	}

	// Up only after the router answers (a hung router accepts TCP); before that Send says ErrDown.
	if _, probe := c.target(); probe != nil {
		if err := wait(l.rx.heard); err != nil {
			return err
		}
	}
	c.mu.Lock()
	c.q = q
	c.mu.Unlock()
	c.state(StateUp, nil)
	if c.OnUp != nil {
		c.OnUp()
	}
	return wait(nil)
}

func (c *Client) tx(e TxEvent) {
	if c.OnTx != nil {
		c.OnTx(e)
	}
	if e.Why.Done != nil {
		close(e.Why.Done)
	}
}

func (c *Client) write(conn net.Conn, b []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	if c.Debug {
		c.logf("tx % X", b)
	}
	conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err := conn.Write(b)
	return err
}

// Monotonic offset from the session's start, so a wall-clock step cannot fake or hide a reply.
type lastRx struct {
	start time.Time
	at    atomic.Int64
	heard chan struct{}
	once  sync.Once
}

func newLastRx() *lastRx {
	return &lastRx{start: time.Now(), heard: make(chan struct{})}
}

func (l *lastRx) now() time.Duration { return time.Since(l.start) }

func (l *lastRx) mark() {
	l.at.Store(int64(l.now()))
	l.once.Do(func() { close(l.heard) })
}

func (l *lastRx) since(t time.Duration) bool { return time.Duration(l.at.Load()) > t }

func (l *lastRx) idle() time.Duration { return l.now() - time.Duration(l.at.Load()) }

func (c *Client) reader(conn net.Conn, acks chan bool, rx *lastRx) error {
	var dec Decoder
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			return err
		}
		rx.mark()
		if c.Debug {
			c.logf("rx % X", buf[:n])
		}
		var werr error
		dec.Feed(buf[:n], func(f Frame) {
			switch f.Kind {
			case KindAck, KindNak:
				select {
				case acks <- f.Kind == KindAck:
				default:
				}
			case KindBad:
				c.logf("%v, sending NAK", f.Err)
				werr = c.write(conn, NakFrame)
			case KindMsg:
				if f.Err != nil && c.Debug {
					c.logf("%v (accepted)", f.Err)
				}
				werr = c.write(conn, AckFrame)
				if c.OnMsg != nil {
					c.OnMsg(f.Msg)
				}
			}
		})
		if werr != nil {
			return werr
		}
	}
}

// link is what the writer of one session keeps.
type link struct {
	conn net.Conn
	acks chan bool
	rx   *lastRx
	// silent: writes in a row that the router said nothing after. The link drops at sendTries, whatever the messages
	// were, so a take on a frozen router waits no longer than the probe does.
	silent int
}

func (c *Client) writer(ctx context.Context, q chan out, l *link) error {
	tick := time.NewTicker(c.probeTick)
	defer tick.Stop()
	// The first probe, sent at once: the session waits for its reply.
	if err := c.check(ctx, l); err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case m := <-q:
			if ctx.Err() != nil { // picked over Done: it will not be written
				c.tx(TxEvent{Msg: m.msg, Why: m.why, At: m.at, Result: TxDropped})
				return ctx.Err()
			}
			if err := c.transmit(ctx, l, m); err != nil {
				return err
			}
		case <-tick.C:
			if l.rx.idle() > c.probeIdle {
				if err := c.check(ctx, l); err != nil {
					return err
				}
			}
		}
	}
}

// check sends the probe until the router says something. A router that says nothing (off, cable pulled, hung) ends
// the session.
func (c *Client) check(ctx context.Context, l *link) error {
	_, probe := c.target()
	if probe == nil {
		return nil
	}
	e := TxEvent{Msg: probe, Why: Why{Reason: ReasonKeepalive}, At: time.Now(), Result: TxNoAck}
	defer func() { c.tx(e) }()
	for l.silent < sendTries {
		if _, err := c.try(ctx, l, &e); err != nil || l.silent == 0 {
			return err
		}
	}
	return ErrSilent
}

// transmit sends o until the router ACKs it, sendTries times at most. The last write that can be silent is the
// probe's: the router can ignore one command and be well.
func (c *Client) transmit(ctx context.Context, l *link, o out) (err error) {
	e := TxEvent{Msg: o.msg, Why: o.why, At: o.at, Result: TxDropped}
	defer func() { c.tx(e) }()
	for range sendTries {
		if l.silent >= sendTries-1 {
			if err := c.check(ctx, l); err != nil {
				return err
			}
		}
		if e.Tries == 0 {
			e.At = time.Now()
		}
		if done, err := c.try(ctx, l, &e); done || err != nil {
			return err
		}
	}
	// A probe was answered on the way here, so the link is good. The next check gets all its tries.
	l.silent = 0
	c.logf("gave up on cmd 0x%02X after %d tries", o.msg[0], sendTries)
	return nil
}

// try writes the message of e one time and waits for its ACK. done: the router ACKed it.
func (c *Client) try(ctx context.Context, l *link, e *TxEvent) (done bool, err error) {
	select {
	case <-l.acks:
	default:
	}
	e.Tries++
	sent, wrote := l.rx.now(), time.Now()
	if err := c.write(l.conn, Encode(e.Msg)); err != nil {
		e.Result, e.Err = TxWrite, err.Error()
		return false, err
	}
	select {
	case ok := <-l.acks:
		l.silent = 0
		if ok {
			e.Result, e.Ack = TxAck, time.Since(wrote)
			return true, nil
		}
		e.Result = TxNak
		c.logf("NAK for cmd 0x%02X (try %d/%d)", e.Msg[0], e.Tries, sendTries)
	case <-time.After(c.ackTimeout):
		e.Result = TxNoAck
		l.silent++
		if l.rx.since(sent) {
			l.silent = 0
		}
		c.logf("no ACK for cmd 0x%02X (try %d/%d)", e.Msg[0], e.Tries, sendTries)
	case <-ctx.Done():
		e.Result = TxNoAck
		return false, ctx.Err()
	}
	return false, nil
}

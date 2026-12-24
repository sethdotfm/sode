package stress

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/sethdotfm/sode/internal/logstore"
)

const answerWait = 60 * time.Second

var errGone = errors.New("the connection ended")

// page is one browser: the WebSocket of the main page, with the routes and the History that a page would show.
type page struct {
	url, ip string
	conn    *websocket.Conn
	gone    chan struct{}

	mu      sync.Mutex
	err     error
	wait    map[string]chan []byte
	tally   map[string]map[[2]int]int // router UID → dst and level → src
	config  json.RawMessage           // cfg of the last hello
	version map[string]string
	recent  map[int]bool // the entries of the first hello
	seen    map[int]int  // entry id → times it came as a new entry
	lost    []string     // entries that a later hello took away
	hello   chan struct{}
	helloed bool
}

type wsMsg struct {
	T         string           `json:"t"`
	ID        *int             `json:"id"`
	U         [][3]int         `json:"u"`
	RouterUID string           `json:"routerUid"`
	E         *logstore.Entry  `json:"e"`
	Update    bool             `json:"update"`
	History   []logstore.Entry `json:"history"`
	Cfg       json.RawMessage  `json:"cfg"`
	Versions  map[string]string
	Routers   []struct {
		UID   string   `json:"uid"`
		Tally [][3]int `json:"tally"`
	} `json:"routers"`
}

func dialPage(base, ip string) (*page, error) {
	ctx, cancel := context.WithTimeout(context.Background(), answerWait)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+base[len("http"):]+"/ws", &websocket.DialOptions{
		HTTPHeader: http.Header{"X-Forwarded-For": {ip}}})
	if err != nil {
		return nil, err
	}
	c.SetReadLimit(1 << 27)
	p := &page{url: base, ip: ip, conn: c, gone: make(chan struct{}), wait: map[string]chan []byte{}, hello: make(chan struct{}),
		tally: map[string]map[[2]int]int{}, seen: map[int]int{}, recent: map[int]bool{}}
	go p.read()
	select {
	case <-p.hello:
	case <-p.gone:
		return nil, p.err
	case <-time.After(answerWait):
		c.CloseNow()
		return nil, errors.New("no hello")
	}
	return p, p.send(map[string]any{"t": "hi", "page": "main"})
}

func (p *page) read() {
	defer close(p.gone)
	for {
		_, b, err := p.conn.Read(context.Background())
		if err != nil {
			p.mu.Lock()
			p.err = err
			p.mu.Unlock()
			return
		}
		p.handle(b)
	}
}

func (p *page) handle(b []byte) {
	var m wsMsg
	// Names have other shapes in the fields that wsMsg reads for tally, so an error only drops a kind not used here.
	if json.Unmarshal(b, &m) != nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	switch m.T {
	case "hello":
		p.config, p.version = m.Cfg, m.Versions
		for _, r := range m.Routers {
			t := map[[2]int]int{}
			for _, x := range r.Tally {
				t[[2]int{x[0], x[1]}] = x[2]
			}
			p.tally[r.UID] = t
		}
		// A later hello (a Settings save) replaces the History of the page.
		top := -1
		for _, e := range m.History {
			top = max(top, e.ID)
		}
		for id := range p.seen {
			if id > top {
				p.lost = append(p.lost, fmt.Sprintf("a hello that ends at entry %d took entry %d away from a page", top, id))
			}
		}
		if !p.helloed {
			p.helloed = true
			for _, e := range m.History {
				p.recent[e.ID] = true
			}
			close(p.hello)
		}
	case "tally":
		for _, x := range m.U {
			p.tally[m.RouterUID][[2]int{x[0], x[1]}] = x[2]
		}
	case "entry":
		if !m.Update && m.E != nil {
			p.seen[m.E.ID]++
		}
	default:
		k := m.T
		if m.ID != nil {
			k = fmt.Sprintf("%s/%d", m.T, *m.ID)
		}
		if ch, ok := p.wait[k]; ok {
			delete(p.wait, k)
			ch <- b
		}
	}
}

func (p *page) send(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return p.conn.Write(ctx, websocket.MessageText, b)
}

func (p *page) expect(keys ...string) []chan []byte {
	out := make([]chan []byte, len(keys))
	p.mu.Lock()
	defer p.mu.Unlock()
	for i, k := range keys {
		out[i] = make(chan []byte, 1)
		p.wait[k] = out[i]
	}
	return out
}

func (p *page) await(ch chan []byte, out any) error {
	select {
	case b := <-ch:
		return json.Unmarshal(b, out)
	case <-p.gone:
		return errGone
	case <-time.After(answerWait):
		return errors.New("no answer")
	}
}

// ask sends m and waits for the answer of kind t with the id of m.
func (p *page) ask(t string, id int, m map[string]any, out any) error {
	ch := p.expect(fmt.Sprintf("%s/%d", t, id))[0]
	m["id"] = id
	if err := p.send(m); err != nil {
		return err
	}
	return p.await(ch, out)
}

func (p *page) signIn(id int, user, pin string) error {
	var r struct {
		OK  bool
		Err string
	}
	if err := p.ask("userSignInResult", id, map[string]any{"t": "userSignIn", "user": user, "pin": pin}, &r); err != nil {
		return err
	}
	if !r.OK {
		return errors.New(r.Err)
	}
	return nil
}

func (p *page) close() {
	_ = p.conn.Close(websocket.StatusNormalClosure, "")
	select {
	case <-p.gone:
	case <-time.After(5 * time.Second):
		p.conn.CloseNow()
	}
}

func (p *page) left() bool {
	select {
	case <-p.gone:
		return true
	default:
		return false
	}
}

// caller is one API caller: an API client, a panel, a user's key or an assistant.
type caller struct {
	base, ip, key string
	head          map[string]string
	hc            *http.Client
}

func newCaller(base, ip, key string) *caller {
	return &caller{base: base, ip: ip, key: key, hc: &http.Client{Timeout: 2 * answerWait, Transport: &http.Transport{MaxIdleConnsPerHost: 4}}}
}

func (c *caller) do(method, path string, body any, idem string) (int, []byte, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.base+path, rd)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("X-Forwarded-For", c.ip)
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if idem != "" {
		req.Header.Set("Idempotency-Key", idem)
	}
	for k, v := range c.head {
		req.Header.Set(k, v)
	}
	res, err := c.hc.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	return res.StatusCode, b, err
}

func (c *caller) close() { c.hc.CloseIdleConnections() }

// tool calls one tool of the MCP server. code is the refusal code, blank for none.
func (c *caller) tool(name string, args map[string]any, out any) (code string, err error) {
	st, b, err := c.do("POST", "/api/v1/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": name, "arguments": args}}, "")
	if err != nil {
		return "", err
	}
	if st != http.StatusOK {
		return errCode(st, b), nil
	}
	var r struct {
		Error  json.RawMessage
		Result struct {
			IsError bool
			Content []struct{ Text string }
		}
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return "", err
	}
	if len(r.Error) > 0 || len(r.Result.Content) == 0 {
		return "", fmt.Errorf("mcp: %s", b)
	}
	text := []byte(r.Result.Content[0].Text)
	if r.Result.IsError {
		var e struct{ Error string }
		_ = json.Unmarshal(text, &e)
		return e.Error, nil
	}
	return "", json.Unmarshal(text, out)
}

func errCode(status int, b []byte) string {
	var e struct{ Error struct{ Code string } }
	if json.Unmarshal(b, &e) == nil && e.Error.Code != "" {
		return e.Error.Code
	}
	return fmt.Sprintf("http_%d", status)
}

// listener is an API stream that a panel or an agent keeps open.
type listener struct {
	conn *websocket.Conn
	gone chan struct{}
}

// openStream reads the stream, or with read false leaves every frame in the buffers, as a stalled client does.
func (c *caller) openStream(query string, read bool) (*listener, error) {
	ctx, cancel := context.WithTimeout(context.Background(), answerWait)
	defer cancel()
	h := http.Header{"X-Forwarded-For": {c.ip}, "Authorization": {"Bearer " + c.key}}
	for k, v := range c.head {
		h.Set(k, v)
	}
	conn, _, err := websocket.Dial(ctx, "ws"+c.base[len("http"):]+"/api/v1/stream?"+query, &websocket.DialOptions{HTTPHeader: h})
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(1 << 27)
	l := &listener{conn: conn, gone: make(chan struct{})}
	go func() {
		defer close(l.gone)
		for read {
			if _, _, err := conn.Read(context.Background()); err != nil {
				return
			}
		}
	}()
	return l, nil
}

func (l *listener) close() { _ = l.conn.CloseNow() }

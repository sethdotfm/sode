package app

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"

	"github.com/sethdotfm/sode/internal/swp08"
)

const sentPage = 500

// Event kinds: link events share the Communication Log (seqs, paging, live view). Cmd, Wire, Dst and Src
// are -1 and hex is empty.
const (
	kindBrowser = "browser" // a browser's WebSocket connected or dropped
	kindCommand = "command" // something a browser asked for that acts
	kindLink    = "link"    // the router link came up, went down or was changed
	kindServer  = "server"  // Sode started or stopped
	// kindAPI is declared in apiaudit.go, and logstore.KindSettings in internal/logstore.
)

func event(kind, why, by, result string) logstore.Sent {
	return logstore.Sent{Kind: kind, Why: why, By: by, Result: result, Cmd: -1, Wire: -1, Dst: -1, Src: -1}
}

// onTx runs on the router writer goroutine (waits for ACKs): it only hands the event on; a
// full queue loses it, counted.
func (a *App) onTx(e swp08.TxEvent) {
	select {
	case a.txq <- e:
	default:
		a.queueFull()
	}
}

// queueFull runs under App.mu too, so it prints nothing: the server's log can be on the disk that does not answer.
func (a *App) queueFull() {
	a.txLost.Add(1)
	a.txFull.Add(1)
}

// tellDrops prints how many rows a full queue dropped: the first time at the next look, then one line in each every.
// It has its own goroutine, since logSent is the one that waits for the disk.
func (a *App) tellDrops(ctx context.Context, look, every time.Duration) {
	t := time.NewTicker(look)
	defer t.Stop()
	var told int64
	var last time.Time
	tell := func() {
		if n := a.txFull.Load() - told; n > 0 {
			log.Printf("sent log: the queue was full, so %d %s not in the Communication Log", n, plural(int(n), "row is", "rows are"))
			told, last = told+n, time.Now()
		}
	}
	for {
		select {
		case <-ctx.Done():
			tell()
			return
		case <-t.C:
			if last.IsZero() || time.Since(last) >= every {
				tell()
			}
		}
	}
}

// Only pushes, so safe under mu; a full queue loses it, counted.
func (a *App) logEvent(e logstore.Sent) {
	e.Time = time.Now()
	select {
	case a.evq <- e:
	default:
		a.queueFull()
	}
}

func (a *App) command(c *client, why, result, note string, err error) {
	a.commandBy(c.who(), why, result, note, err)
}

// commandBy: a command row by a name read before the command changed who c is.
func (a *App) commandBy(by, why, result, note string, err error) {
	e := event(kindCommand, why, by, result)
	e.Note = note
	if err != nil {
		e.Err = err.Error()
	}
	a.logEvent(e)
}

// logSent is the only writer, so seqs, live feed and file agree on order. On ctx end it
// writes what is queued and a stop row.
func (a *App) logSent(ctx context.Context) {
	failing := false // logged once per run of failed writes
	write := func(e logstore.Sent) {
		if e.Cmd >= 0 || e.Kind == kindLink {
			rc := a.r().routerOf(e.Router)
			e.Router, e.RouterTitle = rc.UID, rc.Title
		}
		var err error
		if e.Kind == logstore.KindSettings {
			e.Seq = a.sent.Next()
			err = a.saves.Append(&e)
		} else {
			err = a.sent.Append(&e)
		}
		if err != nil {
			// Not saved, so not shown live; its seq goes to the next entry. Counted with
			// queue drops.
			a.txLost.Add(1)
			if !failing {
				log.Printf("sent log: not saved: %v", err)
			}
			failing = true
			return
		}
		failing = false
		a.mu.Lock()
		a.pendSent = append(a.pendSent, e)
		a.mu.Unlock()
	}
	// Counted before the append so a failing disk does not lose the graph's data.
	tx := func(ev swp08.TxEvent) {
		e := a.describe(ev)
		// A removed router's late message counts on no graph.
		if u, ok := a.unit(ev.Why.Router); ok {
			u.up.Note(e)
		}
		write(e)
	}
	for {
		select {
		case <-ctx.Done():
			for {
				select {
				case ev := <-a.txq:
					tx(ev)
					continue
				case e := <-a.evq:
					write(e)
					continue
				default:
				}
				break
			}
			stop := event(kindServer, "", "", "stop")
			stop.Time = time.Now()
			write(stop)
			return
		case ev := <-a.txq:
			tx(ev)
		case e := <-a.evq:
			write(e)
		}
	}
}

func (a *App) describe(ev swp08.TxEvent) logstore.Sent {
	r := a.r()
	q := swp08.DescribeTx(ev.Msg)
	e := logstore.Sent{Time: ev.At, Kind: q.Kind, Wire: q.Level, Dst: q.Dst, Src: q.Src, Router: ev.Why.Router,
		By: ev.Why.By, Assistant: ev.Why.Assistant, Why: string(ev.Why.Reason), Tries: ev.Tries, Result: ev.Result, Err: ev.Err,
		Hex: fmt.Sprintf("% X", ev.Msg), AckMs: float64(ev.Ack.Microseconds()) / 1000}
	if len(ev.Msg) > 0 {
		e.Cmd = int(ev.Msg[0])
	}
	switch {
	case q.Kind == "salvoStage" || q.Kind == "salvoStageExt":
		e.Note = fmt.Sprintf("salvo %d", q.Group)
	case q.Kind == "salvoGo" && q.Clear:
		e.Note = fmt.Sprintf("salvo %d: clear", q.Group)
	case q.Kind == "salvoGo":
		e.Note = fmt.Sprintf("salvo %d: set", q.Group)
	case q.Kind == "protectSet" || q.Kind == "protectClear":
		e.Note = fmt.Sprintf("device %d", q.Device)
	}
	if ev.Why.Note != "" {
		if e.Note != "" {
			e.Note += "; "
		}
		e.Note += ev.Why.Note
	}
	if ev.Why.Reason == swp08.ReasonKeepalive {
		// A link check; whatever it asks about is beside the point.
		e.Kind = "keepalive"
		q.Level, q.Dst = -1, -1
		e.Wire, e.Dst = -1, -1
	}
	if l, ok := r.levelsOf(ev.Why.Router).byWire[q.Level]; ok && q.Level >= 0 {
		e.Level = l.UI
	}
	a.mu.Lock()
	if u, ok := a.unit(ev.Why.Router); ok {
		if q.Dst >= 0 {
			e.DstName = u.router.dstNames[q.Dst]
		}
		if q.Src >= 0 {
			e.SrcName = u.router.srcNames[q.Src]
		}
	}
	a.mu.Unlock()
	return e
}

// Caller holds mu. Rows with something for an Administrator only go out in two forms, by the reader's Role.
func (a *App) broadcastSent(es []logstore.Sent) {
	split := slices.ContainsFunc(es, adminOnly)
	var forms [2][]byte // by admin: 1 for an Administrator reader
	for c := range a.clients {
		if !c.sent {
			continue
		}
		admin := 0
		if !split || a.roleMu(c) == config.RoleAdministrator {
			admin = 1
		}
		if forms[admin] == nil {
			b, err := json.Marshal(sentAddMsg{T: "logAdd", Entries: forReader(es, admin == 1), Total: a.sent.Total(), Lost: a.txLost.Load()})
			if err != nil {
				log.Printf("marshal: %v", err)
				return
			}
			forms[admin] = b
		}
		a.deliver(c, forms[admin])
	}
}

// before -1 = newest. The read loop subscribed c already, in the policy step.
func (a *App) sentHistory(c *client, before int64, n int) {
	if n <= 0 || n > sentPage {
		n = sentPage
	}
	page, more, err := a.sent.Page(before, n)
	if err != nil {
		log.Printf("sent log: %v", err)
	}
	page = forReader(a.mergeSaves(page, before, more), a.role(c) == config.RoleAdministrator)
	a.reply(c, sentPageMsg{T: "logPage", Before: before, Entries: page, More: more, Total: a.sent.Total(), Lost: a.txLost.Load()})
}

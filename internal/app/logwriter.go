package app

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

const (
	// defaultLogRetry: the time between two tries while the disk does not take rows. The count of lost router messages
	// goes to the pages as often.
	defaultLogRetry = time.Second
	// logWaiting event rows and Settings saves rows can wait in memory for the disk. After that the oldest go.
	logWaiting = 5000
)

// logWriter writes the rows for logSent. A row that the disk does not take waits here and goes in later, with its own
// time. A router message does not wait, since there are too many: it is lost, and counted. Only logSent uses it.
type logWriter struct {
	a       *App
	wait    []logstore.Sent
	err     string     // why the last write failed, "" while the disk works
	owed    int64      // lost rows that no row in the log tells of yet
	late    int        // rows that waited and are in now, since the disk failed
	noted   int64      // what the lost count on the disk says
	full    int64      // how much of App.txFull is in owed
	told    logUnsaved // what the pages know
	toldAt  time.Time
	rowAt   time.Time // the last row of end
	printed bool
	before  bool // an earlier run left some of owed
}

func isSave(e logstore.Sent) bool { return e.Kind == logstore.KindSettings }

func (w *logWriter) write(e logstore.Sent) {
	if e.Cmd >= 0 || e.Kind == kindLink {
		rc := w.a.r().routerOf(e.Router)
		e.Router, e.RouterTitle = rc.UID, rc.Title
	}
	// A row goes behind the ones of its file that wait, so their order stays.
	behind := false
	if e.Cmd < 0 {
		behind = slices.ContainsFunc(w.wait, func(o logstore.Sent) bool { return isSave(o) == isSave(e) })
	}
	if !behind && w.put(&e) {
		w.show(e)
		return
	}
	if e.Cmd >= 0 {
		w.lose(1)
	} else {
		w.wait = append(w.wait, e)
		if n := logWaiting / 10; len(w.wait) > logWaiting {
			w.wait = append(w.wait[:0:0], w.wait[n:]...)
			w.lose(n)
		}
	}
	w.tell()
}

// put writes one row, and gives the cause in w.err when it fails.
func (w *logWriter) put(e *logstore.Sent) bool {
	var err error
	if isSave(*e) {
		e.Seq = w.a.sent.Next()
		err = w.a.saves.Append(e)
	} else {
		err = w.a.sent.Append(e)
	}
	if err == nil {
		return true
	}
	if w.err = err.Error(); !w.printed {
		log.Printf("sent log: not saved: %v", err)
		w.printed = true
	}
	return false
}

func (w *logWriter) show(e logstore.Sent) {
	w.a.mu.Lock()
	w.a.pendSent = append(w.a.pendSent, e)
	w.a.mu.Unlock()
}

func (w *logWriter) lose(n int) {
	w.owed += int64(n)
	w.a.txLost.Add(int64(n))
}

// settle tries the rows that wait. When each of them is in, one row tells of what was lost and ends the failure.
func (w *logWriter) settle() {
	if n := w.a.saves.TakeUnsure(); n > 0 {
		e := event(kindServer, "savesAged", "", "ok")
		e.Note = fmt.Sprintf("%d %s over 365 days old by the server's clock. The clock can be wrong: there was a month or more with no save", n, plural(n, "row", "rows"))
		e.Time = time.Now()
		w.write(e)
	}
	if n := w.a.txFull.Load(); n != w.full {
		w.owed, w.full = w.owed+n-w.full, n
	}
	// A queue that stays full gets one row a minute.
	if w.err == "" && (w.owed == 0 || time.Since(w.rowAt) < time.Minute) {
		w.tell()
		return
	}
	var left []logstore.Sent
	stuck := map[bool]bool{}
	for _, e := range w.wait {
		if save := isSave(e); stuck[save] || !w.put(&e) {
			stuck[save] = true
			left = append(left, e)
			continue
		}
		w.late++
		w.show(e)
	}
	if w.wait = left; len(left) == 0 {
		w.end()
	}
	w.tell()
}

func (w *logWriter) end() {
	e := event(kindServer, "logSaved", "", "ok")
	e.Time, e.Err = time.Now(), w.err
	var parts []string
	if w.late > 0 {
		parts = append(parts, fmt.Sprintf("%d %s waited for the disk and went in late", w.late, plural(w.late, "row", "rows")))
	}
	if w.owed > 0 {
		e.Why, e.Result = "logLost", "error"
		text := fmt.Sprintf("%d %s not in the log", w.owed, plural(int(w.owed), "row is", "rows are"))
		if w.before {
			text += ", from before this start"
		}
		parts = append(parts, text)
	}
	e.Note = strings.Join(parts, "; ")
	if !w.put(&e) {
		return
	}
	w.show(e)
	w.err, w.owed, w.late, w.printed, w.before, w.rowAt = "", 0, 0, false, false, time.Now()
}

// tell gives the state to the pages, and the count of what a restart now would lose to the disk. A change that is only
// one more lost router message waits for the next settle.
func (w *logWriter) tell() {
	a := w.a
	now := logUnsaved{N: len(w.wait), Lost: a.txLost.Load(), Err: w.err}
	if now != w.told && (now.N != w.told.N || now.Err != w.told.Err || time.Since(w.toldAt) >= a.logRetry) {
		w.told, w.toldAt = now, time.Now()
		a.mu.Lock()
		a.logUnsaved = now
		a.broadcast(logUnsavedMsg{T: "logUnsaved", logUnsaved: now})
		a.mu.Unlock()
	}
	if n := w.owed + int64(len(w.wait)); n != w.noted {
		if err := a.sent.SetLost(n); err == nil {
			w.noted = n
		} else if !w.printed {
			log.Printf("sent log: the count of lost rows is not saved: %v", err)
		}
	}
}

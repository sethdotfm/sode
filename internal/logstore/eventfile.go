package logstore

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// The event rows of the Communication Log (Cmd under 0) in their own file, so router messages do not push them out.
// They stay for KeepAge. Over eventCap, the rows that anybody or any poll can write in large numbers go first
// (dropTier). Thus a flood pushes out its own kind and not the sign-ins and keys.

// eventCap holds about 700 rows a day for KeepAge.
const eventCap = 64 << 20

// ageEvery: a look for old rows at each append would write the whole file again for each row.
const ageEvery = 24 * time.Hour

// fullRetry spaces the tries to make room when they fail, as on a full disk.
const fullRetry = time.Minute

func eventPath(path string) string {
	ext := filepath.Ext(path)
	return strings.TrimSuffix(path, ext) + ".events" + ext
}

// dropTier: over the cap, tier 0 goes before tier 1, and tier 2 is last. Tier 0 is what comes and goes in a loop.
// A browser needs no sign-in to connect, a client can read or stream, and a Router link can flap. The uptime record
// keeps the link changes too. Tier 1 is what Sode refused, which a browser with nobody signed in can also cause in a loop.
func dropTier(kind, why, result string) int8 {
	switch {
	case kind == "browser",
		kind == "api" && (why == "read" || why == "streamConnect" || why == "streamDisconnect"),
		kind == "link" && why == "":
		return 0
	case result == "refused" || result == "locked":
		return 1
	}
	return 2
}

// openEvents: with a bad line, the whole file is set aside and the good rows stay.
func (l *SentLog) openEvents() error {
	path := eventPath(l.path)
	temps, _ := filepath.Glob(path + ".tmp-*") // a kill leaves them
	for _, p := range temps {
		os.Remove(p)
	}
	var keep []bool
	bad, last := 0, int64(-1)
	s, err := readSegment(path, true, func(s *segment, b []byte) {
		seq, ok := seqOf(b)
		ok = ok && seq > last && json.Valid(b)
		if ok {
			last = seq
		} else {
			bad++
		}
		s.seqs = append(s.seqs, max(last, 0))
		keep = append(keep, ok)
	})
	if err != nil {
		return err
	}
	l.ev = s
	if bad > 0 {
		aside := badPath(path)
		if err := l.rewriteEvents(keep, aside); err != nil { // such as a full disk: the reads skip the bad lines
			l.noteDamage(fmt.Sprintf("%s: %d damaged lines, and the file could not be written again: %v", path, bad, err))
		} else {
			l.noteDamage(fmt.Sprintf("%s: %d damaged lines skipped; the whole file is kept as %s", path, bad, aside))
		}
	}
	l.agedAt = l.now()
	if err := l.pruneEvents(0); err != nil {
		log.Printf("sent log: old event rows stay: %v", err)
	}
	return nil
}

// eventRoom makes room for n bytes. false: the file is full and cannot be written again. Then the row goes with the
// router messages, which have their own cap. Caller holds mu.
func (l *SentLog) eventRoom(n int64) bool {
	now := l.now()
	over := l.ev.size+n > l.evCap
	if over && now.Sub(l.fullAt) < fullRetry {
		return false
	}
	if !over && now.Sub(l.agedAt) < ageEvery {
		return true
	}
	l.agedAt = now
	if err := l.pruneEvents(n); err != nil {
		log.Printf("sent log: old event rows stay: %v", err)
		if over {
			l.fullAt = now
		}
		return !over
	}
	return true
}

// pruneEvents drops the rows past KeepAge (agedOut), then what is over the cap with n more bytes, down to lowWater. Caller holds
// mu or owns l.
func (l *SentLog) pruneEvents(n int64) error {
	s := l.ev
	if len(s.offs) == 0 {
		return nil
	}
	now := l.now()
	keep := make([]bool, len(s.offs))
	tier := make([]int8, len(s.offs))
	times := make([]time.Time, len(s.offs))
	size, drop := s.size, 0
	r := bufio.NewReader(io.NewSectionReader(s.f, 0, s.size))
	for i := range s.offs {
		b, err := r.ReadBytes('\n')
		if err != nil {
			return err
		}
		var e struct {
			Time   time.Time `json:"time"`
			Kind   string    `json:"kind"`
			Why    string    `json:"why"`
			Result string    `json:"result"`
		}
		if json.Unmarshal(b, &e) != nil && i > 0 {
			e.Time = times[i-1]
		}
		if i == 0 && size+n <= l.evCap && !e.Time.Before(now.Add(-KeepAge)) && !e.Time.After(now) {
			return nil // the oldest row is not old, and there is room
		}
		keep[i], tier[i], times[i] = true, dropTier(e.Kind, e.Why, e.Result), e.Time
	}
	old, _ := agedOut(times, now, sureGap)
	for i := range old {
		keep[i] = false
		size -= s.end(i) - s.offs[i]
		drop++
	}
	if size+n > l.evCap {
		low := l.evCap / 5 * 4
		for t := range int8(3) {
			for i := range keep {
				if size+n <= low {
					break
				}
				if keep[i] && tier[i] == t {
					keep[i] = false
					size -= s.end(i) - s.offs[i]
					drop++
				}
			}
		}
	}
	if drop == 0 {
		return nil
	}
	return l.rewriteEvents(keep, "")
}

// rewriteEvents puts a file with only the lines of keep in the place of the event file. aside is a name for the file
// from before, or "" to drop it. On an error the event file is as it was. Caller holds mu or owns l.
func (l *SentLog) rewriteEvents(keep []bool, aside string) (err error) {
	s, path := l.ev, eventPath(l.path)
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	out := &segment{f: tmp}
	for i := 0; i < len(keep); i++ {
		if !keep[i] {
			continue
		}
		from := i
		for ; i < len(keep) && keep[i]; i++ {
			out.offs = append(out.offs, out.size)
			out.seqs = append(out.seqs, s.seqs[i])
			out.size += s.end(i) - s.offs[i]
		}
		if _, err := io.Copy(tmp, io.NewSectionReader(s.f, s.offs[from], s.end(i-1)-s.offs[from])); err != nil {
			return err
		}
	}
	if config.SyncWrites() {
		if err := tmp.Sync(); err != nil {
			return err
		}
	}
	if aside != "" {
		if err := os.Rename(path, aside); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		if aside != "" {
			os.Rename(aside, path)
		}
		return err
	}
	if d, derr := os.Open(filepath.Dir(path)); derr == nil {
		if config.SyncWrites() {
			d.Sync()
		}
		d.Close()
	}
	s.f.Close()
	l.ev = out
	return nil
}

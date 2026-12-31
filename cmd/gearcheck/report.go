package main

import (
	"fmt"
	"slices"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

const memoryLines = 12

// report is the text for a person. It can be made at any time, so an early stop has one too.
func (w *watcher) report() string {
	var b strings.Builder
	say := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	table := func(head string, rows func(row func(...any))) {
		t := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
		fmt.Fprintln(t, "  "+strings.ReplaceAll(head, "|", "\t"))
		rows(func(cells ...any) {
			for i, c := range cells {
				if i > 0 {
					fmt.Fprint(t, "\t")
				} else {
					fmt.Fprint(t, "  ")
				}
				fmt.Fprint(t, c)
			}
			fmt.Fprintln(t)
		})
		t.Flush()
		say("")
	}
	watched := w.now.Sub(w.start)

	say("SODE READ-ONLY CHECK")
	say("Sode:     %s, %s", w.version, w.r.base)
	say("From:     %s", stamp(w.start))
	say("To:       %s", stamp(w.now))
	say("Watched:  %s of %s%s", span(watched), span(w.limit), map[bool]string{true: ", stopped early"}[w.early])
	say("Server:   runs for %s, starts in this check: %d", span(time.Duration(w.uptime)*time.Second), w.restarts)
	say("")

	say("ROUTER LINKS")
	table("Router|Now|Drops|No reply|Reconnects|Time down|Up", func(row func(...any)) {
		for _, k := range w.routers {
			down := w.downOf(k)
			up := 100.0
			if watched > 0 {
				up = 100 * max(0, 1-float64(down)/float64(watched))
			}
			row(k.name, k.link, k.drops, k.silent, k.backUp, span(down), fmt.Sprintf("%.3f%%", up))
		}
	})
	if len(w.drops) > 0 {
		if w.dropCount > len(w.drops) {
			say("The last %d of %d drops:", len(w.drops), w.dropCount)
		} else {
			say("Each drop:")
		}
		table("At|Router|Down for|Reason", func(row func(...any)) {
			for _, d := range w.drops {
				long := "still down"
				if !d.back.IsZero() {
					long = span(d.back.Sub(d.at))
				}
				row(stamp(d.at), d.router.name, long, d.why)
			}
		})
	}

	say("ANSWERS")
	table("Router|Messages|Bad|Slow|Slowest ACK|Takes|Late|Failed", func(row func(...any)) {
		for _, k := range w.routers {
			row(k.name, k.messages, k.bad, k.slow, fmt.Sprintf("%.0f ms", k.worst), k.takes, len(k.late), len(k.failed))
		}
	})

	say("MEMORY AND COMMUNICATION LOG")
	table("At|Memory in use|Memory held|Log rows|Log size|Drops", func(row func(...any)) {
		points := slices.Clone(w.points)
		if n := len(points); n == 0 || points[n-1] != w.newest {
			points = append(points, w.newest)
		}
		for _, p := range pick(points, memoryLines) {
			live, held := mb(int64(p.live)), mb(int64(p.held))
			if w.noMemory {
				live, held = "not given", "not given"
			}
			if p.live == 0 && !w.noMemory {
				live = "not known yet"
			}
			row(stamp(p.at), live, held, p.rows, mb(p.size), p.drops)
		}
	})

	say("LOOK AT THIS")
	n := 0
	look := func(is bool, format string, args ...any) {
		if is {
			n++
			say("- "+format, args...)
		}
	}
	for _, k := range w.routers {
		look(k.drops > 0, "%s: drops of the link: %d.", k.name, k.drops)
		look(k.silent > 0, "%s: drops for no reply: %d. If the router was well then, it is too slow for the 2 s check.", k.name, k.silent)
		look(!k.downAt.IsZero(), "%s: the link is not up.", k.name)
		look(len(k.late) > 0, "%s: takes with a Late result: %d.", k.name, len(k.late))
		look(len(k.failed) > 0, "%s: Failed takes: %d. History has the reason of each.", k.name, len(k.failed))
		look(k.bad > 0, "%s: messages with no ACK, or only after a retry: %d.", k.name, k.bad)
		look(k.slow > 0, "%s: messages that needed more than %d ms for the ACK: %d.", k.name, logstore.SlowAckMs, k.slow)
	}
	look(w.restarts > 0, "Starts of Sode in this check: %d.", w.restarts)
	look(w.changed > 0, "Changes of a router in Settings: %d.", w.changed)
	look(w.lost > 0, "Communication Log rows that Sode could not save since it started: %d. The counts here can be too low.", w.lost)
	look(w.readErrs > 0, "Reads of Sode that failed: %d of %d. The last reason: %v", w.readErrs, w.reads, w.readErr)
	look(w.noMemory, "This Sode does not give its memory. It is too old, or the key does not have the log scope.")
	look(w.apiReads > 0, "Log API reads is on, so this check wrote rows in the log. Turn it off to measure the log.")
	if n == 0 {
		say("- Nothing. No link dropped, and no answer was late or missing.")
	}
	say("- Compare the first and the last line of the memory table. Memory in use must not grow all the time.")
	say("")
	say("This check only read from Sode. It sent nothing to a router.")
	return b.String()
}

func (w *watcher) downOf(k *routerSum) time.Duration {
	if k.downAt.IsZero() {
		return k.down
	}
	return k.down + max(0, w.now.Sub(k.downAt))
}

// pick gives n points at most, with the first and the last.
func pick(ps []point, n int) []point {
	if len(ps) <= n {
		return ps
	}
	out := make([]point, 0, n)
	for i := range n {
		out = append(out, ps[i*(len(ps)-1)/(n-1)])
	}
	return out
}

func stamp(t time.Time) string { return t.Local().Format("2006-01-02 15:04:05") }

func span(d time.Duration) string {
	if d < 10*time.Second {
		return d.Round(100 * time.Millisecond).String()
	}
	return d.Round(time.Second).String()
}

func mb(n int64) string {
	if n < 1e6 {
		return fmt.Sprintf("%.0f KB", float64(n)/1e3)
	}
	return fmt.Sprintf("%.1f MB", float64(n)/1e6)
}

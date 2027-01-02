package logstore

import "time"

// sureGap: a longer time with no row can be a clock that jumped.
const sureGap = 30 * 24 * time.Hour

// agedOut is how many of the oldest rows are past KeepAge. times are in file order, oldest first. A clock can jump, so the
// time of a row is no proof of its age. The age is the sum of the steps from each row to the next one and to now. A
// step back, or one longer than gap, counts as none. So a clock that is years ahead takes out no row, and a server that
// was off for long keeps its rows for longer. unsure: a step longer than sureGap counted.
func agedOut(times []time.Time, now time.Time, gap time.Duration) (n int, unsure bool) {
	var age time.Duration
	next, cut := now, now.Add(-KeepAge)
	for i := len(times) - 1; i >= 0; i-- {
		t := times[i]
		if d := next.Sub(t); d > 0 && d <= gap {
			age += d
			unsure = unsure || d > sureGap
		}
		if age > KeepAge && (t.Before(cut) || t.After(now)) {
			return i + 1, unsure
		}
		next = t
	}
	return 0, false
}

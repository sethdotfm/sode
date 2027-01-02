package logstore

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func eventRow(at time.Time, kind, why, by string) *Sent {
	return &Sent{Time: at, Kind: kind, Why: why, By: by, Result: "ok", Cmd: -1, Wire: -1, Dst: -1, Src: -1}
}

func linkCheck(at time.Time) *Sent {
	return &Sent{Time: at, Kind: "keepalive", Cmd: 1, Wire: -1, Dst: -1, Src: -1, Result: "ack"}
}

func mustAppend(t *testing.T, l *SentLog, e *Sent) {
	t.Helper()
	if err := l.Append(e); err != nil {
		t.Fatal(err)
	}
}

func openTestLog(t *testing.T, path string, capBytes, evCap int64, now func() time.Time) *SentLog {
	t.Helper()
	l, err := openSentLog(path, capBytes, evCap, now)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeLog(l) })
	return l
}

func closeLog(l *SentLog) {
	for _, s := range l.segments() {
		s.f.Close()
	}
}

func eachSeq(t *testing.T, l *SentLog) []int64 {
	t.Helper()
	var out []int64
	if err := l.Each(func(e Sent) error { out = append(out, e.Seq); return nil }); err != nil {
		t.Fatal(err)
	}
	return out
}

func countWhy(t *testing.T, l *SentLog, why string) int {
	t.Helper()
	n := 0
	if err := l.Each(func(e Sent) error {
		if e.Why == why {
			n++
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return n
}

// Router messages rotate away and the event rows stay. The two files read as one log. Each page holds exactly the
// rows under its cursor, in the order of the writes, also after a reopen.
func TestSentLogEventRowsOutliveRouterMessages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sent.jsonl")
	const capBytes = 3000
	l := openTestLog(t, path, capBytes, eventCap, time.Now)
	check := func() {
		t.Helper()
		all := eachSeq(t, l)
		if int64(len(all)) != l.Total() || l.Oldest() != all[0] {
			t.Fatalf("%d rows, total %d, oldest %d of %d", len(all), l.Total(), l.Oldest(), all[0])
		}
		for before := int64(-1); before <= l.next+1; before++ {
			top := len(all)
			for before >= 0 && top > 0 && all[top-1] >= before {
				top--
			}
			for _, n := range []int{1, 3, 7, 500} {
				page, more, err := l.Page(before, n)
				if err != nil {
					t.Fatal(err)
				}
				want := min(n, top)
				if len(page) != want || more != (top > want) {
					t.Fatalf("before %d n %d: %v more %v, want %d of %v", before, n, seqs(page), more, want, all[:top])
				}
				for i, e := range page {
					if e.Seq != all[top-1-i] {
						t.Fatalf("before %d n %d: %v, want the end of %v", before, n, seqs(page), all[:top])
					}
				}
			}
		}
	}
	events := 0
	for i := range 160 {
		if i%7 == 0 || i > 60 && i < 75 {
			mustAppend(t, l, eventRow(time.Now(), "command", "userSignIn", "Ana"))
			events++
		} else {
			mustAppend(t, l, linkCheck(time.Now()))
		}
		if i%20 == 0 {
			check()
		}
		if i%50 == 49 {
			closeLog(l)
			l = openTestLog(t, path, capBytes, eventCap, time.Now)
			if l.next != int64(i)+1 {
				t.Fatalf("next %d after a reopen, want %d", l.next, i+1)
			}
			check()
		}
	}
	if n := countWhy(t, l, "userSignIn"); n != events {
		t.Fatalf("%d sign-ins of %d", n, events)
	}
	if l.Oldest() != 0 || l.Total() >= 160 {
		t.Fatalf("oldest %d, total %d: no router message rotated away", l.Oldest(), l.Total())
	}
}

// A file from before the event file holds event rows too. They stay in it, and the new rows go on after them.
func TestSentLogReadsEventRowsOfAnOldInstall(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sent.jsonl")
	var b strings.Builder
	for i := range 6 {
		kind, cmd := "keepalive", 1
		if i%2 == 1 {
			kind, cmd = "command", -1
		}
		fmt.Fprintf(&b, `{"seq":%d,"time":"2026-12-01T10:00:0%dZ","kind":%q,"cmd":%d,"level":0,"wire":-1,"dst":-1,"src":-1,"tries":0,"result":"ok","hex":""}`+"\n", 40+i, i, kind, cmd)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	l := openTestLog(t, path, 1<<20, eventCap, time.Now)
	mustAppend(t, l, eventRow(time.Now(), "command", "userSignIn", "Ana"))
	mustAppend(t, l, linkCheck(time.Now()))
	page, more, err := l.Page(-1, 100)
	if err != nil || more || fmt.Sprint(seqs(page)) != "[47 46 45 44 43 42 41 40]" || page[1].Why != "userSignIn" {
		t.Fatalf("%v more %v err %v", seqs(page), more, err)
	}
	if got := readFile(t, path); !strings.HasPrefix(got, b.String()) {
		t.Fatal("the old rows of the file changed")
	}
	if len(l.Damaged()) != 0 {
		t.Fatalf("damaged %v", l.Damaged())
	}
}

func TestSentLogEventRowsStayAYear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sent.jsonl")
	c := &clock{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	l := openTestLog(t, path, 1<<20, eventCap, c.now)
	mustAppend(t, l, eventRow(c.t, "command", "first", "Ana"))
	c.add(24 * time.Hour)
	mustAppend(t, l, eventRow(c.t, "command", "second", "Ana"))
	weeks := (KeepAge - 25*time.Hour) / (7 * 24 * time.Hour)
	for range weeks {
		c.add(7 * 24 * time.Hour)
		mustAppend(t, l, eventRow(c.t, "command", "week", "Ana"))
	}
	c.add((KeepAge - 25*time.Hour) % (7 * 24 * time.Hour))
	mustAppend(t, l, eventRow(c.t, "command", "third", "Ana"))
	if countWhy(t, l, "first") != 1 {
		t.Fatal("a row went before 365 days")
	}
	c.add(24*time.Hour + time.Minute) // the look comes at most a day late
	mustAppend(t, l, eventRow(c.t, "command", "fourth", "Ana"))
	if countWhy(t, l, "first") != 0 || countWhy(t, l, "second") != 1 || l.Total() != 3+int64(weeks) {
		t.Fatalf("after 365 days: total %d", l.Total())
	}
	// Each append now has a row that is old, but the file is written again once a day, not for each.
	c.add(23 * time.Hour)
	f := l.ev.f
	for range 20 {
		mustAppend(t, l, eventRow(c.t, "command", "more", "Ana"))
	}
	if l.ev.f != f {
		t.Fatal("the file was written again in the same day")
	}
	// A long stop looks the same as a clock that jumped, so the rows stay. "second" is over 365 days now.
	n := l.Total() - 1
	c.add(2 * KeepAge)
	if l := openTestLog(t, path, 1<<20, eventCap, c.now); l.Total() != n {
		t.Fatalf("after a long stop: total %d, want %d", l.Total(), n)
	}
}

// A clock that jumps years ahead, and back, takes out no event row.
func TestSentLogEventRowsOutliveAClockJump(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sent.jsonl")
	c := &clock{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	l := openTestLog(t, path, 1<<20, eventCap, c.now)
	for _, d := range []time.Duration{0, 24 * time.Hour, 3 * KeepAge, 48 * time.Hour, -3 * KeepAge, 48 * time.Hour, -60 * KeepAge, 60 * KeepAge, 48 * time.Hour} {
		c.add(d)
		mustAppend(t, l, eventRow(c.t, "command", "userSignIn", "Ana"))
		l = openTestLog(t, path, 1<<20, eventCap, c.now)
	}
	if l.Total() != 9 {
		t.Fatalf("%d of 9 rows are left", l.Total())
	}
}

// A flood of connects drops connects. The sign-ins go only when they are over the cap themselves, oldest first.
func TestSentLogEventCapDropsFloodsFirst(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sent.jsonl")
	const evCap = 20_000
	l := openTestLog(t, path, 1<<20, evCap, time.Now)
	for i := range 20 {
		mustAppend(t, l, eventRow(time.Now(), "command", "userSignIn", fmt.Sprint("U", i)))
	}
	mustAppend(t, l, eventRow(time.Now(), "link", "routerNames", "Sode"))
	for i := range 1000 {
		mustAppend(t, l, eventRow(time.Now(), []string{"browser", "link"}[i%2], []string{"connect", ""}[i%2], "10.0.0.9"))
		mustAppend(t, l, eventRow(time.Now(), "api", []string{"read", "streamConnect"}[i%2], "Bot"))
	}
	if n := countWhy(t, l, "userSignIn"); n != 20 || countWhy(t, l, "routerNames") != 1 {
		t.Fatalf("%d of 20 sign-ins stay", n)
	}
	size := func() int64 {
		st, err := os.Stat(eventPath(path))
		if err != nil {
			t.Fatal(err)
		}
		return st.Size()
	}
	if n := size(); n > evCap || n != l.ev.size {
		t.Fatalf("%d bytes, cap %d", n, evCap)
	}
	for i := range 300 {
		mustAppend(t, l, eventRow(time.Now(), "command", "take", fmt.Sprint("T", i)))
	}
	if n := size(); n > evCap {
		t.Fatalf("%d bytes, cap %d", n, evCap)
	}
	page, _, err := l.Page(-1, 1)
	if err != nil || len(page) != 1 || page[0].By != "T299" || countWhy(t, l, "userSignIn") != 0 || countWhy(t, l, "connect") != 0 {
		t.Fatalf("newest %+v err %v", page, err)
	}
	closeLog(l)
	if l := openTestLog(t, path, 1<<20, evCap, time.Now); len(l.Damaged()) != 0 {
		t.Fatalf("the gaps read as damage: %v", l.Damaged())
	}
}

// When the event file is full and cannot be written again, event rows go with the router messages, which have a cap.
func TestSentLogFullEventFileThatCannotBeWritten(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root writes in any directory")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "sent.jsonl")
	c := &clock{time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	const evCap = 2000
	l := openTestLog(t, path, 1<<20, evCap, c.now)
	os.Chmod(dir, 0o500) // no new file, so no rewrite
	defer os.Chmod(dir, 0o700)
	for range 50 {
		mustAppend(t, l, eventRow(c.t, "command", "take", "Ana"))
	}
	if l.ev.size > evCap || len(l.cur.offs) == 0 || len(eachSeq(t, l)) != 50 {
		t.Fatalf("event file %d bytes, %d rows with the router messages", l.ev.size, len(l.cur.offs))
	}
	os.Chmod(dir, 0o700)
	c.add(2 * fullRetry)
	mustAppend(t, l, eventRow(c.t, "command", "take", "Ana"))
	if n := len(l.ev.seqs); l.ev.seqs[n-1] != 50 {
		t.Fatal("the event file did not take rows again")
	}
}

// One bad line does not hide a year of rows: the good ones stay, and the file from before is kept and named.
func TestSentLogDamagedEventFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sent.jsonl")
	l := openTestLog(t, path, 1<<20, eventCap, time.Now)
	for range 5 {
		mustAppend(t, l, eventRow(time.Now(), "command", "userSignIn", "Ana"))
	}
	f, _ := os.OpenFile(eventPath(path), os.O_RDWR, 0)
	f.WriteAt([]byte(strings.Repeat("#", 20)), l.ev.offs[2])
	f.WriteAt([]byte("not json\n{\"seq\":5,"), l.ev.size)
	f.Close()
	closeLog(l)
	l = openTestLog(t, path, 1<<20, eventCap, time.Now)
	mustAppend(t, l, eventRow(time.Now(), "command", "userSignIn", "Ana"))
	if got := fmt.Sprint(eachSeq(t, l)); got != "[0 1 3 4 5]" {
		t.Fatalf("rows %s", got)
	}
	bad, _ := filepath.Glob(eventPath(path) + ".bad-*")
	if len(bad) != 1 || len(l.Damaged()) != 1 || !strings.Contains(l.Damaged()[0], bad[0]) {
		t.Fatalf("set aside %v, named %v", bad, l.Damaged())
	}
}

// Refused tries need no sign-in, so they go before the sign-ins and keys that worked. The newest of them stay.
func TestSentLogEventCapDropsRefusedRowsNext(t *testing.T) {
	const evCap = 20_000
	l := openTestLog(t, filepath.Join(t.TempDir(), "sent.jsonl"), 1<<20, evCap, time.Now)
	mustAppend(t, l, eventRow(time.Now(), "command", "userSignIn", "Ana"))
	mustAppend(t, l, eventRow(time.Now(), "api", "keyCreate", "Ana"))
	for i := range 1000 {
		e := eventRow(time.Now(), "command", []string{"userSignIn", "take"}[i%2], fmt.Sprint("10.0.0.", i))
		e.Result = []string{"refused", "locked"}[i%2]
		mustAppend(t, l, e)
	}
	ok := 0
	if err := l.Each(func(e Sent) error {
		if e.Result == "ok" {
			ok++
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	page, _, err := l.Page(-1, 1)
	if ok != 2 || err != nil || page[0].By != "10.0.0.999" || l.Total() > 500 {
		t.Fatalf("%d of 2 good rows, total %d, newest %+v, err %v", ok, l.Total(), page, err)
	}
}

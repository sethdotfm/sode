package app

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"

	"github.com/sethdotfm/sode/internal/logstore"
)

// readOnlyFrom swaps the open file at path for a read-only one, so each later write to it fails.
func readOnlyFrom(t *testing.T, path string) {
	t.Helper()
	_, drop := readOnlyUntil(t, path)
	drop() // else the next call finds the kept file
}

// readOnlyUntil is readOnlyFrom with a way back. drop gives up the way back.
func readOnlyUntil(t *testing.T, path string) (fix, drop func()) {
	t.Helper()
	ro, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	fds, _ := os.ReadDir("/proc/self/fd")
	for _, d := range fds {
		var fd int
		fmt.Sscan(d.Name(), &fd)
		if to, _ := os.Readlink("/proc/self/fd/" + d.Name()); to == path && fd != int(ro.Fd()) {
			was, err := syscall.Dup(fd)
			if err == nil {
				err = syscall.Dup3(int(ro.Fd()), fd, syscall.O_CLOEXEC)
			}
			if err != nil {
				t.Fatal(err)
			}
			undo := sync.OnceFunc(func() { syscall.Close(was) })
			t.Cleanup(undo)
			return func() {
				if err := syscall.Dup3(was, fd, syscall.O_CLOEXEC); err != nil {
					t.Error(err)
				}
				undo()
			}, undo
		}
	}
	t.Fatalf("%s is not open", path)
	return nil, nil
}

// The row says what happened, not what the browser asked for.
func TestClearHistoryRowTellsAFailure(t *testing.T) {
	a := newTestApp(t)
	path := filepath.Join(t.TempDir(), "history.jsonl")
	h, err := logstore.OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	a.hist = h
	a.record(&logstore.Entry{Src: 1, Dst: 2, OK: true})
	defer startLog(t, a)()
	p := dialPeer(t, a)
	readOnlyFrom(t, path)
	p.send(map[string]any{"t": "clearHistory"})
	if r := p.until("clearHistoryResult"); r["ok"] == true || r["err"] == "" {
		t.Fatalf("answer %v", r)
	}
	if e := lastRow(t, a, "clearHistory"); e.Result != "error" || e.Err == "" {
		t.Fatalf("row %+v", e)
	}
}

package app

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/logstore"
)

// The logs hold names, addresses and settings, so only Sode's own user reads them, also a file that an older
// release made 0644.
func TestLogFilesAreOwnerOnly(t *testing.T) {
	dir := t.TempDir()
	hist, sent, saves := filepath.Join(dir, "history.jsonl"), filepath.Join(dir, "sent.jsonl"), filepath.Join(dir, "saves.jsonl")
	events := filepath.Join(dir, "sent.events.jsonl")
	for _, p := range []string{hist, sent, events, saves} {
		if err := os.WriteFile(p, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		os.Chmod(p, 0o644) // past the umask
	}
	h, err := logstore.OpenHistory(hist)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Append(&logstore.Entry{Time: time.Now()}); err != nil {
		t.Fatal(err)
	}
	_, err = logstore.OpenSentLog(sent, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	sl, err := logstore.OpenSaveLog(saves)
	if err != nil {
		t.Fatal(err)
	}
	if err := sl.Append(&logstore.Sent{Time: time.Now()}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{hist, sent, events, saves} {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if m := fi.Mode().Perm(); m != 0o600 {
			t.Errorf("%s is %o, want 600", filepath.Base(p), m)
		}
	}
}

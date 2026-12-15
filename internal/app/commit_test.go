package app

import (
	"errors"
	"os"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

func TestCommit(t *testing.T) {
	a := newTestApp(t)
	err := a.commit(func(cfg *config.Config) error {
		cfg.FilterSets = []config.FilterSet{{Name: "x"}}
		return nil
	}, commitOpts{})
	if err != nil || len(a.r().cfg.FilterSets) != 1 {
		t.Fatalf("commit: err=%v sets=%d", err, len(a.r().cfg.FilterSets))
	}

	want := errors.New("no")
	err = a.commit(func(*config.Config) error { return want }, commitOpts{})
	if err != want || len(a.r().cfg.FilterSets) != 1 {
		t.Fatalf("failed commit: err=%v", err)
	}
}

// A mutate error writes nothing, sends nothing and changes no token or key.
func TestCommitMutateErrorChangesNothing(t *testing.T) {
	a := userApp(t, false)
	w := watcher(a, "10.0.0.2")
	w()
	file := func() string {
		b, err := os.ReadFile(a.cfgPath)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return string(b)
	}
	before := file()
	was := a.r()
	a.cfgMu.Lock()
	err := a.commit(func(cfg *config.Config) error {
		cfg.Locks.Main = true
		cfg.Users[0].Persistent = true
		return errNoCheckChange
	}, commitOpts{})
	a.cfgMu.Unlock()
	if !errors.Is(err, errNoCheckChange) {
		t.Fatalf("err = %v", err)
	}
	if a.r() != was {
		t.Fatal("the runtime changed")
	}
	if file() != before {
		t.Fatal("the file changed")
	}
	if got := w(); len(got) != 0 {
		t.Fatalf("a failed commit sent %d messages", len(got))
	}
}

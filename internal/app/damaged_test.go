package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// Each store writes its file whole, so a file that does not load stays on disk when the next change writes.
func TestDamagedStoreFileIsSetAside(t *testing.T) {
	n := 1
	uid := func(a *App) string { return a.r().cfg.Routers[0].UID }
	write := map[string]func(*App) error{
		"icons.yaml": func(a *App) error { _, err := a.icons.add("Star", imgBytes("png", 1, 1), "image/png"); return err },
		"artdefaults.yaml": func(a *App) error {
			_, err := a.artDefaults.set(ArtDefault{Kind: artKindSource, Router: uid(a), N: &n, Name: "CAM 1", Art: "icon:video"}, nil)
			return err
		},
		"protects.json": func(a *App) error {
			return a.protects.put(protectRec{Router: uid(a), Dst: 1, Levels: []int{1}})
		},
		"panelwatch.yaml": func(a *App) error { return a.mon.setWatchInst("ana", "p-00000001", "", true) },
		"panelsets/everyone.yaml": func(a *App) error {
			_, err := a.panels.sets.create(PanelSet{Name: "New", Scope: panelShareAll})
			return err
		},
		"names/tielines.changes.yaml": func(a *App) error {
			a.tieChanges.set("t1", a.now(), false)
			a.tieChanges.write([]config.TieLine{{ID: "t1"}})
			return nil
		},
	}
	for name, change := range write {
		t.Run(name, func(t *testing.T) {
			a := userApp(t, false)
			path := filepath.Join(filepath.Dir(a.cfgPath), filepath.FromSlash(name))
			bad := "\t{ three records, one bad byte"
			if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
				t.Fatal(err)
			}
			var b *App
			lines := logsOf(t, func() { b = fixRestart(t, a, func(*config.Config) {}) })
			if err := change(b); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(path); err != nil {
				t.Fatalf("the change wrote no file: %v", err)
			}
			copies := fixDamagedCopies(t, filepath.Dir(path), filepath.Base(path))
			if len(copies) != 1 {
				t.Fatalf("copies %v, want one", copies)
			}
			if got, _ := os.ReadFile(copies[0]); string(got) != bad {
				t.Errorf("the copy holds %q", got)
			}
			for what, s := range map[string]string{"log": strings.Join(lines, "\n"), "start row": strings.Join(b.damaged, "\n")} {
				if !strings.Contains(s, copies[0]) {
					t.Errorf("the %s does not name the copy: %q", what, s)
				}
			}
		})
	}
}

func TestDamagedCheckpointsAreSetAside(t *testing.T) {
	a := userApp(t, false)
	p, err := a.panels.create(Panel{Name: "Desk", Rows: 1, Cols: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a.panels.cpPath(p.ID), []byte("\tbad"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.panels.pushLayout(p.ID, layoutOf(p), "ana", "push", nil); err != nil {
		t.Fatal(err)
	}
	if c := fixDamagedCopies(t, a.panels.Dir(), p.ID+".checkpoints"); len(c) != 1 {
		t.Fatalf("copies %v, want one", c)
	}
	if cps, _ := a.panels.checkpoints(p.ID); len(cps) != 1 {
		t.Fatalf("checkpoints: %+v", cps)
	}
}

// The next write drops a record that the load skipped, so one copy of the file stays, and only one.
func TestSkippedRecordKeepsACopyOfTheFile(t *testing.T) {
	a := userApp(t, false)
	dir := filepath.Dir(a.cfgPath)
	body := "rev: 3\nicons:\n  - {id: 0000000a, name: Good, type: image/png, size: 1}\n  - {id: nope, name: Bad id, type: image/png, size: 1}\n"
	if err := os.WriteFile(filepath.Join(dir, "icons.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		b := fixRestart(t, a, func(*config.Config) {})
		if len(b.icons.list()) != 1 || len(b.damaged) != 1 {
			t.Fatalf("icons %+v, damaged %q", b.icons.list(), b.damaged)
		}
	}
	c := fixDamagedCopies(t, dir, "icons.yaml")
	if len(c) != 1 {
		t.Fatalf("copies %v, want one", c)
	}
	if got, _ := os.ReadFile(c[0]); string(got) != body {
		t.Fatalf("the copy holds %q", got)
	}
}

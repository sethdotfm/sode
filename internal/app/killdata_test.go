package app

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// dataApp opens an App on the files of dir, as main does.
func dataApp(t testing.TB, dir string) *App {
	cfgPath := filepath.Join(dir, "config.yaml")
	cfg, exists, err := config.Load(cfgPath)
	if err != nil {
		t.Fatalf("config after a restart: %v", err)
	}
	if !exists {
		cfg = config.Defaults()
		withAdministrator(&cfg)
		cfg.Normalize()
		if err := config.Save(cfgPath, cfg); err != nil {
			t.Fatal(err)
		}
	}
	h, err := logstore.OpenHistory(filepath.Join(dir, "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	sl, err := logstore.OpenSentLog(filepath.Join(dir, "sent.jsonl"), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	sv, err := logstore.OpenSaveLog(filepath.Join(dir, "saves.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	a, err := New(cfg, cfgPath, h, sl, false)
	if err != nil {
		t.Fatal(err)
	}
	a.SetSettingsSaves(sv)
	return a
}

// A kill in the middle of Settings saves, panel saves, History and both logs. After each kill Sode starts, finds no
// damaged file, and has everything that it confirmed before.
func TestKillLosesNothingConfirmed(t *testing.T) {
	if dir := os.Getenv("SODE_TEST_KILL_DIR"); dir != "" {
		killChild(t, dir)
		return
	}
	slowTest(t)
	dir := settledTempDir(t)
	saved, entries, panels, rows, lostQueue := 0, 0, 0, 0, 0
	for round := range 12 {
		cmd := exec.Command(os.Args[0], "-test.run", "^TestKillLosesNothingConfirmed$", "-test.timeout", "60s")
		cmd.Env = append(os.Environ(), "SODE_TEST_KILL_DIR="+dir)
		out, _ := cmd.StdoutPipe()
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		lines := make(chan string, 10000)
		go func() {
			sc := bufio.NewScanner(out)
			for sc.Scan() {
				lines <- sc.Text()
			}
			close(lines)
		}()
		for l := range lines {
			if l == "READY" {
				break
			}
		}
		time.Sleep(time.Duration(50+rand.Intn(400)) * time.Millisecond)
		cmd.Process.Kill()
		title, hist, panel, save := "", -1, "", ""
		for l := range lines {
			f := strings.Fields(l)
			if len(f) != 2 {
				continue
			}
			switch f[0] {
			case "SAVED":
				title = f[1]
				saved++
			case "HIST":
				fmt.Sscan(f[1], &hist)
				entries++
			case "PANEL":
				panel = f[1]
				panels++
			case "ROW":
				save = f[1]
				rows++
			}
		}
		cmd.Wait()
		a := dataApp(t, dir)
		if len(a.damaged) > 0 || a.panels.dirFailed || len(a.panels.skipped) > 0 {
			t.Fatalf("round %d: damaged %q skipped %v", round, a.damaged, a.panels.skipped)
		}
		if len(a.r().cfg.Users) != 1 {
			t.Fatal("users gone")
		}
		var got, want int
		fmt.Sscan(strings.TrimPrefix(a.r().cfg.DefaultRouter().Title, "T"), &got)
		fmt.Sscan(strings.TrimPrefix(title, "T"), &want)
		if got < want {
			t.Errorf("round %d: settings at %d, confirmed %d", round, got, want)
		}
		if e, ok := a.hist.Get(hist); hist >= 0 && (!ok || !e.OK) {
			t.Errorf("round %d: History entry %d gone", round, hist)
		}
		if _, ok := a.panels.Get(panel); panel != "" && !ok {
			t.Errorf("round %d: panel %s gone", round, panel)
		}
		found := save == ""
		for _, r := range logged(t, a) {
			found = found || r.Note == save
		}
		if !found {
			lostQueue++
		}
	}
	t.Logf("12 kills: %d saves, %d entries, %d panels confirmed; all there. %d rows queued; the last queued row was missing %d times", saved, entries, panels, rows, lostQueue)
}

func killChild(t *testing.T, dir string) {
	a := dataApp(t, dir)
	startLog(t, a)
	c := adminClient(t, a)
	n := 0
	fmt.Sscan(strings.TrimPrefix(a.r().cfg.DefaultRouter().Title, "T"), &n)
	key := "router/" + a.r().cfg.DefaultRouter().UID + "/title"
	fmt.Println("READY")
	var ids []string
	for {
		n++
		title := fmt.Sprintf("T%d", n)
		mustSave(t, a, c, map[string]any{key: title})
		fmt.Println("SAVED", title)
		e := &logstore.Entry{Time: time.Now(), Src: 1, Dst: n, Levels: []int{1}, Prev: [][2]int{}, OK: true}
		if err := a.hist.Append(e); err == nil {
			fmt.Println("HIST", e.ID)
		}
		p := Panel{Name: title, Owner: c.userID(), Type: panelTypeButtons}
		if len(ids) > 20 {
			a.panels.delete(ids[0])
			ids = ids[1:]
		}
		if made, err := a.panels.create(p); err == nil {
			ids = append(ids, made.ID)
			fmt.Println("PANEL", made.ID)
		}
		a.command(c, "marker", "ok", title, nil)
		fmt.Println("ROW", title)
	}
}

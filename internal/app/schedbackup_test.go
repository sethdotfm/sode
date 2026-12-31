package app

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

func backupNames(t *testing.T, a *App) []string {
	t.Helper()
	got, err := filepath.Glob(filepath.Join(filepath.Dir(a.cfgPath), "backups", "*.zip"))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// Sode runs over two nights, and is then off at the time of the third.
func TestScheduledBackupEachNight(t *testing.T) {
	a := userApp(t, false)
	var clock atomic.Int64
	set := func(day, hour, min int) {
		clock.Store(time.Date(2026, 12, day, hour, min, 0, 0, time.Local).UnixNano())
	}
	a.now = func() time.Time { return time.Unix(0, clock.Load()) }
	run := func(a *App, day, hour, min int) (stop func()) {
		set(day, hour, min)
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { a.Run(ctx); close(done) }()
		return func() { cancel(); <-done }
	}
	want := func(what string, n int) {
		t.Helper()
		waitFor(t, what, func() bool { return len(backupNames(t, a)) == n })
	}
	stop := run(a, 1, 22, 0)
	defer func() { stop() }()
	time.Sleep(300 * time.Millisecond) // three ticks
	if got := backupNames(t, a); len(got) != 0 {
		t.Fatalf("a backup before the routers had their minute to answer: %v", got)
	}
	set(1, 22, 1)
	want("the first backup, since there was none", 1)
	set(2, 2, 59)
	time.Sleep(300 * time.Millisecond)
	if got := backupNames(t, a); len(got) != 1 {
		t.Fatalf("a second backup before 03:00: %v", got)
	}
	set(2, 3, 1)
	want("the backup of the night", 2)
	if fi, err := os.Stat(backupNames(t, a)[1]); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v, %v", fi.Mode(), err)
	}
	stop()
	hist, _ := logstore.OpenHistory("")
	next, err := New(a.r().cfg, a.cfgPath, hist, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	next.now = a.now
	stop = run(next, 4, 9, 0)
	time.Sleep(300 * time.Millisecond)
	set(4, 9, 1)
	want("one after the start, for the nights that Sode was off", 3)
}

// backupAt is one look of the scheduler at now, with no wait.
func backupAt(a *App, now time.Time) {
	a.mu.Lock()
	a.backup.busy = true
	a.mu.Unlock()
	a.backupIfDue(now, a.r().cfg.BackupKeep)
}

func backupNight(day int) time.Time { return time.Date(2026, 12, day, 3, 0, 30, 0, time.Local) }

func getBackup(t *testing.T, a *App, tok, path string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest("GET", path, nil)
	r.Header.Set(sessionHeader, tok)
	rec := httptest.NewRecorder()
	a.Handler(fstest.MapFS{}).ServeHTTP(rec, r)
	return rec
}

// The file of the night is Back up everything without This browser. The setup wizard of a new install restores it, and
// a second backup there is the same.
func TestScheduledBackupRestoresOnANewInstall(t *testing.T) {
	a, byHand := backupOf(t, true)
	backupAt(a, backupNight(2))
	names := backupNames(t, a)
	if len(names) != 1 {
		t.Fatalf("backups %v", names)
	}
	file, err := os.ReadFile(names[0])
	if err != nil {
		t.Fatal(err)
	}
	same := func(what string, want, got map[string][]byte) {
		t.Helper()
		for name := range want {
			// The manifest lists the categories, and only the file from a person has This browser.
			if name != "browser.yaml" && name != "manifest.yaml" && !bytes.Equal(want[name], got[name]) {
				t.Errorf("%s: %s differs:\n%s\n---\n%s", what, name, want[name], got[name])
			}
		}
		for name := range got {
			if _, ok := want[name]; !ok {
				t.Errorf("%s: %s is extra", what, name)
			}
		}
	}
	same("Back up everything", unzipAll(t, byHand), unzipAll(t, file))
	b := setupApp(t)
	_, key := restoreKey(t, b)
	if res := restored(t, postRestore(t, b, key, file, "")); len(res.Failed) != 0 {
		t.Fatalf("failed: %v", res.Failed)
	}
	backupAt(b, backupNight(3))
	again, err := os.ReadFile(backupNames(t, b)[0])
	if err != nil {
		t.Fatal(err)
	}
	same("the restored install", unzipAll(t, file), unzipAll(t, again))
}

func TestScheduledBackupPrunesOnlyItsOwn(t *testing.T) {
	a := userApp(t, false)
	lifeCommit(t, a, func(c *config.Config) { c.BackupKeep = 2 })
	dir := a.backupsPath()
	other := []string{"mine.zip", "sode-backup-old.zip", "sode-backup-20261201T030000Z.zip.keep", "notes.txt"}
	if err := os.MkdirAll(filepath.Join(dir, "sode-backup-20200101T030000Z.zip"), 0o700); err != nil {
		t.Fatal(err)
	}
	for _, n := range append(other, ".sode-123.tmp", "sode-backup-20991231T030000Z.zip") {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for day := 1; day <= 4; day++ {
		backupAt(a, backupNight(day))
	}
	var got []string
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		got = append(got, e.Name())
	}
	stamp := func(day int) string { return "sode-backup-" + backupNight(day).UTC().Format(backupStamp) + ".zip" }
	want := append(other, "sode-backup-20200101T030000Z.zip", stamp(3), stamp(4))
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("in the directory %v, want %v", got, want)
	}
}

// A backup that stops in the middle leaves the last good one, says why, and goes again an hour later.
func TestScheduledBackupKeepsTheLastGoodOne(t *testing.T) {
	a, _ := backupOf(t, true)
	c := &client{ip: "10.0.0.9", send: make(chan []byte, 4096)}
	register(a, c)
	run, stop := context.WithCancel(context.Background())
	defer stop()
	go a.logSent(run)
	backupAt(a, backupNight(1))
	good := backupNames(t, a)
	was, _ := os.ReadFile(good[0])
	left := func(what string) {
		t.Helper()
		ents, _ := os.ReadDir(a.backupsPath())
		if now, _ := os.ReadFile(good[0]); len(ents) != 1 || !bytes.Equal(now, was) {
			t.Fatalf("%s: %d files, the last good one is the same: %v", what, len(ents), bytes.Equal(now, was))
		}
	}
	why := func() any {
		f, _ := helloMap(t, a)["backupFailed"].(map[string]any)
		return f["why"]
	}

	n := 0
	a.backup.wrote = func(b int) error {
		if n++; n > 1 {
			return &os.PathError{Op: "write", Path: "/data/secret", Err: syscall.ENOSPC}
		}
		return nil
	}
	backupAt(a, backupNight(2))
	left("a full disk")
	if why() != "the disk is full" {
		t.Fatalf("the hello says %v", why())
	}
	if n < 2 {
		t.Fatal("it did not stop in the middle")
	}
	if e := lastRow(t, a, "backup", 2); e.Kind != kindServer || e.Result != "error" || e.Err != "the disk is full" {
		t.Fatalf("row %+v", e)
	}

	a.backup.wrote = nil
	a.backup.free = func(string) (int64, bool) { return int64(2*len(was)) - 1, true }
	backupAt(a, backupNight(2))
	left("too little room")
	if s, _ := why().(string); !strings.HasPrefix(s, "the disk has too little free space") {
		t.Fatalf("the hello says %v", why())
	}
	lifeCommit(t, a, func(c *config.Config) { c.ScheduledBackup = false })
	if why() != nil {
		t.Fatalf("off, and the hello still says %v", why())
	}
	lifeCommit(t, a, func(c *config.Config) { c.ScheduledBackup = true })

	// The scheduler waits an hour, then the disk has room again.
	a.backup.free = func(string) (int64, bool) { return int64(4 * len(was)), true }
	now := backupNight(2).Add(59 * time.Minute)
	a.now = func() time.Time { return now }
	a.mu.Lock()
	a.backup.checked = backupNight(2)
	a.mu.Unlock()
	a.backupTick()
	a.writes.wg.Wait()
	left("before the hour")
	now = now.Add(time.Minute)
	a.backupTick()
	a.writes.wg.Wait()
	if len(backupNames(t, a)) != 2 || why() != nil {
		t.Fatalf("after the hour: %v, %v", backupNames(t, a), why())
	}

	// A stop of Sode ends it, and that is no failure.
	a.writes.close()
	backupAt(a, backupNight(3))
	if len(backupNames(t, a)) != 2 || why() != nil {
		t.Fatalf("a stop in the middle: %v, %v", backupNames(t, a), why())
	}
}

func TestScheduledBackupNeedsAConfigAndTheSetting(t *testing.T) {
	for name, a := range map[string]*App{"no config path": newTestApp(t), "off": userApp(t, false), "setup is not done": setupApp(t)} {
		if name == "off" {
			lifeCommit(t, a, func(c *config.Config) { c.ScheduledBackup = false })
		}
		now := backupNight(2)
		a.now = func() time.Time { return now }
		for range 3 {
			a.backupTick()
			a.writes.wg.Wait()
			now = now.Add(24 * time.Hour)
		}
		if name == "no config path" {
			if a.cfgPath != "" {
				t.Fatal("the app has a config path")
			}
			if _, err := os.Stat(backupsDir); err == nil {
				t.Error("no config path, and a backup in the working directory")
			}
		} else if got := backupNames(t, a); len(got) != 0 {
			t.Errorf("%s: %v", name, got)
		}
	}
}

func TestLastNight(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Skip(err)
	}
	at := func(m time.Month, d, h, min int) time.Time { return time.Date(2026, m, d, h, min, 0, 0, berlin) }
	for _, c := range [][2]time.Time{
		{at(12, 2, 2, 59), at(12, 1, 3, 0)},
		{at(12, 2, 3, 0), at(12, 2, 3, 0)},
		{at(3, 29, 1, 59), at(3, 28, 3, 0)}, // the night that has no 02:30
		{at(3, 29, 3, 1), at(3, 29, 3, 0)},
		{at(10, 25, 2, 30), at(10, 24, 3, 0)},
		{at(1, 1, 1, 0), time.Date(2025, 12, 31, 3, 0, 0, 0, berlin)},
	} {
		if got := lastNight(c[0]); !got.Equal(c[1]) {
			t.Errorf("at %v: %v, want %v", c[0], got, c[1])
		}
	}
}

// The rights are those of Back up everything: an Administrator, and a PIN recheck for a file with PIN hashes.
func TestScheduledBackupDownload(t *testing.T) {
	a, tok := exportApp(t)
	backupAt(a, backupNight(1))
	var list struct {
		At    string
		Files []backupFile
	}
	rec := getBackup(t, a, tok, "/api/backups")
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || rec.Code != 200 || len(list.Files) != 1 || !strings.HasPrefix(list.At, "03:00 ") {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	path := "/api/backups/" + list.Files[0].Name
	ana := signInToken(t, a, "Ana", "1234")
	for _, p := range []string{"/api/backups", path} {
		if rec := getBackup(t, a, ana, p); rec.Code != 403 {
			t.Errorf("a Standard user, %s: %d", p, rec.Code)
		}
		if rec := getBackup(t, a, "", p); rec.Code != 401 {
			t.Errorf("signed out, %s: %d", p, rec.Code)
		}
	}
	a.mu.Lock()
	for c := range a.clients {
		c.u.recheck = recheck{}
	}
	a.mu.Unlock()
	if rec := getBackup(t, a, tok, path); rec.Code != 403 || !strings.Contains(rec.Body.String(), "recheck") {
		t.Fatalf("with no recheck: %d %s", rec.Code, rec.Body)
	}
	defer recheckSession(a, tok)()
	rec = getBackup(t, a, tok, path)
	want, _ := os.ReadFile(backupNames(t, a)[0])
	if rec.Code != 200 || !bytes.Equal(rec.Body.Bytes(), want) || !strings.Contains(rec.Header().Get("Content-Disposition"), list.Files[0].Name) {
		t.Fatalf("download: %d, %d bytes, %v", rec.Code, rec.Body.Len(), rec.Header())
	}
	if err := os.WriteFile(filepath.Join(a.backupsPath(), "mine.zip"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"mine.zip", "..%2Fconfig.yaml", "..%2f..%2fetc%2fpasswd", ".", "sode-backup-20200101T030000Z.zip"} {
		if rec := getBackup(t, a, tok, "/api/backups/"+name); rec.Code == 200 {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
}

func TestScheduledBackupIsAnAdministratorsSetting(t *testing.T) {
	a := userApp(t, false)
	c := &client{ip: "10.0.0.8", send: make(chan []byte, 4096)}
	register(a, c)
	if err := a.UserUnlockAs(c, "Ana", "1234"); err != nil {
		t.Fatal(err)
	}
	res, _ := a.saveKeys(c, map[string]any{"scheduledBackup": false})
	if a.r().cfg.ScheduledBackup != true || res["scheduledBackup"].Reason != reasonRole {
		t.Fatalf("a Standard user: %+v", res["scheduledBackup"])
	}
	for _, n := range []int{0, config.MaxBackupKeep + 1} {
		if res, _ := a.saveKeys(adminClient(t, a), map[string]any{"backupKeep": n}); res["backupKeep"].Reason != reasonInvalid {
			t.Errorf("keep %d: %+v", n, res["backupKeep"])
		}
	}
}

package app

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"syscall"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// The scheduled backup (docs/agents/server.md): the file of Back up everything, each night, in backupsDir beside the
// config. A browser's own values are not in it, since no browser takes part.

const (
	backupsDir  = "backups"
	backupHour  = 3 // in the time zone of the server
	backupStamp = "20060102T150405Z"
	// backupCheck is also the wait after a start, in which the routers answer and send their names.
	backupCheck = time.Minute
	backupRetry = time.Hour
)

// Sode lists, sends and deletes only files with these names in backupsDir.
var (
	backupNameRe = regexp.MustCompile(`^sode-backup-(\d{8}T\d{6}Z)\.zip$`)
	backupTempRe = regexp.MustCompile(`^\.sode-\d+\.tmp$`) // config.AtomicWriteTo's, after a stop in the middle
)

var backupCategories = slices.DeleteFunc(exportCategoryNames(), func(c string) bool { return c == catBrowser })

// backupState is guarded by App.mu. free and wrote are test seams, set before Run.
type backupState struct {
	checked time.Time // the last look at what is due
	busy    bool
	failed  *backupFailed // nil after a good one
	free    func(dir string) (int64, bool)
	wrote   func(n int) error // runs before each write of n bytes
}

type backupFile struct {
	Name string    `json:"name"`
	At   time.Time `json:"at"`
	Size int64     `json:"size"`
}

func (a *App) backupsPath() string { return filepath.Join(filepath.Dir(a.cfgPath), backupsDir) }

// listBackups gives the newest first. One from after now is from a wrong clock and counts as the oldest. So it does not
// stop the next backup or push out a good one.
func listBackups(dir string, now time.Time) ([]backupFile, error) {
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []backupFile
	for _, e := range ents {
		m := backupNameRe.FindStringSubmatch(e.Name())
		if m == nil || !e.Type().IsRegular() {
			continue
		}
		at, err := time.Parse(backupStamp, m[1])
		if err != nil {
			continue
		}
		if fi, err := e.Info(); err == nil {
			out = append(out, backupFile{e.Name(), at, fi.Size()})
		}
	}
	slices.SortFunc(out, func(x, y backupFile) int {
		if fx, fy := x.At.After(now), y.At.After(now); fx != fy {
			if fx {
				return 1
			}
			return -1
		}
		return y.At.Compare(x.At)
	})
	return out, nil
}

// lastNight is the last time before now at which a backup was due.
func lastNight(now time.Time) time.Time {
	y, m, d := now.Date()
	if t := time.Date(y, m, d, backupHour, 0, 0, 0, now.Location()); !t.After(now) {
		return t
	}
	return time.Date(y, m, d-1, backupHour, 0, 0, 0, now.Location())
}

// backupTick looks once a minute for a backup that is due: none since last night. So a server that was off at that
// time makes one after its start.
func (a *App) backupTick() {
	cfg, now := a.r().cfg, a.now()
	if a.cfgPath == "" || !cfg.ScheduledBackup || a.setupPendingCfg(cfg) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	b := &a.backup
	if b.checked.IsZero() {
		b.checked = now
	}
	if since := now.Sub(b.checked); b.busy || since >= 0 && since < backupCheck {
		return
	}
	b.checked = now
	if b.failed != nil {
		if since := now.Sub(time.UnixMilli(b.failed.At)); since >= 0 && since < backupRetry {
			return
		}
	}
	done, ok := a.writes.start("backup")
	if !ok {
		return
	}
	b.busy = true
	go func() {
		defer done()
		a.backupIfDue(now, cfg.BackupKeep)
	}()
}

func (a *App) backupIfDue(now time.Time, keep int) {
	have, err := listBackups(a.backupsPath(), now)
	made := false
	var note string
	if err == nil && (len(have) == 0 || have[0].At.After(now) || have[0].At.Before(lastNight(now))) {
		made = true
		note, err = a.makeBackup(have, now, keep)
	}
	var failed *backupFailed
	if err != nil && !errors.Is(err, errShuttingDown) {
		log.Printf("backup: %v", err)
		failed = &backupFailed{now.UnixMilli(), backupWhy(err)}
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	was := a.backup.failed
	a.backup.busy = false
	if errors.Is(err, errShuttingDown) || failed == nil && !made && was == nil {
		return
	}
	a.backup.failed = failed
	a.broadcastPage(backupStatusMsg{T: "backupStatus", Failed: a.backupFailedMu(a.r().cfg)})
	if failed != nil && (was == nil || was.Why != failed.Why) { // one row for a fault, not one each hour
		e := event(kindServer, "backup", "", "error")
		e.Err = failed.Why
		a.logEvent(e)
	}
	if failed == nil && made {
		e := event(kindServer, "backup", "", "ok")
		e.Note = note
		a.logEvent(e)
	}
}

// Caller holds mu.
func (a *App) backupFailedMu(cfg config.Config) *backupFailed {
	if !cfg.ScheduledBackup {
		return nil
	}
	return a.backup.failed
}

type backupRoomErr struct{ need int64 }

func (e backupRoomErr) Error() string {
	return fmt.Sprintf("the disk has too little free space: a backup needs %d MiB", (e.need+1<<20-1)>>20)
}

// makeBackup writes the backup of now and then deletes the oldest past keep. have is listBackups. The note names the
// file and what it does not hold.
func (a *App) makeBackup(have []backupFile, now time.Time, keep int) (note string, err error) {
	dir := a.backupsPath()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	sweepBackupTemps(dir)
	name := "sode-backup-" + now.UTC().Format(backupStamp) + ".zip"
	var size int64
	for try := 0; ; try++ {
		plan, err := a.planExport(exportReq{Categories: backupCategories, IncludePins: true})
		if err == nil {
			size, err = plan.size()
		}
		if err != nil {
			return "", err
		}
		need := 2 * size
		if len(have) > 0 {
			need = max(need, 2*have[0].Size)
		}
		if free, ok := a.backup.free(dir); ok && free < need {
			return "", backupRoomErr{need}
		}
		note = fmt.Sprintf("%s, %d bytes", name, size)
		if n := len(plan.leftOut); n > 0 {
			note += ", " + plan.leftOutText()
		}
		err = config.AtomicWriteTo(filepath.Join(dir, name), func(w io.Writer) error { return plan.write(backupWriter{a, w}) })
		if err == nil {
			break
		}
		if !errors.Is(err, errExportChanged) || try == 2 {
			return "", err
		}
	}
	for i, f := range have {
		if i >= keep-1 && f.Name != name {
			if err := os.Remove(filepath.Join(dir, f.Name)); err != nil {
				log.Printf("backup: deleting an old one: %v", err)
			}
		}
	}
	return note, nil
}

// backupWriter ends a backup when Sode stops, so a large one does not hold the stop.
type backupWriter struct {
	a *App
	w io.Writer
}

func (b backupWriter) Write(p []byte) (int, error) {
	if b.a.writes.closing() {
		return 0, errShuttingDown
	}
	if b.a.backup.wrote != nil {
		if err := b.a.backup.wrote(len(p)); err != nil {
			return 0, err
		}
	}
	return b.w.Write(p)
}

func sweepBackupTemps(dir string) {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if backupTempRe.MatchString(e.Name()) && e.Type().IsRegular() {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// backupWhy is the cause in words, with no path: each page gets it, also a locked one.
func backupWhy(err error) string {
	var path *fs.PathError
	var link *os.LinkError
	switch {
	case errors.Is(err, syscall.ENOSPC), errors.Is(err, syscall.EDQUOT):
		return "the disk is full"
	case errors.Is(err, syscall.EROFS), errors.Is(err, fs.ErrPermission):
		return "Sode cannot write to its data directory"
	case errors.As(err, &path):
		return path.Err.Error()
	case errors.As(err, &link):
		return link.Err.Error()
	}
	return err.Error()
}

// serveBackups lists the scheduled backups for Settings, newest first.
func (a *App) serveBackups(w http.ResponseWriter, r *http.Request) {
	if !a.httpAdmin(w, r, "") {
		return
	}
	now := a.now()
	zone, _ := now.Zone()
	files := []backupFile{}
	if a.cfgPath != "" {
		have, err := listBackups(a.backupsPath(), now)
		if err != nil {
			apiFail(w, http.StatusInternalServerError, "internal", "Sode cannot read its backups: "+backupWhy(err)+".")
			return
		}
		files = append(files, have...)
	}
	w.Header().Set("Cache-Control", "no-store")
	apiJSON(w, struct {
		At    string       `json:"at"`
		Files []backupFile `json:"files"`
	}{fmt.Sprintf("%02d:00 %s", backupHour, zone), files})
}

// serveBackup sends one backup. It has PIN hashes, so it needs the same PIN recheck as Back up everything. The name
// only picks from the list, and never becomes a path.
func (a *App) serveBackup(w http.ResponseWriter, r *http.Request) {
	if !a.httpAdmin(w, r, "backupDownload") {
		return
	}
	by := a.importActor(r).Name
	if !a.tokenRechecked(r.Header.Get(sessionHeader)) {
		a.commandBy(by, "backupDownload", "refused", "", recheckErr{})
		apiFail(w, http.StatusForbidden, "recheck", recheckErr{}.Error())
		return
	}
	var have []backupFile
	if a.cfgPath != "" {
		have, _ = listBackups(a.backupsPath(), a.now())
	}
	i := slices.IndexFunc(have, func(f backupFile) bool { return f.Name == r.PathValue("name") })
	if i < 0 {
		apiFail(w, http.StatusNotFound, "not_found", "Sode does not have this backup any more.")
		return
	}
	f, err := os.Open(filepath.Join(a.backupsPath(), have[i].Name))
	var fi os.FileInfo
	if err == nil {
		defer f.Close()
		fi, err = f.Stat()
	}
	if err != nil {
		a.commandBy(by, "backupDownload", "error", have[i].Name, errors.New(backupWhy(err)))
		apiFail(w, http.StatusInternalServerError, "internal", "Sode cannot read this backup: "+backupWhy(err)+".")
		return
	}
	a.commandBy(by, "backupDownload", "ok", have[i].Name, nil)
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", `attachment; filename="`+have[i].Name+`"`)
	w.Header().Set("Content-Length", strconv.FormatInt(fi.Size(), 10))
	if _, err := io.Copy(w, f); err != nil {
		panic(http.ErrAbortHandler) // as serveExport
	}
}

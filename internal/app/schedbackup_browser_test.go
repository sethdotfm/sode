package app

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// backupPage is Settings > Scheduled backup of an Administrator, with three backups.
func backupPage(t *testing.T) (*tab, *App) {
	t.Helper()
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	for day := 1; day <= 3; day++ {
		backupAt(a, backupNight(day))
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/#settings")
	b.waitFor("Settings open", `document.documentElement.dataset.view === 'settings'`)
	signInSettings(b)
	b.waitFor("the backups", `document.querySelectorAll('#backup-pick option').length === 3 && !document.getElementById('backup-download').disabled`)
	b.eval(`(() => {
		// No real download: the runner's Downloads folder stays empty.
		const click = HTMLAnchorElement.prototype.click;
		HTMLAnchorElement.prototype.click = function () { if (this.download) window.downloaded = this.download; else click.call(this); };
		document.querySelector('[data-section="scheduled-backup"]').scrollIntoView({ block: 'center', behavior: 'instant' });
		return true;
	})()`)
	return b, a
}

func failBackup(a *App) {
	a.mu.Lock()
	a.backup.free = func(string) (int64, bool) { return 0, true }
	a.mu.Unlock()
	backupAt(a, time.Now())
}

const backupNote = `document.getElementById('backup-note').textContent`

func TestChromeScheduledBackup(t *testing.T) {
	b, a := backupPage(t)
	b.waitFor("the last good one", backupNote+`.startsWith('Last good backup: 2026-12-03')`)
	b.shot("good")

	b.eval(`(() => {
		window.reads = 0;
		const real = window.fetch;
		window.fetch = (u, o) => { if (/api\/backups\/.*zip/.test(u?.url || u)) window.reads++; return real(u, o); };
		return true;
	})()`)
	busy := func(id string) string {
		return `(() => { const n = document.getElementById('` + id + `'); return n.getAttribute('aria-busy') === 'true' && !n.disabled && n.matches('.bl-btn--async.bl-btn--loading') && !!n.textContent; })()`
	}
	b.eval(`document.getElementById('backup-download').click(); true`)
	b.waitFor("PIN recheck before Cancel", `!!document.getElementById('recheck-pin')?.offsetParent`)
	b.eval(`document.getElementById('recheck-cancel').click(); true`)
	b.waitFor("Cancel gives the resting line again", backupNote+`.startsWith('Last good backup: ') && !document.querySelector('#backup-note .bl-note--error') && !document.getElementById('backup-restore').disabled`)

	b.eval(`(() => { const n = document.getElementById('backup-download'); n.focus(); n.click(); return true; })()`)
	b.waitFor("PIN recheck asked", `!!document.getElementById('recheck-pin')?.offsetParent`)
	b.waitFor("Download is busy and keeps its words", busy("backup-download"))
	reads := b.eval(`window.reads`)
	b.eval(`document.getElementById('backup-download').click(); document.getElementById('backup-restore').click(); true`)
	if now := b.eval(`window.reads`); now != reads {
		t.Errorf("a press while a backup is read started another read: %v, was %v", now, reads)
	}
	b.eval(`document.getElementById('recheck-pin').value = '1234'; document.getElementById('recheck-go').click(); true`)
	b.waitFor("the focus is on Download again", backupNote+`.startsWith('Saved') && document.activeElement?.id === 'backup-download' && !document.activeElement.hasAttribute('aria-busy')`)
	if got := b.eval(`Promise.all([import('/exportcalls.js'), import('/scheduledbackup.js')]).then(([c, s]) => Date.parse(c.lastBackup()) > 0 && c.lastBackup() === s.lastNightly())`); got != true {
		t.Error("the review does not count a download from Scheduled backup")
	}
	if got := b.eval(`[...document.querySelectorAll('#backup-pick option')].every((o) => /^\d{4}-\d\d-\d\d \d/.test(o.textContent))`); got != true {
		t.Error("a backup in the list has no date")
	}
	b.waitFor("saved", `/^Saved sode-backup-20261203T/.test(`+backupNote+`) && /^sode-backup-20261203T/.test(window.downloaded)`)

	// A restore is the import of today: the review, Replace import, and nothing written before Import.
	b.eval(`(() => { const s = document.getElementById('backup-pick'); s.selectedIndex = 2; const n = document.getElementById('backup-restore'); n.focus(); n.click(); return true; })()`)
	b.waitFor("the Import tab with the file", `!!document.querySelector('.sode__xi-file')?.offsetParent && /sode-backup-20261201T/.test(document.querySelector('.sode__xi-file').textContent)`)
	b.waitFor("Replace import picked", `!!document.getElementById('xi-mode-replace')?.checked`)
	if got := b.eval(`!document.querySelector('.sode__xi-import .sode__xi-head[data-cat="browser"]') && !!document.querySelector('.sode__xi-import .sode__xi-head[data-cat="users"]')`); got != true {
		t.Error("the file has This browser")
	}
	restoring := `document.getElementById('xi-title').textContent === 'Restore from a backup' && !document.getElementById('tab-xi-import-tab').offsetParent`
	b.waitFor("the title and no tabs", restoring)
	b.shot("restore")
	b.eval(`document.getElementById('xi-review').click(); true`)
	b.waitFor("the review of the restore", restoring+` && (() => { const n = document.getElementById('xi-import'); return !!n.offsetParent && n.textContent === 'Replace and restore' && n.matches('.bl-btn--danger'); })()`)
	b.shot("C52-after")
	realKey(b, "Escape", "Escape", 27)
	b.waitFor("Esc gives the focus back to Restore", `!document.getElementById('xi-close').offsetParent && document.activeElement?.id === 'backup-restore'`)

	failBackup(a)
	b.waitFor("the failure in Settings", `/^Failed .*too little free space.*Sode tries again each hour\. Last good backup: 2026-12-03/.test(`+backupNote+`)`)
	b.shot("failed")
	b.eval(`document.getElementById('settings-exit').click(); true`)
	b.waitFor("the Server status", `document.querySelector('#conn .sode__conn-srv').getAttribute('aria-label').startsWith('Server connected. The last backup failed')`)
	b.eval(`document.querySelector('#conn .sode__conn-srv').click(); true`)
	b.waitFor("the router list says why", `/Backup\s*Failed .*too little free space/.test(document.querySelector('#conn .sode-statusinfo:not([hidden])')?.textContent || '')`)
	b.shot("status")

	// A page that opens now shows it too. A Standard user and a locked page do not.
	lifeCommit(t, a, func(c *config.Config) {
		c.Users = append(c.Users, mkUser(t, "Bo", "4321"))
		c.Users[0].Role = config.RoleAdministrator
	})
	b.eval(`location.reload(); true`)
	b.waitFor("the status after a reload", `document.querySelector('#conn .sode__conn-srv')?.getAttribute('aria-label')?.includes('The last backup failed')`)
	lifeCommit(t, a, func(c *config.Config) {
		c.Users[1].Role, c.Users[0].Role = config.RoleAdministrator, config.RoleStandard
	})
	b.waitFor("no status for a Standard user", `!document.querySelector('#conn .sode__conn-srv').getAttribute('aria-label').includes('backup')`)
	checkButRecheck(b, fmt.Sprintf("/api/backups/sode-backup-%s.zip", backupNight(3).UTC().Format(backupStamp)))
}

func TestChromeButtonsStayInPlaceScheduledBackup(t *testing.T) {
	b, a := backupPage(t)
	b.pressHoldsStill("Download", "#settings-view", "#backup-download", `!!document.getElementById('recheck-pin')?.offsetParent`)
	b.eval(`document.getElementById('recheck-pin').value = '1234'; document.getElementById('recheck-go').click(); true`)
	b.waitFor("saved", `/^Saved/.test(`+backupNote+`)`)
	fails := `/^Failed/.test(` + backupNote + `)`
	b.eventHoldsStill("a failed backup, Settings", "#settings-view", "#backup-download", func() { failBackup(a) }, fails)
	b.eventHoldsStill("a failed backup, the status", "#conn", ".sode__conn-srv", func() { failBackup(a) }, fails)
}

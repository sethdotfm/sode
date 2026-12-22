package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// The Presets dialog's list rows are one line each at each Density, also with a long name and a Broken badge.
func TestChromePresetsDialogListOneLine(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.Presets = []config.Preset{
			{ID: "pfirst", Name: "First", Items: []config.PresetItem{{Src: config.Ref{N: simSrc}, Dsts: []config.Ref{{N: simDst}}}}},
			{ID: "pshow", Name: "Show", Items: []config.PresetItem{{Src: config.Ref{N: simSrc}, Dsts: []config.Ref{{N: simDst + 1}}}}},
			{ID: "pthird", Name: "Third", Items: []config.PresetItem{{Src: config.Ref{N: simSrc}, Dsts: []config.Ref{{N: simDst + 2}}}}},
			{ID: "plong", Name: "Evening news studio B with every monitor wall and the green room", Items: []config.PresetItem{{Src: config.Ref{N: simSrc}, Dsts: []config.Ref{{N: simDst + 3}}}}},
			{ID: "pgone", Name: "Gone", Items: []config.PresetItem{{Src: config.Ref{N: 9999}, Dsts: []config.Ref{{N: simDst}}}}},
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	srv := httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(func() { srv.CloseClientConnections(); srv.Close() })
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))

	b.open(srv.URL + "/#preset=pshow&install=" + a.r().cfg.InstallUID)
	b.waitFor("the Presets dialog", `!document.getElementById('presets').hidden && document.querySelectorAll('#presets-list [role="option"]').length === 5`)
	for _, d := range []string{"1", "2", "3"} {
		b.eval(`import('./device.js').then((m) => { m.setPref('density', '` + d + `'); return true; })`)
		b.waitFor("Density "+d, `document.documentElement.dataset.density === '`+d+`'`)
		b.shot("density-" + d)
		presetsListOneLine(t, b, "Density "+d)
	}
	b.check()
}

// presetsListOneLine checks the list of the open Presets dialog. Each row is one line at the kit's menu item height.
// The parts of a row share its centre line, and a name ends before its scope. The names of the saved rows start on
// one line down the list. what names the state in a failure.
func presetsListOneLine(t *testing.T, b *tab, what string) {
	t.Helper()
	got := b.eval(`(() => {
		const rows = [...document.querySelectorAll('#presets-list [role="option"]')];
		const box = (x) => x.getBoundingClientRect();
		const mid = (r) => r.top + r.height / 2;
		const min = parseFloat(getComputedStyle(rows[0]).minHeight);
		const bad = [];
		for (const r of rows) {
			const h = box(r).height;
			if (Math.abs(h - min) > 0.5) bad.push(r.dataset.ref + ' is ' + h.toFixed(1) + ' px, want ' + min.toFixed(1));
			const name = r.querySelector('.sode-presets__name');
			if (name.scrollHeight > name.clientHeight + 1 || getComputedStyle(name).whiteSpace !== 'nowrap') bad.push(r.dataset.ref + ' name is not one line');
			for (const part of r.children) {
				if (!box(part).height) continue;
				if (Math.abs(mid(box(part)) - mid(box(r))) > 1.5) bad.push(r.dataset.ref + ' ' + part.className + ' is off the centre line');
			}
			const scope = r.querySelector('.sode-presets__scope');
			if (box(name).right > box(scope).left + 0.5) bad.push(r.dataset.ref + ' name runs into the scope');
		}
		const lefts = new Set(rows.filter((r) => r.dataset.ref !== 'new').map((r) => Math.round(box(r.querySelector('.sode-presets__name')).left)));
		if (lefts.size !== 1) bad.push('the names start at ' + [...lefts].join(', '));
		return bad.join('; ') || 'ok';
	})()`)
	if got != "ok" {
		t.Errorf("%s: %v", what, got)
	}
}

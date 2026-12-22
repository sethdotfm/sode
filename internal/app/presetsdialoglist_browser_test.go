package app

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// The Presets dialog's list rows keep room between rows and between a name and its details, at each Density.
func TestChromePresetsDialogListHasRoom(t *testing.T) {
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
	b.waitFor("the Presets dialog", `!document.getElementById('presets').hidden && document.querySelectorAll('#presets .sode-presets__item').length === 5`)
	for _, d := range []string{"1", "2", "3"} {
		b.eval(`import('./device.js').then((m) => { m.setPref('density', '` + d + `'); return true; })`)
		b.waitFor("Density "+d, `document.documentElement.dataset.density === '`+d+`'`)
		b.shot("density-" + d)
		presetsListRoom(t, b, "Density "+d)
	}
	b.check()
}

// presetsListRoom checks the list of the open Presets dialog. Rows have room between them and round each name. A name has room
// before its scope, and the scope is on the name's line. what names the state in a failure.
func presetsListRoom(t *testing.T, b *tab, what string) {
	t.Helper()
	// rem: the root font size. control: the kit's control height. pitch: one row top to the next.
	// gap: from the end of the name's text to the start of its details (the scope). inset: the name from the row's edge.
	m, _ := b.eval(`(() => {
		const rows = [...document.querySelectorAll('#presets .sode-presets__item')];
		const box = (x) => x.getBoundingClientRect();
		const rem = parseFloat(getComputedStyle(document.documentElement).fontSize);
		const control = parseFloat(getComputedStyle(document.getElementById('presets-search')).height);
		let gap = Infinity, line = 0, inset = Infinity;
		for (const r of rows) {
			const strong = r.querySelector('.sode-presets__name');
			const name = box(strong);
			const range = document.createRange();
			range.selectNodeContents(strong);
			const words = [...range.getClientRects()];
			const hint = r.querySelector('.sode-presets__scope');
			const scope = box(hint);
			const text = scope.left + parseFloat(getComputedStyle(hint).paddingLeft);
			gap = Math.min(gap, text - Math.max(...words.map((w) => w.right)));
			line = Math.max(line, Math.abs(scope.top + scope.height / 2 - (name.top + name.height / 2)));
			inset = Math.min(inset, name.left - box(r).left);
		}
		return { rem, control, pitch: box(rows[1]).top - box(rows[0]).top, gap, line, inset };
	})()`).(map[string]any)
	rem, control, pitch, gap, line, inset := m["rem"].(float64), m["control"].(float64), m["pitch"].(float64), m["gap"].(float64), m["line"].(float64), m["inset"].(float64)
	t.Logf("%s: control %.1f, pitch %.1f, room %.1f, name to scope %.1f, name inset %.1f", what, control, pitch, pitch-control, gap, inset)
	if pitch-control < 0.7*rem {
		t.Errorf("%s: a row is %.1f px from the next, %.1f px over the control height; want at least %.1f px over", what, pitch, pitch-control, 0.7*rem)
	}
	if gap < rem {
		t.Errorf("%s: the scope is %.1f px from the name; want at least %.1f px", what, gap, rem)
	}
	if inset < rem/2 {
		t.Errorf("%s: a name is %.1f px from its row's edge; want at least %.1f px", what, inset, rem/2)
	}
	if line > 1 {
		t.Errorf("%s: the scope is not on the name's line (%.1f px apart)", what, line)
	}
}

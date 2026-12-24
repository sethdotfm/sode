package app

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// failingHistory gives a a History with one entry and a file that refuses each write. fix makes the file work again.
func failingHistory(t *testing.T, a *App) (path string, fix func()) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "history.jsonl")
	h, err := logstore.OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	a.hist = h
	a.record(&logstore.Entry{Src: 1, Dst: 2, Levels: []int{1}, Prev: [][2]int{}, OK: true})
	readOnlyFrom(t, path)
	return path, func() { a.hist.Retry(0); a.tellUnsaved() }
}

// While the History file refuses writes, takes go on. Each take keeps its own row and can be undone, and each page
// says that History is not saved. When the file works again it gets every entry, and the pages say so.
func TestTakesGoOnWithAFailingHistoryFile(t *testing.T) {
	a := newTestApp(t)
	path, fix := failingHistory(t, a)
	defer startLog(t, a)()
	got := registerAll(a, &client{ip: "10.0.0.5"})
	for i := range 3 {
		a.record(&logstore.Entry{Src: 5, Dst: 10 + i, Levels: []int{1}, Prev: [][2]int{{1, 4}}, OK: true})
	}
	var ids, counts []float64
	for _, m := range got() {
		switch m["t"] {
		case "entry":
			ids = append(ids, m["e"].(map[string]any)["id"].(float64))
		case "historyUnsaved":
			counts = append(counts, m["n"].(float64))
			if m["err"] == "" {
				t.Errorf("no reason in %v", m)
			}
		}
	}
	if len(ids) != 3 || ids[0] != 1 || ids[1] != 2 || ids[2] != 3 {
		t.Fatalf("entry ids %v, want 1 2 3", ids)
	}
	if len(counts) != 3 || counts[2] != 3 {
		t.Fatalf("not saved counts %v, want 1 2 3", counts)
	}
	if e, ok := a.hist.Get(2); !ok || e.Dst != 11 || len(e.Prev) != 1 {
		t.Fatalf("entry 2 for its Undo: %+v %v", e, ok)
	}
	if m := helloMap(t, a); m["historyUnsaved"] == nil || len(m["history"].([]any)) != 4 {
		t.Fatalf("a page that opens now gets %v", m["historyUnsaved"])
	}
	if e := lastRow(t, a, "historyNotSaved"); e.Kind != kindServer || e.Result != "error" || e.Err == "" {
		t.Fatalf("row %+v", e)
	}
	fix()
	last := got()
	if m := last[len(last)-1]; m["t"] != "historyUnsaved" || m["n"] != 0.0 {
		t.Fatalf("the pages did not hear that it works again: %v", last)
	}
	lastRow(t, a, "historySaved")
	if m := helloMap(t, a); m["historyUnsaved"] != nil {
		t.Fatalf("hello %v", m["historyUnsaved"])
	}
	h, err := logstore.OpenHistory(path)
	if err != nil || h.Len() != 4 {
		t.Fatalf("after a restart: %d entries, %v", h.Len(), err)
	}
}

// The banner sits under the boxes in both layouts, so it moves no control when it shows or goes. /log has it too.
func TestChromeHistoryNotSavedBanner(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleAdministrator })
	path, fix := failingHistory(t, a)
	fix()
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	const banner = `(() => { const n = [...document.querySelectorAll('[data-history-unsaved]')].find((x) => x.getClientRects().length); return n ? n.textContent : ''; })()`
	for _, c := range []struct {
		name, path, control string
		w, h                int
	}{
		{"desktop", "/", "#patch", 1440, 900},
		{"phone", "/", "#m-go", 390, 844},
		{"log", "/log", "#log-uptime-title", 1440, 900},
	} {
		readOnlyFrom(t, path)
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": c.w, "height": c.h, "deviceScaleFactor": 1, "mobile": c.name == "phone"})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": c.name == "phone", "maxTouchPoints": 5})
		b.open(srv.URL + c.path)
		b.waitFor(c.name+": the page", `document.documentElement.dataset.conn === 'up' && document.fonts.status === 'loaded' && !!document.querySelector('`+c.control+`')?.getClientRects().length`)
		b.waitFor(c.name+": no banner", banner+` === ''`)
		b.stillBoxes(c.control)
		place := `(() => { const r = document.querySelector('` + c.control + `').getBoundingClientRect(); return [r.x, r.y, r.width, r.height].join(' '); })()`
		was := b.eval(place)
		a.record(&logstore.Entry{Src: 1, SrcName: "CAM 2", Dst: 3, DstName: "MON 4", Levels: []int{1}, Prev: [][2]int{}, OK: true})
		b.waitFor(c.name+": the banner", banner+`.includes('1 entry is only in memory')`)
		b.shot("not-saved-" + c.name)
		if now := b.eval(place); now != was {
			t.Errorf("%s: the banner moved %s from %v to %v", c.name, c.control, was, now)
		}
		b.open(srv.URL + c.path)
		b.waitFor(c.name+": the banner after a reload", banner+`.includes('History is not saved')`)
		fix()
		b.waitFor(c.name+": the banner goes", banner+` === ''`)
		if now := b.eval(place); now != was {
			t.Errorf("%s: %s is at %v after the banner went, was at %v", c.name, c.control, now, was)
		}
	}
	// The smallest phone at a large Scale: the banner fits above the composer and covers none of it.
	readOnlyFrom(t, path)
	a.record(&logstore.Entry{Src: 1, SrcName: "CAM 2", Dst: 3, DstName: "MON 4", Levels: []int{1}, Prev: [][2]int{}, OK: true})
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 320, "height": 568, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/")
	b.eval(`localStorage.setItem('sode-scale', '150')`)
	b.open(srv.URL + "/")
	b.waitFor("small: the banner", banner+` !== '' && document.fonts.status === 'loaded'`)
	b.stillBoxes("#m-go")
	b.shot("not-saved-small")
	if got := b.eval(`(() => {
		const shown = (s) => [...document.querySelectorAll(s)].find((x) => x.getClientRects().length).getBoundingClientRect();
		const n = shown('[data-history-unsaved]'), c = shown('.sode-m__composer'), go = shown('#m-go');
		const stage = document.querySelector('.sode-m__stage');
		const held = stage.getBoundingClientRect().bottom <= c.top && getComputedStyle(stage).overflowY === 'hidden';
		return held && n.bottom <= c.top && go.bottom <= innerHeight ? '' : ` + "`banner ${n.top} to ${n.bottom}, composer from ${c.top}, Next to ${go.bottom}`" + `;
	})()`); got != "" {
		t.Errorf("small phone: %v", got)
	}
	// The matches get the room of the banner while the user types.
	b.eval(`(() => { const i = document.getElementById('m-src'); i.focus(); i.value = 'CAM'; i.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`)
	b.waitFor("small: matches in the room of the banner", banner+` === '' && document.getElementById('m-matches').getBoundingClientRect().height > 100`)
	b.shot("not-saved-small-typing")
	b.eval(`localStorage.removeItem('sode-scale')`)
	fix()
	b.check()
}

// A take can show the banner, and the next write that works takes it away. The boxes row and the phone's composer hold
// still through both (AGENTS.md, Buttons stay in place).
func TestChromeButtonsStayInPlaceHistoryNotSaved(t *testing.T) {
	b := startBrowser(t)
	b.patience = 60 * time.Second
	a := simApp(t, startSim(t))
	path, fix := failingHistory(t, a)
	fix()
	p := stillPage{tab: b, url: seamServer(t, a).URL}
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	const shows = `[...document.querySelectorAll('[data-history-unsaved]')].some((x) => x.getClientRects().length)`
	const goes = `!` + shows
	other := func() {
		a.record(&logstore.Entry{Src: 1, SrcName: "CAM 2", Dst: 3, DstName: "MON 4", Levels: []int{1}, Prev: [][2]int{}, OK: true})
	}
	// With a route in the boxes, so Take and Clear are on.
	both := func(what, root, control string) {
		t.Helper()
		b.waitFor(what+": no banner", goes)
		readOnlyFrom(t, path)
		b.eventHoldsStill(what+": the banner of another take", root, control, other, shows)
		b.eventHoldsStill(what+": the banner goes", root, control, fix, goes)
	}
	// One row, two rows and one column.
	for _, w := range []int{1440, 1000, 520} {
		what := fmt.Sprintf("%d px", w)
		stillConfirm(p)
		sizeTo(b, w, 900)
		b.waitFor("the width", fmt.Sprintf(`innerWidth === %d`, w))
		settle(b)
		readOnlyFrom(t, path)
		b.pressHoldsStill(what+": Take", ".sode__boxes", "#confirm-ok", `!!document.querySelector('#result .sode__banner') && `+shows)
		b.eventHoldsStill(what+": the banner goes after the take", ".sode__boxes", "#patch", fix, goes)
		stillMain(p)
		sizeTo(b, w, 900)
		b.waitFor("the width", fmt.Sprintf(`innerWidth === %d`, w))
		settle(b)
		both(what, ".sode__boxes", "#patch")
	}
	// The slide of a phone take goes back to the Source step. So its composer is compared with the one after a take
	// that Sode saved.
	const composer = `[...document.querySelectorAll('.sode-m__composer button, .sode-m__composer input')].filter((e) => e.getClientRects().length).map((e) => {
		const r = e.getBoundingClientRect();
		return (e.id || e.textContent.trim()) + ' ' + [r.x, r.y, r.width, r.height].map((v) => v.toFixed(1)).join(' ');
	}).join('\n')`
	slide := func(until string) any {
		t.Helper()
		stillPhone("lvl")(p)
		p.click("#m-go")
		b.waitFor("the sheet", `!document.getElementById('m-sheet').hidden && !document.getElementById('m-slide').classList.contains('sode__slide--locked')`)
		b.eval(`document.getElementById('m-slide-handle').dispatchEvent(new KeyboardEvent('keydown', { key: 'ArrowRight', bubbles: true })); true`)
		b.waitFor("the phone take", `document.getElementById('m-sheet').hidden && document.getElementById('m-bar').dataset.step === 'src' && document.getElementById('m-result').childElementCount > 0 && `+until)
		b.stillBoxes("#m-go")
		b.shot("phone-take")
		return b.eval(composer)
	}
	slide(goes) // The first take can add the Last chip.
	was := slide(goes)
	readOnlyFrom(t, path)
	if now := slide(shows); now != was {
		t.Errorf("phone: after a take with the banner the composer is\n%v\nwant\n%v", now, was)
	}
	b.eventHoldsStill("phone: the banner goes after the take", ".sode-m__composer", "#m-go", fix, goes)
	p.home(true)
	both("phone, Source", ".sode-m__composer", "#m-go")
	stillPhone("lvl")(p)
	// While a field of the composer has the focus, the matches have the room of the banner.
	b.eval(`document.activeElement.blur(); true`)
	both("phone, Levels", ".sode-m__composer", "#m-go")
	b.check()
}

// Shutdown writes what still waits.
func TestShutdownSavesWaitingHistory(t *testing.T) {
	a := newTestApp(t)
	path, _ := failingHistory(t, a)
	a.record(&logstore.Entry{Src: 1, Dst: 3, OK: true})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.Run(ctx); close(done) }()
	a.hist.Retry(0)
	cancel()
	<-done
	if h, err := logstore.OpenHistory(path); err != nil || h.Len() != 2 {
		t.Fatalf("%d entries, %v", h.Len(), err)
	}
}

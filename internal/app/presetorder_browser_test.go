package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

const presetChips = `[...document.querySelectorAll('#patch-view [data-presets] [data-preset-key]')]`

// stripNames: the strip's chips as "key name", in strip order.
const stripNames = presetChips + `.map((c) => c.querySelector('.sode__chip-key').textContent + ' ' + c.textContent.slice(1).trim()).join(' | ')`

// dialogStrip: the Presets dialog's rows on the strip, by name, in list order.
const dialogStrip = `[...document.querySelectorAll('#presets-list [data-strip="on"] .sode-presets__name')].map((n) => n.textContent).join(' | ')`

// dragStripRow drags the strip row named from onto the half of the row named to (after: the lower half), with the
// events a browser sends.
const dragStripRowJS = `window.dragStripRow = (from, to, after) => {
	const row = (n) => [...document.querySelectorAll('#presets-list [data-strip="on"]')].find((r) => r.querySelector('.sode-presets__name').textContent === n);
	const a = row(from), b = row(to), r = b.getBoundingClientRect();
	const y = after ? r.bottom - 2 : r.top + 2;
	const dt = new DataTransfer();
	a.dispatchEvent(new DragEvent('dragstart', { bubbles: true, dataTransfer: dt }));
	b.dispatchEvent(new DragEvent('dragover', { bubbles: true, cancelable: true, dataTransfer: dt, clientY: y }));
	b.dispatchEvent(new DragEvent('drop', { bubbles: true, cancelable: true, dataTransfer: dt, clientY: y }));
	a.dispatchEvent(new DragEvent('dragend', { bubbles: true, dataTransfer: dt }));
	return true;
}; true`

func altDigit(b *tab, d string, shift bool) {
	b.t.Helper()
	mods := modAlt
	if shift {
		mods |= modShift
	}
	realKeyMods(b, d, "Digit"+d, int(d[0]), mods)
}

func stripOrderApp(t *testing.T, edit func(*config.Config)) (*tab, *App, string) {
	t.Helper()
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) {
		c.GuestRole = config.RoleTrusted
		c.ConfirmEnter = true
		c.Presets = []config.Preset{
			{ID: "pa", Name: "Alpha", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}},
			{ID: "pb", Name: "Bravo", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst+1)}},
			{ID: "pc", Name: "Charlie", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst+2)}},
		}
		if edit != nil {
			edit(c)
		}
	})
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	return b, a, srv.URL + "/"
}

// The Presets strip follows the person's strip order (GLOSSARY.md). A drag in the Presets dialog and Alt+Up/Down move
// a preset, and the strip follows. Untick takes a preset off the strip; its row goes under the divider. Alt+digit goes
// to the preset at that place. A Guest's order survives a reload, and Save as preset puts a new preset at the end.
func TestChromePresetStripOrder(t *testing.T) {
	b, _, url := stripOrderApp(t, nil)
	b.open(url)
	b.waitFor("each preset on the strip in the presets' own order, each with its digit", stripNames+` === '1 Alpha | 2 Bravo | 3 Charlie'`)
	if got := b.eval(presetChips + `[1].getAttribute('aria-keyshortcuts')`); got != "Alt+2" {
		t.Errorf("chip 2 has aria-keyshortcuts %v", got)
	}
	openPresetsMore(b)
	b.waitFor("the dialog lists the strip first", dialogStrip+` === 'Alpha | Bravo | Charlie' && `+presetsName+` === 'Alpha'`)

	// Drag Charlie onto the top half of Alpha.
	b.eval(dragStripRowJS)
	b.eval(`dragStripRow('Charlie', 'Alpha', false)`)
	b.waitFor("a drag changes the strip", stripNames+` === '1 Charlie | 2 Alpha | 3 Bravo' && `+dialogStrip+` === 'Charlie | Alpha | Bravo'`)

	// Alt+Up on the selected row (Alpha).
	b.eval(`document.getElementById('presets-search').focus(); true`)
	realKeyMods(b, "ArrowUp", "ArrowUp", 38, modAlt)
	b.waitFor("Alt+Up moves Alpha up", stripNames+` === '1 Alpha | 2 Charlie | 3 Bravo'`)
	realKeyMods(b, "ArrowDown", "ArrowDown", 40, modAlt)
	realKeyMods(b, "ArrowDown", "ArrowDown", 40, modAlt)
	b.waitFor("Alt+Down two times moves it to the end", stripNames+` === '1 Charlie | 2 Bravo | 3 Alpha'`)
	if got := b.eval(presetsName); got != "Alpha" {
		t.Errorf("the selection moved to %v, want Alpha", got)
	}

	// Untick Show on the strip, then Save.
	b.waitFor("Alpha is on the strip", `document.getElementById('presets-strip').checked`)
	b.eval(`document.getElementById('presets-strip').click(); true`)
	b.waitFor("Save shows for the change", `!document.getElementById('presets-save').hidden`)
	b.eval(`document.getElementById('presets-save').click(); true`)
	b.waitFor("untick takes Alpha off the strip", stripNames+` === '1 Charlie | 2 Bravo' && `+dialogStrip+` === 'Charlie | Bravo'`)
	b.waitFor("Alpha is under the divider", `document.querySelector('#presets-list .sode-strip__divider + [data-strip="off"] .sode-presets__name')?.textContent === 'Alpha'`)

	// A search keeps the rank order and has no drag.
	b.eval(`(() => { const s = document.getElementById('presets-search'); s.value = 'a'; s.dispatchEvent(new Event('input')); return true })()`)
	b.waitFor("no grip and no divider while a search shows", `!document.querySelector('#presets-list [draggable="true"], #presets-list .sode-strip__divider')`)
	b.eval(`document.getElementById('presets-close').click(); true`)
	b.waitFor("the dialog closes", presetsShut)

	// Alt+2 goes to the preset at place 2.
	b.eval(`document.activeElement?.blur(); true`)
	altDigit(b, "2", false)
	b.waitFor("Alt+2 opens the Confirm of Bravo", `!document.getElementById('confirm').hidden && document.getElementById('confirm').textContent.includes('Bravo')`)
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	b.waitFor("the Confirm closes", `document.getElementById('confirm').hidden`)

	// A Guest's order is in this browser: a reload keeps it.
	b.open(url)
	b.waitFor("the order survives a reload", stripNames+` === '1 Charlie | 2 Bravo'`)

	// Save as preset: a new preset goes on the strip at the end.
	popTyped(b, "src", "CAM 2")
	popTyped(b, "dst", "DSM 1")
	b.waitFor("Save as preset is on", `!document.getElementById('save-preset').disabled`)
	b.eval(`document.getElementById('save-preset').click(); true`)
	b.waitFor("the dialog opens", `!!document.getElementById('preset-save-name')?.offsetParent`)
	b.eval(`document.getElementById('preset-save-name').focus(); true`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the dialog closes", `!document.getElementById('preset-save')`)
	b.waitFor("the new preset is at the end of the strip", stripNames+` === '1 Charlie | 2 Bravo | 3 CAM 2 to DSM1'`)
	b.check()
}

// A signed-in user's strip order is in the profile, not in the browser. In a browser with no order of its own, the
// user's order comes back with the sign-in.
func TestChromePresetStripOrderFollowsUser(t *testing.T) {
	b, a, url := stripOrderApp(t, nil)
	b.open(url)
	b.waitFor("the Guest's strip", stripNames+` === '1 Alpha | 2 Bravo | 3 Charlie'`)
	b.eval(`document.getElementById('settings-open').click(); document.getElementById('account-login').click(); true`)
	signInAs(b, "Ana", "1234")
	b.eval(`document.getElementById('settings-back').click(); true`)
	b.waitFor("Home", `document.documentElement.dataset.view !== 'settings'`)
	openPresetsMore(b)
	b.eval(dragStripRowJS)
	b.eval(`dragStripRow('Alpha', 'Charlie', true)`)
	b.waitFor("Ana's drag changes the strip", stripNames+` === '1 Bravo | 2 Charlie | 3 Alpha'`)
	var got []config.PresetOrderEntry
	for i := 0; ; i++ {
		u, _ := a.r().cfg.FindUserByName("Ana")
		got = u.Profile.PresetOrder
		if len(got) == 3 && got[0].Preset == "preset:global:pb" && got[2].Preset == "preset:global:pa" {
			break
		}
		if i > 100 {
			t.Fatalf("Ana's profile order %+v", got)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if b.eval(`localStorage.getItem('sode-preset-order')`) != nil {
		t.Error("a signed-in user's order went to this browser")
	}

	// Another browser: no order of its own, and Ana's order comes with her sign-in.
	b.eval(`localStorage.clear(); sessionStorage.clear(); true`)
	b.open(url)
	b.waitFor("a Guest in a clean browser has the presets' own order", stripNames+` === '1 Alpha | 2 Bravo | 3 Charlie'`)
	b.eval(`document.getElementById('settings-open').click(); document.getElementById('account-login').click(); true`)
	signInAs(b, "Ana", "1234")
	b.eval(`document.getElementById('settings-back').click(); true`)
	b.waitFor("Ana's order follows her", stripNames+` === '1 Bravo | 2 Charlie | 3 Alpha'`)
	b.check()
}

// A long list stays easy to read. With 30 presets, each row of the Presets dialog is one line at the kit's menu item
// height, at each Density. The parts of a row share its centre line. A long name ends before its scope. A new
// preset's Not saved badge does not make its row taller.
func TestChromePresetsDialogLongList(t *testing.T) {
	b, _, url := stripOrderApp(t, func(c *config.Config) {
		c.Presets = c.Presets[:0]
		for i := 1; i <= 30; i++ {
			name := fmt.Sprintf("Show %02d", i)
			if i == 2 {
				name = "Evening news B all monitor wall"
			}
			c.Presets = append(c.Presets, config.Preset{ID: fmt.Sprintf("p%d", i), Name: name, Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}})
		}
	})
	b.open(url)
	b.waitFor("nine chips", presetChips+`.length === 9`)
	openPresetsMore(b)
	b.waitFor("30 rows", `document.querySelectorAll('#presets-list [role="option"]').length === 30`)
	b.eval(`document.getElementById('presets-new').click(); true`)
	b.waitFor("the new preset's row", `!!document.querySelector('#presets-list [data-ref="new"] .bl-badge')`)
	for _, d := range []string{"1", "2", "3"} {
		b.eval(`import('./device.js').then((m) => { m.setPref('density', '` + d + `'); return true; })`)
		b.waitFor("Density "+d, `document.documentElement.dataset.density === '`+d+`'`)
		presetsListOneLine(t, b, "Density "+d)
		if keys := b.eval(`[...document.querySelectorAll('#presets-list .sode-presets__key kbd')].map((k) => k.textContent).join('')`); keys != "123456789" {
			t.Errorf("Density %s: the keys are %v, want 1 to 9 on the first nine", d, keys)
		}
		b.shot("presets-long-list-density-" + d)
	}
	b.check()
}

// Nine of twelve presets with long names in a narrow window and on a 390 px phone. The strip shows nine chips in
// order, More is whole in the window after them, and the chips scroll sideways in their run. The phone page does not
// scroll sideways.
func TestChromePresetStripNineChipsFit(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		for i := 1; i <= 12; i++ {
			c.Presets = append(c.Presets, config.Preset{ID: fmt.Sprintf("p-%d", i), Name: fmt.Sprintf("Studio %d evening long name", i), Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}})
		}
	})
	srv := seamServer(t, a)
	const shown = `[...document.querySelectorAll('[data-presets]')].find((x) => x.offsetParent)`
	fits := `(() => {
		const box = ` + shown + `;
		if (!box) return 'no strip';
		const chips = [...box.querySelectorAll('[data-preset-key]')];
		if (chips.map((c) => c.dataset.presetKey).join('') !== '123456789') return 'keys ' + chips.map((c) => c.dataset.presetKey).join('');
		if (!chips[8].textContent.includes('Studio 9 ')) return 'chip 9 is ' + chips[8].textContent;
		const more = box.querySelector('.sode__presets-all'), run = box.querySelector('.sode__sets-run');
		const m = more.getBoundingClientRect(), r = run.getBoundingClientRect();
		if (!more.offsetParent || m.width < 1 || m.left < 0 || m.right > innerWidth) return 'More is not whole in the window';
		if (m.left < r.right - 1) return 'More is not after the run';
		if (run.scrollWidth <= run.clientWidth) return 'the run does not scroll';
		return 'ok';
	})()`
	for _, w := range []struct {
		name  string
		width int
		phone bool
	}{{"narrow window", 760, false}, {"phone", 390, true}} {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": w.width, "height": 844, "deviceScaleFactor": 1, "mobile": w.phone})
		b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": w.phone, "maxTouchPoints": 5})
		b.open(srv.URL + "/")
		layout := "desktop"
		if w.phone {
			layout = "phone"
		}
		b.waitFor(w.name+": the "+layout+" layout", `document.documentElement.dataset.layout === '`+layout+`'`)
		b.waitFor(w.name+": nine chips, then More, whole", fits+` === 'ok'`)
		if w.phone {
			if got := b.eval(`document.documentElement.scrollWidth <= innerWidth`); got != true {
				t.Errorf("%s: the page scrolls sideways", w.name)
			}
		}
		b.shot("preset-strip-nine-" + layout)
	}
	b.check()
}

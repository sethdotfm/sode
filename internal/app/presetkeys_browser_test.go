package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

const presetChips = `[...document.querySelectorAll('#patch-view [data-presets] [data-preset-key]')]`

// stripKeys: the strip's chips as "key name" (the key from the chip's digit), in strip order.
const stripKeys = presetChips + `.map((c) => c.querySelector('.sode__chip-key').textContent + ' ' + c.textContent.slice(1).replace(/No access$/, '').trim() + (c.dataset.state === 'ok' ? '' : ' ' + c.dataset.state)).join(' | ')`

func altDigit(b *tab, d string, shift bool) {
	b.t.Helper()
	mods := modAlt
	if shift {
		mods |= modShift
	}
	realKeyMods(b, d, "Digit"+d, int(d[0]), mods)
}

// The Presets strip (presetstrip.js): a chip for each Preset key, in key order, with its digit, then More. Save as
// preset gives the new preset the lowest free key, and its chip shows at once. Alt+2 opens the preset's take Confirm
// and Enter takes. An empty key does nothing, and on Linux its Alt+digit is still prevented. Alt+Shift+1 fills the
// boxes. A reorder, a rename or a delete of another preset moves no chip. A chip outside the Rights shows No access,
// and a click opens the Palette's why.
func TestChromePresetKeys(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		c.ConfirmEnter = true
		bo := mkUser(t, "Bo", "5678")
		bo.Rights = config.Rights{Presets: &[]string{"p-in"}}
		c.Users = append(c.Users, bo)
		c.Presets = []config.Preset{
			{ID: "p-in", Name: "Studio In", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}},
			{ID: "p-out", Name: "Studio Out", Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst+1)}},
		}
		c.PresetKeys = []config.PresetKey{{Key: 1, Preset: "preset:global:p-in"}, {Key: 3, Preset: "preset:global:p-out"}}
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1280, "height": 900, "deviceScaleFactor": 1, "mobile": false})

	b.open(srv.URL + "/")
	b.waitFor("Everyone's two keys, each chip with its digit", stripKeys+` === '1 Studio In | 3 Studio Out'`)
	b.waitFor("More after the chips", `(() => { const m = document.querySelector('#patch-view [data-presets] .sode__presets-all'); const c = `+presetChips+`.at(-1); return !!m?.offsetParent && m.textContent.trim() === 'More' && m.getBoundingClientRect().left >= c.getBoundingClientRect().right; })()`)
	if got := b.eval(presetChips + `[0].getAttribute('aria-keyshortcuts')`); got != "Alt+1" {
		t.Errorf("chip 1 has aria-keyshortcuts %v", got)
	}

	// Save as preset: the Key field starts on the lowest free key, and the chip shows at once.
	popTyped(b, "src", "CAM 2")
	popTyped(b, "dst", "DSM 1")
	b.waitFor("Save as preset is on", `!document.getElementById('save-preset').disabled`)
	b.eval(`document.getElementById('save-preset').click(); true`)
	b.waitFor("the dialog opens", `!!document.getElementById('preset-save-key')?.offsetParent`)
	if k := b.eval(`document.getElementById('preset-save-key').value`); k != "2" {
		t.Errorf("the Key field starts on %v, want the lowest free key 2", k)
	}
	b.eval(`document.getElementById('preset-save-name').focus(); true`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("the dialog closes", `!document.getElementById('preset-save')`)
	b.waitFor("the new chip on key 2", stripKeys+` === '1 Studio In | 2 CAM 2 to DSM1 | 3 Studio Out'`)

	// Alt+2 opens the preview and Enter takes.
	b.eval(`document.activeElement?.blur(); true`)
	altDigit(b, "2", false)
	b.waitFor("Alt+2 opens the Confirm with the preview table", `!document.getElementById('confirm').hidden && document.querySelectorAll('#confirm-body .sode-preview__table tbody tr').length === 1`)
	b.waitFor("the Confirm unlocks", `!document.getElementById('confirm-ok').disabled`)
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter takes", `document.getElementById('confirm').hidden`)
	b.waitFor("History has the take of the preset", `document.getElementById('history').textContent.includes('CAM 2 to DSM1')`)

	// An empty key does nothing. Linux is not a Mac, so its Alt+digit is still prevented (Firefox switches tabs).
	if got := b.eval(`(() => { const e = new KeyboardEvent('keydown', { key: '5', code: 'Digit5', altKey: true, bubbles: true, cancelable: true }); document.body.dispatchEvent(e); return e.defaultPrevented; })()`); got != true {
		t.Error("Alt+5 on an empty key is not prevented on Linux")
	}
	time.Sleep(200 * time.Millisecond)
	if b.eval(`document.getElementById('confirm').hidden`) != true {
		t.Error("Alt+5 on an empty key opened the Confirm")
	}

	// Alt+Shift+1 fills the boxes and opens no Confirm.
	b.eval(`for (let i = 0; i < 6; i++) { const t = document.getElementById('src'); t.focus(); t.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', code: 'Escape', bubbles: true, cancelable: true })); } document.activeElement.blur(); true`)
	b.waitFor("the boxes are empty", `document.getElementById('src').value === ''`)
	altDigit(b, "1", true)
	b.waitFor("Alt+Shift+1 fills the boxes", `document.getElementById('src').value.includes('`+simSrcName+`')`)
	if b.eval(`document.getElementById('confirm').hidden`) != true {
		t.Error("Alt+Shift+1 opened the Confirm")
	}

	// A reorder and a rename of other presets move no chip; a delete takes away only its own chip.
	lifeCommit(t, a, func(c *config.Config) {
		ps := config.ClonePresets(c.Presets)
		ps[0], ps[1] = ps[1], ps[0]
		for i := range ps {
			if ps[i].ID == "p-out" {
				ps[i].Name = "Studio Out B"
			}
		}
		c.Presets = ps
	})
	b.waitFor("a reorder and a rename move no chip", stripKeys+` === '1 Studio In | 2 CAM 2 to DSM1 | 3 Studio Out B'`)
	lifeCommit(t, a, func(c *config.Config) {
		c.Presets = []config.Preset{c.Presets[0]}
	})
	b.waitFor("a delete takes away only its chip", stripKeys+` === '2 CAM 2 to DSM1 | 3 Studio Out B'`)

	// Bo's Rights hold only the deleted preset: key 3 shows No access, and its click opens the Palette's why.
	b.eval(`document.getElementById('settings-open').click(); document.getElementById('account-login').click(); true`)
	signInAs(b, "Bo", "5678")
	b.eval(`document.getElementById('settings-back').click(); true`)
	b.waitFor("outside Bo's Rights: No access, and This browser's key is not Bo's", stripKeys+` === '3 Studio Out B noAccess'`)
	b.eval(presetChips + `[0].click(); true`)
	b.waitFor("a click shows the Palette's why", paletteShown+` && !document.querySelector('.sode-palette__why').hidden && document.querySelector('.sode-palette__why').textContent.includes('Outside your Rights')`)
	if b.eval(`document.getElementById('confirm').hidden`) != true {
		t.Error("a No access chip opened the Confirm")
	}
	b.check()
}

// Nine chips with long names in a narrow window and on a 390 px phone. The strip keeps all nine in key order. More
// stays whole inside the window after them, and the chips scroll sideways in their run. The phone page does not
// scroll sideways.
func TestChromePresetKeysNineChipsFit(t *testing.T) {
	b := startBrowser(t)
	sim := startSim(t)
	a := simApp(t, sim, func(c *config.Config) {
		for i := 1; i <= 9; i++ {
			id := fmt.Sprintf("p-%d", i)
			c.Presets = append(c.Presets, config.Preset{ID: id, Name: fmt.Sprintf("Studio %d evening long name", i), Items: []config.PresetItem{presetItem(simSrc, []int{1}, simDst)}})
			c.PresetKeys = append(c.PresetKeys, config.PresetKey{Key: i, Preset: "preset:global:" + id})
		}
	})
	srv := seamServer(t, a)
	const shown = `[...document.querySelectorAll('[data-presets]')].find((x) => x.offsetParent)`
	fits := `(() => {
		const box = ` + shown + `;
		if (!box) return 'no strip';
		const chips = [...box.querySelectorAll('[data-preset-key]')];
		if (chips.map((c) => c.dataset.presetKey).join('') !== '123456789') return 'keys ' + chips.map((c) => c.dataset.presetKey).join('');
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
		b.shot("preset-keys-nine-" + layout)
	}
	b.check()
}

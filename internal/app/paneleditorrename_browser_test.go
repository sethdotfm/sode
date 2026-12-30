package app

import "testing"

func TestChromeEditorRenameButton(t *testing.T) {
	b, _, _, _ := editorTab(t, `{"name":"Wall","rows":2,"cols":2,"cells":[]}`)
	b.waitFor("panel loaded", `document.getElementById('ed-name').value === 'Wall'`)
	b.waitFor("the Rename icon shown", `!!document.getElementById('ed-name-btn')?.querySelector('svg') && document.getElementById('ed-name-btn').innerText === 'Rename in sidebar'`)
	if tip := b.eval(`document.getElementById('ed-name-btn').dataset.sodeTip`); tip != "Goes to the Name field in the Panel tab." {
		t.Errorf("the Rename icon's tip is %v", tip)
	}
	if n := b.eval(`(() => { const c = document.querySelector('.sode-ed__bar').cloneNode(true); c.querySelector('#ed-pick').remove(); return c.textContent.split('Wall').length - 1 + (document.getElementById('ed-pick').selectedOptions[0]?.text === 'Wall' ? 1 : 0); })()`); n != float64(1) {
		t.Errorf("the toolbar shows the name %v times, want once", n)
	}
	if v := b.eval(`document.getElementById('ed-name').closest('label').hidden`); v != true {
		t.Errorf("the toolbar's name field shows, hidden = %v", v)
	}

	// A real Tab (a script KeyboardEvent moves no focus) goes from the panel picker to the Rename icon.
	b.eval(`document.getElementById('ed-pick').focus(); true`)
	for _, typ := range []string{"keyDown", "keyUp"} {
		b.call("Input.dispatchKeyEvent", map[string]any{"type": typ, "key": "Tab", "code": "Tab", "windowsVirtualKeyCode": 9})
	}
	b.waitFor("Tab reaches the Rename icon", `document.activeElement === document.getElementById('ed-name-btn')`)

	b.eval(`document.getElementById('tab-ed-cell').click(); document.getElementById('ed-name-btn').click(); true`)
	b.waitFor("the Panel tab opens with Name focused", `document.getElementById('tab-ed-panel').getAttribute('aria-selected') === 'true' && document.activeElement === document.getElementById('ed-side-name')`)
	// The mark that shows where the name is: the kit's focus ring, with the whole name selected.
	inSight := `(() => { const n = document.getElementById('ed-side-name'), r = n.getBoundingClientRect(), s = getComputedStyle(n); return document.activeElement === n && r.top >= 0 && r.bottom <= innerHeight && !!document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)?.closest('#ed-side-name') && n.selectionStart === 0 && n.selectionEnd === n.value.length && s.boxShadow.endsWith('0px 0px 0px 1px') && s.borderColor !== getComputedStyle(document.getElementById('ed-set-slug') || document.querySelector('#ed-side .bl-input:not(:focus)')).borderColor; })()`
	b.waitFor("the name is in sight, selected, with the focus ring", inSight)
	b.shot("rename")
	if got := b.eval(`(() => { const mid = (id) => { const r = document.getElementById(id).getBoundingClientRect(); return r.y + r.height / 2; }; return innerWidth + ' ' + (Math.abs(mid('ed-save') - mid('ed-name-btn')) < 2); })()`); got != "1280 true" {
		t.Errorf("the toolbar is one row at 1280 px: %v", got)
	}
	b.eval(`document.getElementById('ed-side').scrollTop = 1e5; document.activeElement.blur(); true`)
	realClick(b, "#ed-name-btn")
	b.waitFor("the sidebar scrolls back to the name", inSight)
	// The narrow layout has the sidebar under the grid.
	sizeTo(b, 760, 420)
	// Instant, since the kit glides a page scroll and a click on a moving button misses it.
	b.eval(`document.activeElement.blur(); window.scrollTo({ top: 0, behavior: 'instant' }); true`)
	b.waitFor("the name is out of sight", `document.getElementById('ed-side-name').getBoundingClientRect().top > innerHeight`)
	// The header wraps after the resize and moves the button, and a click where it was hits nothing.
	b.waitFor("the button is still", `(async () => { const top = () => document.getElementById('ed-name-btn').getBoundingClientRect().top; const was = top(); await new Promise((r) => setTimeout(r, 300)); return top() === was; })()`)
	realClick(b, "#ed-name-btn")
	b.waitFor("the page scrolls to the name", inSight)
	b.shot("rename-narrow")
	b.eval(`{ const n = document.getElementById('ed-side-name'); n.value = 'Wall two'; n.dispatchEvent(new Event('input', { bubbles: true })); } true`)
	b.waitFor("the name reaches the editor", `document.getElementById('ed-name').value === 'Wall two' && document.getElementById('ed-state').textContent === 'Unsaved changes'`)
	b.check()
}

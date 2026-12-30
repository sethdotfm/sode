package app

import (
	"fmt"
	"strings"
	"testing"
)

const leaveSetup = `
	window.stat = () => document.getElementById('ed-status');
	window.state = () => document.getElementById('ed-state').textContent;
	window.nameNow = () => document.getElementById('ed-name').value;
	window.retitle = (v) => { const n = document.getElementById('ed-name'); n.value = v; n.dispatchEvent(new Event('input', { bubbles: true })); };
	window.pickTo = (id) => { const p = document.getElementById('ed-pick'); p.focus(); p.value = id; p.dispatchEvent(new Event('change', { bubbles: true })); };
	window.leaveAsks = () => !!document.getElementById('ed-leave') && document.activeElement.id === 'ed-leave-stay';
	window.leaveBody = () => document.getElementById('ed-leave-body').textContent;
	window.answer = (what) => document.getElementById('ed-leave-' + what).click();
	window.opened = () => new URLSearchParams(location.search).get('panel');
	window.stays = 1; true`

// Each way to leave unsaved edits asks one question, and only an answer lets them go.
func TestChromeEditorLeaveAsks(t *testing.T) {
	b, a, ana, one := editorTabPrep(t, `{"name":"One","rows":1,"cols":2,"cells":[]}`, nil)
	two := makePanel(t, a, ana, `{"name":"Two","rows":1,"cols":2,"cells":[]}`)
	b.reload()
	b.waitFor("both panels in the picker", `document.getElementById('ed-name').value === 'One' && document.querySelectorAll('#ed-pick option').length === 3`)
	b.eval(leaveSetup)
	name := func(id, want string) {
		t.Helper()
		if p, _ := a.panels.Get(id); p.Name != want {
			t.Errorf("panel %s is stored as %q, want %q", id, p.Name, want)
		}
	}
	at := func(what, id, shown string) {
		t.Helper()
		b.waitFor(what, fmt.Sprintf(`!document.getElementById('ed-leave') && opened() === %q && document.getElementById('ed-pick').value === %q && nameNow() === %q`, id, id, shown))
	}

	b.eval(`pickTo('` + two + `'); true`)
	at("with no edit the picker opens Two and asks nothing", two, "Two")

	b.eval(`retitle('Two edited'); pickTo('` + one + `'); true`)
	b.waitFor("the picker asks, and the focus is on Stay", `leaveAsks() && leaveBody() === 'Two edited has changes that are not saved. If you leave without saving, they are lost.'`)
	shotLooks(b, "leave")
	b.key("Escape", "Escape", 27, "")
	at("Esc is Stay: the picker, the address and the edit are as they were", two, "Two edited")
	b.eval(`pickTo('` + one + `'); true`)
	b.waitFor("a second try asks again", `leaveAsks()`)
	b.eval(`answer('drop'); true`)
	at("Leave without saving opens One", one, "One")
	name(two, "Two")

	// The history is One, Two, One. Back goes to Two.
	b.eval(`retitle('One edited'); history.back(); true`)
	b.waitFor("Back asks, and the address is still that of One", `leaveAsks() && opened() === '`+one+`'`)
	b.eval(`history.back(); true`)
	b.waitFor("Back again throws nothing away", `leaveAsks() && opened() === '`+one+`' && nameNow() === 'One edited' && history.state.ed === 2`)
	b.eval(`answer('stay'); true`)
	at("Stay keeps One", one, "One edited")
	b.eval(`history.back(); true`)
	b.waitFor("Back asks again", `leaveAsks()`)
	b.eval(`answer('save'); true`)
	at("Save and leave goes back to Two", two, "Two")
	name(one, "One edited")
	b.eval(`retitle('Two again'); history.forward(); true`)
	b.waitFor("Forward asks", `leaveAsks()`)
	b.eval(`answer('drop'); true`)
	at("Leave without saving goes forward to One", one, "One edited")
	name(two, "Two")

	b.eval(`retitle(' '); true`)
	b.pressHoldsStill("Editor, a header link with an unsaved edit", ".sode-ed", ".sode-ed .sode-bar__home", `leaveAsks()`)
	b.waitFor("a bar link asks", `leaveAsks() && leaveBody().startsWith('One edited has changes')`)
	b.eval(`answer('save'); true`)
	b.waitFor("a refused save keeps the page and the edit, and says why", `!document.getElementById('ed-leave') && stat().classList.contains('bl-note--error')
		&& stat().textContent === 'Not saved. The panel has no name. Type a name. Your changes are still here.' && nameNow() === ' ' && state() === 'Not saved'`)
	name(one, "One edited")

	b.eval(`retitle('One more'); document.querySelector('.sode-ed .sode-bar__home').click(); true`)
	b.waitFor("the link asks again", `leaveAsks()`)
	b.eval(`answer('stay'); true`)
	at("Stay after a link", one, "One more")
	b.eval(`document.querySelector('.sode-ed .sode-bar__panels').click(); answer('save'); true`)
	b.waitFor("Save and leave opens /panels", `location.pathname === '/panels'`)
	name(one, "One more")

	b.open(strings.Split(b.eval(`location.href`).(string), "/panels")[0] + "/panels/editor?new")
	b.waitFor("a new panel", `document.getElementById('ed-name').value === 'New panel' && document.querySelectorAll('#ed-pick option').length === 3`)
	b.eval(leaveSetup)
	b.eval(`retitle('Fresh'); pickTo('` + two + `'); true`)
	b.waitFor("a new panel has its own words", `leaveAsks() && leaveBody() === 'This new panel is not saved. If you leave without saving, it is lost.'`)
	b.eval(`answer('save'); true`)
	at("the new panel is saved, and Two opens", two, "Two")
	if n := len(a.panels.list()); n != 3 {
		t.Errorf("%d panels stored, want 3", n)
	}

	// Real presses, since Chrome shows its own prompt only after one.
	b.eval(`retitle('Two last'); true`)
	press := func(sel string) {
		t.Helper()
		p := b.stillBoxes(sel)[0]
		b.mouseAt((p.Left+p.Right)/2, (p.Top+p.Bottom)/2)
	}
	press(".sode-ed .sode-bar__home")
	b.waitFor("the dialog after a real press", `leaveAsks()`)
	press("#ed-leave-drop")
	b.waitFor("Leave without saving opens Home with no prompt of the browser", `location.pathname === '/'`)
	name(two, "Two")
	for _, e := range b.problems() {
		if !strings.Contains(e, "status of 400") {
			t.Errorf("page error: %s", e)
		}
	}
}

// A panel with no Take cell, on which users can stage, asks before each save.
func TestChromeEditorNoTakeAsks(t *testing.T) {
	b, a, ana, id := editorTabPrep(t, `{"name":"Bare","rows":2,"cols":4,"cells":[
		{"r":1,"c":1,"rs":1,"cs":1,"kind":"source","n":1},{"r":1,"c":2,"rs":1,"cs":1,"kind":"destination","n":1}]}`, func(b *tab, _ *App, _, _ string) {
		b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": holdPuts})
	})
	b.eval(leaveSetup + `; window.asks = () => !!document.getElementById('ed-notake') && document.activeElement.id === 'ed-notake-cancel';
		window.no = () => document.getElementById('ed-notake-cancel').click(); window.yes = () => document.getElementById('ed-notake-save').click(); true`)
	stored := func(want string) {
		t.Helper()
		if p, _ := a.panels.Get(id); p.Name != want || p.Acts != "session" {
			t.Errorf("stored as %q acting as %q, want %q", p.Name, p.Acts, want)
		}
	}

	b.eval(`retitle('Bare 1'); true`)
	b.pressHoldsStill("Editor, a save with no Take cell", ".sode-ed", "#ed-save", `asks()`)
	b.waitFor("the dialog says what is missing", `document.getElementById('ed-notake-body').textContent.startsWith('This panel has no Take button. Users can stage a route but cannot take it.')`)
	shotLooks(b, "no-take")
	b.eval(`no(); true`)
	b.waitFor("Cancel keeps the edit and sends nothing", `!document.getElementById('ed-notake') && window.puts === 0 && nameNow() === 'Bare 1' && state() === 'Unsaved changes'
		&& stat().textContent === 'Not saved. Your changes are still here.' && stat().classList.contains('bl-hint')`)

	b.eval(`(() => { const g = document.getElementById('ed-grid'); g.focus(); const key = (k, more) => g.dispatchEvent(new KeyboardEvent('keydown', { bubbles: true, cancelable: true, key: k, code: k, ...more }));
		key('ArrowDown'); key('s', { ctrlKey: true }); return true; })()`)
	b.waitFor("Ctrl+S asks too", `asks()`)
	b.shot("no-take-grid")
	b.eval(`no(); true`)
	b.waitFor("the selection and the focus in the grid are as they were", `!!document.querySelector('#ed-grid .is-sel') && document.activeElement.id === 'ed-grid'`)

	b.eval(`document.getElementById('ed-live').click(); true`)
	b.waitFor("the Live Editor asks", `asks()`)
	b.eval(`no(); true`)
	b.waitFor("Cancel starts no Live Editor", `!document.getElementById('ed-notake') && document.getElementById('ed-live-view').hidden`)

	b.eval(`document.querySelector('.sode-ed .sode-bar__home').click(); answer('save'); true`)
	b.waitFor("Save and leave asks", `asks()`)
	b.eval(`no(); true`)
	b.waitFor("Cancel keeps the page", `window.stays === 1 && !document.getElementById('ed-notake') && !document.getElementById('ed-leave') && nameNow() === 'Bare 1'`)

	b.eval(`document.getElementById('tab-ed-access').click(); document.querySelector('#ed-acts input[value="both"]').click(); true`)
	b.waitFor("the switch asks for its own Confirm", `document.querySelector('#ed-side .sode__confirm-ok')?.disabled === false`)
	b.eval(`document.querySelector('#ed-side .sode__confirm-ok').click(); true`)
	b.waitFor("the Authentication mode asks", `asks()`)
	b.eval(`no(); true`)
	b.waitFor("Cancel puts the mode back", `document.querySelector('#ed-acts input:checked').value === 'session' && window.puts === 0`)
	stored("Bare")

	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitFor("the question again", `asks()`)
	b.eval(`yes(); true`)
	b.waitFor("Save anyway saves", `state() === 'Saved' && window.puts === 1`)
	stored("Bare 1")
	b.eval(`retitle('Bare 2'); document.getElementById('ed-save').click(); true`)
	b.waitFor("each save asks", `asks()`)
	b.eval(`no(); true`)
	_ = ana
	b.check()
}

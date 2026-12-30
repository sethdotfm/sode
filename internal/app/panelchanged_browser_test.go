package app

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// A panel that changed elsewhere while the editor had edits. Parts that only one side changed are joined with no
// question. A part that both changed opens the dialog, and no choice but Load new copy drops an edit.
func TestChromeEditorSaveAfterChangeElsewhere(t *testing.T) {
	b, a, ana, id := editorTab(t, `{"name":"Wall","rows":2,"cols":4,"pages":[{"id":"p1","enabled":true,"cells":[{"r":1,"c":1,"rs":1,"cs":1,"kind":"source","n":1}]}]}`)
	// elsewhere saves a change to the stored copy, as another editor would.
	elsewhere := func(change func(p map[string]any)) {
		t.Helper()
		p := readPanel(t, a, ana, id)
		change(p)
		body, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, string(body)); rec.Code != 200 {
			t.Fatalf("the save elsewhere: %d %s", rec.Code, rec.Body)
		}
	}
	name := func(to string) {
		t.Helper()
		b.eval(fmt.Sprintf(`(() => { const n = document.getElementById('ed-name'); n.value = %q; n.dispatchEvent(new Event('input', { bubbles: true })); return true; })()`, to))
	}
	is := func(what, wantName string, wantRows int) {
		t.Helper()
		if p, _ := a.panels.Get(id); p.Name != wantName || p.Rows != wantRows {
			t.Errorf("%s: stored %q with %d rows, want %q with %d", what, p.Name, p.Rows, wantName, wantRows)
		}
	}
	b.eval(`window.stat = () => document.getElementById('ed-status').textContent; window.state = () => document.getElementById('ed-state').textContent;
		window.nameNow = () => document.getElementById('ed-name').value; window.asked = () => !!document.getElementById('ed-changed'); true`)

	name("Mine")
	elsewhere(func(p map[string]any) { p["rows"] = 3 })
	b.eval(`document.dispatchEvent(new Event('visibilitychange')); true`)
	b.waitFor("the editor says that the panel changed", `stat().startsWith('This panel changed elsewhere. A save keeps')`)
	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitFor("both changes are saved with no question", `state() === 'Saved' && stat().includes('Both changes are saved') && nameNow() === 'Mine' && !asked()`)
	is("a joined save", "Mine", 3)
	b.shot("changed-joined")

	name("Mine 2")
	elsewhere(func(p map[string]any) { p["name"], p["rows"] = "Theirs", 4 })
	b.pressHoldsStill("Editor, a save that meets another change", "main", "#ed-save", `asked()`)
	b.waitFor("the dialog names the part, and Cancel has focus", `document.getElementById('ed-changed-parts').textContent === 'Name' && document.activeElement.id === 'ed-changed-cancel' && state() === 'Not saved'`)
	b.shot("changed-dialog")
	is("the dialog is open", "Theirs", 4)
	b.eval(`document.getElementById('ed-changed-cancel').click(); true`)
	b.waitFor("Cancel keeps the edits", `!asked() && nameNow() === 'Mine 2' && stat() === 'Not saved. This panel changed elsewhere. Your changes are still here.' && !document.getElementById('ed-save').disabled`)
	is("Cancel", "Theirs", 4)

	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitFor("the dialog again", `asked()`)
	b.eval(`document.getElementById('ed-changed-mine').click(); true`)
	b.waitFor("my version is saved", `!asked() && state() === 'Saved' && nameNow() === 'Mine 2'`)
	is("Save my version", "Mine 2", 4)

	name("Mine 3")
	elsewhere(func(p map[string]any) { p["name"] = "Theirs 2" })
	b.eval(`document.getElementById('ed-save').click(); true`)
	b.waitFor("the dialog a third time", `asked()`)
	b.eval(`document.getElementById('ed-changed-new').click(); true`)
	b.waitFor("the new copy is open", `!asked() && nameNow() === 'Theirs 2' && state() === 'Saved' && document.getElementById('ed-status').hidden`)
	is("Load new copy", "Theirs 2", 4)
	// Each refused save is a 409, which Chrome logs.
	for _, e := range b.problems() {
		if !strings.Contains(e, "status of 409") || !strings.HasSuffix(e, "/api/v1/panels/"+id) {
			t.Errorf("page error: %s", e)
		}
	}
}

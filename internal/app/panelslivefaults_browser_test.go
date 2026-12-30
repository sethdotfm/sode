package app

import (
	"fmt"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// holdLists lets a check hold the page's reads of the list after Sode answered them. hold() starts it, and free() ends
// it. waiting counts the held reads. refuse makes each read of the list fail. A press on Notify me or Hide waits for
// sendMark() while holdMark is set.
const holdLists = `{ const f = window.fetch, json = Response.prototype.json; let gate = null, go = null;
	window.lists = { waiting: 0, refuse: false,
		hold() { gate ||= new Promise((r) => { go = r; }); return true; },
		free() { go?.(); gate = go = null; return true; } };
	window.fetch = async (url, init) => {
		if (lists.refuse && String(url).endsWith('api/v1/panels')) return new Response('{"error":{"message":"Busy now"}}', { status: 500 });
		if (lists.holdMark && /\/(watch|instances\/hide)/.test(String(url))) await new Promise((r) => { lists.sendMark = r; });
		return f(url, init);
	};
	Response.prototype.json = async function () {
		const body = await json.call(this);
		if (gate && Array.isArray(body?.panels)) { lists.waiting++; await gate; lists.waiting--; }
		return body;
	}; }`

const (
	liveRows   = `[...document.querySelectorAll('.sode-ov__item strong')].map((n) => n.textContent).join()`
	liveTitle  = `(document.querySelector('.sode-ov__title')?.firstChild.textContent || '')`
	liveDetail = `document.getElementById('panels-detail').textContent`
	liveCur    = `document.querySelector('.sode-ov__item[aria-current="true"]')?.dataset.id`
)

// listPage opens /panels as Ana with holdLists in place. names are Ana's panels, and ids are theirs.
func listPage(t *testing.T, names ...string) (b *tab, a *App, ana string, ids []string) {
	t.Helper()
	b = startBrowser(t)
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": holdLists})
	a = simApp(t, startSim(t), func(c *config.Config) { c.Users = append(c.Users, mkUser(t, "Ben", "5678")) })
	srv := seamServer(t, a)
	ana = userKey(t, a, "Ana")
	for _, n := range names {
		ids = append(ids, makePanel(t, a, ana, fmt.Sprintf(`{"name":%q}`, n)))
	}
	b.open(srv.URL + "/panels")
	signInOnPad(b)
	// Under the Lock the page is inert, so a control there takes no focus.
	b.waitFor("the Lock is gone", `!document.documentElement.hasAttribute('data-sode-lock') && !document.querySelector('.sode-ov').inert`)
	b.waitFor("the rows", fmt.Sprintf(`document.querySelectorAll('.sode-ov__item').length === %d`, len(names)))
	return b, a, ana, ids
}

func putPanel(t *testing.T, a *App, key, id, body string) {
	t.Helper()
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, key, body); rec.Code != 200 {
		t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
	}
}

func dropPanel(t *testing.T, a *App, key, id string) {
	t.Helper()
	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+id, key, ""); rec.Code >= 300 {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
}

func pickPanel(b *tab, id string) {
	b.t.Helper()
	b.eval(`document.querySelector('.sode-ov__item[data-id="` + id + `"]').click()`)
	b.waitFor("the panel opens", liveCur+` === '`+id+`' && !!document.querySelector('#panels-detail [data-act="delete"]')`)
}

const twoPolls = `new Promise((r) => setTimeout(() => r(true), 4600))`

// A read that a sign-out overtakes shows nothing of the user who left.
func TestChromePanelsListReadEndsAfterSignOut(t *testing.T) {
	b, _, _, _ := listPage(t, "Alpha desk")
	for _, first := range []bool{false, true} {
		if first { // The first read of a sign-in, not a poll.
			b.eval(`document.getElementById('panels-signin').click()`)
			b.eval(`lists.hold()`)
			signInOnPad(b)
		} else {
			b.eval(`lists.hold()`)
		}
		b.waitFor("a read is held", `lists.waiting > 0`)
		b.eval(`import('./core.js').then((m) => { m.emit('logout'); return true })`)
		b.waitFor("signed out", `!document.getElementById('panels-signin').hidden && !document.querySelector('.sode-ov__item')`)
		b.eval(`lists.free()`)
		b.eval(`new Promise((r) => setTimeout(() => r(true), 300))`)
		if got := b.eval(liveRows + ` + ` + liveTitle); got != "" {
			t.Errorf("first read %v: a signed-out page shows %q", first, got)
		}
		if first {
			break
		}
		b.eval(`[...document.querySelectorAll('.sode-lock__body button')].find((x) => x.textContent === 'Cancel')?.click(); true`)
	}
}

// Reads that fail: the first one is tried again, and a note about a failed read goes when a later one works.
func TestChromePanelsListReadsAgainAfterAFailure(t *testing.T) {
	b, a, _, _ := listPage(t, "Alpha desk")
	note := `document.getElementById('panels-note')`
	bens := makePanel(t, a, userKey(t, a, "Ben"), `{"name":"Mid desk","share":{"mode":"everyone"}}`)
	b.waitFor("the shared panel", `!!document.querySelector('.sode-ov__item[data-id="`+bens+`"]')`)
	b.eval(`document.querySelector('.sode-ov__item[data-id="` + bens + `"]').click()`)
	b.waitFor("the panel opens", `!!document.querySelector('[data-act="copy"]')`)
	b.eval(`lists.refuse = true`)
	b.eval(`document.querySelector('[data-act="copy"]').click()`)
	b.waitFor("the note", `!`+note+`.hidden && `+note+`.textContent.includes('Busy now')`)
	if got := b.eval(liveTitle); got != "Mid desk" {
		t.Errorf("a failed read opened %v", got)
	}
	b.eval(`lists.refuse = false`)
	b.waitFor("the copy comes and the note goes", `document.querySelectorAll('.sode-ov__item').length === 3 && `+note+`.hidden`)

	b.eval(`import('./core.js').then((m) => { lists.refuse = true; m.emit('logout'); return true })`)
	b.waitFor("signed out", `!document.getElementById('panels-signin').hidden && !document.querySelector('.sode-ov__item')`)
	signInOnPad(b)
	b.waitFor("the first read fails", `!`+note+`.hidden && `+note+`.textContent.includes('Busy now')`)
	b.eval(`lists.refuse = false`)
	b.waitFor("the list comes with no reload", `document.querySelectorAll('.sode-ov__item').length === 3 && `+note+`.hidden`)
}

// The open panel stays when another page gives it a name that Find does not list. The next press then still acts on it.
func TestChromePanelsListKeepsTheOpenPanelInFind(t *testing.T) {
	b, a, ana, ids := listPage(t, "Studio A", "Studio B")
	b.eval(`(() => { const f = document.getElementById('panels-find'); f.value = 'studio'; f.dispatchEvent(new Event('input', {bubbles: true})); })()`)
	pickPanel(b, ids[1])
	putPanel(t, a, ana, ids[1], `{"name":"Remote truck"}`)
	b.waitFor("the new name", liveTitle+` === 'Remote truck' && `+liveRows+` === 'Studio A'`)
	b.eval(`document.querySelector('[data-act="delete"]').click()`)
	b.waitFor("Delete is armed", `!!document.querySelector('#panels-detail .bl-btn--danger')`)
	if got := b.eval(liveTitle); got != "Remote truck" {
		t.Errorf("the first press on Delete opened %v", got)
	}

	// A Find word after the open panel is gone picks a panel as it always does.
	dropPanel(t, a, ana, ids[1])
	b.waitFor("the deleted panel says so", liveDetail+`.includes('Remote truck was deleted')`)
	b.eval(`(() => { const f = document.getElementById('panels-find'); f.value = 'studio a'; f.dispatchEvent(new Event('input', {bubbles: true})); })()`)
	b.waitFor("Find opens its first panel", liveTitle+` === 'Studio A'`)
}

// Notify me shows what Sode has, also when a change from another page redraws the panel while the press is out.
func TestChromePanelsListWatchDuringARedraw(t *testing.T) {
	b, a, ana, ids := listPage(t, "Alpha desk")
	b.eval(`lists.holdMark = true`)
	b.eval(`document.getElementById('panels-watch').click()`)
	putPanel(t, a, ana, ids[0], `{"name":"Beta desk"}`)
	b.waitFor("the redraw", liveTitle+` === 'Beta desk'`)
	b.eval(`lists.sendMark(); true`)
	b.waitFor("the box follows Sode", `document.getElementById('panels-watch').checked`)
}

func pageHas(t *testing.T, a *App, key, id, device string) {
	t.Helper()
	if c := keepalive(a, id, key, device); c != 200 {
		t.Fatalf("keepalive %d", c)
	}
}

// A change from another page keeps the keyboard where it is, in the Open now list too.
func TestChromePanelsListKeepsFocus(t *testing.T) {
	b, a, ana, ids := listPage(t, "Alpha desk")
	pageHas(t, a, ana, ids[0], "Lobby tablet")
	for i, sel := range []string{`[data-watch-instance="Lobby tablet"]`, `[data-hide-instance="Lobby tablet"]`, `#panels-watch`, `[data-act="delete"]`} {
		b.waitFor(sel, `!!document.querySelector('`+sel+`')`)
		b.eval(`document.querySelector('` + sel + `').focus()`)
		name := fmt.Sprintf("Desk %d", i)
		putPanel(t, a, ana, ids[0], fmt.Sprintf(`{"name":%q}`, name))
		b.waitFor("the new name", liveTitle+` === '`+name+`'`)
		if b.eval(`!!document.activeElement?.matches('`+sel+`')`) != true {
			t.Errorf("%s lost the focus to %v", sel, b.eval(`document.activeElement?.outerHTML.slice(0, 120)`))
		}
	}
}

// A press that a read overtakes still counts in the Open now list, and a Hide does not come back from an older read.
func TestChromePanelsListOpenNowDuringARead(t *testing.T) {
	b, a, ana, ids := listPage(t, "Alpha desk")
	pageHas(t, a, ana, ids[0], "Lobby tablet")
	hide := `document.querySelector('[data-hide-instance="Lobby tablet"]')`
	b.waitFor("Hide", `!!`+hide)
	b.eval(`window.btn = ` + hide + `; btn.dispatchEvent(new PointerEvent('pointerdown', {bubbles: true})); true`)
	b.eval(twoPolls)
	if b.eval(`btn.isConnected`) != true {
		t.Error("a read replaced a button under a held press")
	}
	b.eval(`document.body.dispatchEvent(new PointerEvent('pointerup', {bubbles: true})); lists.hold()`)
	b.waitFor("a read is held", `lists.waiting > 0`)
	b.eval(hide + `.click()`)
	b.waitFor("hidden", `!`+hide)
	b.eval(`window.back = false; new MutationObserver(() => { if (` + hide + `) window.back = true; }).observe(document.getElementById('panels-detail'), {childList: true, subtree: true}); lists.free()`)
	b.eval(twoPolls)
	if b.eval(`back`) != false {
		t.Error("an older read brought a hidden instance back")
	}
}

// A dialog keeps its place on the page: the panel behind it changes when the dialog closes, and the focus goes back.
func TestChromePanelsListLiveBehindADialog(t *testing.T) {
	b, a, ana, ids := listPage(t, "Alpha desk")
	open := `!!document.querySelector('.sode-ov__share')?.offsetParent`
	share := func() {
		b.eval(`(() => { const s = document.querySelector('[data-act="share"]'); s.focus(); s.click(); })()`)
		b.waitFor("Share", open)
	}
	cancel := func() {
		b.eval(`[...document.querySelectorAll('.sode-ov__share button')].find((x) => x.textContent === 'Cancel').click()`)
		b.waitFor("Share closes", `!(`+open+`)`)
	}
	share()
	putPanel(t, a, ana, ids[0], `{"name":"Beta desk"}`)
	b.eval(twoPolls)
	cancel()
	if b.eval(`!!document.activeElement?.matches('[data-act="share"]')`) != true {
		t.Error("the focus did not go back to Share")
	}
	b.waitFor("the new name", liveTitle+` === 'Beta desk'`)
	if b.eval(`!!document.activeElement?.matches('[data-act="share"]')`) != true {
		t.Error("the redraw lost the focus")
	}

	// Share keeps a layout that another page saved while the dialog was open.
	share()
	putPanel(t, a, ana, ids[0], `{"name":"Gamma desk","rows":2,"cols":3}`)
	b.eval(`document.querySelector('[data-mode="everyone"]').click()`)
	b.eval(`[...document.querySelectorAll('.sode-ov__share button')].find((x) => x.textContent === 'Save').click()`)
	b.waitFor("saved", `!(`+open+`) && `+liveTitle+` === 'Gamma desk'`)
	if p := mustPanel(t, a, ids[0]); p.Rows != 2 || p.Cols != 3 || p.Share.Mode != "everyone" {
		t.Errorf("Share saved %d by %d, mode %s", p.Rows, p.Cols, p.Share.Mode)
	}

	// Share of a panel that is deleted says so.
	share()
	dropPanel(t, a, ana, ids[0])
	b.eval(`document.querySelector('[data-mode="me"]').click()`)
	b.eval(`[...document.querySelectorAll('.sode-ov__share button')].find((x) => x.textContent === 'Save').click()`)
	b.waitFor("the reason", `document.querySelector('.sode-ov__share .sode-foot').textContent.includes('This panel was deleted, or it is no longer shared with you.')`)
	cancel()
	b.waitFor("the page says so", liveDetail+`.includes('Gamma desk was deleted')`)
}

// A panel that comes in or goes moves no button of the open panel, also where the list is above it. Safari has no scroll
// anchoring, and no browser anchors a page at its start.
func TestChromePanelsListHoldsItsPlace(t *testing.T) {
	b, a, ana, ids := listPage(t, "Panel 1", "Panel 2", "Panel 3")
	top := `Math.round(document.querySelector('[data-act="delete"]').getBoundingClientRect().top)`
	b.eval(`document.documentElement.style.overflowAnchor = 'none'; true`)
	for _, c := range []struct {
		w     int
		block string
	}{{1280, "start"}, {700, "start"}, {700, "center"}} {
		what := fmt.Sprintf("%d px, %s", c.w, c.block)
		sizeTo(b, c.w, 700)
		pickPanel(b, ids[1])
		b.eval(`window.scrollTo({ top: 0, behavior: 'instant' }); ` + fmt.Sprint(c.block == "center") + ` && document.querySelector('[data-act="delete"]').scrollIntoView({block: 'center', behavior: 'instant'}); true`)
		b.eval(`new Promise((r) => setTimeout(() => r(true), 300))`)
		was := b.eval(top)
		in := makePanel(t, a, ana, `{"name":"A new one"}`)
		b.waitFor("the new panel", `document.querySelectorAll('.sode-ov__item').length === 4`)
		b.eval(`new Promise((r) => setTimeout(() => r(true), 200))`)
		if now := b.eval(top); now != was {
			t.Errorf("%s: a new panel moved Delete from %v to %v", what, was, now)
		}
		dropPanel(t, a, ana, in)
		b.waitFor("it goes", `document.querySelectorAll('.sode-ov__item').length === 3`)
		b.eval(`new Promise((r) => setTimeout(() => r(true), 200))`)
		if now := b.eval(top); now != was {
			t.Errorf("%s: a deleted panel moved Delete from %v to %v", what, was, now)
		}
	}

	// With the open panel out of view, the row under the pointer keeps its place.
	for i := range 14 {
		makePanel(t, a, ana, fmt.Sprintf(`{"name":"Wall %02d"}`, i))
	}
	b.waitFor("a long list", `document.querySelectorAll('.sode-ov__item').length === 17`)
	pickPanel(b, ids[0])
	row := `Math.round([...document.querySelectorAll('.sode-ov__item')].find((n) => n.textContent.includes('Wall 03')).getBoundingClientRect().top)`
	b.eval(`window.scrollTo({top: 500, behavior: 'instant'}); true`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 300))`)
	was := b.eval(row)
	makePanel(t, a, ana, `{"name":"A new one"}`)
	b.waitFor("one more", `document.querySelectorAll('.sode-ov__item').length === 18`)
	if now := b.eval(row); now != was {
		t.Errorf("a scrolled list moved from %v to %v", was, now)
	}
	b.check()
}

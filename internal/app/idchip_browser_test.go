package app

import (
	"fmt"
	"strings"
	"testing"
)

// boxText is JS for what a Source or Destination box says: the ID of its pick, a space and the name, or the typed text.
func boxText(id string) string {
	return `(() => { const i = document.getElementById('` + id + `'), c = document.getElementById('` + id + `-id'); return (c.hidden ? '' : c.textContent + ' ') + i.value; })()`
}

// idChipPage opens a page on two routers that have the same source numbers.
func idChipPage(t *testing.T) (*tab, string) {
	t.Helper()
	b := startBrowser(t)
	long := "src 15 Presentation Studio Camera Position Seven"
	a := simRoutersApp(t, []string{
		startSim(t, simNames(t, "src 11 Camera A", "src 12 Camera B", "src 13 4 ME 1", "src 14 4 ME 2", long, "src 40 Camera B")),
		startSim(t, simNames(t, "src 11 Camera A", "src 12 Camera B", "dst 3 Truck Mon")),
	})
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	uids := routerUIDs(a)
	waitRouterRead(t, a, ana, uids[0], "DSM1")
	waitRouterRead(t, a, ana, uids[1], "Truck Mon")
	return b, srv.URL
}

// A pick shows its ID as a chip and its name as text. One letter of the name changed finds the other name, on the router
// of the pick first. The chip, or Backspace at the start of the name, turns the ID back into text. Take never sends the
// pick that an edit replaced.
func TestChromeBoxIDChip(t *testing.T) {
	b, url := idChipPage(t)
	sizeTo(b, 1440, 900)
	b.open(url + "/")
	b.waitFor("the names", `import('/core.js').then((m) => m.S.routers.length === 2 && m.S.routers.every((r) => m.routerData(r.uid).srcs.length > 0))`)
	boxes := `[...document.querySelectorAll('.sode__boxes :is(input, #patch, #clear-all, #dst-add, #src-all button)')].map((n) => { const r = n.getBoundingClientRect(); return [n.id, r.x, r.y, r.width, r.height].join(); }).join('|')`
	empty := b.eval(boxes)
	first := `(document.querySelector('#src-menu [aria-selected="true"]')?.textContent || '')`
	key := func(name string, vk int) { realKey(b, name, name, vk) }
	text := func(s string) { b.call("Input.insertText", map[string]any{"text": s}) }
	pick := func(id, typed, want string) {
		t.Helper()
		b.eval(`(() => { const i = document.getElementById('` + id + `'); i.focus(); i.select(); return true; })()`)
		text(typed)
		b.waitFor("the matches", `!document.getElementById('`+id+`-menu').hidden`)
		key("Tab", 9)
		b.waitFor(typed+" picks "+want, boxText(id)+` === '`+want+`'`)
	}
	pick("src", "B.12", "B.12 Camera A")
	b.shot("pick")
	if got := b.eval(boxes); got != empty {
		t.Errorf("a pick moved a control:\n%v\n%v", empty, got)
	}
	if got := b.eval(`(() => {
		const i = document.getElementById('src'), c = document.getElementById('src-id'), a = c.getBoundingClientRect(), b = i.getBoundingClientRect();
		const copied = new ClipboardEvent('copy', { clipboardData: new DataTransfer(), cancelable: true });
		i.focus();
		i.dispatchEvent(copied);
		return [i.value, i.getAttribute('aria-describedby'), c.getAttribute('aria-label'), c.tabIndex, c.scrollWidth <= c.clientWidth,
			a.left > b.left && a.right <= b.left + parseFloat(getComputedStyle(i).paddingLeft), copied.clipboardData.getData('text/plain')].join('|');
	})()`); got != "Camera A|src-id|ID B.12, change the ID|-1|true|true|B.12 Camera A" {
		t.Errorf("the pick is %q", got)
	}

	// The one-letter edit.
	key("End", 35)
	key("Backspace", 8)
	b.waitFor("the edit drops the pick", `document.getElementById('src-id').hidden && document.getElementById('src').value === 'Camera ' && document.getElementById('src-router').textContent === 'Router B'`)
	text("B")
	b.waitFor("Camera B of the same router is first", first+`.includes('B.13') && `+first+`.includes('Camera B')`)
	b.shot("edit")
	key("Tab", 9)
	b.waitFor("Tab picks it", boxText("src")+` === 'B.13 Camera B'`)

	// The ID edit: a press on the chip, then Backspace at the start of the name.
	x, y := touchAt(b, `document.getElementById('src-id')`)
	b.mouseAt(x, y)
	atEnd := `document.activeElement.id === 'src' && document.getElementById('src').selectionStart === 4 && document.getElementById('src').selectionEnd === 4`
	b.waitFor("the chip is text", boxText("src")+` === 'B.13' && `+atEnd)
	if got := b.eval(boxes); got != empty {
		t.Errorf("the chip's press moved a control:\n%v\n%v", empty, got)
	}
	key("Backspace", 8)
	text("2")
	b.waitFor("B.12 is first", first+`.includes('B.12')`)
	key("Tab", 9)
	b.waitFor("Tab picks B.12", boxText("src")+` === 'B.12 Camera A'`)
	b.eval(`document.getElementById('src').focus(); true`)
	key("Home", 36)
	key("Backspace", 8)
	b.waitFor("Backspace at the start gives the ID", boxText("src")+` === 'B.12' && `+atEnd)
	b.eval(`document.getElementById('clear-all').click(); true`)

	// A name that starts with a digit is a name.
	pick("src", "A.14", "A.14 4 ME 1")
	b.eval(`document.getElementById('src').focus(); true`)
	key("End", 35)
	key("Backspace", 8)
	text("2")
	b.waitFor("4 ME 2 is first", first+`.includes('A.15')`)
	key("Tab", 9)
	b.waitFor("Tab picks 4 ME 2", boxText("src")+` === 'A.15 4 ME 2'`)

	// Typing over a pick is a new search, on the default router.
	pick("src", "12", "A.12 Camera A")

	// Take after an edit takes what the box says, or nothing.
	pick("dst", "DSM 1", "A.3 DSM1")
	b.eval(`document.getElementById('src').focus(); true`)
	key("End", 35)
	key("Backspace", 8)
	text("zz9")
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("no match: the box is red and there is no Confirm", `document.getElementById('src').classList.contains('bl-input--invalid') && document.getElementById('confirm').hidden`)
	b.shot("invalid")
	for range 3 {
		key("Backspace", 8)
	}
	text("B")
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the Confirm", `!document.getElementById('confirm').hidden`)
	if body := b.eval(`document.getElementById('confirm-body').textContent`).(string); !strings.Contains(body, "A.13 Camera B") || strings.Contains(body, "A.12") {
		t.Errorf("the Confirm after an edit says %q", body)
	}
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	b.waitFor("the Confirm closes", `document.getElementById('confirm').hidden`)
	b.check()
}

// IDCHIP PHONE
var _ = fmt.Sprint

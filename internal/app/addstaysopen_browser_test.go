package app

import (
	"os"
	"path/filepath"
	"testing"
)

// The Destination box's + adds and keeps the match list open for the next add (owner, #93), on both layouts. The box
// empties, the rows left stay, focus stays in the box and the + button does not move. Enter then takes and picks no row.
func TestChromeAddDestinationStaysOpen(t *testing.T) {
	b := startBrowser(t)
	names := filepath.Join(t.TempDir(), "names")
	if err := os.WriteFile(names, []byte("dst 60 ZED 1\ndst 70 ZED 2\ndst 80 ZED 3\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := simApp(t, startSim(t, "SIM_NAMES_FILE="+names))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))

	at := func(sel string) string {
		return b.eval(`JSON.stringify(document.querySelector('` + sel + `').getBoundingClientRect())`).(string)
	}
	still := func(sel, was string) {
		t.Helper()
		if now := at(sel); now != was {
			t.Fatalf("%s moved on the press: %s, was %s", sel, now, was)
		}
	}
	rows := func(menu string) string {
		return `[...document.querySelectorAll('` + menu + ` [role="option"]')].map((r) => r.querySelector('.sode__num').textContent.trim()).join('|')`
	}
	ready := func(input, menu, left string) string {
		return `document.activeElement === document.querySelector('` + input + `') && document.querySelector('` + input + `').value === '' && !document.querySelector('` + menu + `').hidden && ` + rows(menu) + ` === '` + left + `'`
	}

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 1440, "height": 900, "deviceScaleFactor": 1, "mobile": false})
	b.open(srv.URL + "/")
	b.waitFor("17 level picks", `document.querySelectorAll('#lvl-pick > button').length === 17`)
	chips := `[...document.querySelectorAll('#dst-chips .sode__dst-chip')].map((c) => c.firstChild.textContent).join('|')`
	search := func() {
		b.eval(`document.getElementById('dst').focus(); true`)
		b.call("Input.insertText", map[string]any{"text": "ZED"})
		b.waitFor("three ZED rows", rows("#dst-menu")+` === '61|71|81'`)
	}
	esc := func() { realKey(b, "Escape", "Escape", 27) }

	popTyped(b, "src", "CAM 1")
	for _, add := range []struct {
		name string
		do   func()
	}{
		{"the + button", func() { realClick(b, "#dst-add") }},
		{"+", func() { realKey(b, "+", "Equal", 187) }},
		{"Ctrl+Enter", func() { realKeyMods(b, "Enter", "Enter", 13, modCtrl) }},
	} {
		search()
		was := at("#dst-add")
		add.do()
		b.waitFor(add.name+" adds and the list stays", chips+` === '61 ZED 1' && `+ready("#dst", "#dst-menu", "71|81"))
		still("#dst-add", was)
		b.shot("open")
		realClick(b, `#dst-menu [role="option"]:last-of-type .sode__menu-add`)
		b.waitFor("a row's + adds it and the list stays", chips+` === '61 ZED 1|81 ZED 3' && `+ready("#dst", "#dst-menu", "71"))
		realKey(b, "ArrowDown", "ArrowDown", 40)
		realClick(b, "#dst-add")
		b.waitFor("the row moved to is added, and the whole list opens", chips+` === '61 ZED 1|81 ZED 3|71 ZED 2' && document.activeElement.id === 'dst' && !document.getElementById('dst-menu').hidden && document.querySelectorAll('#dst-menu [role="option"]').length > 20`)
		still("#dst-add", was)
		if add.name == "Ctrl+Enter" {
			break
		}
		esc()
		b.waitFor("Esc closes the list and keeps the destinations", `document.getElementById('dst-menu').hidden && document.querySelectorAll('#dst-chips .sode__dst-chip').length === 3`)
		esc()
		b.waitFor("the next Esc clears", `document.getElementById('dst-chips').hidden`)
		popTyped(b, "src", "CAM 1")
	}
	realKey(b, "Enter", "Enter", 13)
	b.waitFor("Enter takes the three and picks no row", `!document.getElementById('confirm').hidden && document.getElementById('confirm-body').textContent.includes('3 destinations')`)
	b.eval(`document.getElementById('confirm-cancel').click(); true`)

	b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": true})
	b.call("Emulation.setTouchEmulationEnabled", map[string]any{"enabled": true, "maxTouchPoints": 5})
	b.open(srv.URL + "/")
	b.waitFor("the phone's Source step", `document.getElementById('m-src').offsetParent !== null`)
	// The composer moves when a box gets focus, so a real click on Go could miss it. The hello can come after the page.
	b.waitFor("the Destination step", `(() => { if (document.getElementById('m-bar').dataset.step === 'src') document.getElementById('m-go').click(); document.getElementById('m-dst').focus(); return document.activeElement.id === 'm-dst'; })()`)
	b.waitFor("three ZED rows", `(() => { const t = document.getElementById('m-dst'); t.value = 'ZED'; t.dispatchEvent(new Event('input', { bubbles: true })); return `+rows("#m-matches")+` === '61|71|81'; })()`)
	b.waitFor("the composer is still", `new Promise((ok) => { const y = () => document.getElementById('m-add').getBoundingClientRect().top; const was = y(); setTimeout(() => ok(y() === was), 150); })`)
	was := at("#m-add")
	realClick(b, "#m-add")
	b.waitFor("the phone's + adds and the list stays", ready("#m-dst", "#m-matches", "71|81"))
	still("#m-add", was)
	b.shot("phone")
	realClick(b, `#m-matches [role="option"]:last-of-type .sode__num`)
	b.waitFor("a tap on a row left adds it and goes on", `document.getElementById('m-dst').hidden && document.getElementById('m-compose').textContent.includes('ZED 3')`)
	b.check()
}

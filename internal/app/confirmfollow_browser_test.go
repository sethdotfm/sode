package app

import (
	"encoding/json"
	"testing"
)

// pageGets gives the page a message as its socket does, so a check chooses the moment of a router change.
func pageGets(b *tab, msg map[string]any) {
	b.t.Helper()
	raw, err := json.Marshal(msg)
	if err != nil {
		b.t.Fatal(err)
	}
	text, _ := json.Marshal(string(raw))
	b.eval(`import('/core.js').then((m) => { m.S.ws.onmessage({ data: ` + string(text) + ` }); return true; })`)
}

// routerRenames sends the page the names it has, with the changes of edit. edit is JS over src and dst, two maps of number
// to name.
func routerRenames(b *tab, edit string) {
	b.t.Helper()
	b.eval(`import('/core.js').then((m) => {
		const r = m.routerData('');
		const src = new Map(r.srcs.map((i) => [i.n, i.name])), dst = new Map(r.dsts.map((i) => [i.n, i.name]));
		` + edit + `
		m.S.ws.onmessage({ data: JSON.stringify({ t: 'names', routerUid: r.uid, srcs: [...src], dsts: [...dst] }) });
		return true;
	})`)
}

const (
	srcCam2 = `[...src].find(([, name]) => name === 'CAM 2')[0]`
	dstDSM2 = `[...dst].find(([, name]) => name === 'DSM2')[0]`
	dstDSM1 = `[...dst].find(([, name]) => name === 'DSM1')[0]`
)

// confirmPage opens the main page with names and tally, on the desktop or the phone layout.
func confirmPage(t *testing.T, phone bool) (*tab, *App) {
	t.Helper()
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	waitNamesAndTally(t, a, userKey(t, a, "Ana"))
	stillPage{tab: b, url: srv.URL}.home(phone)
	b.waitFor("the names", `import('/core.js').then((m) => [...m.routerData('').dstBy.values()].some((i) => i.name === 'DSM1'))`)
	return b, a
}

// A picked source or destination shows the name that the router has now, in the boxes and in the Confirm. One that the
// router no longer has leaves the boxes with a note.
func TestChromePicksFollowNames(t *testing.T) {
	b, _ := confirmPage(t, false)
	popTyped(b, "src", "CAM 2")
	b.eval(`document.getElementById('dst').focus(); true`)
	b.call("Input.insertText", map[string]any{"text": "DSM 1"})
	b.waitFor("the matches", `!document.getElementById('dst-menu').hidden`)
	b.eval(`document.getElementById('dst-add').click(); true`)
	popTyped(b, "dst", "DSM 2")
	routerRenames(b, `src.set(`+srcCam2+`, 'VTR Z'); dst.set(`+dstDSM1+`, 'NEW 1'); dst.set(`+dstDSM2+`, 'NEW 2');`)
	b.waitFor("the new names in the boxes", `document.getElementById('src').value === '14 VTR Z' && document.getElementById('dst').value === '4 NEW 2' && document.querySelector('#dst-chips .sode__lbl').textContent === '3 NEW 1'`)
	b.eval(`document.getElementById('patch').click(); true`)
	b.waitFor("the Confirm with the new names", `/^Take Source 14 VTR Z to 2 destinations: 3 NEW 1 and 4 NEW 2\?/.test(document.getElementById('confirm-body').textContent)`)
	b.eval(`document.getElementById('confirm-cancel').click(); true`)
	routerRenames(b, `src.delete([...src].find(([, name]) => name === 'VTR Z')[0]);`)
	b.waitFor("the Source box is empty, with a note", `document.getElementById('src').value === '' && document.getElementById('dst').value === '4 NEW 2' && document.getElementById('result').textContent.includes('Not on the router now: 14 VTR Z.')`)
	b.check()
}

func TestChromePhonePicksFollowNames(t *testing.T) {
	b, _ := confirmPage(t, true)
	phonePick(b)
	routerRenames(b, `src.set(`+srcCam2+`, 'VTR Z'); dst.set(`+dstDSM1+`, 'NEW 1');`)
	b.waitFor("the new names in the summary", `(() => { const t = document.querySelector('.sode-m__sum').textContent; return t.includes('14 VTR Z') && t.includes('3 NEW 1'); })()`)
	b.eval(`document.getElementById('m-go').click(); true`)
	b.waitFor("the sheet with the new names", `/^Take Source 14 VTR Z to Destination 3 NEW 1\?/.test(document.getElementById('m-sheet-body').textContent)`)
	b.check()
}

// phonePick picks CAM 2 and DSM1 on the phone and stops at Levels.
func phonePick(b *tab) {
	b.t.Helper()
	for _, s := range [][3]string{{"src", "CAM 2", "dst"}, {"dst", "DSM1", "lvl"}} {
		b.eval(`document.getElementById('m-` + s[0] + `').focus(); true`)
		b.call("Input.insertText", map[string]any{"text": s[1]})
		b.waitFor("matches", `!document.getElementById('m-matches').hidden`)
		b.eval(`document.getElementById('m-go').click(); true`)
		b.waitFor("step "+s[2], `document.getElementById('m-bar').dataset.step === '`+s[2]+`'`)
	}
}

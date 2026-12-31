package app

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// TestChromeMultiviewKeyboard: a producer changes a pip with real keys only. A Page change keeps the focus in the grid,
// and a held Enter does not press the cell that takes it.
func TestChromeMultiviewKeyboard(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	body := func(mode, guard string) string {
		return fmt.Sprintf(`{"name":"Producer","rows":2,"cols":4,"settings":{"mode":%q,"guard":%q,"multiview":true,"askInstanceName":false},"pages":[
			{"id":"wall","name":"Wall","cells":[
				{"r":1,"c":1,"kind":"destination","n":2,"page":"cams"},{"r":1,"c":2,"kind":"destination","n":3,"page":"cams"},{"r":2,"c":4,"kind":"take"}]},
			{"id":"cams","name":"Cams","cells":[
				{"r":1,"c":1,"kind":"source","n":7},{"r":1,"c":2,"kind":"source","n":8},{"r":2,"c":3,"kind":"backToMultiview"},{"r":2,"c":4,"kind":"take"}]}]}`, mode, guard)
	}
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	tabKey := func() { realKey(b, "Tab", "Tab", 9) }
	enterKey := map[string]any{"key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13, "text": "\r"}
	send := func(kind string, more map[string]any) {
		m := map[string]any{"type": kind}
		for k, v := range more {
			m[k] = v
		}
		b.call("Input.dispatchKeyEvent", m)
	}
	enter := func() {
		time.Sleep(450 * time.Millisecond) // the press guard
		send("keyDown", enterKey)
		send("keyUp", enterKey)
	}
	on := func(what, want string) {
		t.Helper()
		b.waitFor(what, fmt.Sprintf(`(document.activeElement?.closest('.sode-panel__cell')?.getAttribute('aria-label') || document.activeElement?.textContent || '').startsWith(%q)`, want))
	}
	signedIn := false
	open := func(id string) {
		t.Helper()
		b.open(srv.URL + "/panels/" + id)
		if !signedIn {
			signInOnPad(b)
			signedIn = true
		}
		b.waitFor("the names", `!document.querySelector('.sode-lock.is-on') && !!document.querySelector('.sode-pip')?.textContent.includes('DSM1')`)
		for range 25 {
			if b.eval(`!!document.activeElement?.classList.contains('sode-pip')`) == true {
				return
			}
			tabKey()
		}
		t.Fatal("Tab does not get to the first pip")
	}

	open(makePanel(t, a, ana, body("take", "none")))
	on("the first pip", "DSM1")
	b.shot("pip")
	time.Sleep(450 * time.Millisecond)
	send("keyDown", enterKey)
	b.waitFor("the Source Page", `!!document.querySelector('.sode-panel__cell--source')`)
	for range 12 {
		send("keyDown", map[string]any{"key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13, "text": "\r", "autoRepeat": true})
		time.Sleep(50 * time.Millisecond)
	}
	send("keyUp", enterKey)
	on("the first source has the focus", "CG3 Key")
	b.waitFor("a held Enter stages nothing", `!document.querySelector('[data-s="pending"]')`)
	tabKey()
	on("Tab goes to the next source", "Replay A")
	enter()
	b.waitFor("staged", `document.activeElement.dataset.state === 'next'`)
	b.shot("source")
	tabKey()
	on("Back to Multiview", "Back to Multiview")
	enter()
	on("the pip that was open has the focus", "DSM1, ")
	b.waitFor("the pip says what is staged", `document.activeElement.getAttribute('aria-label').includes('Staged: Replay A')`)
	tabKey()
	on("the next pip", "DSM2")
	time.Sleep(450 * time.Millisecond)
	realKey(b, " ", "Space", 32)
	on("Space opens a pip too", "CG3 Key")
	enter()
	tabKey()
	tabKey()
	tabKey()
	on("Take is on the Source Page", "Take 2")
	enter()
	b.waitFor("the take", `document.querySelector('.sode-panel__take').disabled && document.querySelector('.sode-panel__take').textContent === 'Take'`)
	realKeyMods(b, "Tab", "Tab", 9, modShift)
	on("the focus goes on from Take", "Back to Multiview")
	enter()
	on("the second pip", "DSM2, current source CG3 Key")
	b.shot("after-take")

	open(makePanel(t, a, ana, body("take", "hold")))
	enter()
	on("the first source", "CG3 Key")
	enter()
	tabKey()
	tabKey()
	tabKey()
	on("the guarded Take", "Hold to take")
	time.Sleep(450 * time.Millisecond)
	send("keyDown", enterKey)
	time.Sleep(1200 * time.Millisecond)
	send("keyUp", enterKey)
	b.waitFor("a held Enter takes", `document.querySelector('.sode-panel__take').disabled`)

	open(makePanel(t, a, ana, body("take", "double")))
	enter()
	on("the first source with Twice", "CG3 Key")
	tabKey()
	enter()
	tabKey()
	tabKey()
	on("Take with Twice", "Take")
	enter()
	on("one press only asks for the second", "Press again")
	send("keyDown", enterKey)
	send("keyUp", enterKey)
	b.waitFor("the second press takes", `document.querySelector('.sode-panel__take').disabled`)

	open(makePanel(t, a, ana, body("instant", "none")))
	enter()
	on("the first source in Instant mode", "CG3 Key")
	tabKey()
	enter()
	b.waitFor("the source is routed", `document.activeElement.dataset.s === 'current'`)
	b.check()
}

// mvLowCells names each staged source that is not whole in its strip. It also names each pip whose name is larger than its source.
const mvLowCells = `(() => {
	const bad = [], px = (n) => parseFloat(getComputedStyle(n).fontSize);
	for (const c of document.querySelectorAll('.sode-panel__cell[data-state="next"]')) {
		const box = c.getBoundingClientRect(), say = c.querySelector('.sode-tile__say'), r = say?.getBoundingClientRect();
		if (!r || r.height < 6 || r.top < box.top || r.bottom > box.bottom + 0.5 || r.left < box.left || r.right > box.right + 0.5 || say.scrollHeight > say.clientHeight + 2) bad.push('staged source of ' + c.textContent);
	}
	for (const c of document.querySelectorAll('.sode-pip')) {
		if (c.querySelector('.sode-tile__name').offsetHeight && px(c.querySelector('.sode-tile__name')) > px(c.querySelector('.sode-tile__main')) + 0.1) bad.push('name of ' + c.textContent);
	}
	return bad.join(' | ');
})()`

// TestChromeMultiviewLowCells: a panel of many rows at the largest text keeps each staged source in view, on pips and on
// plain Destination cells. A name of 16 characters shows whole on an 8 by 4 panel.
func TestChromeMultiviewLowCells(t *testing.T) {
	b := startBrowser(t)
	var names []string
	for i := range 20 {
		names = append(names, fmt.Sprintf("src %d Stadium cam %d W", i, i+10), fmt.Sprintf("dst %d MV1 PIP %d lower", i, i+10))
	}
	a := simRoutersApp(t, []string{startSim(t, simNames(t, names...))}, func(c *config.Config) { c.Routers[0].NameLength = 16 })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitRouterRead(t, a, ana, routerUIDs(a)[0], "MV1 PIP 10 lower")
	wall, cams := "", ""
	for i := range 16 {
		at := fmt.Sprintf(`{"r":%d,"c":%d,`, i/8+1, i%8+1)
		wall += at + fmt.Sprintf(`"kind":"destination","n":%d,"page":"cams"},`, i)
		cams += at + fmt.Sprintf(`"kind":"source","n":%d},`, i)
	}
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	pref := func(k, v string) {
		b.eval(fmt.Sprintf(`import('/device.js').then((m) => { m.setPref(%q, %q); return true; })`, k, v))
	}
	for i, v := range []struct {
		shape      string
		rows, wide int
	}{{"16:9", 4, 1440}, {"16:9", 4, 1920}, {"16:9", 4, 2560}, {"16:9", 8, 1440}, {"16:9", 12, 1440}, {"4:3", 4, 1440}, {"4:3", 4, 1920}, {"4:3", 12, 1440}, {"square", 4, 1440}} {
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Low","rows":%d,"cols":8,"settings":{"mode":"take","multiview":true,"cellShape":%q,"askInstanceName":false},"pages":[
			{"id":"wall","cells":[%s{"r":3,"c":1,"kind":"destination","n":0},{"r":3,"c":2,"kind":"destination","n":1},{"r":4,"c":1,"kind":"take"}]},
			{"id":"cams","cells":[%s{"r":4,"c":1,"kind":"backToMultiview"}]}]}`, v.rows, v.shape, wall, cams))
		sizeTo(b, v.wide, v.wide*5/8)
		b.open(srv.URL + "/panels/" + id)
		if i == 0 {
			signInOnPad(b)
		}
		b.waitFor("the names", `!document.querySelector('.sode-lock.is-on') && !!document.querySelector('.sode-pip')?.getAttribute('aria-label')?.includes('Stadium cam 10')`)
		b.eval(mvCellJS)
		b.eval(`cell(1, 1).click(); cell(1, 8).click(); cell(4, 1).click(); cell(1, 2).click(); cell(1, 7).click(); true`)
		what := fmt.Sprintf("%s-8x%d-%d", v.shape, v.rows, v.wide)
		for _, scale := range []string{"100", "130"} {
			for _, density := range []string{"1", "3"} {
				pref("scale", scale)
				pref("density", density)
				time.Sleep(300 * time.Millisecond)
				if got := evalText(b, mvCutLines); got != "" {
					t.Errorf("%s at %s, density %s, Back to Multiview: %s", what, scale, density, got)
				}
				b.shot(fmt.Sprintf("%s-scale-%s-density-%s-sources", what, scale, density))
				b.eval(`cell(4, 1).click(); true`)
				b.waitFor("the staged cells", `document.querySelectorAll('.sode-panel__cell[data-s="staged"]').length === 4`)
				b.shot(fmt.Sprintf("%s-scale-%s-density-%s", what, scale, density))
				if got := evalText(b, mvLowCells); got != "" {
					t.Errorf("%s at %s, density %s: %s", what, scale, density, got)
				}
				if v.rows == 4 && b.eval(`[...document.querySelectorAll('.sode-pip .sode-tile__cut')].some((n) => n.scrollWidth > n.clientWidth + 1 || n.scrollHeight > n.clientHeight * 1.2)`) == true {
					t.Errorf("%s at %s, density %s: a source name is cut", what, scale, density)
				}
				b.eval(`cell(1, 2).click(); true`)
			}
		}
	}
	b.check()
}

// TestChromeMultiviewShowID: Show ID and Text size on a Multiview Page. A pip has its ID before its name, and a staged
// source stays whole in a low cell at each size.
func TestChromeMultiviewShowID(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	wall := ""
	for i := range 8 {
		wall += fmt.Sprintf(`{"r":1,"c":%d,"kind":"destination","n":%d,"page":"cams","showId":true},`, i+1, i)
	}
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	sizeTo(b, 1440, 900)
	first := true
	for _, rows := range []int{4, 12} {
		for _, size := range []int{80, 100, 130} {
			id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"IDs","rows":%d,"cols":8,"settings":{"mode":"take","multiview":true,"cellShape":"16:9","fontSize":%d,"askInstanceName":false},"pages":[
				{"id":"wall","cells":[%s{"r":3,"c":1,"kind":"destination","n":0,"showId":true},{"r":3,"c":2,"kind":"destination","n":2,"showId":true},{"r":4,"c":1,"kind":"take"}]},
				{"id":"cams","cells":[{"r":1,"c":1,"kind":"source","n":12,"showId":true},{"r":4,"c":1,"kind":"backToMultiview"}]}]}`, rows, size, wall))
			b.open(srv.URL + "/panels/" + id)
			if first {
				signInOnPad(b)
				first = false
			}
			b.waitFor("the names", `!document.querySelector('.sode-lock.is-on') && document.querySelector('.sode-pip')?.getAttribute('aria-label').startsWith('1 ')`)
			b.eval(mvCellJS)
			b.eval(`cell(1, 1).click(); cell(1, 1).click(); cell(4, 1).click(); true`)
			b.waitFor("the staged cells", `document.querySelectorAll('.sode-panel__cell[data-s="staged"]').length === 2`)
			what := fmt.Sprintf("8x%d-size-%d", rows, size)
			b.shot(what)
			if got := b.eval(`cell(1, 2).querySelector('.sode-tile__name').textContent.trim().startsWith('2 ')`); got != true {
				t.Errorf("%s: a pip with Show ID has no ID before its name", what)
			}
			if got := evalText(b, mvLowCells); got != "" {
				t.Errorf("%s: %s", what, got)
			}
			b.open(srv.URL + "/panels/editor?panel=" + id)
			b.waitFor("the editor", `document.querySelectorAll('.sode-ed__sq .sode-ed__id').length === 10`)
			b.shot(what + "-editor")
		}
	}
	b.check()
}

// TestChromeMultiviewImageArt: a pip shows an uploaded image, also when it is the Default artwork of a source that no cell
// of a Public panel has.
func TestChromeMultiviewImageArt(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleTrusted })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	im := image.NewGray(image.Rect(0, 0, 320, 180))
	for i := range im.Pix {
		if (i/320/30+i%320/40)%2 == 0 {
			im.Pix[i] = 255
		}
	}
	var file bytes.Buffer
	if err := png.Encode(&file, im); err != nil {
		t.Fatal(err)
	}
	const body = `{"name":"Producer","rows":2,"cols":3,"acts":"public","settings":{"mode":"take","multiview":true},"pages":[
		{"id":"wall","cells":[{"r":1,"c":1,"kind":"destination","n":2,"page":"cams"},{"r":1,"c":2,"kind":"destination","n":3,"page":"cams","hideText":true},{"r":1,"c":3,"kind":"destination","n":4,"page":"cams"},{"r":2,"c":3,"kind":"take"}]},
		{"id":"cams","cells":[{"r":1,"c":1,"kind":"source","n":7},{"r":1,"c":2,"kind":"source","n":4%s},{"r":2,"c":1,"kind":"backToMultiview"},{"r":2,"c":3,"kind":"take"}]}]}`
	id := makePanel(t, a, ana, fmt.Sprintf(body, ""))
	rec := apiSendRaw(a, "POST", "/api/v1/panels/"+id+"/artwork", ana, file.Bytes())
	if rec.Code != 201 {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
	img := textOf(apiBody(t, rec)["id"])
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, fmt.Sprintf(body, `,"art":"`+img+`"`)); rec.Code != 200 {
		t.Fatalf("the Source cell's image: %d %s", rec.Code, rec.Body)
	}
	for n := 2; n <= 3; n++ {
		if rec := apiSend(a, "PUT", "/api/v1/default-artwork", ana, fmt.Sprintf(`{"kind":"source","n":%d,"art":%q,"panel":%q}`, n, img, id)); rec.Code != 200 {
			t.Fatalf("default: %d %s", rec.Code, rec.Body)
		}
	}
	b.call("Emulation.setEmulatedMedia", map[string]any{"features": []map[string]string{{"name": "prefers-reduced-motion", "value": "reduce"}}})
	sizeTo(b, 1440, 900)
	b.open(srv.URL + "/panels/" + id + "?instance=Desk")
	b.waitFor("three images", `(() => { const all = [...document.querySelectorAll('.sode-pip img.sode-panel__art-a')]; return all.length === 3 && all.every((i) => i.complete && i.naturalWidth === 320); })()`)
	b.eval(mvCellJS)
	b.eval(`cell(1, 1).click(); cell(1, 1).click(); cell(2, 1).click(); true`)
	b.waitFor("staged over the image", `cell(1, 1).dataset.s === 'staged' && !!cell(1, 1).querySelector('img')`)
	for _, theme := range []string{"light", "dark"} {
		b.eval(fmt.Sprintf(`import('/device.js').then((m) => { m.setPref('theme', %q); return true; })`, theme))
		time.Sleep(300 * time.Millisecond)
		b.shot("image-" + theme)
	}
	b.check()
}

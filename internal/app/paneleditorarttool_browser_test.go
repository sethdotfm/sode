package app

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"
)

func TestChromeEditorArtTool(t *testing.T) {
	b, a, ana, id := editorTab(t, `{"name":"Art tool","rows":2,"cols":3,"cells":[
		{"r":1,"c":1,"kind":"take"},{"r":1,"c":2,"kind":"clear"},{"r":1,"c":3,"kind":"source"},
		{"r":2,"c":1,"kind":"current"},{"r":2,"c":3,"kind":"take"}]}`)
	stored := func() string {
		var p Panel
		if err := json.Unmarshal(apiDo(a, "GET", "/api/v1/panels/"+id, ana, nil).Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, c := range p.Pages[0].Cells {
			out = append(out, fmt.Sprintf("%v,%v=%v/%v", c["r"], c["c"], c["art"], c["artB"]))
		}
		sort.Strings(out)
		return strings.Join(out, " ")
	}
	before := stored()
	// A headless page never has focus, so focusin would not fire; the flyout's preview follows focus as in a real window.
	b.call("Emulation.setFocusEmulationEnabled", map[string]any{"enabled": true})

	b.waitFor("grid drawn", `document.querySelectorAll('#ed-grid .sode-ed__sq').length === 6`)
	b.eval(`window.press = (r, c, shift) => { const sq = document.querySelector('.sode-ed__sq[data-r="' + r + '"][data-c="' + c + '"]'); const b = sq.getBoundingClientRect(); sq.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0, shiftKey: shift, clientX: b.x + 4, clientY: b.y + 4 })); };
		window.key = (n, k) => n.dispatchEvent(new KeyboardEvent('keydown', { key: k, bubbles: true, cancelable: true }));
		window.tool = () => document.querySelector('.sode-arttool');
		window.toolItem = () => tool()?.parentElement.querySelector(':scope > .bl-menu__item');
		press(1, 1); press(2, 3, true); true`)
	b.waitFor("block selected with the menu", `document.querySelectorAll('.sode-ed__sq.is-sel').length === 6 && !document.querySelector('.sode-ed__menu').hidden`)
	b.waitFor("Artwork sits below Find", `(() => { const items = [...document.querySelectorAll('.sode-ed__menu > li > .bl-menu__item')].map((n) => n.textContent); return items.indexOf('Artwork') === items.findIndex((t) => t.startsWith('Find')) + 1; })()`)

	b.eval(`toolItem().focus(); key(toolItem(), toolItem().parentElement.dataset.subSide === 'left' ? 'ArrowLeft' : 'ArrowRight'); true`)
	b.waitFor("the arrow enters the flyout at its search box", `document.activeElement === tool().querySelector('input[type=search]')`)
	b.waitFor("the flyout is open", `getComputedStyle(tool()).display !== 'none'`)
	b.eval(`key(document.activeElement, 'ArrowDown'); true`)
	b.waitFor("Down enters the icons", `document.activeElement?.dataset.choice?.startsWith('a:icon:')`)
	b.waitFor("a focused icon previews on the five cells", `document.querySelectorAll('.sode-ed__sq.is-preview').length === 5 && /Sets Icon A on 5 cells\. 1 empty square skipped\./.test(tool().querySelector('.sode-find__note').textContent)`)
	b.eval(`key(document.activeElement, 'Escape'); true`)
	b.waitFor("Esc closes the menu, drops the preview and goes to the grid", `document.activeElement === document.getElementById('ed-grid') && !document.querySelector('.sode-ed__sq.is-preview')`)
	b.waitSaved("Esc changed nothing")

	b.eval(`press(1, 1); press(2, 3, true); toolItem().click(); true`)
	b.waitFor("the item opens the flyout", `document.activeElement === tool().querySelector('input[type=search]')`)
	b.eval(`const s = tool().querySelector('input[type=search]'); s.value = 'camera'; s.dispatchEvent(new Event('input')); true`)
	b.waitFor("the search finds camera by name, then video by its words", `[...tool().querySelectorAll('[data-choice^="a:icon:"]')].filter((x) => x.offsetParent).map((x) => x.getAttribute('aria-label')).join() === 'camera,video'`)
	b.shot("arttool-search")
	b.eval(`tool().querySelector('[data-choice="a:icon:camera"]').focus(); tool().querySelector('[data-choice="a:icon:camera"]').click(); true`)
	b.waitFor("Icon A on every cell", `document.querySelectorAll('.sode-ed__sq.has-cell .sode-panel__art-a').length === 5 && /Set Icon A on 5 cells/.test(document.getElementById('ed-status').textContent)`)
	b.waitFor("focus stays on the choice", `document.activeElement?.dataset.choice === 'a:icon:camera'`)
	b.eval(`tool().querySelector('[data-choice="b:15"]').focus(); true`)
	b.waitFor("the Icon B preview names what is left", `/Sets Icon B 15 to 16 on 2 cells\. 3 cells left without Icon B\./.test(tool().querySelector('.sode-find__note').textContent)`)
	b.eval(`tool().querySelector('[data-choice="b:15"]').click(); true`)
	b.waitFor("Icon B applied", `/Set Icon B 15 to 16/.test(document.getElementById('ed-status').textContent)`)
	b.shot("arttool")

	b.eval(`document.getElementById('ed-save').click()`)
	b.waitSaved("saved")
	got := stored()
	want := "1,1=icon:camera/15 1,2=icon:camera/16 1,3=icon:camera/<nil> 2,1=icon:camera/<nil> 2,3=icon:camera/<nil>"
	if got != want {
		t.Errorf("stored after the Artwork tool:\n got %s\nwant %s\n(before %s)", got, want, before)
	}
	b.check()
}

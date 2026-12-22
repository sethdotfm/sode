package app

import (
	"fmt"
	"testing"
)

// The empty note and the chips share one row, and More has one place in it.
func TestChromeFirstPresetMovesNothing(t *testing.T) {
	browserTest(t)
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	for _, phone := range []bool{false, true} {
		t.Run(fmt.Sprintf("phone %v", phone), func(t *testing.T) {
			b := startBrowser(t)
			p := stillPage{tab: b, url: srv.URL}
			root, chip := "#patch-view", `document.querySelector('#patch-view [data-presets] .sode__set')?.textContent.includes('First')`
			if phone {
				root, chip = ".sode-m [data-presets]", `document.querySelector('.sode-m [data-presets] .sode__set')?.textContent.includes('First')`
			}
			p.home(phone)
			p.wait(root + " .sode__sets-empty")
			save := fmt.Sprintf(`import('/presetstore.js').then((m) => m.saveLocalPreset({ id: 'first', name: 'First', items: [{ src: %d, dsts: [%d], levels: [1] }] }))`, simSrc, simDst)
			b.eval(`(() => { const x = document.createElement('button'); x.id = 'save-first'; x.textContent = 'Save'; x.style.cssText = 'position:fixed;left:0;bottom:0;z-index:9999'; x.onclick = () => ` + save + `; document.body.append(x); return true; })()`)
			b.pressHoldsStill("the first preset", root, "#save-first", "!!"+"("+chip+")")
			b.check()
		})
	}
}

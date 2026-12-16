package app

import (
	"fmt"
	"strings"
	"testing"
)

// A narrow window with a mouse keeps the desktop layout, and the panel pages still fit it. The kit puts its page floor
// on a grid table, not on body, so the main page has no floor to compare with.
func TestChromePanelPagesFitNarrowMouseWindow(t *testing.T) {
	b, _, _, id := editorTabPrep(t, `{"name":"Narrow","rows":4,"cols":8,"cells":[]}`, func(b *tab, _ *App, _, _ string) {
		b.call("Emulation.setDeviceMetricsOverride", map[string]any{"width": 390, "height": 844, "deviceScaleFactor": 1, "mobile": false})
	})
	fits := `document.documentElement.dataset.layout === 'desktop' && document.documentElement.scrollWidth <= document.documentElement.clientWidth`
	b.waitFor("the editor fits a 390 px mouse window", fits)
	b.shot("narrow-editor")
	origin := fmt.Sprint(b.eval(`location.origin`))
	for _, path := range []string{"/panels", "/panels/" + id} {
		b.open(origin + path)
		b.waitFor(path+" loaded", `document.readyState === 'complete' && !!document.querySelector('main')`)
		b.waitFor(path+" fits a 390 px mouse window", fits)
		b.shot("narrow" + strings.ReplaceAll(path, "/", "-"))
	}
	b.check()
}

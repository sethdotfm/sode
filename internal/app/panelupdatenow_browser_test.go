package app

import (
	"fmt"
	"testing"
	"time"
)

// Apply updates immediately comes with the save that turns it on. A staged route still holds the new copy.
func TestChromePanelUpdateNow(t *testing.T) {
	b := startBrowser(t)
	b.patience = 20 * time.Second
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	body := func(name string) string {
		return fmt.Sprintf(`{"name":%q,"rows":2,"cols":3,"cells":[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":2,"c":1,"kind":"clear"}],"settings":{"mode":"take","askInstanceName":false,"updateNow":true}}`, name, simDst, simSrc)
	}
	save := func(id, name string) {
		t.Helper()
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, body(name)); rec.Code != 200 {
			t.Fatalf("save: %d %s", rec.Code, rec.Body.String())
		}
	}
	id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Before","rows":2,"cols":3,"cells":[{"r":1,"c":1,"kind":"destination","n":%d}],"settings":{"mode":"take","askInstanceName":false}}`, simDst))
	b.open(srv.URL + "/panels/" + id)
	signInOnPad(b)
	b.waitFor("the panel", `document.querySelector('.sode-panel__cell--destination')?.textContent.includes('DSM1')`)
	b.eval(`window.banners = 0; new MutationObserver(() => (window.banners += document.getElementById('panel-update').hidden ? 0 : 1)).observe(document.getElementById('panel-update'), { attributes: true }); true`)
	title := func(s string) string {
		return fmt.Sprintf(`document.getElementById('panel-title').textContent === %q`, s)
	}
	save(id, "Second")
	b.waitFor("the new copy", title("Second"))
	if n := b.eval(`window.banners`); n != 0.0 {
		t.Errorf("the banner showed %v times before an immediate update", n)
	}

	b.eval(`document.querySelector('.sode-panel__cell--destination').click(); document.querySelector('.sode-panel__cell--source').click(); true`)
	b.waitFor("route staged", `document.querySelector('.sode-panel__cell--destination').dataset.s === 'staged'`)
	save(id, "Third")
	b.waitFor("the banner waits for the staged route", `/take or clear/.test(document.getElementById('panel-update-text').textContent) && `+title("Second"))
	b.eval(`document.querySelector('.sode-panel__cell--clear').click(); true`)
	b.waitFor("the held copy", title("Third"))
	b.check()
}

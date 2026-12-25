package app

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	imgpng "image/png"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// A panel page with the panel's own key, long or Public, draws each kind of artwork. It also draws an icon that a
// person adds while the page is open.
func TestChromePanelKeyDrawsItsArt(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.Users[0].Role = config.RoleTrusted })
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	pic := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	draw.Draw(pic, pic.Bounds(), image.NewUniform(color.NRGBA{200, 40, 40, 255}), image.Point{}, draw.Src)
	var buf bytes.Buffer
	if err := imgpng.Encode(&buf, pic); err != nil {
		t.Fatal(err)
	}
	png := buf.Bytes()
	icon := func(name string) string {
		return "lib:" + apiBody(t, apiSend(a, "POST", "/api/v1/icon-library", ana, iconUpload(name, png, "")))["id"].(string)
	}
	first, later := icon("First"), icon("Later")
	put := func(n int, d ArtDefault, img *artImage) {
		d.Kind, d.N, d.Router = artKindSource, &n, a.r().cfg.DefaultRouter().UID
		if _, err := a.artDefaults.set(d, img); err != nil {
			t.Fatal(err)
		}
	}
	put(2, ArtDefault{}, &artImage{png, "image/png"})
	put(3, ArtDefault{Art: icon("Default")}, nil)

	drawn := func(img string) string {
		return `(() => { const i = ` + img + `; return !!i && !i.hidden && i.complete && i.naturalWidth === 64 && i.src.startsWith('blob:'); })()`
	}
	open := func(id, acts, title string) {
		t.Helper()
		at := srv.URL + "/panels/" + id + "?instance=Lobby"
		if acts != "public" {
			secret, _ := mintKey(t, a, ana, id)
			at += "#key=" + strings.TrimPrefix(secret, keyPrefix)
		}
		b.open(at)
		b.waitFor(title+" opened with no sign-in", `document.getElementById('panel-title')?.textContent === '`+title+`' && document.getElementById('panels-signin').hidden`)
	}
	upload := func(id string) string {
		t.Helper()
		rec := apiSendRaw(a, "POST", "/api/v1/panels/"+id+"/artwork", ana, png)
		if rec.Code != 201 {
			t.Fatalf("artwork: %d %s", rec.Code, rec.Body)
		}
		return apiBody(t, rec)["id"].(string)
	}
	save := func(id, body string) {
		t.Helper()
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, body); rec.Code != 200 {
			t.Fatalf("save: %d %s", rec.Code, rec.Body)
		}
	}

	for _, acts := range []string{"public", "api"} {
		title := "Wall " + acts
		id := makePanel(t, a, ana, `{"name":"`+title+`","acts":"`+acts+`"}`)
		own := upload(id)
		body := func(art string) string {
			return fmt.Sprintf(`{"name":%q,"acts":%q,"rows":1,"cols":4,"cells":[
				{"r":1,"c":1,"kind":"source","n":1,"art":%q},{"r":1,"c":2,"kind":"source","n":4,"art":%q},
				{"r":1,"c":3,"kind":"source","n":2},{"r":1,"c":4,"kind":"source","n":3}]}`, title, acts, own, art)
		}
		save(id, body(first))
		open(id, acts, title)
		for i, what := range []string{"its own image", "an Icon library icon", "a Default artwork image", "a Default artwork icon"} {
			b.waitFor(title+" draws "+what, drawn(fmt.Sprintf(`document.querySelectorAll('.sode-panel__cell--source')[%d]?.querySelector('img.sode-panel__art-a')`, i)))
		}
		b.shot("panelkeyart-" + acts)
		b.eval(`window.before = document.querySelectorAll('.sode-panel__cell--source')[1].querySelector('img.sode-panel__art-a').src; true`)
		save(id, body(later))
		b.waitFor(title+" offers the change", `!document.getElementById('panel-update').hidden`)
		b.eval(`document.getElementById('panel-apply').click(); true`)
		again := `document.querySelectorAll('.sode-panel__cell--source')[1]?.querySelector('img.sode-panel__art-a')`
		b.waitFor(title+" draws the icon that a person changed to", drawn(again)+` && `+again+`.src !== window.before`)
	}

	id := makePanel(t, a, ana, `{"name":"Grid","type":"grid","acts":"public"}`)
	own := upload(id)
	save(id, gridBody(t, `{"name":"Grid","type":"grid","acts":"public",
		"sources":{"members":"all","items":{"1":{"art":"`+first+`"}}},"destinations":{"members":"all","items":{"1":{"art":"`+own+`"}}}}`))
	open(id, "public", "Grid")
	edge := func(kind string, n int) string {
		return fmt.Sprintf(`document.querySelector('.sode-gridpanel__%s[data-%s="%d"]:not([hidden]) .sode-gridpanel__art:not([hidden]) img:not([hidden])')`, kind, kind, n)
	}
	b.waitFor("the Grid draws an Icon library icon", drawn(edge("src", 1)))
	b.waitFor("the Grid draws a Default artwork image", drawn(edge("src", 2)))
	b.waitFor("the Grid draws a Default artwork icon", drawn(edge("src", 3)))
	b.waitFor("the Grid draws its own image", drawn(edge("dst", 1)))
	b.shot("panelkeyart-grid")
	b.check()
}

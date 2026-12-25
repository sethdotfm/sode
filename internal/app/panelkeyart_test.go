package app

import (
	"bytes"
	"fmt"
	"image"
	imgpng "image/png"
	"slices"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// A panel's key, long or Public, reads the artwork that its panel draws. The other callers read all of it.
func TestPanelKeyReadsTheArtOfItsPanel(t *testing.T) {
	a := panelsApp(t)
	cy := userKey(t, a, "Cy")
	png := b64(t, tinyPNG)
	icon := map[string]string{}
	for _, n := range []string{"Cell", "Second", "Edge", "Default", "Other"} {
		icon[n] = apiBody(t, apiSend(a, "POST", "/api/v1/icon-library", cy, iconUpload(n, png, "")))["id"].(string)
	}
	uid := a.r().cfg.DefaultRouter().UID
	put := func(n int, art string, img *artImage) string {
		d, err := a.artDefaults.set(ArtDefault{Kind: artKindSource, Router: uid, N: &n, Art: art}, img)
		if err != nil {
			t.Fatal(err)
		}
		return d.Art
	}
	put(1, "lib:"+icon["Default"], nil)
	// The id is a hash of the bytes, so the other image needs its own.
	put(2, "", &artImage{png, "image/png"})
	var big bytes.Buffer
	if err := imgpng.Encode(&big, image.NewGray(image.Rect(0, 0, 3, 3))); err != nil {
		t.Fatal(err)
	}
	other := put(3, "", &artImage{big.Bytes(), "image/png"})
	buttons := makePanel(t, a, cy, `{"name":"Wall","acts":"public","pages":[
		{"id":"one","cells":[{"r":1,"c":1,"kind":"source","n":1},{"r":1,"c":2,"kind":"source","n":2},{"r":1,"c":3,"kind":"info","art":"lib:`+icon["Cell"]+`"}]},
		{"id":"two","enabled":false,"cells":[{"r":1,"c":1,"kind":"clear","art":"lib:`+icon["Second"]+`"}]}]}`)
	grid := makePanel(t, a, cy, `{"name":"Grid","type":"grid","acts":"public","sources":{"members":[{"n":2}],"items":[{"n":2,"art":"lib:`+icon["Edge"]+`"}]},"destinations":{"members":[{"n":0}]}}`)
	for _, c := range []struct {
		panel    string
		icons    []string
		defaults int
	}{
		{buttons, []string{"Cell", "Default", "Second"}, 2},
		{grid, []string{"Edge"}, 1},
	} {
		long := apiTestKey(t, a, keyOwner{Kind: actorClient, Name: panelClientName(c.panel)}, "Lobby", time.Time{})
		for _, key := range []string{long, publicKeyOf(t, a, c.panel)} {
			var got []string
			for _, ic := range iconList(t, a, key) {
				got = append(got, dig(ic, "name").(string))
			}
			if slices.Sort(got); !slices.Equal(got, c.icons) {
				t.Errorf("icons %v, want %v", got, c.icons)
			}
			for n, id := range icon {
				want := 404
				if slices.Contains(c.icons, n) {
					want = 200
				}
				if rec := apiSend(a, "GET", "/api/v1/icon-library/"+id, key, ""); rec.Code != want {
					t.Errorf("icon %s: %d, want %d", n, rec.Code, want)
				}
			}
			if l := artDefaultList(t, a, key); len(l) != c.defaults {
				t.Errorf("defaults %v", l)
			}
			// What the panel read names, the key can fetch.
			for _, d := range fullPanel(t, a, key, c.panel)["artDefaults"].([]any) {
				ref, _ := parseArtRef(dig(d, "art").(string))
				at := "/api/v1/default-artwork/images/" + ref.id
				if ref.kind == artRefLib {
					at = "/api/v1/icon-library/" + ref.id
				}
				if rec := apiSend(a, "GET", at, key, ""); rec.Code != 200 {
					t.Errorf("%s: %d", at, rec.Code)
				}
			}
			wantErr(t, apiSend(a, "GET", "/api/v1/default-artwork/images/"+other, key, ""), 404, "not_found")
		}
	}
	lifeCommit(t, a, func(c *config.Config) { c.APIClients[0].Scopes = append(c.APIClients[0].Scopes, config.ScopePanels) })
	for who, key := range map[string]string{"user": cy, "client": botKey(t, a), "assistant": assistantKey(t, a, "Cy", nil)} {
		if n, d := len(iconList(t, a, key)), len(artDefaultList(t, a, key)); fmt.Sprint(n, d) != "5 3" {
			t.Errorf("%s: %d icons, %d defaults", who, n, d)
		}
	}
}

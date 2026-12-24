package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPanelRevMovesOnEveryStoredChange(t *testing.T) {
	a := panelsApp(t)
	ana, bo := userKey(t, a, "Ana"), userKey(t, a, "Bo")
	id := makePanel(t, a, ana, `{"name":"Wall","share":{"mode":"everyone"},"rev":99}`)
	rev := func(key string) float64 {
		t.Helper()
		r, _ := apiBody(t, apiDo(a, "GET", "/api/v1/panels/"+id, key, nil))["rev"].(float64)
		return r
	}
	first := rev(ana)
	if first != 1 || rev(bo) != first {
		t.Fatalf("a new panel starts at 1 and the use-only reader sees it too: %v", first)
	}
	if rev(ana) != first {
		t.Fatal("a read must not move the revision")
	}

	apiSend(a, "PUT", "/api/v1/panels/"+id, ana, `{"name":"Wall 2","share":{"mode":"everyone"},"rev":1000}`)
	second := rev(bo)
	if second != first+1 {
		t.Fatalf("a save moves rev by one and ignores the body's rev: %v then %v", first, second)
	}
	if p, _ := a.panels.Get(id); p.Extra["rev"] != nil {
		t.Fatalf("rev must not land in Extra: %v", p.Extra)
	}

	// Any store replace moves it, so a Push can use the same path as a save.
	p, _ := a.panels.Get(id)
	if _, err := a.panels.replace(p); err != nil {
		t.Fatal(err)
	}
	if rev(ana) != second+1 {
		t.Fatalf("replace did not move rev: %v", rev(ana))
	}

	c := apiBody(t, apiSend(a, "POST", "/api/v1/panels/"+id+"/copy", bo, ``))
	if r, _ := c["rev"].(float64); r < 1 || r > 2 { // it is possible that artwork copies add one
		t.Fatalf("copy rev %v", c["rev"])
	}
}

func TestPanelRevSurvivesReload(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall"}`)
	apiSend(a, "PUT", "/api/v1/panels/"+id, ana, `{"name":"Wall 2"}`)
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(a.cfgPath), "panels", id+".yaml"))
	if err != nil || !strings.Contains(string(raw), "rev: 2") {
		t.Fatalf("file: %v %s", err, raw)
	}
	if got, ok := loadPanels(a.cfgPath).Get(id); !ok || got.Rev != 2 {
		t.Fatalf("reload %+v", got)
	}
}

// Artwork and the owner are not part of what an open page draws or an editor sends, so they leave Rev as it is.
// A name in Share is in the editor's copy, so it moves Rev.
func TestPanelRevHoldsForArtworkAndOwner(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall","share":{"mode":"named","users":["Bo"]}}`)
	want := 1
	is := func(what string) {
		t.Helper()
		p, _ := a.panels.Get(id)
		if p.Rev != want {
			t.Errorf("%s: rev %d, want %d", what, p.Rev, want)
		}
		if disk, ok := loadPanels(a.cfgPath).Get(id); !ok || disk.Rev != p.Rev || len(disk.Art) != len(p.Art) || disk.Owner != p.Owner {
			t.Errorf("%s: the file has %+v", what, disk)
		}
	}
	made := apiBody(t, apiSendRaw(a, "POST", "/api/v1/panels/"+id+"/artwork", ana, b64(t, tinyPNG)))
	art, _ := made["id"].(string)
	if art == "" {
		t.Fatalf("upload: %v", made)
	}
	is("an artwork upload")
	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+id+"/artwork/"+art, ana, ""); rec.Code != 204 {
		t.Fatalf("delete: %d", rec.Code)
	}
	is("an artwork delete")
	if n, err := a.panels.moveOwners(map[string]string{idOf(a, "Ana"): idOf(a, "Bo")}); n != 1 || err != nil {
		t.Fatalf("moveOwners: %d %v", n, err)
	}
	is("a new owner")
	if n, err := a.panels.followUsers(map[string]string{"bo": "Bob"}, nil); n != 1 || err != nil {
		t.Fatalf("followUsers: %d %v", n, err)
	}
	want++
	is("a renamed user in Share")
}

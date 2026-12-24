package app

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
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

	apiSend(a, "PUT", "/api/v1/panels/"+id, ana, `{"name":"Wall 2","share":{"mode":"everyone"}}`)
	second := rev(bo)
	if second != first+1 {
		t.Fatalf("a save moves rev by one: %v then %v", first, second)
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

// A save that sends the rev it read is refused when the panel changed since, so it cannot undo the other change.
func TestPanelStaleRevIsRefused(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	id := makePanel(t, a, ana, `{"name":"Wall","acts":"api"}`)
	first := mustPanel(t, a, id).Rev // making the client can move it
	old := strconv.Itoa(first)
	put := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		return apiSend(a, "PUT", "/api/v1/panels/"+id, ana, body)
	}
	is := func(name string, rev int) {
		t.Helper()
		if p, _ := a.panels.Get(id); p.Name != name || p.Rev != rev {
			t.Fatalf("stored %q rev %d, want %q rev %d", p.Name, p.Rev, name, rev)
		}
	}
	if rec := put(`{"name":"Ana's","acts":"api","rev":` + old + `}`); rec.Code != 200 {
		t.Fatalf("the rev as read: %d %s", rec.Code, rec.Body)
	}
	is("Ana's", first+1)
	for _, rev := range []string{old, "1000", "-1"} {
		wantErr(t, put(`{"name":"Old copy","acts":"api","rev":`+rev+`}`), 409, "conflict")
	}
	is("Ana's", first+1)

	// The first answer was lost and the client sends the same body again: it is stored, so it is no conflict.
	if rec := put(`{"name":"Ana's","acts":"api","rev":` + old + `}`); rec.Code != 200 || apiBody(t, rec)["rev"] != float64(first+1) {
		t.Fatalf("the same save again: %d %s", rec.Code, rec.Body)
	}
	is("Ana's", first+1)
	// With other Rights it is a new change, so the old rev is refused and the Rights stay.
	was, _ := clientOfPanel(a.r().cfg, mustPanel(t, a, id))
	wantErr(t, put(`{"name":"Ana's","acts":"api","rev":`+old+`,"clientRights":{"sources":[{"n":1}],"dsts":[{"n":1}]}}`), 409, "conflict")
	if now, _ := clientOfPanel(a.r().cfg, mustPanel(t, a, id)); !reflect.DeepEqual(now.Rights, was.Rights) {
		t.Errorf("a refused save changed the client's Rights: %+v", now.Rights)
	}

	if rec := put(`{"name":"No rev","acts":"api"}`); rec.Code != 200 {
		t.Fatalf("no rev: %d %s", rec.Code, rec.Body)
	}
	is("No rev", first+2)
	if rec := put(`{"name":"Zero","acts":"api","rev":0}`); rec.Code != 200 {
		t.Fatalf("rev 0: %d %s", rec.Code, rec.Body)
	}
	is("Zero", first+3)
}

// Each answer that carries a panel has the rev that is stored. With an older one, the caller's next save is refused as
// a change of somebody else.
func TestPanelAnswersCarryTheStoredRev(t *testing.T) {
	a := panelsApp(t)
	a.r().cfg.PublicPanels = true
	ana := userKey(t, a, "Ana")
	check := func(what string, rec *httptest.ResponseRecorder) string {
		t.Helper()
		p := apiBody(t, rec)
		id, _ := p["id"].(string)
		if stored := mustPanel(t, a, id).Rev; rec.Code/100 != 2 || p["rev"] != float64(stored) {
			t.Errorf("%s: %d with rev %v, stored is %d", what, rec.Code, p["rev"], stored)
		}
		return id
	}
	for _, acts := range []string{"session", "api", "both", "public"} {
		id := check("make "+acts, apiSend(a, "POST", "/api/v1/panels", ana, `{"name":"`+acts+`","acts":"`+acts+`"}`))
		check("copy "+acts, apiSend(a, "POST", "/api/v1/panels/"+id+"/copy", ana, `{}`))
		// The rev of the answer is good for a save, also one that changes the client.
		for _, next := range []string{"api", "session", "both"} {
			rev := strconv.Itoa(mustPanel(t, a, id).Rev)
			check(acts+" to "+next, apiSend(a, "PUT", "/api/v1/panels/"+id, ana, `{"name":"`+acts+`","acts":"`+next+`","rev":`+rev+`}`))
		}
	}
	src := makePanel(t, a, ana, `{"name":"Src"}`)
	dst := makePanel(t, a, ana, `{"name":"Dst","acts":"api"}`)
	if code, _ := pushTo(a, ana, src, dst); code != 200 {
		t.Fatalf("push: %d", code)
	}
	cp := checkpointsOf(t, a, ana, dst)[0]["id"].(string)
	check("restore", apiSend(a, "POST", "/api/v1/panels/"+dst+"/checkpoints/"+cp+"/restore", ana, ``))
}

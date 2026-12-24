package app

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// noKeyWrites makes each write of the key files fail, as on a full disk, until the result is called.
func noKeyWrites(a *App) (restore func()) {
	path := a.keys.path
	a.keys.path = filepath.Join(filepath.Dir(path), "missing", "keys.json")
	return func() { a.keys.path = path }
}

func TestRevokeSaysWhenItIsNotSaved(t *testing.T) {
	a := panelsApp(t)
	c, _ := signedIn(t, a, "10.0.0.1", "1234")
	key := userKey(t, a, "Ana")
	k, _, _ := a.keys.find(key, time.Now())
	restore := noKeyWrites(a)

	got, err := a.RevokeOwnKey(c, k.ID)
	if err == nil || !strings.Contains(err.Error(), "restart") || got.ID != k.ID {
		t.Fatalf("revoke: %+v, %v", got, err)
	}
	if _, _, ok := a.keys.find(key, time.Now()); ok {
		t.Error("the key works after the revoke")
	}
	if _, err := a.RevokeOwnKey(c, k.ID); err == nil || !strings.Contains(err.Error(), "restart") {
		t.Errorf("a second revoke: %v", err)
	}

	restore()
	a.expireKeys(time.Now()) // too early: a retry waits
	a.keys.mu.Lock()
	a.keys.lastW = time.Now().Add(-keyRetryEvery)
	a.keys.mu.Unlock()
	a.expireKeys(time.Now())
	again := loadKeys(a.cfgPath)
	if _, _, ok := again.find(key, time.Now()); ok {
		t.Error("the key works again after a restart")
	}
	if _, ended := again.endedAs(key); !ended {
		t.Error("the ended key is forgotten after a restart")
	}
}

func TestPanelKeyRevokeSaysWhenItIsNotSaved(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, apiPanel+`}`)
	path := "/api/v1/panels/" + id + "/key"
	made := apiBody(t, apiSend(a, "POST", path, cy, `{"instance":"Lobby"}`))
	key := made["key"].(string)
	restore := noKeyWrites(a)

	if rec := apiSend(a, "POST", path, cy, `{"instance":"Lobby"}`); rec.Code != http.StatusInternalServerError || strings.Contains(rec.Body.String(), keyPrefix) {
		t.Fatalf("rotate: %d %s", rec.Code, rec.Body)
	}
	if _, _, ok := a.keys.find(key, time.Now()); ok {
		t.Error("the old key works after the rotate")
	}
	if o := (keyOwner{Kind: actorClient, Name: panelClientName(id)}); len(a.keys.instanceKeys(o)) != 0 {
		t.Error("a key that nobody has is kept")
	}
	wantErr(t, apiSend(a, "DELETE", path+"?instance=Lobby", cy, ""), http.StatusInternalServerError, "internal")
	restore()
	if rec := apiSend(a, "DELETE", path+"?instance=Lobby", cy, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("revoke: %d %s", rec.Code, rec.Body)
	}
	if _, _, ok := loadKeys(a.cfgPath).find(key, time.Now()); ok {
		t.Error("the key works again after a restart")
	}
}

// Sode writes the ended keys first, so a key in that file stays ended although keys.json still has it.
func TestEndedKeyStaysEndedAfterARestart(t *testing.T) {
	a := panelsApp(t)
	key := userKey(t, a, "Ana")
	k, _, _ := a.keys.find(key, time.Now())
	old := loadKeys(a.cfgPath)
	a.keys.revoke(k.ID)
	old.mu.Lock()
	old.dirty = true
	old.mu.Unlock()
	old.flush() // keys.json with the key again
	if _, _, ok := loadKeys(a.cfgPath).find(key, time.Now()); ok {
		t.Error("the key works again")
	}
}

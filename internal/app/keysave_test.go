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
	a.keys.mu.Lock()
	if n := len(a.keys.endedAt); n != 1 {
		t.Errorf("%d ended keys, want only the old one", n)
	}
	a.keys.mu.Unlock()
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

// A sign-out that could not be saved is saved later, so the session stays ended after a restart.
func TestEndedSessionIsSavedAgain(t *testing.T) {
	a := panelsApp(t)
	c, _ := signedIn(t, a, "10.0.0.1", "1234")
	tok := a.issueSessionTab(c, true)
	cfg := a.r().cfg
	if _, ok := loadTokens(a.cfgPath).user(tok, cfg); !ok {
		t.Fatal("the session is not saved")
	}
	path := a.tokens.path
	a.tokens.path = filepath.Join(filepath.Dir(path), "missing", "tokens.json")
	a.tokens.forget(tok)
	a.tokens.path = path
	a.expireKeys(time.Now()) // too early: a retry waits
	if _, ok := loadTokens(a.cfgPath).user(tok, cfg); !ok {
		t.Fatal("the write did not fail")
	}
	a.tokens.mu.Lock()
	a.tokens.failed = time.Now().Add(-keyRetryEvery)
	a.tokens.mu.Unlock()
	a.expireKeys(time.Now())
	if _, ok := loadTokens(a.cfgPath).user(tok, cfg); ok {
		t.Error("the session is back after a restart")
	}
}

func TestUsedSetupLinkIsSavedAgain(t *testing.T) {
	a := panelsApp(t)
	o := keyOwner{Kind: actorClient, Name: "PanelsBot"}
	m, err := a.keys.replaceInstance(o, "Lobby", true, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	restore := noKeyWrites(a)
	if _, ok := a.keys.takeSetup(o, m.token, time.Now()); !ok {
		t.Fatal("the link does not work")
	}
	restore()
	a.keys.mu.Lock()
	a.keys.lastW = time.Now().Add(-keyRetryEvery)
	a.keys.mu.Unlock()
	a.expireKeys(time.Now())
	if _, ok := loadKeys(a.cfgPath).takeSetup(o, m.token, time.Now()); ok {
		t.Error("the used link works again after a restart")
	}
}

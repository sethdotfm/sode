package app

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// noKeyWrites makes each write of the key files fail, also of the marks, until the result is called.
func noKeyWrites(a *App) (restore func()) {
	path, marks := noKeyRoom(a), a.keys.marks.path
	a.keys.marks.path = filepath.Join(filepath.Dir(marks), "missing", "marks")
	return func() { path(); a.keys.marks.path = marks }
}

// noKeyRoom makes each write of a new file fail, as on a full disk. A mark goes over old bytes, so it works.
func noKeyRoom(a *App) (restore func()) {
	path := a.keys.path
	a.keys.path = filepath.Join(filepath.Dir(path), "missing", "keys.json")
	return func() { a.keys.path = path }
}

func noTokenRoom(a *App) (restore func()) {
	path := a.tokens.path
	a.tokens.path = filepath.Join(filepath.Dir(path), "missing", "tokens.json")
	return func() { a.tokens.path = path }
}

func noTokenWrites(a *App) (restore func()) {
	path, marks := noTokenRoom(a), a.tokens.marks.path
	a.tokens.marks.path = filepath.Join(filepath.Dir(marks), "missing", "marks")
	return func() { path(); a.tokens.marks.path = marks }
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
	restore := noTokenWrites(a)
	if err := a.tokens.forget(tok); err == nil || !strings.Contains(err.Error(), "restart") {
		t.Errorf("forget: %v", err)
	}
	restore()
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

func TestSetupLinkIsSpentOnlyWhenThatIsSaved(t *testing.T) {
	a := panelsApp(t)
	o := keyOwner{Kind: actorClient, Name: "PanelsBot"}
	m, err := a.keys.replaceInstance(o, "Lobby", true, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	restore := noKeyWrites(a)
	if _, ok, err := a.keys.takeSetup(o, m.token, time.Now()); ok || err == nil {
		t.Fatalf("no write works: %v, %v", ok, err)
	}
	restore()
	restore = noKeyRoom(a)
	if name, ok, err := a.keys.takeSetup(o, m.token, time.Now()); name != "Lobby" || !ok || err != nil {
		t.Fatalf("the link does not work: %v, %v", ok, err)
	}
	restore()
	if _, ok, _ := loadKeys(a.cfgPath).takeSetup(o, m.token, time.Now()); ok {
		t.Error("the used link works again after a restart")
	}
}

func TestEndsStayWhenTheDiskIsFull(t *testing.T) {
	a := panelsApp(t)
	c, _ := signedIn(t, a, "10.0.0.1", "1234")
	tok := a.issueSessionTab(c, true)
	first, second := userKey(t, a, "Ana"), userKey(t, a, "Ana")
	id := func(key string) string { k, _, _ := a.keys.find(key, time.Now()); return k.ID }
	keyRoom, tokenRoom := noKeyRoom(a), noTokenRoom(a)
	for _, key := range []string{first, second} {
		if _, err := a.RevokeOwnKey(c, id(key)); err != nil {
			t.Fatalf("revoke: %v", err)
		}
	}
	if err := a.SignOut(c); err != nil {
		t.Fatalf("sign out: %v", err)
	}
	keyRoom()
	tokenRoom()
	// Two starts: the first one reads the marks, and its files are still as they were.
	for range 2 {
		keys, toks := loadKeys(a.cfgPath), loadTokens(a.cfgPath)
		for _, key := range []string{first, second} {
			if _, _, ok := keys.find(key, time.Now()); ok {
				t.Error("an ended key works after a restart")
			}
			if _, ended := keys.endedAs(key); !ended {
				t.Error("an ended key reads as unknown after a restart")
			}
		}
		if _, ok := toks.user(tok, a.r().cfg); ok {
			t.Error("an ended session works after a restart")
		}
	}
	keys, toks := loadKeys(a.cfgPath), loadTokens(a.cfgPath)
	keys.flush()
	toks.retry()
	for _, f := range []string{keys.path, toks.path} {
		if b, _ := os.ReadFile(f); strings.Contains(string(b), keyHash(first)) || strings.Contains(string(b), tokenKey(tok)) {
			t.Errorf("%s still has an ended secret", filepath.Base(f))
		}
	}
	if keys.marks.owed[0] != "" || toks.marks.owed[0] != "" {
		t.Error("a saved end keeps its mark")
	}
}

func TestPanelKeyRotateOnAFullDisk(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, apiPanel+`}`)
	path := "/api/v1/panels/" + id + "/key"
	key := apiBody(t, apiSend(a, "POST", path, cy, `{"instance":"Lobby"}`))["key"].(string)
	defer noKeyRoom(a)()
	if rec := apiSend(a, "POST", path, cy, `{"instance":"Lobby"}`); rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "ended for good") {
		t.Fatalf("rotate: %d %s", rec.Code, rec.Body)
	}
	if _, _, ok := loadKeys(a.cfgPath).find(key, time.Now()); ok {
		t.Error("the old key works after a restart")
	}
	if rec := apiSend(a, "DELETE", path+"?instance=Lobby", cy, ""); rec.Code != http.StatusNoContent {
		t.Errorf("revoke: %d %s", rec.Code, rec.Body)
	}
}

func TestEndMarks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.marks")
	var d damagedFiles
	m, _ := loadEndMarks(path, &d)
	if m.add([]string{keyHash("early")}) == nil {
		t.Error("a mark with no file")
	}
	m.make()
	var all []string
	for i := range endMarkMax {
		all = append(all, keyHash(fmt.Sprint(i)))
	}
	if err := m.add(all[:3]); err != nil {
		t.Fatal(err)
	}
	if err := m.add(all); err != nil {
		t.Fatal(err)
	}
	if m.add([]string{keyHash("one more")}) == nil {
		t.Error("a mark past the end of the file")
	}
	again, has := loadEndMarks(path, &d)
	if len(has) != endMarkMax || !has[all[0]] || !has[all[endMarkMax-1]] {
		t.Fatalf("%d marks", len(has))
	}
	again.keep(map[string]bool{all[0]: true})
	if err := again.add([]string{keyHash("next")}); err != nil {
		t.Fatal(err)
	}
	if _, has = loadEndMarks(path, &d); !has[all[0]] || !has[keyHash("next")] {
		t.Error("a mark that is owed is gone")
	}
	// A file that was cut gets its size again and keeps its marks.
	if err := os.Truncate(path, 3*endMarkLen+10); err != nil {
		t.Fatal(err)
	}
	cut, has := loadEndMarks(path, &d)
	cut.make()
	if fi, _ := os.Stat(path); len(has) != 3 || fi.Size() != endMarkMax*endMarkLen || fi.Mode().Perm() != 0o600 {
		t.Errorf("%d marks after a cut, %v", len(has), fi)
	}
	if _, has = loadEndMarks(path, &d); len(has) != 3 || d.stop != nil {
		t.Errorf("%d marks after the repair, %v", len(has), d.stop)
	}
}

func TestLockStaysWhenTheDiskIsFull(t *testing.T) {
	a := panelsApp(t)
	c, _ := signedIn(t, a, "10.0.0.1", "1234")
	tok := a.issueSessionTab(c, true)
	locked := func(when string, want bool) {
		t.Helper()
		s := loadTokens(a.cfgPath)
		if _, ok := s.user(tok, a.r().cfg); !ok || s.locked(tok) != want {
			t.Errorf("%s: known %v, locked %v, want %v", when, ok, s.locked(tok), want)
		}
	}
	locked("signed in", false)
	restore := noTokenRoom(a)
	a.setHeld(c, true)
	locked("locked with no room", true)
	locked("a second start", true)
	restore()
	a.tokens.save()
	locked("locked and saved", true)
	a.setHeld(c, false)
	locked("open and saved", false)
	// The Lock of the browser stays on when only its end is not saved.
	a.setHeld(c, true)
	restore = noTokenRoom(a)
	a.setHeld(c, false)
	locked("open with no room", true)
	restore()
	a.tokens.save()
	locked("the end saved again", false)
	// A start that reads a mark writes the file, and then the mark is gone.
	restore = noTokenRoom(a)
	a.setHeld(c, true)
	restore()
	s := loadTokens(a.cfgPath)
	s.retry()
	s.setLocked(tok, false)
	s.save()
	locked("open after a start that read the mark", false)
}

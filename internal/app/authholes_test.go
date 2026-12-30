package app

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

func pinHashesIn(t *testing.T, zipBody []byte) int {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(zipBody), int64(len(zipBody)))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		n += strings.Count(string(b), "pbkdf2-sha256$")
	}
	return n
}

// A browser left signed in as an Administrator does not hand out PIN hashes, which can be attacked offline.
func TestExportWithPinsNeedsPinRecheck(t *testing.T) {
	a := userApp(t, false)
	p := dialPeer(t, a)
	p.signIn("Ada", "2468")
	tok, _ := p.ask("exportSession", 2, nil)["token"].(string)
	if tok == "" {
		t.Fatal("no export token")
	}
	withPins := map[string]any{"categories": []string{"users"}, "includePins": true}
	if rec := postExport(t, a, tok, withPins); rec.Code != 403 || !strings.Contains(rec.Body.String(), `"recheck"`) {
		t.Fatalf("PINs with no recheck: %d %s", rec.Code, rec.Body)
	}
	if rec := postExport(t, a, tok, map[string]any{"categories": []string{"users"}}); rec.Code != 200 || pinHashesIn(t, rec.Body.Bytes()) != 0 {
		t.Fatalf("no PINs: %d", rec.Code)
	}
	if r := p.recheck("2468"); r["ok"] != true {
		t.Fatalf("recheck: %v", r)
	}
	rec := postExport(t, a, tok, withPins)
	if rec.Code != 200 || pinHashesIn(t, rec.Body.Bytes()) == 0 {
		t.Fatalf("PINs after the recheck: %d", rec.Code)
	}
}

// v1upgradedApp: a v1 install with users and a main lock, after the v1 move. It comes up with setup pending.
func v1upgradedApp(t *testing.T, code string) *App {
	t.Helper()
	dir := settledTempDir(t)
	path := filepath.Join(dir, "config.yaml")
	hash, err := config.HashPin("2468")
	if err != nil {
		t.Fatal(err)
	}
	v1 := "router: 10.0.0.1:8910\nlocks:\n  main: true\nusers:\n  - name: Ada\n    pin: " + hash + "\n    len: 4\n    admin: true\n"
	if err := os.WriteFile(path, []byte(v1), 0o600); err != nil {
		t.Fatal(err)
	}
	if dst, err := MoveV1Files(path); err != nil || dst == "" {
		t.Fatalf("v1 move: %q %v", dst, err)
	}
	cfg, exists, err := config.Load(path)
	if err != nil || exists {
		t.Fatalf("load after the move: exists %v, %v", exists, err)
	}
	hist, _ := logstore.OpenHistory("")
	a, err := New(cfg, path, hist, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	a.SetSetupCode(code)
	shortTimers(a)
	return a
}

func finishSetup(p *wsPeer, id int, name string) map[string]any {
	ans := wizardAnswers()
	ans["name"], ans["pin"], ans["preset"] = name, "0000", "open"
	return p.ask("setupFinish", id, map[string]any{"setup": ans})
}

// With no setup code, setup stays open to the first browser (owner's decision).
func TestSetupWithoutCodeStaysOpen(t *testing.T) {
	a := v1upgradedApp(t, "")
	p := dialPeer(t, a)
	if r := p.ask("setupClaim", 1, nil); r["ok"] != true {
		t.Fatalf("claim: %v", r)
	}
	if r := finishSetup(p, 2, "Mallory"); r["ok"] != true {
		t.Fatalf("finish: %v", r)
	}
}

// With a setup code, no browser claims, takes control, finishes or gets the restore key without it.
func TestSetupCodeKeepsStrangersOut(t *testing.T) {
	a := v1upgradedApp(t, "orange-17")
	if h := string(a.hello(helloPage{})); !strings.Contains(h, `"code":true`) || strings.Contains(h, "orange-17") {
		t.Fatalf("hello: %s", h)
	}
	stranger := dialPeer(t, a)
	for i, m := range []map[string]any{nil, {"take": true}, {"take": true, "code": "guess"}} {
		if r := stranger.ask("setupClaim", 1+i, m); r["ok"] == true || r["code"] != true {
			t.Fatalf("claim %v with no right code: %v", m, r)
		}
	}
	if r := stranger.ask("setupRouter", 5, map[string]any{"router": "10.9.9.9:1"}); r["ok"] == true {
		t.Fatal("setupRouter with no code")
	}
	stranger.send(map[string]any{"t": "setupRestoreKey", "id": 6})
	if r := stranger.until("setupRestoreKeyResult"); r["ok"] == true || r["key"] != nil {
		t.Fatalf("restore key with no code: %v", r)
	}
	if r := finishSetup(stranger, 7, "Mallory"); r["ok"] == true {
		t.Fatal("a stranger finished setup with no code")
	}

	owner := dialPeer(t, a)
	if r := owner.ask("setupClaim", 1, map[string]any{"code": "orange-17"}); r["ok"] != true {
		t.Fatalf("claim with the code: %v", r)
	}
	if r := stranger.ask("setupClaim", 8, map[string]any{"take": true}); r["ok"] == true {
		t.Fatal("a stranger took control with no code")
	}
	owner.send(map[string]any{"t": "setupRestoreKey", "id": 2})
	if r := owner.until("setupRestoreKeyResult"); r["ok"] != true {
		t.Fatalf("restore key with the code: %v", r)
	}
	if r := finishSetup(owner, 3, "Ada"); r["ok"] != true {
		t.Fatalf("finish with the code: %v", r)
	}
	if u, ok := a.r().cfg.FindUserByName("Ada"); !ok || u.Role != config.RoleAdministrator {
		t.Fatalf("Ada: %+v", u)
	}
}

// A keyless take needs no preflight as a text/plain form post, so another site could make one through a browser
// that reaches Sode. A call with no key must be JSON and not cross-site; apps and same-site pages still pass.
func TestKeylessCallRefusesCrossSitePost(t *testing.T) {
	a, _ := apiTestApp(t, func(c *config.Config) {
		c.API.GuestEnabled = true
		c.GuestAPIScopes = []string{config.ScopeNames, config.ScopeTake}
	})
	body := `{"routes":[{"src":1,"dst":2,"levels":[1]}]}`
	for _, h := range []map[string]string{
		{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site", "Content-Type": "text/plain;charset=UTF-8"},
		{"Origin": "https://evil.example", "Content-Type": "application/json"},
		{"Sec-Fetch-Site": "cross-site", "Content-Type": "application/json"},
		{"Content-Type": "text/plain"},
		{"Content-Type": ""},
	} {
		if rec := apiPost(a, "/api/v1/takes", "", body, h); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), `"cross_site"`) {
			t.Fatalf("%v: %d %s", h, rec.Code, rec.Body)
		}
	}
	for _, h := range []map[string]string{
		{"Content-Type": "application/json"},
		{"Content-Type": "application/json; charset=utf-8", "Origin": "http://example.com", "Sec-Fetch-Site": "same-origin"},
	} {
		if rec := apiPost(a, "/api/v1/takes", "", body, h); rec.Code != http.StatusOK {
			t.Fatalf("%v: %d %s", h, rec.Code, rec.Body)
		}
	}
}

// Wrong PINs from a stranger do not keep the user out. The wait is per address and name, the name pool waits only
// after many more tries, and the user's own Lock has its own pool.
func TestStrangerCannotLockAUserOut(t *testing.T) {
	a := userApp(t, true)
	for range pinFreeTries + 2 {
		if err := a.UserUnlockAs(&client{ip: "10.0.0.66"}, "Ada", "0000"); err == nil {
			t.Fatal("wrong PIN accepted")
		}
	}
	if err := a.UserUnlockAs(&client{ip: "10.0.0.66"}, "Ada", "2468"); !waits(err) {
		t.Fatalf("the stranger's address does not wait: %v", err)
	}
	ada := &client{ip: "10.0.0.7", send: make(chan []byte, 4096)}
	register(a, ada)
	if err := a.UserUnlockAs(ada, "Ada", "2468"); err != nil {
		t.Fatalf("Ada's right PIN from her own browser: %v", err)
	}

	a.UserLock(ada)
	for i := range pinFreeTries + nameExtraTries + 2 {
		a.UserUnlockAs(&client{ip: fmt.Sprintf("10.1.0.%d", i)}, "Ada", "0000")
	}
	if err := a.UserUnlockAs(&client{ip: "10.2.0.1"}, "Ada", "2468"); !waits(err) {
		t.Fatalf("no outer limit on the name after tries from many addresses: %v", err)
	}
	if err := a.UserUnlockAs(ada, "", "2468"); err != nil {
		t.Fatalf("Ada's own Lock: %v", err)
	}
}

// The log lock is on. A user without a PIN gets a tab token on the main page, whose lock is off. That token does not
// download the log, since HTTP routes judge a token as a socket of their page.
func TestLogLockHoldsAgainstNoPinToken(t *testing.T) {
	a := userApp(t, false)
	lifeCommit(t, a, func(cfg *config.Config) {
		cfg.Users = append(cfg.Users, config.User{ID: config.NewUserID(), Name: "Cy", Role: config.RoleStandard})
		cfg.Locks.Log = true
	})
	req := map[string]any{"parts": []string{"log"}, "for": "full"}
	if rec := logDownload(t, a, "", req); rec.Code != 401 {
		t.Fatalf("no token: %d, want 401 under the log lock", rec.Code)
	}
	p := dialPeer(t, a)
	p.send(map[string]any{"t": "userSignIn", "user": "Cy", "pin": "", "tab": true, "id": 1})
	tok, _ := p.until("userSignInResult")["token"].(string)
	if tok == "" {
		t.Fatal("no tab token for Cy")
	}
	if rec := logDownload(t, a, tok, req); rec.Code != 401 {
		t.Fatalf("Cy's token under the log lock: %d", rec.Code)
	}
}

// Hi takes some tab tokens only under their Lock: a user who is not Persistent, under a PIN lock. Such a token works
// over HTTP only while its page is open. Before, the export token of such a user worked for 48 hours after the page closed.
func TestHeldOnlyTokenEndsWithItsPage(t *testing.T) {
	a := userApp(t, true)
	p := dialPeer(t, a)
	p.signIn("Ada", "2468")
	tok, _ := p.ask("exportSession", 2, nil)["token"].(string)
	if tok == "" {
		t.Fatal("no export token")
	}
	users := map[string]any{"categories": []string{"users"}}
	if rec := postExport(t, a, tok, users); rec.Code != 200 {
		t.Fatalf("export with the page open: %d %s", rec.Code, rec.Body)
	}
	p.ws.CloseNow()
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		a.mu.Lock()
		n := len(a.clients)
		a.mu.Unlock()
		if n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the page did not close")
		}
	}
	if rec := postExport(t, a, tok, users); rec.Code != 401 {
		t.Fatalf("export after the page closed: %d %s", rec.Code, rec.Body)
	}
}

// A user without a PIN holds no lasting keys, so their session key makes no panel client and no key for one. Any
// browser can make that sign-in with an empty PIN.
func TestNoPinUserGetsNoLastingPanelKey(t *testing.T) {
	a, _ := noPinApp(t)
	c, _ := signInNoPin(t, a, "10.0.0.5", "Cy")
	ses, _, err := a.SessionKey(c, "")
	if err != nil {
		t.Fatal(err)
	}
	if rec := apiPost(a, "/api/v1/panels", ses, apiPanel+`}`, nil); rec.Code != 403 || !strings.Contains(rec.Body.String(), "pin_required") {
		t.Fatalf("a panel client made by a user without a PIN: %d %s", rec.Code, rec.Body)
	}
	// A panel an Administrator gave Cy: Cy still makes no key for it.
	ada := userKey(t, a, "Ada")
	id := makePanel(t, a, ada, apiPanel+`}`)
	p, _ := a.panels.Get(id)
	p.Owner = idOf(a, "Cy")
	if _, err := a.panels.replace(p); err != nil {
		t.Fatal(err)
	}
	if rec := apiPost(a, "/api/v1/panels/"+id+"/key", ses, `{"instance":"mine"}`, nil); rec.Code != 403 || !strings.Contains(rec.Body.String(), "pin_required") {
		t.Fatalf("a key made by a user without a PIN: %d %s", rec.Code, rec.Body)
	}
}

// A session key is the proof of a signed-in page, which can be left open. A panel key or setup link outlives that
// page, so a session key makes one only after a PIN recheck.
func TestSessionKeyNeedsRecheckForPanelKey(t *testing.T) {
	a, _ := clientApp(t)
	c, _ := signedIn(t, a, "10.0.0.5", "4321")
	a.mu.Lock()
	c.u.recheck = recheck{} // signedIn grants one
	a.mu.Unlock()
	ses, _, err := a.SessionKey(c, "")
	if err != nil {
		t.Fatal(err)
	}
	id := makePanel(t, a, ses, apiPanel+`}`)
	for _, body := range []string{`{"instance":"Lobby"}`, `{"instance":"Lobby","setup":true}`} {
		if rec := apiPost(a, "/api/v1/panels/"+id+"/key", ses, body, nil); rec.Code != 403 || !strings.Contains(rec.Body.String(), `"recheck"`) {
			t.Fatalf("%s with no recheck: %d %s", body, rec.Code, rec.Body)
		}
	}
	grantRecheck(a, c)
	if rec := apiPost(a, "/api/v1/panels/"+id+"/key", ses, `{"instance":"Lobby"}`, nil); rec.Code != 201 {
		t.Fatalf("after the recheck: %d %s", rec.Code, rec.Body)
	}
	if rec := apiPost(a, "/api/v1/panels/"+id+"/key", userKey(t, a, "Cy"), `{"instance":"Hall"}`, nil); rec.Code != 201 {
		t.Fatalf("a lasting user key needs no recheck: %d %s", rec.Code, rec.Body)
	}
}

// Only an Assign lets a session key make a lasting key with no PIN recheck. That key goes only down the stream of an
// open instance. Making a key or a setup link by hand still asks, on the same page.
func TestAssignFromASessionNeedsNoRecheck(t *testing.T) {
	a, _ := clientApp(t)
	c, _ := signedIn(t, a, "10.0.0.5", "4321")
	a.mu.Lock()
	c.u.recheck = recheck{} // signedIn grants one
	a.mu.Unlock()
	ses, _, err := a.SessionKey(c, "")
	if err != nil {
		t.Fatal(err)
	}
	from := makePanel(t, a, ses, `{"name":"Studio A"}`)
	to := makePanel(t, a, ses, assignTarget)
	lobby := assignHold(t, a, from, userKey(t, a, "Cy"), "Lobby")

	rec := apiPost(a, "/api/v1/panels/"+to+"/assign", ses, assignBody(from, "Lobby", ""), nil)
	if rec.Code != 200 {
		t.Fatalf("assign with no recheck: %d %s", rec.Code, rec.Body)
	}
	key, _ := assignLineOf(t, lobby)["key"].(string)
	if !strings.HasPrefix(key, "sode_") {
		t.Fatalf("the instance got no key: %q", key)
	}
	if strings.Contains(rec.Body.String(), "sode_") {
		t.Fatalf("the caller got the key: %s", rec.Body)
	}
	for _, body := range []string{`{"instance":"Hall"}`, `{"instance":"Hall","setup":true}`} {
		wantErr(t, apiPost(a, "/api/v1/panels/"+to+"/key", ses, body, nil), 403, "recheck")
	}
}

// An Assign asks no PIN, but it keeps every other rule of a lasting key. A refused one makes no key and sends no line.
func TestAssignKeepsTheOtherRulesOfALastingKey(t *testing.T) {
	a, _ := clientApp(t)
	ada, cy := userKey(t, a, "Ada"), userKey(t, a, "Cy")
	from := makePanel(t, a, ada, `{"name":"Studio A","share":{"mode":"everyone"}}`)
	wide := makePanel(t, a, ada, apiPanel+`,"share":{"mode":"everyone"}}`)
	narrow := makePanel(t, a, ada, apiPanel+`,"share":{"mode":"everyone"},"clientRights":{"sources":[{"n":1}],"dsts":[{"n":2}]}}`)
	lobby := assignHold(t, a, from, cy, "Lobby")
	c, _ := signedIn(t, a, "10.0.0.5", "4321") // with a PIN recheck, which does not help
	ses, _, err := a.SessionKey(c, "")
	if err != nil {
		t.Fatal(err)
	}
	refused := func(what, to, key, code string) {
		t.Helper()
		keys := len(a.keys.list())
		wantErr(t, apiPost(a, "/api/v1/panels/"+to+"/assign", key, assignBody(from, "Lobby", ""), nil), 403, code)
		if n := len(a.keys.list()); n != keys {
			t.Fatalf("%s: keys %d -> %d", what, keys, n)
		}
	}
	refused("wider Rights, a user key", wide, cy, "administrator_only")
	refused("wider Rights, a session key", wide, ses, "administrator_only")
	refused("a key without the take scope", narrow, assistantKey(t, a, "Cy", nil), "scope")

	// Guests act as Trusted here, so a user without a PIN gets as far as the PIN rule.
	lifeCommit(t, a, func(cfg *config.Config) {
		cfg.GuestRole = config.RoleTrusted
		cfg.Users = slices.Clone(cfg.Users)
		i := slices.IndexFunc(cfg.Users, func(u config.User) bool { return u.Name == "Cy" })
		cfg.Users[i].Pin, cfg.Users[i].Len, cfg.Users[i].PinNeeded = "", 0, true
	})
	refused("a user without a PIN", narrow, userKey(t, a, "Cy"), "pin_required")
	select {
	case m := <-lobby:
		t.Fatalf("the instance heard a refused Assign: %v", m)
	case <-time.After(200 * time.Millisecond):
	}
}

// A Trusted user with narrow Rights makes no key for a panel client whose Rights are wider than theirs.
func TestPanelKeyNeedsClientRightsWithinCaller(t *testing.T) {
	a, _ := clientApp(t)
	id := makePanel(t, a, userKey(t, a, "Ada"), apiPanel+`,"share":{"mode":"everyone"}}`)
	cy := userKey(t, a, "Cy")
	if rec := apiPost(a, "/api/v1/panels/"+id+"/key", cy, `{"instance":"Lobby"}`, nil); rec.Code != 403 {
		t.Fatalf("Cy's key for Ada's wider client: %d %s", rec.Code, rec.Body)
	}
	narrow := makePanel(t, a, userKey(t, a, "Ada"), apiPanel+`,"share":{"mode":"everyone"},"clientRights":{"sources":[{"n":1}],"dsts":[{"n":2}]}}`)
	if rec := apiPost(a, "/api/v1/panels/"+narrow+"/key", cy, `{"instance":"Lobby"}`, nil); rec.Code != 201 {
		t.Fatalf("Cy's key for a client within her Rights: %d %s", rec.Code, rec.Body)
	}
}

// keyCreate asks the user's own PIN, so keyCreateFor, which makes the same lasting key, asks a PIN recheck. Else an
// unattended Administrator browser makes a key for anyone.
func TestKeyCreateForNeedsPinRecheck(t *testing.T) {
	a := userApp(t, false)
	p := dialPeer(t, a)
	p.signIn("Ada", "2468")
	ask := map[string]any{"owner": map[string]any{"kind": "user", "user": idOf(a, "Ada")}, "keyName": "left behind"}
	if r := p.ask("keyCreateFor", 2, ask); r["ok"] == true || r["recheck"] != true {
		t.Fatalf("no recheck: %v", r)
	}
	if r := p.recheck("2468"); r["ok"] != true {
		t.Fatalf("recheck: %v", r)
	}
	if r := p.ask("keyCreateFor", 3, ask); r["ok"] != true || r["key"] == "" {
		t.Fatalf("after the recheck: %v", r)
	}
}

package app

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/tieplan"
)

// Each door that says who set a Protect: only the page of an Administrator gets the address of a browser.
func TestProtectGivesNoBrowserAddress(t *testing.T) {
	a, _ := protectApp(t)
	editCfg(t, a, func(cfg *config.Config) { cfg.GuestRole = config.RoleTrusted })
	browser := &client{ip: "10.7.7.7"}
	protEntry(t, a.protectSet(browser, 4, nil))

	guest, bo, ada := dialPeer(t, a), dialPeer(t, a), dialPeer(t, a)
	byOf := func(m map[string]any) map[string]any {
		t.Helper()
		by := m["by"].([]any)
		if len(by) == 0 {
			t.Fatalf("no Protect in %v", m)
		}
		return by[0].(map[string]any)
	}
	hello := guest.hello["routers"].([]any)[0].(map[string]any)["protectBy"].([]any)[0].(map[string]any)
	if hello["by"] != "" || hello["kind"] != byGuest {
		t.Errorf("the hello of a Guest: %v", hello)
	}
	bo.signIn("Bo", "567890")
	ada.send(map[string]any{"t": "userSignIn", "user": "Ada", "pin": "2468", "id": 1})
	if b := byOf(ada.until("protected")); b["by"] != "10.7.7.7" {
		t.Errorf("an Administrator after the sign-in: %v", b)
	}

	protEntry(t, a.protectSet(browser, 5, nil))
	for who, p := range map[string]*wsPeer{"a Guest": guest, "Bo": bo} {
		if m := p.until("protected"); hasAddr(m) || byOf(m)["kind"] != byGuest {
			t.Errorf("the live message to %s: %v", who, m)
		}
	}
	if m := ada.until("protected"); !hasAddr(m) {
		t.Errorf("the live message to an Administrator: %v", m)
	}
	// The flush of router messages is the other sender.
	a.mu.Lock()
	a.firstUnit().router.pendProt = []protChange{{Dst: 6, Level: 1, Dev: 9}}
	a.mu.Unlock()
	a.flush()
	for m := guest.until("protected"); ; m = guest.until("protected") {
		if hasAddr(m) {
			t.Errorf("a flush to a Guest: %v", m)
		}
		if strings.Contains(string(mustJSON(t, m["u"])), "[6,1,9") {
			break
		}
	}
	// No address stays on the page for the next person.
	ada.send(map[string]any{"t": "userSignOut"})
	for m := ada.until("protected"); hasAddr(m); m = ada.until("protected") {
	}

	key := userKey(t, a, "Ada")
	rec := apiDo(a, http.MethodGet, "/api/v1/protected", key, nil)
	if s := rec.Body.String(); rec.Code != 200 || strings.Contains(s, "10.7.7.7") || !strings.Contains(s, `"sodeUser":"a browser"`) {
		t.Errorf("GET /protected with the key of an Administrator: %d %s", rec.Code, s)
	}

	setRole(t, a, "Bo", config.RoleTrusted)
	pe := protRefused(t, a.protectClear(signedClient(t, a, "Bo", "567890"), 4, nil, nil), "administrator_only", "a browser set this Protect")
	if strings.Contains(pe.Error(), "10.7.7.7") {
		t.Errorf("the refusal: %v", pe)
	}

	r := a.r()
	recs := map[int]protectRec{}
	for _, rec := range a.protects.list(r.cfg.Routers[0].UID) {
		if rec.By != "10.7.7.7" {
			t.Errorf("the stored record changed: %+v", rec)
		}
		recs[rec.Dst] = rec
	}
	a.mu.Lock()
	h := a.firstUnit().router.protect[4][1]
	a.mu.Unlock()
	if hold := holdOf(r, tieplan.End{Router: a.firstUnit().uid(), N: 4}, h, 126, recs); hold.By != aBrowser {
		t.Errorf("the hold of a tie line plan: %+v", hold)
	}

	var held []int
	a.mu.Lock()
	for l := range a.firstUnit().router.protect[4] {
		held = append(held, l)
	}
	by := a.heldBy(r, routeReq{Router: a.firstUnit().uid(), Dst: 4}, held)
	a.mu.Unlock()
	if by != "Protected by "+aBrowser {
		t.Errorf("the refusal of a tie line take: %q", by)
	}

	// The browser that set them frees them, and so does any other guest.
	protEntry(t, a.protectClear(browser, 4, nil, nil))
	protEntry(t, a.protectClear(&client{ip: "10.0.0.51"}, 5, nil, nil))
}

// An instance with no name goes by its address. Each reader but the page of an Administrator gets a stand-in, and the
// calls that name an instance accept it.
func TestInstanceStandInHidesTheAddress(t *testing.T) {
	a, clk := monApp(t)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, `{"name":"Wall","acts":"both","settings":{"askInstanceName":false},"share":{"mode":"everyone"}}`)
	stand := instAlias("127.0.0.1")
	if hideAddrs(stand) != stand || stand == "127.0.0.1" {
		t.Fatalf("stand-in %q", stand)
	}
	stop := monHold(t, a, id, cy, "")

	_, cyNext := signedIn(t, a, "10.0.0.3", "4321")
	adaC, adaNext := signedIn(t, a, "10.0.0.4", "2468")
	page := sessionKeyOf(t, a, adaC, adaNext)
	has := func(door, body string, want bool) {
		t.Helper()
		if got := strings.Contains(body, "127.0.0.1"); got != want {
			t.Errorf("%s: address %v, want %v: %s", door, got, want, body)
		}
	}
	read := func(key string) string { return apiSend(a, "GET", "/api/v1/panels/"+id, key, "").Body.String() }
	q := "?instance=" + url.QueryEscape(stand)
	for _, path := range []string{"/watch", "/instances/hide"} {
		if rec := apiSend(a, "POST", "/api/v1/panels/"+id+path+q, cy, ""); rec.Code != 204 {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	// A page that was open over a restart has a stand-in that means nothing now.
	for _, path := range []string{"/watch", "/instances/hide"} {
		if rec := apiSend(a, "POST", "/api/v1/panels/"+id+path+"?instance="+url.QueryEscape("browser 0123456789"), cy, ""); rec.Code != 409 {
			t.Errorf("%s with an old stand-in: %d %s", path, rec.Code, rec.Body)
		}
	}
	if !a.mon.watchingInst(idOf(a, "Cy"), id, "127.0.0.1") {
		t.Error("the watch does not name the instance")
	}
	m := panelOf(t, a, id, cy)
	for _, k := range []string{"watchingInstances", "hiddenInstances"} {
		if l := m[k].([]any); len(l) != 1 || l[0] != stand {
			t.Errorf("%s %v", k, l)
		}
	}
	has("the read of a Trusted user", read(cy), false)
	has("the read with a plain key of an Administrator", read(userKey(t, a, "Ada")), false)
	has("the read of an Administrator's page", read(page), true)

	stop()
	for end := time.Now().Add(5 * time.Second); monConns(a, id) > 0 && time.Now().Before(end); {
		time.Sleep(5 * time.Millisecond)
	}
	watchPanel(t, a, id, page)
	clk.advance(time.Minute)
	a.monSweep()
	cyMsgs, adaMsgs := cyNext(), adaNext()
	for _, kind := range []string{"panelNotice", "panelsOffline"} {
		c, d := notices(cyMsgs, kind), notices(adaMsgs, kind)
		if len(c) == 0 || len(d) == 0 {
			t.Fatalf("%s: %v, %v", kind, c, d)
		}
		has(kind+" to a Trusted user", string(mustJSON(t, c)), false)
		has(kind+" to an Administrator", string(mustJSON(t, d)), true)
	}

	// A reload ends the stream with no notice, so it is last.
	monHold(t, a, id, cy, "")
	if rec := apiSend(a, "POST", "/api/v1/panels/"+id+"/instances/reload", cy, `{"instance":"`+stand+`"}`); rec.Code != 200 {
		t.Errorf("reload: %d %s", rec.Code, rec.Body)
	}
}

// A key can have an address as its name. The list shows the stand-in, and Rotate and Revoke accept it.
func TestKeyNamedByAnAddress(t *testing.T) {
	a := panelsApp(t)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, assignTarget)
	old := instanceKey(t, a, id, cy, "10.7.7.7")
	stand := instAlias("10.7.7.7")
	keys := func() string { return apiSend(a, "GET", "/api/v1/panels/"+id+"/keys", cy, "").Body.String() }
	if s := keys(); strings.Contains(s, "10.7.7.7") || !strings.Contains(s, stand) {
		t.Fatalf("keys %s", s)
	}
	rec := apiSend(a, "POST", "/api/v1/panels/"+id+"/key", cy, `{"instance":"`+stand+`"}`)
	if m := apiBody(t, rec); rec.Code != 201 || m["rotated"] != true || strings.Contains(rec.Body.String(), "10.7.7.7") {
		t.Fatalf("rotate: %d", rec.Code)
	}
	if c := panelsStatus(a, old); c != http.StatusUnauthorized {
		t.Errorf("the old key still works: %d", c)
	}
	instanceKey(t, a, id, cy, "10.7.7.8")
	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+id+"/key?instance="+url.QueryEscape(instAlias("10.7.7.8")), cy, ""); rec.Code != 204 {
		t.Fatalf("revoke: %d %s", rec.Code, rec.Body)
	}
	if s := keys(); strings.Contains(s, instAlias("10.7.7.8")) {
		t.Errorf("the key is still there: %s", s)
	}
}

// A Rotate that makes no key leaves the key of the device with the name it had.
func TestRefusedRotateKeepsTheKeyName(t *testing.T) {
	a := panelsApp(t)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, assignTarget)
	instanceKey(t, a, id, cy, "10.7.7.7")
	a.keys.mu.Lock()
	i := slices.IndexFunc(a.keys.recs, func(r keyRec) bool { return r.Name == "10.7.7.7" })
	owner := a.keys.recs[i].Owner
	for n := range panelKeyMax {
		a.keys.recs = append(a.keys.recs, keyRec{apiKey: apiKey{ID: fmt.Sprintf("%012x", n), Owner: owner, Name: fmt.Sprintf("Wall %d", n)}})
	}
	a.keys.mu.Unlock()
	if rec := apiSend(a, "POST", "/api/v1/panels/"+id+"/key", cy, `{"instance":"`+instAlias("10.7.7.7")+`"}`); rec.Code != 409 {
		t.Fatalf("rotate: %d %s", rec.Code, rec.Body)
	}
	if !slices.ContainsFunc(a.keys.instanceKeys(owner), func(r keyRec) bool { return r.Name == "10.7.7.7" }) {
		t.Error("the key lost its name")
	}
}

// The refusal of an Assign outside the allowed networks names no address to a Trusted user.
func TestAssignRefusalNamesNoAddress(t *testing.T) {
	a := panelsApp(t)
	cy := userKey(t, a, "Cy")
	to := makePanel(t, a, cy, assignTarget)
	editCfg(t, a, func(c *config.Config) {
		for i := range c.APIClients {
			if c.APIClients[i].Name == panelClientName(to) {
				c.APIClients[i].Networks = []string{"192.0.2.0/24"}
			}
		}
	})
	from := makePanel(t, a, cy, `{"name":"Studio A"}`)
	keylessHold(t, a, from, "")
	kid := keylessRow(t, a, from, cy, instAlias("127.0.0.1"))["keyless"].(string)
	code, m := keylessAssign(a, to, cy, kid, "")
	if s := string(mustJSON(t, m)); code != 403 || strings.Contains(s, "127.0.0.1") || !strings.Contains(s, "a browser") {
		t.Fatalf("%d %s", code, s)
	}
}

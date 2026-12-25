package app

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

func assistantKey(t *testing.T, a *App, user string, scopes []string) string {
	t.Helper()
	got, err := (&assistantReq{Scopes: scopes}).scopes()
	if err != nil {
		t.Fatal(err)
	}
	o := ownerOf(a, user)
	u, _ := a.r().cfg.FindUserByID(o.User)
	secret, _, err := a.keys.createAssistant(o, "Claude", time.Time{}, 0, pinFP(u.Pin), got)
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

const directorPanel = `{"name":"Director","slug":"director","acts":"session","rows":2,"cols":4,"settings":{"mode":"instant"},
	"pages":[{"name":"Main","cells":[{"r":1,"c":1,"kind":"source","n":1},{"r":2,"c":1,"kind":"destination","n":2}]}]}`

func TestAssistantKeyMakesPanelsButCannotTake(t *testing.T) {
	a := panelsApp(t)
	defer startLog(t, a)()
	key := assistantKey(t, a, "Cy", nil)
	if rec := apiSend(a, "GET", "/api/v1/names", key, ""); rec.Code != 200 {
		t.Fatalf("names: %d %s", rec.Code, rec.Body.String())
	}
	if rec := apiSend(a, "POST", "/api/v1/takes", key, `{"routes":[{"src":1,"dst":2}]}`); rec.Code != 403 {
		t.Fatalf("take: %d %s, want 403", rec.Code, rec.Body.String())
	}
	if rec := apiSend(a, "POST", "/api/v1/protected/2", key, ""); rec.Code != 403 {
		t.Fatalf("protect: %d %s, want 403", rec.Code, rec.Body.String())
	}
	id := makePanel(t, a, key, directorPanel)
	p, _ := a.panels.Get(id)
	if p.Owner != ownerOf(a, "Cy").User || p.Slug != "director" || p.Acts != panelActsSession {
		t.Fatalf("panel %+v", p)
	}
	row := waitLoggedWhy(t, a, "panelCreate")
	if !row.Assistant {
		t.Fatalf("panelCreate row has no assistant mark: %+v", row)
	}
}

func TestAssistantTakesNeedTheSettingAndTheScope(t *testing.T) {
	a := panelsApp(t)
	withTake := append(slices.Clone(assistantDefaultScopes), config.ScopeTake)
	key := assistantKey(t, a, "Cy", withTake)
	if rec := apiSend(a, "POST", "/api/v1/takes", key, `{"routes":[{"src":1,"dst":2}]}`); rec.Code != 403 {
		t.Fatalf("take with Assistant takes off: %d %s, want 403", rec.Code, rec.Body.String())
	}
	cfg := a.r().cfg
	cfg.API.AssistantTakes = true
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if rec := apiSend(a, "POST", "/api/v1/takes", key, `{"routes":[{"src":1,"dst":2}]}`); rec.Code == 403 {
		t.Fatalf("take with Assistant takes on: %d %s", rec.Code, rec.Body.String())
	}
	page, err := a.hist.Page(-1, 1)
	if err != nil || len(page) != 1 {
		t.Fatalf("history: %v %v", page, err)
	}
	if last := page[0]; last.Actor == nil || !last.Actor.Assistant {
		t.Fatalf("History entry has no assistant mark: %+v", last)
	}
	// The default key has no take scope, so the setting alone gives it nothing.
	plain := assistantKey(t, a, "Cy", nil)
	if rec := apiSend(a, "POST", "/api/v1/takes", plain, `{"routes":[{"src":1,"dst":2}]}`); rec.Code != 403 {
		t.Fatalf("default key take: %d, want 403", rec.Code)
	}
}

// A panel that acts as an API client has a key of its own, which can take. So a key makes such a panel, or a key for
// one, only when it can use each scope of the panel's client itself.
func TestAKeyGivesAPanelNoScopeItLacks(t *testing.T) {
	a := panelsApp(t)
	cy := userKey(t, a, "Cy")
	key := assistantKey(t, a, "Cy", append(slices.Clone(assistantDefaultScopes), config.ScopeTake))
	const rights = `,"clientRights":{"sources":[{"n":1}],"dsts":[{"n":2},{"n":3}]}}`
	person := makePanel(t, a, cy, `{"name":"Person","acts":"api"`+rights)
	plain := makePanel(t, a, key, `{"name":"Plain"}`)
	at := func(id, more string) string { return "/api/v1/panels/" + id + more }
	doors := []struct{ what, method, path, body string }{
		{"make Public", "POST", "/api/v1/panels", `{"name":"P","acts":"public"}`},
		{"make API", "POST", "/api/v1/panels", `{"name":"P","acts":"api"}`},
		{"make Both", "POST", "/api/v1/panels", `{"name":"P","acts":"both"}`},
		{"turn Public", "PUT", at(plain, ""), `{"name":"Plain","acts":"public"}`},
		{"turn API into Public", "PUT", at(person, ""), `{"name":"Person","acts":"public"}`},
		{"wider Rights", "PUT", at(person, ""), `{"name":"Person","acts":"api","clientRights":{"sources":[{"n":1}],"dsts":[{"n":2},{"n":3},{"n":4}]}}`},
		{"copy", "POST", at(person, "/copy"), ``},
		{"key", "POST", at(person, "/key"), `{"instance":"Hall"}`},
		{"setup link", "POST", at(person, "/key"), `{"instance":"Hall","setup":true}`},
	}
	panels := len(a.panels.list())
	for _, d := range doors {
		rec := apiSend(a, d.method, d.path, key, d.body)
		if rec.Code != 403 || dig(apiBody(t, rec), "error", "code") != "scope" {
			t.Errorf("%s with Assistant takes off: %d %s, want 403 scope", d.what, rec.Code, rec.Body.String())
		}
	}
	if n := len(a.panels.list()); n != panels || len(keyList(t, a, cy, person)) != 0 {
		t.Fatalf("%d panels, want %d, and no key", n, panels)
	}
	if m := mcpRefused(t, a, key, "sode_create_panel", "scope", map[string]any{"panel": map[string]any{"name": "P", "acts": "public"}}); !strings.Contains(textOf(m["message"]), "session") {
		t.Errorf("the tool does not say what to do: %v", m)
	}
	// What gives no scope stays open.
	for _, d := range []struct{ what, method, path, body string }{
		{"save an API panel", "PUT", at(person, ""), `{"name":"Person 2","acts":"api"}`},
		{"narrower Rights", "PUT", at(person, ""), `{"name":"Person 2","acts":"api","clientRights":{"sources":[{"n":1}],"dsts":[{"n":2}]}}`},
		{"copy a panel people sign in to", "POST", at(plain, "/copy"), ``},
	} {
		if rec := apiSend(a, d.method, d.path, key, d.body); rec.Code/100 != 2 {
			t.Errorf("%s: %d %s", d.what, rec.Code, rec.Body.String())
		}
	}
	// With the scope in use, each door opens. So it does for a person's key.
	cfg := a.r().cfg
	cfg.API.AssistantTakes = true
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{key, cy} {
		if rec := apiSend(a, "POST", at(person, "/key"), k, `{"instance":"Hall"}`); rec.Code != 201 {
			t.Errorf("key: %d %s", rec.Code, rec.Body.String())
		}
		makePanel(t, a, k, `{"name":"P","acts":"public"`+rights)
	}
}

func TestAssistantScopesRefuseLog(t *testing.T) {
	if _, err := (&assistantReq{Scopes: []string{config.ScopeLog}}).scopes(); err == nil {
		t.Fatal("log scope accepted")
	}
	if got, _ := (*assistantReq)(nil).scopes(); got != nil {
		t.Fatalf("plain key got scopes %v", got)
	}
	if got := assistantScopes([]string{config.ScopeTake, config.ScopeNames}, false); !slices.Equal(got, []string{config.ScopeNames}) {
		t.Fatalf("takes off: %v", got)
	}
}

package app

import (
	"slices"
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

const directorPanel = `{"name":"Director","slug":"director","acts":"public","rows":2,"cols":4,"settings":{"mode":"instant"},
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
	if p.Owner != ownerOf(a, "Cy").User || p.Slug != "director" || p.Acts != panelActsPublic {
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

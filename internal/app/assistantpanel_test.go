package app

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// takingAssistant is an assistant key that has take in use, so only the access rules can refuse it.
func takingAssistant(t *testing.T, a *App) string {
	t.Helper()
	lifeCommit(t, a, func(c *config.Config) { c.API.AssistantTakes, c.API.RateLimit = true, 0 })
	return assistantKey(t, a, "Cy", append(slices.Clone(assistantDefaultScopes), config.ScopeTake))
}

func TestAssistantKeepsOrNarrowsNetworks(t *testing.T) {
	a := panelsApp(t)
	cy, key := userKey(t, a, "Cy"), takingAssistant(t, a)
	for _, c := range []struct {
		was, now string
		ok       bool
	}{
		{``, `"10.1.0.0/16"`, true},
		{``, ``, true},
		{`"10.1.0.0/16"`, `"10.1.0.0/16"`, true},
		{`"10.1.0.0/16"`, `"10.1.2.0/24","10.1.9.9"`, true},
		{`"10.1.0.0/16","2001:db8::/32"`, `"2001:db8:1::/48"`, true},
		{`"10.1.0.0/16"`, ``, false},
		{`"10.1.0.0/16"`, `" "`, false},
		{`"10.1.0.0/16"`, `"10.0.0.0/8"`, false},
		{`"10.1.0.0/16"`, `"10.1.2.0/24","10.2.0.0/16"`, false},
		{`"10.1.0.0/16"`, `"0.0.0.0/0"`, false},
		{`"10.1.0.0/16"`, `"::/0"`, false},
	} {
		id := makePanel(t, a, cy, `{"name":"Desk","acts":"public"}`)
		at := "/api/v1/panels/" + id + "/networks"
		if rec := apiSend(a, "PUT", at, cy, `{"networks":[`+c.was+`]}`); rec.Code != 200 {
			t.Fatalf("person: %d %s", rec.Code, rec.Body)
		}
		was := fmt.Sprint(fullPanel(t, a, cy, id)["clientNetworks"])
		rec := apiSend(a, "PUT", at, key, `{"networks":[`+c.now+`]}`)
		if c.ok != (rec.Code == 200) {
			t.Errorf("[%s] to [%s]: %d %s", c.was, c.now, rec.Code, rec.Body)
		}
		if !c.ok {
			wantErr(t, rec, http.StatusForbidden, "assistant_key_refused")
			if now := fmt.Sprint(fullPanel(t, a, cy, id)["clientNetworks"]); now != was {
				t.Errorf("a refused change stored %s", now)
			}
		}
		if rec := apiSend(a, "PUT", at, cy, `{"networks":[`+c.now+`]}`); rec.Code != 200 {
			t.Errorf("person, [%s]: %d %s", c.now, rec.Code, rec.Body)
		}
	}
}

func TestAssistantKeepsOrNarrowsPanelAccess(t *testing.T) {
	a := panelsApp(t)
	cy, key := userKey(t, a, "Cy"), takingAssistant(t, a)
	for _, c := range []struct {
		was, now string
		ok       bool
	}{
		{`"acts":"public"`, `"acts":"public"`, true},
		{`"acts":"public"`, `"acts":"both"`, true},
		{`"acts":"both"`, `"acts":"api"`, true},
		{`"acts":"api"`, `"acts":"session"`, true},
		{`"acts":"session"`, `"acts":"api"`, false},
		{`"acts":"session"`, `"acts":"public"`, false},
		{`"acts":"api"`, `"acts":"both"`, false},
		{`"acts":"both"`, `"acts":"public"`, false},
		{`"share":{"mode":"everyone"}`, `"share":{"mode":"named","users":["Ana"]}`, true},
		{`"share":{"mode":"named","users":["Ana","Bob"]}`, `"share":{"mode":"named","users":["ana"]}`, true},
		{`"share":{"mode":"everyone"}`, `"name":"Desk"`, true},
		{`"share":{"mode":"me"}`, `"share":{"mode":"named","users":["Ana"]}`, false},
		{`"share":{"mode":"named","users":["Ana"]}`, `"share":{"mode":"named","users":["Ana","Bob"]}`, false},
		{`"share":{"mode":"named","users":["Ana"]}`, `"share":{"mode":"everyone"}`, false},
		{`"acts":"public"`, `"acts":"public","hideFromDirectory":true`, true},
		{`"acts":"public","hideFromDirectory":true`, `"acts":"public"`, true},
		{`"acts":"public","hideFromDirectory":true`, `"acts":"public","hideFromDirectory":false`, false},
		{`"settings":{}`, `"settings":{"kiosk":true}`, true},
		{`"settings":{"kiosk":true}`, `"settings":{"kiosk":true,"mode":"instant"}`, true},
		{`"settings":{"kiosk":true}`, `"settings":{}`, false},
		{`"settings":{"kiosk":true}`, `"settings":{"kiosk":false}`, false},
	} {
		id := makePanel(t, a, cy, `{"name":"Desk",`+c.was+`}`)
		at, before := "/api/v1/panels/"+id, a.panelNow(id)
		rec := apiSend(a, "PUT", at, key, `{"name":"Desk",`+c.now+`}`)
		if c.ok != (rec.Code == 200) {
			t.Errorf("%s to %s: %d %s", c.was, c.now, rec.Code, rec.Body)
		}
		if !c.ok {
			wantErr(t, rec, http.StatusForbidden, "assistant_key_refused")
			if a.panelNow(id).Rev != before.Rev {
				t.Errorf("%s to %s: a refused save changed the panel", c.was, c.now)
			}
		}
		if rec := apiSend(a, "PUT", at, cy, `{"name":"Desk",`+c.now+`}`); rec.Code != 200 {
			t.Errorf("person, %s to %s: %d %s", c.was, c.now, rec.Code, rec.Body)
		}
	}
}

func (a *App) panelNow(id string) Panel { p, _ := a.panels.Get(id); return p }

// The allowed networks go with the API client, so the panel keeps both.
func TestAssistantKeepsTheClientThatHasNetworks(t *testing.T) {
	a := panelsApp(t)
	cy, key := userKey(t, a, "Cy"), takingAssistant(t, a)
	id := makePanel(t, a, cy, `{"name":"Desk","acts":"public"}`)
	at := "/api/v1/panels/" + id
	if rec := apiSend(a, "PUT", at+"/networks", cy, `{"networks":["10.1.0.0/16"]}`); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	wantErr(t, apiSend(a, "PUT", at, key, `{"name":"Desk","acts":"session"}`), http.StatusForbidden, "assistant_key_refused")
	if rec := apiSend(a, "PUT", at, key, `{"name":"Desk 2","acts":"api"}`); rec.Code != 200 {
		t.Fatalf("to api: %d %s", rec.Code, rec.Body)
	}
	if got := fmt.Sprint(fullPanel(t, a, cy, id)["clientNetworks"]); got != "[10.1.0.0/16]" {
		t.Errorf("networks: %s", got)
	}
}

func TestAssistantSaveNeedsTheCopyItRead(t *testing.T) {
	a := panelsApp(t)
	cy, key := userKey(t, a, "Cy"), takingAssistant(t, a)
	id := makePanel(t, a, cy, `{"name":"Desk"}`)
	rev := a.panelNow(id).Rev
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, cy, `{"name":"Desk 2"}`); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	for _, r := range []int{rev, rev + 5} {
		wantErr(t, apiSend(a, "PUT", "/api/v1/panels/"+id, key, fmt.Sprintf(`{"name":"Mine","rev":%d}`, r)), http.StatusConflict, "conflict")
	}
	if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, key, fmt.Sprintf(`{"name":"Mine","rev":%d}`, rev+1)); rec.Code != 200 {
		t.Errorf("the live rev: %d %s", rec.Code, rec.Body)
	}
}

// Kiosk mode is in the layout, so a Push, a Checkpoint set and a restore can change it too.
func TestAssistantLayoutKeepsKioskMode(t *testing.T) {
	a := panelsApp(t)
	cy, key := userKey(t, a, "Cy"), takingAssistant(t, a)
	src := makePanel(t, a, cy, `{"name":"Plain"}`)
	other := makePanel(t, a, cy, `{"name":"Other"}`)
	id := makePanel(t, a, cy, `{"name":"Kiosk"}`)
	at := "/api/v1/panels/" + id
	set := textOf(apiBody(t, apiSend(a, "POST", "/api/v1/panel-sets", cy, `{"name":"All","panels":["`+other+`","`+id+`"]}`))["id"])
	if rec := apiSend(a, "PUT", at, cy, `{"name":"Kiosk","settings":{"kiosk":true}}`); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	if rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/push", cy, `{"targets":["`+id+`"]}`); rec.Code != 200 {
		t.Fatal(rec.Body)
	}
	cps, _ := a.panels.checkpoints(id) // with Kiosk mode
	kiosk := cps[len(cps)-1].ID
	if rec := apiSend(a, "POST", at+"/checkpoints/"+kiosk+"/restore", key, ``); rec.Code != 200 || !kioskSet(a.panelNow(id).Settings) {
		t.Fatalf("restore with Kiosk mode: %d %s", rec.Code, rec.Body)
	}
	cps, _ = a.panels.checkpoints(id)
	plain := cps[len(cps)-1].ID
	otherRev := a.panelNow(other).Rev
	doors := map[string][2]string{
		"push":    {"/api/v1/panels/" + src + "/push", `{"targets":["` + other + `","` + id + `"]}`},
		"set":     {"/api/v1/panel-sets/" + set + "/push", ``},
		"restore": {at + "/checkpoints/" + plain + "/restore", ``},
	}
	for what, d := range doors {
		rec := apiSend(a, "POST", d[0], key, d[1])
		if rec.Code != 403 || !strings.Contains(rec.Body.String(), "assistant_key_refused") {
			t.Errorf("%s: %d %s", what, rec.Code, rec.Body)
		}
	}
	if !kioskSet(a.panelNow(id).Settings) || a.panelNow(other).Rev != otherRev {
		t.Error("a refused change was stored in part")
	}
	for what, d := range doors {
		if rec := apiSend(a, "POST", d[0], cy, d[1]); rec.Code != 200 {
			t.Errorf("person, %s: %d %s", what, rec.Code, rec.Body)
		}
	}
}

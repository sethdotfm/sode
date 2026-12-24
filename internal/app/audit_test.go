package app

import (
	"slices"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// The facts that an operator needs after an incident (docs/research/audit-gaps-2026-12-24.md).

func TestSettingsSavesRowMarksAnAssistant(t *testing.T) {
	a := panelsApp(t)
	defer startLog(t, a)()
	makePanel(t, a, assistantKey(t, a, "Cy", nil), directorPanel)
	if e := waitSaves(t, a, 1)[0]; e.Why != "api" || !e.Assistant || e.By != "Cy (Claude)" {
		t.Fatalf("row %+v", e)
	}
	makePanel(t, a, userKey(t, a, "Cy"), `{"name":"Lobby","acts":"api"}`)
	if e := waitSaves(t, a, 2)[0]; e.Assistant {
		t.Fatalf("a person's key has the assistant mark: %+v", e)
	}
}

// The router messages of a take name who caused them, as the take's own row does.
func TestRouterMessageRowsMarkAnAssistant(t *testing.T) {
	a, f := clientApp(t)
	shortTimers(a)
	cfg := a.r().cfg.Clone()
	cfg.API.AssistantTakes = true
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	f.seed(2, 1, 0)
	take := func(key string) (marked, all int) {
		t.Helper()
		f.mu.Lock()
		f.whys = nil
		f.mu.Unlock()
		if rec := apiPost(a, "/api/v1/takes", key, `{"routes":[{"src":3,"dst":2,"levels":[1]}]}`, nil); rec.Code != 200 {
			t.Fatalf("%d %s", rec.Code, rec.Body.String())
		}
		f.mu.Lock()
		defer f.mu.Unlock()
		for _, w := range f.whys {
			if w.why.By == "" {
				continue
			}
			all++
			if a.describe(swp08.TxEvent{Msg: []byte{0x02}, Why: w.why}).Assistant {
				marked++
			}
		}
		return marked, all
	}
	scopes := append(slices.Clone(assistantDefaultScopes), config.ScopeTake)
	if marked, all := take(assistantKey(t, a, "Cy", scopes)); all == 0 || marked != all {
		t.Fatalf("%d of %d router messages of an assistant's take have the mark", marked, all)
	}
	if marked, all := take(userKey(t, a, "Cy")); all == 0 || marked != 0 {
		t.Fatalf("%d of %d router messages of a person's take have the assistant mark", marked, all)
	}
}

package app

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// followApp has a second router "r2", and stores that name it and the users Ana and Bo.
func followApp(t *testing.T) (a *App, ana, bo config.User, panel Panel) {
	t.Helper()
	a = userApp(t, false)
	addRouter(t, a, "r2", "T", map[int]string{1: "CAM 1"}, nil)
	cfg := a.r().cfg
	ana, _ = cfg.FindUserByName("Ana")
	bo, _ = cfg.FindUserByName("Bo")
	n := 1
	p, err := a.panels.create(Panel{Name: "Desk", Owner: bo.ID, Rows: 1, Cols: 1, Share: PanelShare{Mode: panelShareNamed, Users: []string{"Ana"}},
		Pages: []PanelPage{{ID: "pg-1", Enabled: true, Cells: []map[string]any{{"id": "c-1", "row": 0, "col": 0, "kind": "source", "router": "r2", "n": 1}}}}})
	_, derr := a.artDefaults.set(ArtDefault{Kind: artKindSource, Router: "r2", N: &n, Name: "CAM 1", Art: "icon:video"}, nil)
	if err := errors.Join(err, derr, a.protects.put(protectRec{Router: "r2", Dst: 1, Levels: []int{1}})); err != nil {
		t.Fatal(err)
	}
	a.names.save("r2", a.now(), map[int]string{1: "CAM 1"}, nil)
	return a, ana, bo, p
}

func followed(t *testing.T, a *App, owner, share, id string) {
	t.Helper()
	p, ok := a.panels.Get(id)
	if !ok || p.Owner != owner || strings.Join(p.Share.Users, ",") != share {
		t.Errorf("panel owner %q shared with %v, want %q and %s", p.Owner, p.Share.Users, owner, share)
	}
	if len(p.Broken) != 1 || p.Broken[0].Kind != config.MissingRouter {
		t.Errorf("Broken marks %+v", p.Broken)
	}
	if a.names.path("r2") != "" {
		if _, err := os.Stat(a.names.path("r2")); err == nil {
			t.Error("the saved names of the removed router are still there")
		}
	}
	if len(a.protects.list("r2")) > 0 || len(a.artDefaults.list()) > 0 {
		t.Errorf("Protect records %v, Default artwork %v", a.protects.list("r2"), a.artDefaults.list())
	}
	if len(a.followUps.open) > 0 {
		t.Errorf("open follow-ups %+v", a.followUps.open)
	}
}

// Sode stops after it writes config.yaml and before the stores follow.
func TestStartCompletesASaveThatStopped(t *testing.T) {
	a, ana, bo, p := followApp(t)
	next := a.r().cfg.Clone()
	next.Routers = next.Routers[:1]
	for i := range next.Users {
		if next.Users[i].ID == ana.ID {
			next.Users[i].Name = "Anna"
		}
	}
	next.Users = append([]config.User(nil), next.Users...)
	for i, u := range next.Users {
		if u.ID == bo.ID {
			next.Users = append(next.Users[:i], next.Users[i+1:]...)
			break
		}
	}
	a.followUps.begin(followUp{Routers: []string{"r2"}, Users: usersFollowUp(a.r().cfg.Users, next.Users), Owners: map[string]string{bo.ID: ana.ID}})

	same := fixRestart(t, a, func(*config.Config) {})
	if q, _ := same.panels.Get(p.ID); q.Owner != bo.ID || len(same.protects.list("r2")) != 1 || len(same.artDefaults.list()) != 1 {
		t.Fatalf("the config was not saved, but the stores changed: %+v", q)
	}

	a.followUps.begin(followUp{Routers: []string{"r2"}, Users: usersFollowUp(a.r().cfg.Users, next.Users), Owners: map[string]string{bo.ID: ana.ID}})
	b := fixRestart(t, a, func(c *config.Config) { c.Routers, c.Users = next.Routers, next.Users })
	followed(t, b, ana.ID, "Anna", p.ID)
}

// A store that does not take the change: the save says so, its row says so, and the next start completes it.
func TestSaveTellsWhatDidNotFollow(t *testing.T) {
	a, ana, bo, p := followApp(t)
	defer startLog(t, a)()
	file := filepath.Join(a.panels.Dir(), p.ID+".yaml")
	was, err := os.ReadFile(file)
	// A directory in the file's place: the rename over it fails, also for root.
	if err := errors.Join(err, os.Remove(file), os.MkdirAll(filepath.Join(file, "x"), 0o700)); err != nil {
		t.Fatal(err)
	}
	live := a.r().cfg
	edits := map[string]fieldEdit{}
	for k, v := range map[string]any{"user/" + bo.ID + "/remove": map[string]string{"owner": ana.ID}, "router/r2/remove": true} {
		edits[k] = fieldEdit{Value: jsonOf(v), Version: fieldVersion(live, k)}
	}
	res, _, unfinished, err := a.saveSettingsFields(adminClient(t, a), edits, nil, "", "")
	if k, r := firstRefused(res); err != nil || k != "" {
		t.Fatalf("%v %s %+v", err, k, r)
	}
	if want := "Sode could not write all of this: Broken marks of panels, panel owners. Its next start tries again"; unfinished != want {
		t.Errorf("unfinished %q", unfinished)
	}
	waitSaves(t, a, 1)
	if rows := a.saves.Between(-1, 1<<62); !strings.Contains(rows[0].Note, "panel owners") {
		t.Errorf("row note %q", rows[0].Note)
	}
	if err := errors.Join(os.RemoveAll(file), os.WriteFile(file, was, 0o600)); err != nil {
		t.Fatal(err)
	}
	followed(t, fixRestart(t, a, func(*config.Config) {}), ana.ID, "Ana", p.ID)
}

// The Settings saves row counts only the panels that the Swap wrote.
func TestSwapCountsOnlyWrittenPanels(t *testing.T) {
	a, _, _, p := followApp(t)
	file := filepath.Join(a.panels.Dir(), p.ID+".yaml")
	if err := errors.Join(os.Remove(file), os.MkdirAll(filepath.Join(file, "x"), 0o700)); err != nil {
		t.Fatal(err)
	}
	sw, err := a.newSwapper(a.r().cfg, swapReq{Router: "r2", Side: config.MissingSource, From: 1, To: 2})
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	err = sw.panels(a.panels, a.r().cfg, "", func(string) bool { return true }, func(swapItem) { n++ })
	if err == nil || n != 0 {
		t.Fatalf("counted %d panels, err %v", n, err)
	}
}

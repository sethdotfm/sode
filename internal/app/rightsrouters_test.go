package app

import (
	"encoding/json"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// PanelsBot has A.5 only on router A, and every item of router B.
func allOfB(t *testing.T, vis string) (*App, string) {
	t.Helper()
	a, fa, fb, _, key := rightsTwoRouters(t, vis)
	fa.seed(5, 1, 0)
	fb.seed(6, 1, 0)
	lifeCommit(t, a, func(c *config.Config) {
		r := &c.APIClients[0].Rights
		r.AllSourcesOn, r.AllDstsOn = []string{rightsUIDB}, []string{rightsUIDB}
	})
	return a, key
}

func TestAllOfOneRouterLeavesTheLimitOfAnother(t *testing.T) {
	a, key := allOfB(t, "")
	for _, c := range []struct {
		uid  string
		s, d int
		code int
	}{
		{rightsUIDA, 5, 5, http.StatusOK},
		{rightsUIDA, 6, 5, http.StatusForbidden},
		{rightsUIDA, 5, 6, http.StatusForbidden},
		{rightsUIDB, 6, 6, http.StatusOK},
	} {
		if rec := apiPost(a, "/api/v1/takes", key, ends(c.uid, c.uid, c.s, c.d), nil); rec.Code != c.code {
			t.Errorf("%s %d to %d: %d %s, want %d", c.uid, c.s, c.d, rec.Code, rec.Body, c.code)
		}
	}
}

func TestHiddenRightsShowAllOfOneRouter(t *testing.T) {
	a, key := allOfB(t, config.VisHidden)
	for uid, want := range map[string]int{rightsUIDA: 1, rightsUIDB: 2} {
		names := viewGet(t, a, key, "/api/v1/names?router="+uid)
		if s, d := len(names["sources"].([]any)), len(names["destinations"].([]any)); s != want || d != want {
			t.Errorf("router %s: %d sources and %d destinations, want %d", uid, s, d, want)
		}
	}
}

// A router that goes leaves the lists, and the lists stay: a router added later has no items.
func TestRemovedRouterNeverWidensRights(t *testing.T) {
	a, _ := allOfB(t, "")
	c := a.r().cfg.Clone()
	dropRouter(&c, rightsUIDB)
	r := c.APIClients[0].Rights
	if len(r.AllSourcesOn)+len(r.AllDstsOn) != 0 || !refsAre(r.Sources, 5) || !refsAre(r.Dsts, 5) {
		t.Errorf("without B: %+v", r)
	}
	dropRouter(&c, rightsUIDA)
	if r = c.APIClients[0].Rights; r.AllowsSource(config.Ref{Router: "later", N: 1}) || r.AllowsDst(config.Ref{Router: "later", N: 1}) {
		t.Errorf("a later router is open: %+v", r)
	}
	if live := a.r().cfg.APIClients[0].Rights; len(live.AllSourcesOn) != 1 {
		t.Errorf("the live Rights changed: %+v", live)
	}
}

// A save names the items of every router, and the Settings saves row says which routers have every item.
func TestSavedRightsNameItemsOfEveryRouter(t *testing.T) {
	a, _, _, b, _ := rightsTwoRouters(t, "")
	a.mu.Lock()
	b.router.srcNames[6] = "VT 6"
	a.mu.Unlock()
	was := a.r().cfg
	mustSave(t, a, adminClient(t, a), map[string]any{"client/PanelsBot/rights": config.Rights{
		Sources: refsOn(rightsUIDB, 6), AllSourcesOn: []string{rightsUIDA}, Dsts: refsOn(rightsUIDA, 5)}})
	r := a.r().cfg.APIClients[0].Rights
	if got := (*r.Sources)[0].Name; got != "VT 6" {
		t.Errorf("name of B.6: %q", got)
	}
	if !reflect.DeepEqual(r.AllSourcesOn, []string{rightsUIDA}) {
		t.Errorf("allSourcesOn %v", r.AllSourcesOn)
	}
	var row string
	for _, f := range a.savedFields(was, a.r().cfg, []string{"client/PanelsBot/rights"}, &saveCtx{}) {
		if strings.HasSuffix(f.Label, ": allSourcesOn") {
			b, _ := json.Marshal(f)
			row = string(b)
		}
	}
	if !strings.Contains(row, rightsUIDA) || strings.Contains(row, "everything") {
		t.Errorf("saves row %s", row)
	}
}

func TestSaveRefusesAllOnOfAnUnknownRouter(t *testing.T) {
	a, _, _, _, _ := rightsTwoRouters(t, "")
	r := mustRefuse(t, a, adminClient(t, a), map[string]any{"client/PanelsBot/rights": config.Rights{
		Sources: &[]config.Ref{}, AllSourcesOn: []string{"gone"}}})
	if !strings.Contains(r.Err, "names a router Sode does not have") {
		t.Errorf("refusal %+v", r)
	}
}

// Panel clients and own clients stay within the Rights of their user on each router.
func TestClientRightsStayWithinEachRouter(t *testing.T) {
	a, _, _, _, _ := rightsTwoRouters(t, "")
	mine := config.Rights{Sources: refsOn(rightsUIDA, 5), AllSourcesOn: []string{rightsUIDB}}
	u := config.User{ID: "u1", Name: "Cy", Rights: mine}
	for _, c := range []struct {
		name string
		want config.Rights
		ok   bool
	}{
		{"items on B", config.Rights{Sources: refsOn(rightsUIDB, 1, 2)}, true},
		{"all of B", config.Rights{AllSourcesOn: []string{rightsUIDB}}, true},
		{"all of A", config.Rights{AllSourcesOn: []string{rightsUIDA}}, false},
		{"everything", config.Rights{}, false},
	} {
		got, err := ownClientRights(u, &c.want, nil, a.r().cfg)
		if (err == nil) != c.ok {
			t.Errorf("own client, %s: %v", c.name, err)
		}
		if c.ok && got.Sources == nil {
			t.Errorf("own client, %s: no list in %+v", c.name, got)
		}
		cl := &apiCtx{Actor: Actor{Kind: actorUser, User: "u1", Name: "Cy"}, Rights: mine, Scopes: config.AllScopes}
		if _, _, err := a.clientRightsFor(cl, &c.want, nil); (err == nil) != c.ok {
			t.Errorf("panel client, %s: %v", c.name, err)
		}
	}
}

// The remap step of an import moves allSourcesOn as it moves references. A router with no target leaves it, and the
// Rights then allow nothing there.
func TestImportMapsRoutersWithEveryItem(t *testing.T) {
	src, _, tok := importApp(t)
	addRouter(t, src, fileRouterB, "B", map[int]string{7: "VT 7"}, map[int]string{8: "REC 8"})
	lifeCommit(t, src, func(c *config.Config) {
		c.APIClients = []config.APIClient{{Name: "Bot", Scopes: []string{config.ScopeNames},
			Rights: config.Rights{AllSourcesOn: []string{fileRouterB}, AllDstsOn: []string{c.Routers[0].UID, fileRouterB}}}}
	})
	file := foreign(t, exported(t, src, tok, exportReq{Categories: []string{catAPIClients}}))

	a, tok2 := twoRouterLive(t)
	applied(t, postApply(t, a, tok2, file, importReq{Mode: importAdd}))
	c, _ := a.r().cfg.FindAPIClient("Bot")
	if !reflect.DeepEqual(c.Rights.AllSourcesOn, []string{liveRouterB}) || len(c.Rights.AllDstsOn) != 2 ||
		c.Rights.AllowsSource(config.Ref{Router: a.r().cfg.Routers[0].UID, N: 2}) {
		t.Errorf("two routers: %+v", c.Rights)
	}

	one, _, tok3 := importApp(t)
	res := applied(t, postApply(t, one, tok3, file, importReq{Mode: importAdd}))
	c, ok := one.r().cfg.FindAPIClient("Bot")
	uid := one.r().cfg.Routers[0].UID
	if !ok || len(c.Rights.AllSourcesOn) != 0 || c.Rights.AllowsSource(config.Ref{Router: uid, N: 2}) || !reflect.DeepEqual(c.Rights.AllDstsOn, []string{uid}) {
		t.Errorf("one router: %+v", c.Rights)
	}
	if n := res.Plan.Categories[catAPIClients].Items[0].Note; !strings.Contains(n, "lose router") {
		t.Errorf("note %q", n)
	}
}

// A file with allSourcesOn and no list beside it. Its router has no target here, so the client gets no sources.
func TestImportWithNoListAndNoTargetAllowsNoSource(t *testing.T) {
	src, _, tok := importApp(t)
	addRouter(t, src, fileRouterB, "B", map[int]string{7: "VT 7"}, map[int]string{8: "REC 8"})
	lifeCommit(t, src, func(c *config.Config) {
		c.APIClients = []config.APIClient{{Name: "Bot", Scopes: []string{config.ScopeNames},
			Rights: config.Rights{AllSourcesOn: []string{fileRouterB}, AllDstsOn: []string{c.Routers[0].UID}}}}
	})
	files := map[string]string{}
	cut := 0
	for name, b := range unzipAll(t, foreign(t, exported(t, src, tok, exportReq{Categories: []string{catAPIClients}}))) {
		noList := regexp.MustCompile(`(?m)^ *(sources|dsts): \[\]\n`)
		cut += len(noList.FindAll(b, -1))
		files[name] = noList.ReplaceAllString(string(b), "")
	}
	if cut != 2 {
		t.Fatalf("took %d lists out of the file, want 2", cut)
	}
	a, _, tok2 := importApp(t)
	applied(t, postApply(t, a, tok2, zipOf(t, files), importReq{Mode: importAdd}))
	c, ok := a.r().cfg.FindAPIClient("Bot")
	f := config.Ref{Router: a.r().cfg.Routers[0].UID, N: 2}
	if !ok || c.Rights.Sources == nil || c.Rights.AllowsSource(f) || !c.Rights.AllowsDst(f) {
		t.Errorf("Rights %+v", c.Rights)
	}
}

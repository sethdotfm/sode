package app

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/internal/swp08"
)

// The facts that an operator needs after an incident (docs/research/audit-gaps-2026-12-24.md).

func TestSettingsSavesRowMarksAnAssistant(t *testing.T) {
	a := panelsApp(t)
	defer startLog(t, a)()
	cfg := a.r().cfg
	cfg.API.AssistantTakes = true // a Public panel's client can take
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	makePanel(t, a, assistantKey(t, a, "Cy", append(slices.Clone(assistantDefaultScopes), config.ScopeTake)), `{"name":"Lobby","acts":"public"}`)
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

// An export can hold each PIN hash, so the log says who took what out of Sode, and who tried.
func TestExportWritesARow(t *testing.T) {
	a, tok := exportApp(t)
	defer startLog(t, a)()
	req := exportReq{Categories: []string{catUsers, catFilterSets}, IncludePins: true}

	if rec := postExport(t, a, tok, req); rec.Code != 403 {
		t.Fatalf("export of PIN hashes with no recheck: %d", rec.Code)
	}
	if e := lastRow(t, a, "export"); e.Kind != kindCommand || e.Result != "refused" || e.By != "Ada" || !strings.Contains(e.Err, "needs PIN recheck") {
		t.Fatalf("row %+v", e)
	}

	b := exported(t, a, tok, req)
	want := fmt.Sprintf("Users with PIN hashes, Filter sets, %d bytes", len(b))
	if e := lastRow(t, a, "export", 2); e.Result != "ok" || e.By != "Ada" || e.Note != want {
		t.Fatalf("row %+v, want note %q", e, want)
	}

	bo := &client{ip: "10.0.0.8"}
	register(a, bo)
	if err := a.UserUnlockAs(bo, "Bo", "567890"); err != nil {
		t.Fatal(err)
	}
	postExport(t, a, a.issueSessionTab(bo, true), exportReq{Categories: []string{catSettings}})
	if e := lastRow(t, a, "export", 3); e.Result != "refused" || e.By != "Bo" || e.Err == "" {
		t.Fatalf("row %+v", e)
	}
}

func TestOwnExportWritesARow(t *testing.T) {
	a, tok := ownApp(t)
	ownSetup(t, a)
	defer startLog(t, a)()
	b := ownExported(t, a, tok, exportReq{Categories: []string{catPresets}})
	want := fmt.Sprintf("from My user: Presets, %d bytes", len(b))
	if e := lastRow(t, a, "export"); e.By != "Ana" || e.Result != "ok" || e.Note != want {
		t.Fatalf("row %+v, want note %q", e, want)
	}
}

// A category that the request lists two times is in the zip once, and in the row once.
func TestExportNoteNamesEachCategoryOnce(t *testing.T) {
	if got := exportNote(exportReq{Categories: []string{catPresets, catPresets, catFilterSets, catPresets}}, 0); got != "Presets, Filter sets" {
		t.Fatalf("note %q", got)
	}
}

// With no users an export names the browser's address, as the other rows of that browser do.
func TestExportWithNoUsersNamesTheAddress(t *testing.T) {
	a := newTestApp(t)
	defer startLog(t, a)()
	if rec := postExport(t, a, "", exportReq{Categories: []string{catSettings}}); rec.Code != 200 {
		t.Fatalf("export: %d %s", rec.Code, rec.Body)
	}
	if e := lastRow(t, a, "export"); e.By != "192.0.2.1" { // the address httptest gives
		t.Fatalf("row %+v", e)
	}
}

// A failed Step in follows the same rule for the typed name.
func TestFailedStepInRowNamesOnlyAUser(t *testing.T) {
	a := userApp(t, false)
	shortTimers(a)
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.ask("stepIn", 1, map[string]any{"user": "ana", "pin": "9999"})
	if e := lastRow(t, a, "stepIn"); e.Result != "refused" || e.Note != "as Ana" {
		t.Fatalf("row %+v", e)
	}
	typed := strings.Repeat("135790", 100)
	p.ask("stepIn", 2, map[string]any{"user": typed, "pin": "9999"})
	if e := lastRow(t, a, "stepIn", 2); e.Note != "as a name that no user has" || strings.Contains(fmt.Sprintf("%+v", e), "135790") {
		t.Fatalf("row %+v", e)
	}
}

// Past triesLogged in a minute, one row gives the count of an address's other refused tries.
func TestRefusedSignInRowsAreCappedPerAddress(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	c, d := &client{ip: "10.0.0.1"}, &client{ip: "10.0.0.2"}
	registerAll(a, c)
	registerAll(a, d)
	for i := range triesLogged + 5 {
		if i == triesLogged+1 || i == triesLogged+3 {
			a.serveUserUnlock(c, &inMsg{User: "ana", Pin: "9999"})
		} else if i%2 == 0 {
			a.serveUserUnlock(c, &inMsg{User: "nobody", Pin: "9999"})
		} else {
			a.serveStepIn(c, &inMsg{User: "nobody", Pin: "9999"})
		}
	}
	a.serveUserUnlock(d, &inMsg{User: "nobody", Pin: "9999"}) // another address has its own count
	a.flushAuthFails(time.Now().Add(2 * time.Minute))
	a.flushAuthFails(time.Now().Add(3 * time.Minute)) // nothing more to write
	a.commandBy("end", "end", "ok", "", nil)
	lastRow(t, a, "end")
	rows, _, err := a.sent.Page(-1, 200)
	if err != nil {
		t.Fatal(err)
	}
	tries, more := map[string]int{}, []string{}
	for _, e := range rows {
		switch {
		case e.Why != "userSignIn" && e.Why != "stepIn":
		case strings.Contains(e.Note, "more refused"):
			more = append(more, e.By+": "+e.Note)
		default:
			tries[e.By]++
		}
	}
	if tries["10.0.0.1"] != triesLogged || tries["10.0.0.2"] != 1 {
		t.Fatalf("rows per address %v, want %d and 1", tries, triesLogged)
	}
	if len(more) != 1 || more[0] != "10.0.0.1: 5 more refused sign-in tries in a minute, for Ana" {
		t.Fatalf("count rows %q", more)
	}
}

// A row of a failed sign-in names the user it was for. A typed name that no user has can be a PIN in the wrong box,
// so it never goes in a row.
func TestFailedSignInRowNamesTheUserTried(t *testing.T) {
	a := userApp(t, false)
	shortTimers(a)
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.ask("userSignIn", 1, map[string]any{"user": "ana", "pin": "9999"})
	if e := lastRow(t, a, "userSignIn"); e.Result != "refused" || e.Note != "as Ana" {
		t.Fatalf("row %+v", e)
	}
	p.ask("userSignIn", 2, map[string]any{"user": "135790", "pin": "9999"})
	if e := lastRow(t, a, "userSignIn", 2); e.Note != "as a name that no user has" || strings.Contains(fmt.Sprintf("%+v", e), "135790") {
		t.Fatalf("row %+v", e)
	}
	p.ask("userSignIn", 3, map[string]any{"user": "Ana", "pin": "1234"})
	if e := lastRow(t, a, "userSignIn", 3); e.Result != "ok" || e.By != "Ana" || e.Note != "" {
		t.Fatalf("row %+v", e)
	}
	// By is the holder of the Lock whoever types, so the row says where the PIN was typed.
	p.send(map[string]any{"t": "userLock"})
	waitLoggedWhy(t, a, "userLock")
	p.ask("userSignIn", 4, map[string]any{"user": "Ana", "pin": "9999"})
	if e := lastRow(t, a, "userSignIn", 4); e.Result != "refused" || e.By != "Ana" || e.Note != "at the Lock of Ana" {
		t.Fatalf("row %+v", e)
	}
	time.Sleep(2 * a.pinFirstWait)
	p.ask("userSignIn", 5, map[string]any{"user": "Ana", "pin": "1234"})
	if e := lastRow(t, a, "userSignIn", 5); e.Result != "ok" || e.Note != "at the Lock of Ana" {
		t.Fatalf("row %+v", e)
	}
}

func TestRefusedApprovalRowNamesTheApproverTried(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.signIn("Ana", "1234")
	p.saveApproved(1, map[string]any{aKey(a, "address"): "127.0.0.1:9"}, "Ada", "9999")
	if e := lastRow(t, a, "settingsSave"); e.By != "Ana" || e.Note != "Approval by Ada" || e.Err == "" {
		t.Fatalf("row %+v", e)
	}
	p.saveApproved(2, map[string]any{aKey(a, "address"): "127.0.0.1:9"}, "135790", "9999")
	if e := lastRow(t, a, "settingsSave", 2); e.Note != "Approval by a name that no user has" {
		t.Fatalf("row %+v", e)
	}
}

func TestWrongPinOnAnApprovalCardWritesARow(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	ana, ada := dialPeer(t, a), dialPeer(t, a)
	ana.signIn("Ana", "1234")
	ada.signIn("Ada", "2468")
	ada.cardsOn()
	asked(t, ana.askSave(1, map[string]any{aKey(a, "address"): "127.0.0.1:9"}))
	card := ada.until("approvalCard")
	if r := ada.answer(card["request"], true, "9999"); r["ok"] == true {
		t.Fatalf("a wrong PIN approved: %v", r)
	}
	sent := lastRow(t, a, "approvalRequest")
	if e := lastRow(t, a, "approvalAnswer"); e.By != "Ada" || e.Result != "refused" || e.Err == "" || !strings.HasSuffix(e.Note, ", for Ana") || !strings.HasPrefix(sent.Note, strings.TrimSuffix(e.Note, ", for Ana")) {
		t.Fatalf("row %+v after %+v", e, sent)
	}
}

// A take that a lock refused names its destinations: it can be a try at a destination on air.
func TestRefusedTakeRowNamesTheDestinations(t *testing.T) {
	a := userApp(t, true)
	defer startLog(t, a)()
	a.mu.Lock()
	a.firstUnit().router.dstNames[4] = "PGM"
	a.mu.Unlock()
	p := dialPeer(t, a)
	item := func(id, dst int) map[string]any {
		return map[string]any{"id": id, "dst": dst, "src": 1, "levels": []int{1}}
	}
	p.send(map[string]any{"t": "take", "items": []any{item(1, 4), item(2, 5)}})
	if e := lastRow(t, a, "take"); e.Result != "locked" || e.Note != "2 takes: 5 PGM, 6" {
		t.Fatalf("row %+v", e)
	}
	p.send(map[string]any{"t": "take", "items": []any{item(1, 1), item(2, 2), item(3, 3), item(4, 4), item(5, 5), item(6, 6), item(7, 7)}})
	if e := lastRow(t, a, "take", 2); e.Note != "7 takes: 2, 3, 4, 5 PGM, 6 and 2 more" {
		t.Fatalf("row %+v", e)
	}
	p.send(map[string]any{"t": "protectClear", "id": 3, "protect": map[string]any{"dst": 4}})
	if e := lastRow(t, a, "protectClear"); e.Note != "1 destination: 5 PGM" {
		t.Fatalf("row %+v", e)
	}
}

// Rights refuse a take from each kind of caller with one text, which can name only the source.
func TestRightsRefusalRowNamesTheDestinations(t *testing.T) {
	a, _, c := rightsApp(t, config.Rights{Sources: nums(1)})
	defer startLog(t, a)()
	rs := takeResults(t, a, c, []routeReq{{ID: 1, Src: 7, Dst: 5, Levels: []int{1}}, {ID: 2, Src: 7, Dst: 6, Levels: []int{1}}})
	allFailed(t, rs, 2, "source 8")
	if e := lastRow(t, a, "take"); e.Result != "refused" || !strings.HasPrefix(e.Note, "2 routes: 6") || !strings.Contains(e.Note, ", 7") {
		t.Fatalf("row %+v", e)
	}
}

func TestKeyRowSaysAssistantAndExpiry(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.signIn("Ana", "1234")
	exp := time.Now().Add(48 * time.Hour)
	passed(t, "assistant key", p.ask("keyCreate", 1, map[string]any{"pin": "1234", "keyName": "Claude", "expires": exp.UnixMilli(),
		"assistant": map[string]any{"scopes": []string{config.ScopeNames}}}))
	want := `key "Claude" made for Ana, assistant key, expires ` + exp.UTC().Format("2006-01-02 15:04") + " UTC"
	if e := lastRow(t, a, "keyCreate"); e.Note != want {
		t.Fatalf("note %q, want %q", e.Note, want)
	}
	passed(t, "plain key", p.ask("keyCreate", 2, map[string]any{"pin": "1234", "keyName": "Desk"}))
	if e := lastRow(t, a, "keyCreate", 2); e.Note != `key "Desk" made for Ana, never expires` {
		t.Fatalf("note %q", e.Note)
	}
}

// The values stay out: scopes and Rights are Access values, which only an Administrator reads.
func TestMyClientSaveRowNamesTheClientAndWhatChanged(t *testing.T) {
	a, _, c, next := ownClientApp(t)
	defer startLog(t, a)()
	save := func(n int, cl myClientReq, want string) {
		t.Helper()
		if r := send(t, a, c, next, inMsg{T: "myClientSave", ID: 1, MyClient: &cl}, "myClientSaveResult"); r["ok"] != true {
			t.Fatalf("save %d: %v", n, r)
		}
		if e := lastRow(t, a, "myClientSave", n); e.Note != want {
			t.Fatalf("note %q, want %q", e.Note, want)
		}
	}
	save(1, myClientReq{Name: "Bot", Scopes: []string{config.ScopeNames}}, "Bot: made")
	save(2, myClientReq{Name: "Bot", Scopes: []string{config.ScopeNames, config.ScopeTake}}, "Bot: Scopes changed")
	save(3, myClientReq{Name: "Bot", Scopes: []string{config.ScopeNames}, Rights: &config.Rights{Sources: nums(1), Dsts: nums(2)}}, "Bot: Scopes, Rights changed")
	save(4, myClientReq{Name: "Bot", Scopes: []string{config.ScopeNames}}, "Bot: no change")
}

func TestSignOutAllRowNamesTheUser(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.signInRechecked("Ada", "2468")
	passed(t, "sign out all", p.ask("userSignOutAll", 1, map[string]any{"name": "bo"}))
	if e := lastRow(t, a, "userSignOutAll"); e.By != "Ada" || e.Note != "every session of Bo" {
		t.Fatalf("row %+v", e)
	}
}

func TestPinRowTellsARemoveFromAChange(t *testing.T) {
	a := userApp(t, false)
	shortTimers(a)
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.signIn("Ana", "1234")
	if r := p.ask("userSetPin", 1, map[string]any{"old": "9999", "remove": true}); r["ok"] == true {
		t.Fatal("a wrong PIN removed the PIN")
	}
	if e := lastRow(t, a, "userSetPin"); e.Result != "refused" || e.Note != "remove the PIN" {
		t.Fatalf("row %+v", e)
	}
	time.Sleep(2 * a.pinFirstWait)
	passed(t, "change", p.ask("userSetPin", 2, map[string]any{"old": "1234", "new": "8642"}))
	if e := lastRow(t, a, "userSetPin", 2); e.Result != "ok" || e.Note != "set a PIN" {
		t.Fatalf("row %+v", e)
	}
	passed(t, "remove", p.ask("userSetPin", 3, map[string]any{"old": "8642", "remove": true}))
	if e := lastRow(t, a, "userSetPin", 3); e.Result != "ok" || e.Note != "remove the PIN" {
		t.Fatalf("row %+v", e)
	}
}

func TestClearHistoryRowCountsTheEntries(t *testing.T) {
	a := newTestApp(t)
	for range 3 {
		a.record(&logstore.Entry{Src: 1, Dst: 2, OK: true})
	}
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.send(map[string]any{"t": "clearHistory"})
	p.until("historyCleared")
	if e := lastRow(t, a, "clearHistory"); e.Result != "ok" || e.Note != "3 entries" {
		t.Fatalf("row %+v", e)
	}
}

// importRow is the newest Settings saves row, which must be an import.
func importRow(t *testing.T, a *App) logstore.Sent {
	t.Helper()
	e := waitSaves(t, a, 1)[0]
	if e.Why != "import" {
		t.Fatalf("row %+v", e)
	}
	return e
}

func TestRestoreRowSaysWhereItCameFrom(t *testing.T) {
	_, file := backupOf(t, true)
	b := setupApp(t)
	defer startLog(t, b)()
	_, key := restoreKey(t, b)
	restored(t, postRestore(t, b, key, file, ""))
	if e := importRow(t, b); e.By != "192.0.2.1" || e.Note != "restore in the setup wizard" {
		t.Fatalf("row %+v", e)
	}
}

func TestImportWithNoUsersNamesTheAddress(t *testing.T) {
	a := newTestApp(t)
	defer startLog(t, a)()
	file := postExport(t, a, "", exportReq{Categories: []string{catSettings}}).Body.Bytes()
	applied(t, postApply(t, a, "", file, importReq{Mode: importAdd, Categories: []string{catSettings}}))
	if e := importRow(t, a); e.By != "192.0.2.1" {
		t.Fatalf("row %+v", e)
	}
}

func TestOwnImportRowSaysMyUser(t *testing.T) {
	a, tok := ownApp(t)
	ownSetup(t, a)
	defer startLog(t, a)()
	file := ownExported(t, a, tok, exportReq{Categories: []string{catPresets}})
	ownApplied(t, a, tok, file, importReq{Mode: importAdd, Categories: []string{catPresets}})
	if e := importRow(t, a); e.By != "Ana" || e.Note != "into My user" {
		t.Fatalf("row %+v", e)
	}
}

func TestImportRowCountsWhatWasNotWritten(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	plan := &importPlan{Categories: map[string]*importCat{catPanels: {Items: []importItem{{Key: "p1", Name: "Desk"}, {Key: "p2", Name: "Truck"}}}}}
	a.recordImport(Actor{Kind: actorUser, Name: "Ada"}, importAdd, plan, map[string]string{"p1": "disk full"}, "")
	if e := importRow(t, a); e.Note != "1 item not written" {
		t.Fatalf("row %+v", e)
	}
}

// A shared list is saved as a whole, so the row says which of it changed.
func TestListRowsNameWhatChanged(t *testing.T) {
	a, _, _ := importApp(t)
	cfg := a.r().cfg
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.signInRechecked("Ada", "2468")
	n := map[string]int{}
	save := func(why, field string, list any, want string) {
		t.Helper()
		n[why]++
		passed(t, why, p.ask(why, 1, map[string]any{field: list}))
		if e := lastRow(t, a, why, n[why]); e.Note != want {
			t.Fatalf("note %q, want %q", e.Note, want)
		}
	}
	show, other := showPreset(cfg, "Show", "MON 4"), otherPreset(cfg)
	show.ID, other.ID = "p1", "p2"
	save("presets", "presets", []config.Preset{show, other}, "2 presets: added Show, Other")
	// A new name on the router is not a change to a preset.
	a.mu.Lock()
	a.firstUnit().router.srcNames[3] = "CAM 3B"
	a.mu.Unlock()
	save("presets", "presets", []config.Preset{other, show}, "2 presets: order changed")
	moved := show
	moved.Items = other.Items
	save("presets", "presets", []config.Preset{moved}, "1 preset: changed Show; removed Other")
	save("presets", "presets", []config.Preset{moved}, "1 preset: no change")

	cams := config.FilterSet{ID: "f1", Name: "Cams", Src: "CAM", Sode: true, Ext: true}
	save("filterSets", "sets", []config.FilterSet{cams}, "1 set: added Cams")
	cams.Name = "Cameras"
	save("filterSets", "sets", []config.FilterSet{cams}, "1 set: changed Cameras")
	save("filterSets", "sets", []config.FilterSet{}, "0 sets: removed Cameras")
}

func TestPanelUpdateRowNamesWhatChanged(t *testing.T) {
	a := panelsApp(t)
	key := userKey(t, a, "Ana")
	id := makePanel(t, a, key, `{"name":"Desk","type":"buttons","acts":"session","rows":2,"cols":2,"pages":[{"cells":[]}],"settings":{"askInstanceName":true}}`)
	defer startLog(t, a)()
	n := 0
	save := func(edit func(m map[string]any), want string) {
		t.Helper()
		n++
		m := apiBody(t, apiSend(a, "GET", "/api/v1/panels/"+id, key, ""))
		edit(m)
		b, _ := json.Marshal(m)
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, key, string(b)); rec.Code != 200 {
			t.Fatalf("save %d: %d %s", n, rec.Code, rec.Body)
		}
		if e := lastRow(t, a, "panelUpdate", n); e.Note != want {
			t.Fatalf("note %q, want %q", e.Note, want)
		}
	}
	save(func(m map[string]any) { m["name"] = "Truck" }, "panel "+id+" Truck: renamed from Desk")
	save(func(m map[string]any) { m["acts"] = "both" }, "panel "+id+" Truck: sign-in session to both")
	save(func(m map[string]any) { m["rows"] = 3; m["share"] = map[string]any{"mode": "everyone"} }, "panel "+id+" Truck: sharing, layout")
	save(func(m map[string]any) { m["clientRights"] = config.Rights{Sources: nums(1), Dsts: nums(2)} }, "panel "+id+" Truck: Rights")
	save(func(map[string]any) {}, "panel "+id+" Truck: no change")
}

// A panel key on a computer outside its allowed networks can be a copied key.
func TestKeyOutsideItsNetworksWritesARow(t *testing.T) {
	a, _, cy, id := keyedPanel(t)
	secret, _ := mintKey(t, a, cy, id)
	putNetworks(a, cy, id, `["192.0.2.0/24"]`)
	defer startLog(t, a)()
	for range 3 {
		apiDoFrom(a, "198.51.100.9:4000", "GET", "/api/v1/tally", secret, nil)
	}
	a.flushAuthFails(time.Now().Add(2 * time.Minute))
	a.flushAuthFails(time.Now().Add(3 * time.Minute))
	c, _ := clientOfPanel(a.r().cfg, mustPanel(t, a, id))
	e := lastRow(t, a, "networkRefused")
	if e.Kind != "api" || e.Result != "refused" || e.By != "198.51.100.9" || e.Note != "3 calls in a minute with a key or a setup link of "+c.Name {
		t.Fatalf("row %+v", e)
	}
	if b, _ := json.Marshal(e); strings.Contains(string(b), secret) {
		t.Fatal("the row holds the key")
	}
}

func TestSettingsSaveRowNamesTheRefusedFields(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.signIn("Ada", "2468") // no PIN recheck
	p.saveLive(a, 1, map[string]any{"hiddenDsts": "Truck A", aKey(a, "address"): "127.0.0.1:9"})
	e := lastRow(t, a, "settingsSave")
	if e.Note != "1 of 2 fields saved; not saved: Router A: Address (needs PIN recheck)" {
		t.Fatalf("note %q", e.Note)
	}
	p.ask("settingsSave", 2, map[string]any{"fields": map[string]any{"135790": map[string]any{"value": 1, "version": ""}}})
	if e := lastRow(t, a, "settingsSave", 2); e.Note != "0 of 1 field saved; not saved: unknown field (Role)" {
		t.Fatalf("note %q", e.Note)
	}
}

func TestAutoLockWritesARow(t *testing.T) {
	a := userApp(t, false)
	clk := useFakeClock(a)
	setAutoLock(t, a, 5, "")
	defer startLog(t, a)()
	c := &client{ip: "10.0.0.1"}
	register(a, c)
	a.Hi(c, "panel", "")
	if err := a.UserUnlock(c, "1234"); err != nil {
		t.Fatal(err)
	}
	a.idleSweep()
	clk.pass(6 * time.Minute)
	a.idleSweep()
	a.idleSweep()
	if e := lastRow(t, a, "userLock"); e.By != "Ana" || e.Result != "ok" || e.Note != "auto-lock" {
		t.Fatalf("row %+v", e)
	}
	time.Sleep(50 * time.Millisecond)
	n := 0
	for _, e := range logged(t, a) {
		if e.Why == "userLock" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d rows for one Lock", n)
	}
}

func TestStartRowNamesTheBuild(t *testing.T) {
	for _, e := range serverRows(t, newTestApp(t)) {
		if e.Result == "start" && e.Note != "Sode "+BuildLabel() {
			t.Fatalf("row %+v", e)
		}
	}
}

// The keys come from the browser, and a panic in a save ends Sode.
func TestUnsavedNoteTakesAnyKey(t *testing.T) {
	cfg := userApp(t, false).r().cfg
	for _, key := range []string{"", "/", "user/", "user/x/role", "user/new:1/add", "client/", "client/x", "client//scopes", "client/x/scopes",
		"client/new:1/add", "router/", "router/x/levels", "router/new:1/add", routersOrderKey, swapKey, "135790"} {
		got := unsavedNote(map[string]fieldResult{key: {Reason: reasonInvalid}}, cfg)
		if !strings.HasPrefix(got, "; not saved: ") || strings.Contains(got, "135790") {
			t.Errorf("%q: %q", key, got)
		}
		itemLabel(key, cfg, cfg)
	}
}

func TestPushAndArtworkRows(t *testing.T) {
	a := panelsApp(t)
	key := userKey(t, a, "Ana")
	body := `","type":"buttons","acts":"session","rows":2,"cols":2,"pages":[{"cells":[]}]}`
	src, dst := makePanel(t, a, key, `{"name":"Desk`+body), makePanel(t, a, key, `{"name":"Truck`+body)
	defer startLog(t, a)()
	if rec := apiSend(a, "POST", "/api/v1/panels/"+src+"/push", key, `{"targets":["`+dst+`"]}`); rec.Code != 200 {
		t.Fatalf("push: %d %s", rec.Code, rec.Body)
	}
	if e := lastRow(t, a, "panelPush"); e.Note != "panel "+src+" Desk to "+dst+" Truck" {
		t.Fatalf("note %q", e.Note)
	}
	rec := apiSendRaw(a, "POST", "/api/v1/panels/"+src+"/artwork", key, []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
	if rec.Code/100 != 2 {
		t.Fatalf("artwork: %d %s", rec.Code, rec.Body)
	}
	art := apiBody(t, rec)["id"].(string)
	if e := lastRow(t, a, "panelArtAdd"); e.By == "" || e.Note != "panel "+src+" Desk, image/svg+xml, 41 bytes" {
		t.Fatalf("row %+v", e)
	}
	if rec := apiSend(a, "DELETE", "/api/v1/panels/"+src+"/artwork/"+art, key, ""); rec.Code/100 != 2 {
		t.Fatalf("delete: %d", rec.Code)
	}
	if e := lastRow(t, a, "panelArtDelete"); e.Note != "panel "+src+" Desk" {
		t.Fatalf("row %+v", e)
	}
}

func TestProfileSaveRowNamesTheParts(t *testing.T) {
	a := userApp(t, false)
	defer startLog(t, a)()
	p := dialPeer(t, a)
	p.signIn("Ana", "1234")
	passed(t, "profile", p.ask("profileSave", 1, map[string]any{"name": "Ana", "prefs": map[string]string{"theme": "dark"}, "presets": []any{}}))
	if e := lastRow(t, a, "profileSave"); e.Note != "Ana: Preferences, Presets, 1 item" {
		t.Fatalf("note %q", e.Note)
	}
}

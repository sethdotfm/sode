package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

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

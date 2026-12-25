package logstore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// These tests pin the bytes that the four stores write. Each store keeps its file format across releases, so a change
// here is a change to a stored file.

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func fullEntry() Entry {
	n := func(i int) *int { return &i }
	return Entry{Time: time.Date(2026, 3, 4, 5, 6, 7, 8000000, time.UTC), Client: "Ana (Panel 21)",
		Actor:     &Actor{Kind: "user", Name: "Ana", Key: "Panel 21", Owner: "Bo", Via: "desk"},
		BrowserOf: "10.0.0.9", Src: 3, SrcName: "CAM 4", Dst: 7, DstName: "MON 8", Levels: []int{1, 2},
		Prev: [][2]int{{1, -1}, {2, 5}}, OK: false, Err: "nak", Undo: n(4), Retry: n(5), Failed: []int{2},
		Now: [][2]int{{2, -1}}, Already: []int{1}, Group: "g1", GroupN: 2, Preset: "Show", PresetID: "p1", Ext: true,
		FollowGroup: "g0", Follow: n(1), Found: true, Late: []int{2}, Unsent: []int{3}, SendErr: "down", Cut: true,
		Panel: "Wall", PanelID: "pa", Instance: "Front", Router: "r1", RouterTitle: "Ultrix", Protect: "set",
		Still: []int{1}, HoldKind: "protect", Device: 9, Tie: "t1",
		Origin: &TieEnd{Router: "r0", N: 2, Name: "SRC 3"},
		Hops: []TieHop{{Router: "r0", Src: 2, Dst: 10, Levels: []int{1}, Tie: "t1", TieName: "TIE 3", Entry: n(6),
			Result: "connected", Prev: [][2]int{{1, 4}}, Late: true,
			OneOff: &TieOneOff{From: TieEnd{Router: "r0", N: 10}, To: TieEnd{Router: "r1", N: 3, Name: "IN 4"}, By: "Ana"}}},
		ViaPrev:    []ViaLevel{{Level: 1}},
		Also:       []TieAlso{{Router: "r2", N: 1, Name: "OUT 2", Via: []TieRef{{ID: "t1", Name: "TIE 3", OneOff: true}}}},
		AlsoOthers: 2}
}

const fullEntryLine = `{"id":0,"time":"2026-03-04T05:06:07.008Z","client":"Ana (Panel 21)","actor":{"kind":"user","name":"Ana","key":"Panel 21","owner":"Bo","via":"desk"},"browserOf":"10.0.0.9","src":3,"srcName":"CAM 4","dst":7,"dstName":"MON 8","levels":[1,2],"prev":[[1,-1],[2,5]],"ok":false,"err":"nak","undo":4,"retry":5,"failed":[2],"now":[[2,-1]],"already":[1],"group":"g1","groupN":2,"preset":"Show","presetId":"p1","ext":true,"followGroup":"g0","follow":1,"found":true,"late":[2],"unsent":[3],"sendErr":"down","cut":true,"panel":"Wall","panelId":"pa","instance":"Front","router":"r1","routerTitle":"Ultrix","protect":"set","still":[1],"holdKind":"protect","device":9,"tie":"t1","origin":{"router":"r0","n":2,"name":"SRC 3"},"hops":[{"router":"r0","src":2,"dst":10,"levels":[1],"tie":"t1","tieName":"TIE 3","entry":6,"result":"connected","prev":[[1,4]],"late":true,"oneOff":{"from":{"router":"r0","n":10},"to":{"router":"r1","n":3,"name":"IN 4"},"by":"Ana"}}],"viaPrev":[{"level":1,"origin":null,"via":null,"mixed":false,"nothing":false,"unknown":"","loop":false}],"also":[{"router":"r2","n":1,"name":"OUT 2","via":[{"id":"t1","name":"TIE 3","oneOff":true}]}],"alsoOthers":2}` + "\n"

func TestHistoryFileBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.jsonl")
	h, err := OpenHistory(path)
	if err != nil {
		t.Fatal(err)
	}
	e := fullEntry()
	if err := h.Append(&e); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, path); got != fullEntryLine {
		t.Fatalf("history line\n got %s\nwant %s", got, fullEntryLine)
	}
}

func TestCommLogFileBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sent.jsonl")
	l, err := OpenSentLog(path, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	e := Sent{Time: time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC), Kind: "connect", Cmd: 0x82, Level: 1, Wire: 0, Dst: 7,
		DstName: "MON 8", Src: 3, SrcName: "CAM 4", By: "10.0.0.9", Why: "take", Tries: 2, Result: "ack", Err: "slow",
		Hex: "10 02", Note: "n", AckMs: 12.5, Router: "r1", RouterTitle: "Ultrix"}
	if err := l.Append(&e); err != nil {
		t.Fatal(err)
	}
	want := `{"seq":0,"time":"2026-03-04T05:06:07Z","kind":"connect","cmd":130,"level":1,"wire":0,"dst":7,"dstName":"MON 8","src":3,"srcName":"CAM 4","by":"10.0.0.9","why":"take","tries":2,"result":"ack","err":"slow","hex":"10 02","note":"n","ackMs":12.5,"router":"r1","routerTitle":"Ultrix"}` + "\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("Communication Log line\n got %s\nwant %s", got, want)
	}
	ev := Sent{Time: e.Time, Kind: "command", Cmd: -1, Wire: -1, Dst: -1, Src: -1, By: "Ana", Why: "userSignIn", Result: "ok",
		Addr: "10.0.0.9", AddrProxy: true, ClientAddr: true}
	if err := l.Append(&ev); err != nil {
		t.Fatal(err)
	}
	want = `{"seq":1,"time":"2026-03-04T05:06:07Z","kind":"command","cmd":-1,"level":0,"wire":-1,"dst":-1,"src":-1,"by":"Ana","why":"userSignIn","tries":0,"result":"ok","hex":"","addr":"10.0.0.9","addrProxy":true,"clientAddr":true}` + "\n"
	if got := readFile(t, strings.TrimSuffix(path, ".jsonl")+".events.jsonl"); got != want {
		t.Fatalf("event row line\n got %s\nwant %s", got, want)
	}
}

func TestSaveLogFileBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings-saves.jsonl")
	c := &clock{time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)}
	l, err := openSaveLog(path, c.now, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	e := Sent{Seq: 4, Time: c.t, Kind: "settings", Cmd: -1, Wire: -1, Dst: -1, Src: -1, Why: "import", By: "Ada", Result: "ok",
		Save: &SettingsSave{Fields: []SavedField{{Topic: "t", Section: "s", SectionID: "si", Key: "k", Label: "l",
			Old: []byte(`"a"`), New: []byte(`"b"`), Added: []json.RawMessage{json.RawMessage(`1`)}, Removed: []json.RawMessage{json.RawMessage(`2`)}, Changed: true, Note: "n"}},
			Approver: "Bo", Preset: "Ops", Critical: true, Interruptions: []string{"i"}, HiddenInterruptions: 1,
			Import: &ImportSave{Mode: "add", Categories: []ImportCount{{Category: "presets", Added: 1, Updated: 2, Kept: 3,
				Removed: 4, Broken: 5, Refused: true}}}}}
	if err := l.Append(&e); err != nil {
		t.Fatal(err)
	}
	want := `{"seq":4,"time":"2026-03-04T05:06:07Z","kind":"settings","cmd":-1,"level":0,"wire":-1,"dst":-1,"src":-1,"by":"Ada","why":"import","tries":0,"result":"ok","hex":"","id":1,"save":{"fields":[{"topic":"t","section":"s","sectionId":"si","key":"k","label":"l","old":"a","new":"b","added":[1],"removed":[2],"changed":true,"note":"n"}],"approver":"Bo","preset":"Ops","critical":true,"interruptions":["i"],"hiddenInterruptions":1,"import":{"mode":"add","categories":[{"category":"presets","added":1,"updated":2,"kept":3,"removed":4,"broken":5,"refused":true}]}}}` + "\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("saves log line\n got %s\nwant %s", got, want)
	}
}

func TestUptimeFileBytes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "uptime.jsonl")
	c := &clock{time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)}
	u, err := openUptime(path, c.now)
	if err != nil {
		t.Fatal(err)
	}
	c.add(time.Second)
	u.State(true)
	u.Note(Sent{Result: "nak", Tries: 3})
	u.Note(Sent{Result: "ack", Tries: 1, AckMs: 400})
	c.add(time.Minute)
	u.Stop()
	want := `{"t":1772600767000,"s":"down"}` + "\n" + `{"t":1772600768000,"s":"up"}` + "\n" +
		`{"t":1772600828000,"s":"off"}` + "\n" + `{"m":29543346,"bad":1,"slow":1}` + "\n"
	if got := readFile(t, path); got != want {
		t.Fatalf("uptime file\n got %s\nwant %s", got, want)
	}
	if got := readFile(t, path+".alive"); got != "2026-03-04T05:06:07Z" {
		t.Fatalf("alive stamp %q", got)
	}
}

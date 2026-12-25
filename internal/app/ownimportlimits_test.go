package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	goruntime "runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"gopkg.in/yaml.v3"
)

const ownManifest = "format: 1\nsode: 2.0.0\nrouters: []\ncategories: [users]\n"

// ownRefused sends the file to the check and to the apply. Each must refuse it.
func ownRefused(t *testing.T, a *App, tok string, file []byte, code int, want string) {
	t.Helper()
	for _, path := range []string{"/api/own/import", "/api/own/import/apply"} {
		rec := ownMultipart(t, a, tok, path, file, importReq{Mode: importAdd})
		if rec.Code != code || dig(apiBody(t, rec), "error", "code") != want {
			t.Errorf("%s: %d %.300s, want %d %s", path, rec.Code, rec.Body.String(), code, want)
		}
	}
	if ents, _ := filepathGlob(a.stagesDir()); len(ents) != 0 {
		t.Errorf("staging directories left: %v", ents)
	}
}

func TestOwnImportRefusesAFileOverItsLimits(t *testing.T) {
	a, tok := ownApp(t)
	pad := strings.Repeat("#"+strings.Repeat("x", 99)+"\n", int(ownMaxUnpacked)/100+1)
	t.Run("unpacked", func(t *testing.T) {
		ownRefused(t, a, tok, zipOf(t, map[string]string{"manifest.yaml": ownManifest, "users.yaml": "users: []\n" + pad}), 413, "too_large")
	})
	t.Run("the files together", func(t *testing.T) {
		half := pad[:len(pad)*3/5]
		ownRefused(t, a, tok, zipOf(t, map[string]string{"manifest.yaml": ownManifest, "users.yaml": half + "\n", "routers.yaml": half + "\n"}), 413, "too_large")
	})
	t.Run("manifest beside an unknown entry", func(t *testing.T) {
		ownRefused(t, a, tok, zipOf(t, map[string]string{"manifest.yaml": ownManifest + pad, "another.yaml": ""}), 400, "bad_file")
	})
	t.Run("one profile", func(t *testing.T) {
		big := "users: [{name: Ana, profile: {prefs: {pad: " + strings.Repeat("x", config.MaxProfileBytes) + "}}}]\n"
		ownRefused(t, a, tok, zipOf(t, map[string]string{"manifest.yaml": ownManifest, "users.yaml": big}), 413, "too_large")
	})
	t.Run("a YAML alias", func(t *testing.T) {
		ownRefused(t, a, tok, zipOf(t, map[string]string{"manifest.yaml": ownManifest, "users.yaml": "users: [&u {name: Ana}, *u]\n"}), 400, "bad_file")
	})
	t.Run("upload", func(t *testing.T) {
		defer func(n int64) { ownMaxUpload = n }(ownMaxUpload)
		ownMaxUpload = 100
		ownRefused(t, a, tok, zipOf(t, map[string]string{"manifest.yaml": ownManifest, "users.yaml": "users: []\n"}), 413, "too_large")
	})
	// Inside the size limits, with more values than an export has.
	list := func(open, entry, end string) string {
		return open + strings.Repeat(entry, (int(ownMaxUnpacked)-1000)/len(entry)) + end
	}
	keys := ""
	for i := range ownMaxKeys + 1 {
		keys += fmt.Sprintf("k%d: 1, ", i)
	}
	for _, c := range []struct{ name, file, text string }{
		{"empty users in one line", "users.yaml", list("users: [", "{},", "]\n")},
		{"empty users in rows", "users.yaml", list("users:\n", "- {}\n", "")},
		{"empty routers", "routers.yaml", list("routers: [", "{},", "]\n")},
		{"users over the cap", "users.yaml", "users: [" + strings.Repeat("{},", config.MaxUsers+1) + "]\n"},
		{"routers over the cap", "routers.yaml", "routers: [" + strings.Repeat("{},", ownMaxRouters+1) + "]\n"},
		{"a mapping with many keys", "users.yaml", "users: [{name: Ana, " + keys + "}]\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			var was, now goruntime.MemStats
			goruntime.ReadMemStats(&was)
			ownRefused(t, a, tok, zipOf(t, map[string]string{"manifest.yaml": ownManifest, c.file: c.text}), 413, "too_large")
			goruntime.ReadMemStats(&now)
			// All that both requests allocated, so more than the peak.
			if mib := (now.TotalAlloc - was.TotalAlloc) >> 20; mib > 50 {
				t.Errorf("the refusal allocated %d MiB", mib)
			}
		})
	}
	t.Run("a long list of faults", func(t *testing.T) {
		rec := ownMultipart(t, a, tok, "/api/own/import", zipOf(t, map[string]string{"manifest.yaml": ownManifest,
			"users.yaml": "users: [{name: Ana, profile: {presets: [" + strings.Repeat("1,", 10000) + "]}}]\n"}), importReq{Mode: importAdd})
		if rec.Code != 400 || rec.Body.Len() > 2000 {
			t.Errorf("%d, %d bytes", rec.Code, rec.Body.Len())
		}
	})
}

// A backup from an Administrator holds much that an own import does not read. Its size does not count.
func TestOwnImportReadsOwnItemsFromALargeBackup(t *testing.T) {
	a, tok := ownApp(t)
	ownSetup(t, a)
	files := map[string]string{}
	for name, b := range unzipAll(t, ownExported(t, a, tok, exportReq{Categories: []string{catProfile, catPresets, catFilterSets}})) {
		files[name] = string(b)
	}
	pad := strings.Repeat("#"+strings.Repeat("x", 99)+"\n", int(ownMaxUnpacked)/100+1)
	for name := range maps.Clone(files) {
		if strings.HasPrefix(name, "names/") && !strings.HasSuffix(name, "/") {
			files[name] += pad
		}
	}
	files["panels.yaml"] = pad
	got := ownChecked(t, a, tok, zipOf(t, files), importReq{Mode: importAdd})
	if got.From != "Ana" || len(got.Plan.Categories[catPresets].Items) != 2 {
		t.Fatalf("from %q, plan %+v", got.From, got.Plan)
	}
}

// slowOwnImport starts an own import over HTTP and holds its file part open.
func slowOwnImport(t *testing.T, url, tok string) (end func(), answer chan int) {
	t.Helper()
	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)
	r, _ := http.NewRequest("POST", url+"/api/own/import", pr)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	r.Header.Set(sessionHeader, tok)
	answer = make(chan int, 1)
	go func() {
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			answer <- 0
			return
		}
		res.Body.Close()
		answer <- res.StatusCode
	}()
	plan, _ := mw.CreateFormField("plan")
	json.NewEncoder(plan).Encode(importReq{Mode: importAdd})
	file, _ := mw.CreateFormFile("file", "export.zip")
	fmt.Fprint(file, "PK")
	return func() { pw.CloseWithError(io.ErrUnexpectedEOF) }, answer
}

func TestOwnImportHasATimeLimit(t *testing.T) {
	defer func(d time.Duration) { ownImportTime = d }(ownImportTime)
	ownImportTime = 200 * time.Millisecond
	a, tok := ownApp(t)
	srv := httptest.NewServer(a.Handler(fstest.MapFS{}))
	defer srv.Close()
	end, answer := slowOwnImport(t, srv.URL, tok)
	defer end()
	select {
	case code := <-answer:
		if code != http.StatusRequestTimeout {
			t.Fatalf("answer %d, want 408", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the import still waits for its file")
	}
}

func TestOwnImportOneAtATimePerUser(t *testing.T) {
	defer func(d time.Duration) { ownImportWait = d }(ownImportWait)
	ownImportWait = 50 * time.Millisecond
	a, tok := ownApp(t)
	ownSetup(t, a)
	file := ownExported(t, a, tok, exportReq{Categories: []string{catPresets}})
	srv := httptest.NewServer(a.Handler(fstest.MapFS{}))
	defer srv.Close()
	end, answer := slowOwnImport(t, srv.URL, tok)
	defer end()
	waitFor(t, "the first import", func() bool {
		a.ownImports.mu.Lock()
		defer a.ownImports.mu.Unlock()
		return len(a.ownImports.users) == 1
	})
	busy := ownMultipart(t, a, tok, "/api/own/import", file, importReq{Mode: importAdd})
	if busy.Code != 409 || !bytes.Contains(busy.Body.Bytes(), []byte(`"busy"`)) {
		t.Fatalf("second import: %d %s", busy.Code, busy.Body)
	}
	ada := adaToken(t, a)
	if rec := ownMultipart(t, a, ada, "/api/own/import", file, importReq{Mode: importAdd}); rec.Code != 200 {
		t.Fatalf("another user waits too: %d %s", rec.Code, rec.Body)
	}
	end()
	<-answer
	ownImportWait = 5 * time.Second
	ownChecked(t, a, tok, file, importReq{Mode: importAdd})
}

// The largest profiles that Sode saves pass the limits, also many of them in one backup.
func TestOwnImportReadsTheLargestProfiles(t *testing.T) {
	a, tok := ownApp(t)
	uid := a.r().cfg.DefaultRouter().UID
	levels := []int{}
	for l := range config.MaxPresetLevelNum {
		levels = append(levels, l+1)
	}
	full := func(items, dsts int, lv []int) config.Profile {
		p := config.Profile{}
		for i := range 30 {
			p.FilterSets = append(p.FilterSets, config.FilterSet{Name: fmt.Sprintf("Set %d", i), Src: "CAM", Dst: "MON"})
		}
		for i := range config.MaxPalettePins {
			p.PalettePins = append(p.PalettePins, fmt.Sprintf("source:%s:%d", uid, i))
		}
		for i := range config.MaxPresets {
			q := config.Preset{ID: fmt.Sprintf("p-%d", i), Name: fmt.Sprintf("Preset %d", i)}
			for n := range items {
				it := config.PresetItem{Src: config.Ref{Router: uid, N: n}, Levels: lv}
				for d := range dsts {
					it.Dsts = append(it.Dsts, config.Ref{Router: uid, N: n*dsts + d, Name: "MON"})
				}
				q.Items = append(q.Items, it)
			}
			p.Presets = append(p.Presets, q)
			if b, _ := json.Marshal(p); len(b) > config.MaxProfileBytes {
				p.Presets = p.Presets[:i]
				break
			}
		}
		if b, _ := json.Marshal(p); len(b) < config.MaxProfileBytes*3/4 {
			t.Fatalf("the profile has only %d bytes", len(b))
		}
		return p
	}
	usual, many := full(2, 10, levels[:4]), full(5, 1, levels)
	users := []config.User{{Name: "Ana", Profile: many}}
	for i := range 6 {
		users = append(users, config.User{Name: fmt.Sprintf("User %d", i), Profile: usual})
	}
	for what, us := range map[string][]config.User{"one": users[:1], "seven": append(users[1:], config.User{Name: "Ana", Profile: usual})} {
		b, err := yaml.Marshal(exportUsers{Users: us})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: %d bytes, %d marks", what, len(b), yamlMarks(b))
		manifest := "format: 1\nsode: 2.0.0\nrouters: [{uid: " + uid + ", prefix: R1}]\ncategories: [users]\n"
		if rec := ownMultipart(t, a, tok, "/api/own/import", zipOf(t, map[string]string{"manifest.yaml": manifest, "users.yaml": string(b)}), importReq{Mode: importAdd}); rec.Code != 200 {
			t.Errorf("%s: %d %.300s", what, rec.Code, rec.Body)
		}
	}
}

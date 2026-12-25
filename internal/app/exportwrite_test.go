package app

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"testing/fstest"
)

// bigPNG is a PNG header with n bytes after it that do not pack.
func bigPNG(n int) []byte {
	b := append(imgBytes("png", 1, 1), make([]byte, n)...)
	rand.Read(b[len(b)-n:])
	return b
}

// panelWithArt has one image of each data.
func panelWithArt(t *testing.T, a *App, name string, images ...[]byte) Panel {
	t.Helper()
	p, err := a.panels.create(Panel{Name: name, Rows: 1, Cols: 1, Pages: []PanelPage{{ID: "pg-1", Enabled: true}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range images {
		if _, _, err := a.panels.addArt(p.ID, b, "image/png"); err != nil {
			t.Fatal(err)
		}
	}
	p, _ = a.panels.Get(p.ID)
	return p
}

// A full Sode: each panel, the Icon library and Default artwork at its artwork total.
func TestUploadCapHoldsAllThatTheStoresHold(t *testing.T) {
	if most := int64(panelMax+1)*panelArtTotal + iconLibTotal; exportMaxUpload < most || fullLimits(most).total < most+int64(len(exportCategories))*exportMaxEntry {
		t.Fatalf("the upload cap %d is under the %d bytes of artwork that the stores hold", exportMaxUpload, most)
	}
}

// What an entry unpacks to counts against the size of the zip, so a backup with much artwork imports.
func TestExportWithMuchArtworkImports(t *testing.T) {
	defer func(n int64) { exportMaxTotal = n }(exportMaxTotal)
	exportMaxTotal = 64 << 10
	a, tok := exportApp(t)
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><!--` + string(bytes.Repeat([]byte("a"), 300<<10)) + `--></svg>`)
	if _, err := a.icons.add("Star", svg, "image/svg+xml"); err != nil {
		t.Fatal(err)
	}
	panelWithArt(t, a, "Desk", bigPNG(200<<10))
	rec := postExport(t, a, tok, exportReq{Categories: []string{catPanels, catArtwork}})
	if rec.Code != 200 {
		t.Fatalf("export: %d %s", rec.Code, rec.Body)
	}
	if rec := postImport(t, a, tok, rec.Body.Bytes()); rec.Code != 200 {
		t.Fatalf("import: %d %s", rec.Code, rec.Body)
	}
}

func TestExportRefusesAFileThatWouldNotImport(t *testing.T) {
	a, tok := exportApp(t)
	panelWithArt(t, a, "Desk", bigPNG(4000), bigPNG(4000))
	defer func(n int64) { exportMaxUpload = n }(exportMaxUpload)
	exportMaxUpload = 5000
	if rec := postExport(t, a, tok, exportReq{Categories: []string{catPanels}}); rec.Code != 400 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := getItems(t, a, tok); rec.Code != 200 {
		t.Fatalf("the list to pick fewer items from: %d %s", rec.Code, rec.Body)
	}
}

// writeHook runs first at the first write.
type writeHook struct {
	io.Writer
	first func()
}

func (w *writeHook) Write(b []byte) (int, error) {
	if w.first != nil {
		w.first()
		w.first = nil
	}
	return w.Writer.Write(b)
}

// Sode reads an image only when its entry goes out, and the size says each byte in advance.
func TestExportReadsImagesAsItWrites(t *testing.T) {
	a, _ := exportApp(t)
	p := panelWithArt(t, a, "Desk", bigPNG(20<<10), bigPNG(20<<10))
	req := exportReq{Categories: []string{catPanels}}
	plan, err := a.planExport(req)
	if err != nil {
		t.Fatal(err)
	}
	size, err := plan.size()
	var out bytes.Buffer
	if err != nil || plan.write(&out) != nil || int64(out.Len()) != size {
		t.Fatalf("size %d (%v), wrote %d", size, err, out.Len())
	}
	last := filepath.Join(a.panels.Dir(), p.ID+".art", p.Art[1].ID)
	gone := &writeHook{&bytes.Buffer{}, func() { os.Remove(last) }}
	if err := plan.write(gone); err == nil {
		t.Fatal("an image that went during the export gave no error")
	}
}

// hookedRecorder is a response whose first body write runs a hook.
type hookedRecorder struct {
	*httptest.ResponseRecorder
	hook *writeHook
}

func (r hookedRecorder) Write(b []byte) (int, error) { return r.hook.Write(b) }

// The connection is cut, so the browser reports a failed download and keeps no file.
func TestExportCutShortFailsTheDownload(t *testing.T) {
	a, tok := exportApp(t)
	defer startLog(t, a)()
	p := panelWithArt(t, a, "Desk", bigPNG(20<<10), bigPNG(20<<10))
	body, _ := json.Marshal(exportReq{Categories: []string{catPanels}})
	r := httptest.NewRequest("POST", "/api/export", bytes.NewReader(body))
	r.Header.Set(sessionHeader, tok)
	rec := httptest.NewRecorder()
	last := filepath.Join(a.panels.Dir(), p.ID+".art", p.Art[1].ID)
	defer func() {
		if got := recover(); got != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler", got)
		}
		if n, _ := strconv.Atoi(rec.Header().Get("Content-Length")); n < 40<<10 {
			t.Errorf("Content-Length %d", n)
		}
		if e := lastRow(t, a, "export", 2); e.Result != "error" || e.Err == "" {
			t.Errorf("no error row for the cut export: %+v", e)
		}
	}()
	a.Handler(fstest.MapFS{}).ServeHTTP(hookedRecorder{rec, &writeHook{rec, func() { os.Remove(last) }}}, r)
}

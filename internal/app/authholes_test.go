package app

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

func pinHashesIn(t *testing.T, zipBody []byte) int {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(zipBody), int64(len(zipBody)))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		n += strings.Count(string(b), "pbkdf2-sha256$")
	}
	return n
}

// A browser left signed in as an Administrator does not hand out PIN hashes, which can be attacked offline.
func TestExportWithPinsNeedsPinRecheck(t *testing.T) {
	a := userApp(t, false)
	p := dialPeer(t, a)
	p.signIn("Ada", "2468")
	tok, _ := p.ask("exportSession", 2, nil)["token"].(string)
	if tok == "" {
		t.Fatal("no export token")
	}
	withPins := map[string]any{"categories": []string{"users"}, "includePins": true}
	if rec := postExport(t, a, tok, withPins); rec.Code != 403 || !strings.Contains(rec.Body.String(), `"recheck"`) {
		t.Fatalf("PINs with no recheck: %d %s", rec.Code, rec.Body)
	}
	if rec := postExport(t, a, tok, map[string]any{"categories": []string{"users"}}); rec.Code != 200 || pinHashesIn(t, rec.Body.Bytes()) != 0 {
		t.Fatalf("no PINs: %d", rec.Code)
	}
	if r := p.recheck("2468"); r["ok"] != true {
		t.Fatalf("recheck: %v", r)
	}
	rec := postExport(t, a, tok, withPins)
	if rec.Code != 200 || pinHashesIn(t, rec.Body.Bytes()) == 0 {
		t.Fatalf("PINs after the recheck: %d", rec.Code)
	}
}

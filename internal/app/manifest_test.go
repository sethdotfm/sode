package app

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestManifest(t *testing.T) {
	a := newTestApp(t)
	rec := get(t, a, "/manifest.webmanifest")
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/manifest+json") {
		t.Fatalf("%d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var m struct {
		ShortName string `json:"short_name"`
		Icons     []struct{ Src string }
	}
	json.Unmarshal(rec.Body.Bytes(), &m)
	if m.ShortName != "Sode" || len(m.Icons) != 3 || m.Icons[0].Src != iconURL(192) {
		t.Fatalf("manifest %+v", m)
	}
}

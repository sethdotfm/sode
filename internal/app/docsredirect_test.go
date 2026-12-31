package app

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// The old address goes to the Docs, signed out, with its query. The answer is relative, so it works behind a proxy path.
func TestOldHelpAddressRedirects(t *testing.T) {
	a := userApp(t, false)
	cfg := a.r().cfg.Clone()
	cfg.Locks = config.Locks{Main: true, Log: true, Panel: true}
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	h := a.Handler(web.FS)
	for from, to := range map[string]string{
		"/manual":                         "docs/",
		"/manual/":                        "../docs/",
		"/manual/take.html":               "../docs/take.html",
		"/manual/take.html?theme=dark&a=": "../docs/take.html?theme=dark&a=",
		"/manual/img/main.webp":           "../../docs/img/main.webp",
	} {
		rec := staticGet(t, h, from, nil)
		if got := rec.Header().Get("Location"); rec.Code != http.StatusMovedPermanently || got != to {
			t.Errorf("%s: %d %q, want 301 %q", from, rec.Code, got, to)
		}
	}
}

// A browser keeps the anchor, which never reaches a server: in Sode, on GitHub Pages under /sode/ and from a folder.
func TestChromeDocsOldAddress(t *testing.T) {
	b := startBrowser(t)
	a := userApp(t, false)
	sode := seamServer(t, a).URL

	site := filepath.Join(t.TempDir(), "sode")
	for _, dir := range []string{"docs", "vendor"} {
		sub, err := fs.Sub(web.FS, dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.CopyFS(filepath.Join(site, dir), sub); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := exec.Command("node", filepath.Join(repoRoot(), "web", "test", "docsframe.mjs"), "old", site).CombinedOutput(); err != nil {
		t.Fatalf("redirect pages: %v %s", err, out)
	}
	pages := httptest.NewServer(http.FileServer(http.Dir(filepath.Dir(site))))
	t.Cleanup(pages.Close)

	for _, c := range [][2]string{
		{sode + "/manual/take.html?theme=dark#one", sode + "/docs/take.html?theme=dark#one"},
		{sode + "/manual#tour", sode + "/docs/#tour"},
		{pages.URL + "/sode/manual/take.html?theme=dark#one", pages.URL + "/sode/docs/take.html?theme=dark#one"},
		{pages.URL + "/sode/manual/#tour", pages.URL + "/sode/docs/#tour"},
		{"file://" + site + "/manual/levels.html#type", "file://" + site + "/docs/levels.html#type"},
	} {
		b.open(c[0])
		b.waitFor(c[0]+" goes to "+c[1], `location.href === `+strconv.Quote(c[1])+` && !!document.getElementById(location.hash.slice(1))`)
	}
}

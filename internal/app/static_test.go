package app

import (
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sethdotfm/sode/web"
)

func TestStaticCacheKeepsOnlyFiles(t *testing.T) {
	s := &staticFiles{fsys: fstest.MapFS{"a.js": {Data: []byte("x")}}}
	for i := range 500 {
		if s.get("nope"+strings.Repeat("x", i)+".js") != nil {
			t.Fatal("missing file served")
		}
	}
	if s.get("a.js") == nil {
		t.Fatal("file not served")
	}
	n := 0
	s.files.Range(func(any, any) bool { n++; return true })
	if n != 1 {
		t.Fatalf("cache holds %d entries, want 1", n)
	}
}

func staticGet(t *testing.T, h http.Handler, path string, hdr map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", path, nil)
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestStaticFilesETagAndGzip(t *testing.T) {
	h := userApp(t, false).Handler(web.FS)
	for _, path := range []string{"/", "/main.js", "/base.css", "/panels", "/log", "/vendor/belay-ui/icons/lucide.svg"} {
		plain := staticGet(t, h, path, nil)
		if plain.Code != 200 || plain.Header().Get("Content-Encoding") != "" {
			t.Fatalf("%s: %d %v", path, plain.Code, plain.Header())
		}
		tag := plain.Header().Get("ETag")
		if tag == "" || plain.Header().Get("Cache-Control") != "no-cache" || plain.Header().Get("Content-Security-Policy") == "" {
			t.Fatalf("%s: headers %v", path, plain.Header())
		}
		if r := staticGet(t, h, path, map[string]string{"If-None-Match": tag}); r.Code != 304 || r.Body.Len() != 0 {
			t.Errorf("%s: If-None-Match gave %d with %d bytes", path, r.Code, r.Body.Len())
		}
		gz := staticGet(t, h, path, map[string]string{"Accept-Encoding": "br, gzip"})
		if gz.Header().Get("Content-Encoding") != "gzip" || gz.Header().Get("ETag") == tag || !strings.Contains(gz.Header().Get("Vary"), "Accept-Encoding") {
			t.Fatalf("%s: gzip headers %v", path, gz.Header())
		}
		zr, err := gzip.NewReader(gz.Body)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(zr)
		if !bytes.Equal(got, plain.Body.Bytes()) || gz.Body.Len() >= plain.Body.Len() {
			t.Errorf("%s: gzip body %d bytes, plain %d", path, gz.Body.Len(), plain.Body.Len())
		}
		if r := staticGet(t, h, path, map[string]string{"Accept-Encoding": "gzip", "If-None-Match": gz.Header().Get("ETag")}); r.Code != 304 {
			t.Errorf("%s: gzip If-None-Match gave %d", path, r.Code)
		}
		if r := staticGet(t, h, path, map[string]string{"Accept-Encoding": "gzip;q=0"}); r.Header().Get("Content-Encoding") != "" {
			t.Errorf("%s: gzip sent although q=0", path)
		}
	}
	// TrueType is not compressed, so the kit's fonts go gzipped.
	font := staticGet(t, h, "/vendor/belay-ui/fonts/AtkinsonHyperlegibleNext.ttf", map[string]string{"Accept-Encoding": "gzip"})
	if font.Code != 200 || font.Header().Get("Content-Encoding") != "gzip" || font.Header().Get("ETag") == "" || font.Header().Get("Content-Type") != "font/ttf" {
		t.Errorf("ttf: %d %v", font.Code, font.Header())
	}
	if r := staticGet(t, h, "/index.html", nil); r.Code != http.StatusMovedPermanently {
		t.Errorf("/index.html: %d", r.Code)
	}
	if r := staticGet(t, h, "/nope.js", nil); r.Code != 404 {
		t.Errorf("/nope.js: %d", r.Code)
	}
}

// Each page names its scripts and styles by the build, so a browser keeps them with no request.
func TestVersionedFiles(t *testing.T) {
	h := userApp(t, false).Handler(web.FS)
	plain := regexp.MustCompile(`<(?:script|link)[^>]* (?:src|href)="([\w./-]+\.(?:js|css|svg))"`)
	dir := ""
	for _, path := range []string{"/", "/panels", "/panels/editor", "/panels/some-panel", "/log", "/no/such/page"} {
		rec := staticGet(t, h, path, map[string]string{"Accept": "text/html"})
		if cc := rec.Header().Get("Cache-Control"); cc != "no-cache" {
			t.Errorf("%s: Cache-Control %q, want no-cache so a new build shows at once", path, cc)
		}
		names := plain.FindAllStringSubmatch(rec.Body.String(), -1)
		if len(names) < 10 {
			t.Fatalf("%s names %d files", path, len(names))
		}
		for _, m := range names {
			if !strings.HasPrefix(m[1], buildPath) {
				t.Errorf("%s: %s has no build", path, m[1])
				continue
			}
			dir = "/" + strings.Join(strings.Split(m[1], "/")[:2], "/") + "/"
			f := staticGet(t, h, "/"+m[1], nil)
			if f.Code != 200 || f.Header().Get("Cache-Control") != cacheForGood {
				t.Errorf("%s: %s: %d %q", path, m[1], f.Code, f.Header().Get("Cache-Control"))
			}
		}
	}
	// A page of an older build imports late: it gets the file, and nothing keeps it under that address.
	old := staticGet(t, h, "/_b/0123456789ab/approval.js", nil)
	if old.Code != 200 || old.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("another build's file: %d %q", old.Code, old.Header().Get("Cache-Control"))
	}
	for _, name := range []string{"sw.js", "index.html", "nope.js", "../go.mod", "vendor", ""} {
		if r := staticGet(t, h, dir+name, nil); r.Code == 200 {
			t.Errorf("%s%s is served", dir, name)
		}
	}
	// The worker keeps the same addresses.
	m := workerBuild.FindStringSubmatch(staticGet(t, h, "/sw.js", nil).Body.String())
	if m == nil || !strings.HasSuffix(strings.Trim(m[1], `"`), " "+strings.Split(dir, "/")[2]) {
		t.Errorf("the worker's build is %v, the pages have %s", m, dir)
	}
}

// Pages must draw on a network with no internet, so nothing they load comes from another host.
func TestPagesLoadNothingFromOutside(t *testing.T) {
	outside := regexp.MustCompile(`(?i)(href|src)="(https?:)?//|url\(\s*["']?(https?:)?//|@import`)
	err := fs.WalkDir(web.FS, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !(strings.HasSuffix(name, ".html") || strings.HasSuffix(name, ".css")) {
			return err
		}
		b, _ := fs.ReadFile(web.FS, name)
		if strings.HasPrefix(name, "manual/") {
			// The manual links to the long tables on GitHub. A link loads nothing (web/test/manual.test.mjs).
			b = regexp.MustCompile(`<a [^>]*>`).ReplaceAll(b, nil)
		}
		if m := outside.Find(b); m != nil {
			t.Errorf("%s loads from outside Sode: %s", name, m)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"belay.css", "OFL.txt", "AtkinsonHyperlegibleNext.ttf", "AHN-Italic.ttf", "AHM.ttf", "AHM-Italic.ttf", "Inter.ttf"} {
		if _, err := fs.Stat(web.FS, "vendor/belay-ui/fonts/"+f); err != nil {
			t.Error(err)
		}
	}
	if strings.Contains(csp, "https:") {
		t.Errorf("csp names an outside host: %s", csp)
	}
}

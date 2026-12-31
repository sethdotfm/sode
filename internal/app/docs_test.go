package app

import (
	"io/fs"
	"path"
	"regexp"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/web"
)

// With every page lock on and nobody signed in, the Docs open, and they hold nothing of this install.
func TestDocsNeedsNoSignIn(t *testing.T) {
	a := userApp(t, false)
	cfg := a.r().cfg.Clone()
	cfg.Locks = config.Locks{Main: true, Log: true, Panel: true}
	cfg.Routers[0].Title = "Hidden Title"
	if err := a.ApplyConfig(cfg); err != nil {
		t.Fatal(err)
	}
	h := a.Handler(web.FS)
	pages, err := fs.Glob(web.FS, "docs/*.html")
	if err != nil || len(pages) < 10 {
		t.Fatalf("%d pages, %v", len(pages), err)
	}
	asset := regexp.MustCompile(`(?:src|href)="([\w./-]+\.(?:js|css|webp))"`)
	for _, p := range append(pages, "docs/") {
		rec := staticGet(t, h, "/"+p, map[string]string{"Accept": "text/html"})
		body := rec.Body.String()
		if rec.Code != 200 || rec.Header().Get("ETag") == "" || rec.Header().Get("Cache-Control") != cacheAsk {
			t.Errorf("/%s: %d %v", p, rec.Code, rec.Header())
		}
		if strings.Contains(body, "Hidden Title") {
			t.Errorf("/%s shows the router title", p)
		}
		names := asset.FindAllStringSubmatch(body, -1)
		if len(names) < 6 {
			t.Errorf("/%s names %d files", p, len(names))
		}
		for _, m := range names {
			// Scripts and styles have the address of this build, as on every other page. Images keep the plain one.
			if versioned := strings.HasPrefix(m[1], "../"+buildPath); versioned == strings.HasSuffix(m[1], ".webp") {
				t.Errorf("/%s: %s", p, m[1])
			}
			if f := staticGet(t, h, path.Join("/docs", m[1]), nil); f.Code != 200 {
				t.Errorf("/%s: %s: %d", p, m[1], f.Code)
			}
		}
	}
	if rec := staticGet(t, h, "/docs", nil); rec.Code/100 != 3 || !strings.HasSuffix(rec.Header().Get("Location"), "docs/") {
		t.Errorf("/docs: %d %q, want a redirect to /docs/", rec.Code, rec.Header().Get("Location"))
	}
}

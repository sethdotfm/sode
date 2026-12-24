package app

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"
)

// staticFiles serves the embedded web files with an ETag and a gzip copy. Each is made once, on
// the file's first request, not in Handler, which tests call many times. The files cannot
// change while Sode runs. A page's HTML is "no-cache", so a new build shows at once. The HTML names its
// scripts and styles under buildPath, and a browser keeps those with no request (docs/reference.md).
type staticFiles struct {
	fsys  fs.FS
	files sync.Map // name -> *staticFile

	buildOnce sync.Once
	buildID   string
}

// buildPath is the folder of the versioned addresses: /_b/<build>/<file>. Relative imports and CSS urls stay in it.
// sw.js has the same prefix.
const buildPath = "_b/"

const (
	cacheAsk     = "no-cache"
	cacheForGood = "public, max-age=31536000, immutable"
	cacheNever   = "no-store"
)

// webBuild is a hash of every web file's name and content.
func webBuild(fsys fs.FS) (string, error) {
	sum := sha256.New()
	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}
		sum.Write([]byte(name + "\x00"))
		sum.Write(b)
		return nil
	})
	return hex.EncodeToString(sum.Sum(nil)[:6]), err
}

// build is empty when the files cannot be read; the pages then keep their plain addresses.
func (s *staticFiles) build() string {
	s.buildOnce.Do(func() {
		if s.fsys == nil {
			return
		}
		id, err := webBuild(s.fsys)
		if err != nil {
			log.Printf("web build: %v", err)
			return
		}
		s.buildID = id
	})
	return s.buildID
}

var pageAsset = regexp.MustCompile(`(<(?:script|link)\b[^>]*? (?:src|href)=")([\w./-]+)"`)

// versioned gives the page's scripts, styles and icons their addresses of this build. dir is the page's folder below
// the root ("." for the root, "manual" for the manual). The page's addresses are relative to it.
func (s *staticFiles) versioned(html []byte, dir string) []byte {
	build := s.build()
	if build == "" {
		return html
	}
	return pageAsset.ReplaceAllFunc(html, func(m []byte) []byte {
		p := pageAsset.FindSubmatch(m)
		if !shellExts[path.Ext(string(p[2]))] {
			return m
		}
		name, up := path.Join(dir, string(p[2])), ""
		if dir != "." {
			up = strings.Repeat("../", strings.Count(dir, "/")+1)
		}
		if _, err := fs.Stat(s.fsys, name); err != nil {
			return m
		}
		return []byte(string(p[1]) + up + buildPath + build + "/" + name + `"`)
	})
}

// serveBuild answers a versioned address. A page left open from another build can still import a file late, so that
// address gives today's file, which nothing is allowed to keep.
func (s *staticFiles) serveBuild(w http.ResponseWriter, r *http.Request) {
	name, cache := r.PathValue("name"), cacheNever
	if b := s.build(); b != "" && r.PathValue("build") == b {
		cache = cacheForGood
	}
	if s.fsys == nil || !fs.ValidPath(name) || !shellExts[path.Ext(name)] || name == "sw.js" || !s.serve(w, r, name, cache) {
		http.NotFound(w, r)
	}
}

type staticFile struct {
	once  sync.Once
	ok    bool
	body  []byte
	gz    []byte // nil when gzip does not make the file smaller or the type is compressed
	etag  string
	ctype string
}

func (s *staticFiles) get(name string) *staticFile {
	// Unauthenticated callers pick the name, so only a real file gets an entry.
	if _, err := fs.Stat(s.fsys, name); err != nil {
		return nil
	}
	v, _ := s.files.LoadOrStore(name, &staticFile{})
	f := v.(*staticFile)
	f.once.Do(func() {
		b, err := fs.ReadFile(s.fsys, name)
		if err != nil {
			return
		}
		if path.Ext(name) == ".html" {
			b = s.versioned(b, path.Dir(name))
		}
		sum := sha256.Sum256(b)
		f.ok, f.body = true, b
		f.etag = `"` + hex.EncodeToString(sum[:12]) + `"`
		f.ctype = mime.TypeByExtension(path.Ext(name))
		if f.ctype == "" {
			f.ctype = http.DetectContentType(b)
		}
		if compressible(f.ctype) {
			var buf bytes.Buffer
			zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
			zw.Write(b)
			zw.Close()
			// Under 10% saved is not worth the client's decode.
			if buf.Len() < len(b)*9/10 {
				f.gz = buf.Bytes()
			}
		}
	})
	if !f.ok {
		return nil
	}
	return f
}

func compressible(ctype string) bool {
	t, _, _ := strings.Cut(ctype, ";")
	switch t {
	case "application/javascript", "text/javascript", "application/json", "image/svg+xml", "application/manifest+json", "font/ttf":
		return true
	}
	return strings.HasPrefix(t, "text/")
}

// serve writes the file or a 304; false when name is not a file, so the caller can fall back.
func (s *staticFiles) serve(w http.ResponseWriter, r *http.Request, name, cache string) bool {
	f := s.get(name)
	if f == nil {
		return false
	}
	h := w.Header()
	h.Set("Cache-Control", cache)
	h.Set("Content-Type", f.ctype)
	body, etag := f.body, f.etag
	if f.gz != nil {
		h.Add("Vary", "Accept-Encoding")
		if acceptsGzip(r) {
			body = f.gz
			// A distinct tag per encoding, so a cache never pairs a 304 with the other body.
			etag = strings.TrimSuffix(etag, `"`) + `-gz"`
			h.Set("Content-Encoding", "gzip")
			// A range of the gzip bytes means nothing to a client that asked for the plain file.
			r.Header.Del("Range")
		}
	}
	h.Set("ETag", etag)
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	return true
}

func acceptsGzip(r *http.Request) bool {
	for _, part := range strings.Split(r.Header.Get("Accept-Encoding"), ",") {
		enc, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		if !strings.EqualFold(strings.TrimSpace(enc), "gzip") {
			continue
		}
		q := strings.ReplaceAll(params, " ", "")
		return q != "q=0" && q != "q=0.0" && q != "q=0.00" && q != "q=0.000"
	}
	return false
}

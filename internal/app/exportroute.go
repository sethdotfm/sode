package app

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
	"gopkg.in/yaml.v3"
)

// The export routes: POST /api/export answers the zip, POST /api/import unpacks an uploaded zip to a staging
// directory, checks it and answers what it holds. Not /api/v1, whose keys never act as an Administrator, and not
// the Settings socket, whose messages are capped far below a backup. The page signs the request with its
// session token in sessionHeader, never in the address, so another site cannot make the request.
const (
	sessionHeader   = "X-Sode-Session"
	exportReqMax    = 256 << 10 // the export request: picks and This browser's values
	exportStagesDir = "import-staging"
)

// httpSigned answers setup and a session under its Lock. signed is false with no users, or when the
// token signs in no user; each caller judges that case itself. false in ok: it answered already. page is the page
// type whose rules the route follows, as Hi and userOKOnMu judge a socket of that page.
func (a *App) httpSigned(w http.ResponseWriter, r *http.Request, page string) (u config.User, signed bool, cfg config.Config, ok bool) {
	cfg = a.r().cfg
	if a.setupPendingCfg(cfg) {
		apiFail(w, http.StatusServiceUnavailable, "setup_pending", errSetup.Error())
		return u, false, cfg, false
	}
	if len(cfg.Users) == 0 {
		return u, false, cfg, true
	}
	tok := r.Header.Get(sessionHeader)
	if u, signed = a.tokens.user(tok, cfg); signed && a.tokens.locked(tok) {
		apiFail(w, http.StatusForbidden, "locked", errPageLocked.Error())
		return u, signed, cfg, false
	}
	// A user without a PIN is nobody behind the page's lock. Hi takes some tokens only under their Lock. Such a token
	// counts only while a page of its session is open, or it would outlive the page for 48 hours.
	if signed && (!u.HasPin() && pageGates[page].on(cfg.Locks) || heldOnly(u, page, cfg.Locks) && !a.tokenOpen(tok, cfg)) {
		signed = false
	}
	return u, signed, cfg, true
}

// tokenOpen: a connection signed in with this token is open now.
func (a *App) tokenOpen(tok string, cfg config.Config) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for c := range a.clients {
		if c.u.tokenMu() == tok && a.userOKMu(c, cfg) {
			return true
		}
	}
	return false
}

// httpSession is the user the session token signs in, not under its Lock. With no users it passes with
// no user. false: it answered already.
func (a *App) httpSession(w http.ResponseWriter, r *http.Request, signIn string) (config.User, config.Config, bool) {
	u, signed, cfg, ok := a.httpSigned(w, r, "main")
	if ok && !signed && len(cfg.Users) > 0 {
		apiFail(w, http.StatusUnauthorized, "sign_in", signIn)
		return u, cfg, false
	}
	return u, cfg, ok
}

// httpAdmin passes an Administrator's session, as roleMu judges a socket. In env-only mode with no
// users, every browser is an Administrator. why: the command row of a refused Role, "" for none.
func (a *App) httpAdmin(w http.ResponseWriter, r *http.Request, why string) bool {
	u, cfg, ok := a.httpSession(w, r, "sign in as an Administrator on this browser first")
	if !ok || len(cfg.Users) == 0 {
		return ok
	}
	if role, _ := cfg.ActsAs(u); role != config.RoleAdministrator {
		err := roleErr{need: config.RoleAdministrator}
		if why != "" {
			a.commandBy(u.Name, why, "refused", "", err)
		}
		apiFail(w, http.StatusForbidden, "role", err.Error())
		return false
	}
	return true
}

// false: it answered already.
func (a *App) readExportReq(w http.ResponseWriter, r *http.Request, why string) (exportReq, bool) {
	var req exportReq
	if !a.httpAdmin(w, r, why) {
		return req, false
	}
	body, ok := readBody(w, r, exportReqMax, "export request")
	if !ok {
		return req, false
	}
	if err := json.Unmarshal(body, &req); err != nil {
		apiFail(w, http.StatusBadRequest, "bad_request", "the export request is not valid JSON")
		return req, false
	}
	if len(req.Categories) == 0 {
		apiFail(w, http.StatusBadRequest, "bad_request", "pick at least one category")
		return req, false
	}
	return req, true
}

// catWords: the page's words for the categories, for log rows. Keep in step with CATEGORIES in web/exportrules.js.
var catWords = map[string]string{catSettings: "Settings", catRouters: "Routers", catTieLines: "Tie lines", catUsers: "Users",
	catPresets: "Presets", catFilterSets: "Filter sets", catPanels: "Panels", catArtwork: "Artwork", catAPIClients: "API clients",
	catBrowser: "This browser", catProfile: "Profile"}

// exportNote names what an export holds, each category once, never an item or a value.
func exportNote(req exportReq, size int64) string {
	var parts []string
	for _, c := range req.Categories {
		word := catWords[c]
		if c == catUsers && req.IncludePins {
			word += " with PIN hashes"
		}
		if word != "" && !slices.Contains(parts, word) {
			parts = append(parts, word)
		}
	}
	if size > 0 {
		parts = append(parts, fmt.Sprintf("%d bytes", size))
	}
	return strings.Join(parts, ", ")
}

// leftOutHeader is on an export that has not each image: the text for the person, percent-encoded
// (web/exportcalls.js).
const leftOutHeader = "X-Sode-Left-Out"

func (a *App) serveExport(w http.ResponseWriter, r *http.Request) {
	req, ok := a.readExportReq(w, r, "export")
	if !ok {
		return
	}
	by := a.importActor(r).Name
	// PIN hashes can be attacked offline, so a browser left signed in does not hand them out. The size route
	// answers a byte count only and needs no recheck.
	if req.IncludePins && slices.Contains(req.Categories, catUsers) && !a.tokenRechecked(r.Header.Get(sessionHeader)) {
		a.commandBy(by, "export", "refused", exportNote(req, 0), recheckErr{})
		apiFail(w, http.StatusForbidden, "recheck", recheckErr{}.Error())
		return
	}
	plan, err := a.planExport(req)
	var size int64
	if err == nil {
		size, err = plan.size()
	}
	if err != nil {
		a.commandBy(by, "export", "error", exportNote(req, 0), err)
		apiFail(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	note := exportNote(req, size)
	if n := len(plan.leftOut); n > 0 {
		note += fmt.Sprintf(", %d %s Sode cannot read left out", n, plural(n, "image", "images"))
		log.Printf("export: images that Sode cannot read: %s", strings.Join(plan.leftOut, ", "))
		w.Header().Set(leftOutHeader, url.PathEscape(plan.leftOutText()))
	}
	a.commandBy(by, "export", "ok", note, nil)
	exportHeaders(w, size)
	if err := plan.write(w); err != nil {
		a.commandBy(by, "export", "error", exportNote(req, 0), fmt.Errorf("the download stopped: %w", err))
		panic(http.ErrAbortHandler) // a cut connection, so the browser never saves half a backup
	}
}

type importCheck struct {
	Format      int            `json:"format"`
	Sode        string         `json:"sode"`
	SameInstall bool           `json:"sameInstall"`
	Categories  []string       `json:"categories"`
	Routers     []exportRouter `json:"routers"`
	Counts      map[string]int `json:"counts"`
	Unknown     []string       `json:"unknown"`
	Plan        importPlan     `json:"plan"`
	// Browser: the file's This browser values, which the page applies itself after the import.
	Browser map[string]any `json:"browser,omitempty"`
}

// stagesDir is beside the config, so a large file stays on the data volume; a memory-only Sode uses the
// system's temporary directory.
func (a *App) stagesDir() string {
	if a.cfgPath == "" {
		return os.TempDir()
	}
	return filepath.Join(filepath.Dir(a.cfgPath), exportStagesDir)
}

// sweepStages removes what a killed import left. Never the system temporary directory, which others share.
func (a *App) sweepStages() {
	if a.cfgPath != "" {
		os.RemoveAll(a.stagesDir())
	}
}

func (a *App) serveImportCheck(w http.ResponseWriter, r *http.Request) {
	if !a.httpAdmin(w, r, "") {
		return
	}
	req := importReq{Mode: importAdd}
	var bundle *exportBundle
	var done func()
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
		r.Body = http.MaxBytesReader(w, r.Body, exportMaxUpload+exportReqMax+64<<10)
		var ok bool
		req, bundle, done, ok = a.readImportParts(w, r, a.upload(w, r))
		defer done()
		if !ok {
			return
		}
	} else {
		var err error
		bundle, done, err = a.upload(w, r)(http.MaxBytesReader(w, r.Body, exportMaxUpload))
		defer done()
		if err != nil {
			importFail(w, err)
			return
		}
	}
	m := bundle.Manifest
	p := planImport(a.r().cfg, a.liveNameSet(), a.importLive(), bundle, req, a.importActor(r).User, secureRequest(r, a.r().proxies))
	if p.clash != nil {
		apiFail(w, http.StatusBadRequest, "bad_request", p.clash.Error())
		return
	}
	plan := p.plan
	sizeImport(&plan, bundle)
	apiJSON(w, importCheck{Plan: plan, Browser: bundle.Browser,
		Format: m.Format, Sode: m.Sode, SameInstall: m.Install != "" && m.Install == a.r().cfg.InstallUID,
		Categories: m.Categories, Routers: m.Routers, Unknown: bundle.Unknown,
		Counts: map[string]int{
			catUsers: len(bundle.Users), catPresets: len(bundle.Presets), catFilterSets: len(bundle.FilterSets),
			catPanels: len(bundle.Panels.Panels), "templates": len(bundle.Panels.Templates),
			"checkpointSets": len(bundle.Panels.CheckpointSets), catAPIClients: len(bundle.APIClients),
			"artDefaults": len(bundle.Artwork.Defaults), "icons": len(bundle.Artwork.Icons), catRouters: len(bundle.Routers),
			catTieLines: len(bundle.TieLines),
		},
	})
}

// sizeImport gives each plan item the size of its file item. It runs while the staged images are there.
func sizeImport(plan *importPlan, b *exportBundle) {
	sizes := map[string]map[string]int{}
	put := func(cat, key string, v any, extra int) {
		y, err := yaml.Marshal(v)
		if err != nil {
			return
		}
		if sizes[cat] == nil {
			sizes[cat] = map[string]int{}
		}
		sizes[cat][key] = len(y) + extra
	}
	if b.Settings != nil {
		for _, s := range b.Sections {
			if node, err := exportSettings(*b.Settings, []string{s}); err == nil {
				put(catSettings, s, node, 0)
			}
		}
	}
	for _, r := range b.Routers {
		put(catRouters, r.UID, r, 0)
	}
	for _, t := range b.TieLines {
		put(catTieLines, t.ID, t, 0)
	}
	for _, u := range b.Users {
		put(catUsers, cmp.Or(u.ID, u.Name), u, 0)
	}
	for _, p := range b.Presets {
		put(catPresets, p.ID, p, 0)
	}
	for _, s := range b.FilterSets {
		put(catFilterSets, s.ID, s, 0)
	}
	for _, c := range b.APIClients {
		put(catAPIClients, c.Name, c, 0)
	}
	artOf := map[string]int{} // by the entry's directory
	for name, file := range b.Art {
		if fi, err := os.Stat(file); err == nil {
			artOf[path.Dir(name)] += int(fi.Size())
		}
	}
	for _, p := range b.Panels.Panels {
		put(catPanels, p.ID, p, artOf["art/panels/"+p.ID])
	}
	for _, t := range b.Panels.Templates {
		put(catPanels, t.ID, t, 0)
	}
	for _, s := range b.Panels.CheckpointSets {
		put(catPanels, s.ID, s, 0)
	}
	fileSize := func(name string) int {
		if fi, err := os.Stat(b.Art[name]); err == nil && b.Art[name] != "" {
			return int(fi.Size())
		}
		return 0
	}
	for _, ic := range b.Artwork.Icons {
		put(catArtwork, ic.ID, ic, fileSize("art/icons/"+ic.fileName()))
	}
	types := map[string]string{}
	for _, im := range b.Artwork.DefaultImages {
		types[im.ID] = im.Type
	}
	for _, d := range b.Artwork.Defaults {
		put(catArtwork, d.key(), d, fileSize("art/defaults/"+d.Art+"."+artExt[types[d.Art]]))
	}
	if b.Browser != nil {
		put(catBrowser, catBrowser, b.Browser, 0)
	}
	for cat, c := range plan.Categories {
		for i := range c.Items {
			c.Items[i].Size = sizes[cat][c.Items[i].Key]
		}
	}
}

// stageImport keeps the directory, where the bundle's Art files are, until done.
func (a *App) stageImport(body io.Reader) (_ *exportBundle, done func(), _ error) {
	dir, done, err := a.stageDir()
	if err != nil {
		return nil, done, err
	}
	b, err := stageInto(dir, body)
	return b, done, err
}

// stageDir makes a staging directory, which done removes.
func (a *App) stageDir() (_ string, done func(), _ error) {
	done = func() {}
	parent := a.stagesDir()
	if err := os.MkdirAll(parent, 0o700); err != nil {
		return "", done, err
	}
	dir, err := os.MkdirTemp(parent, "import-")
	if err != nil {
		return "", done, err
	}
	return dir, func() { os.RemoveAll(dir) }, nil
}

func stageInto(dir string, body io.Reader) (*exportBundle, error) {
	if err := saveUpload(dir, &roomReader{r: body, dir: dir}); err != nil {
		return nil, err
	}
	fi, err := os.Stat(filepath.Join(dir, "upload.zip"))
	if err != nil {
		return nil, err
	}
	lim := fullLimits(fi.Size())
	lim.room = dir
	files, err := unpackUpload(dir, lim)
	if err != nil {
		return nil, err
	}
	return loadExport(files)
}

func saveUpload(dir string, body io.Reader) error {
	zipPath := filepath.Join(dir, "upload.zip")
	f, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, body)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// unpackUpload gives the directory that holds the entries.
func unpackUpload(dir string, lim stageLimits) (string, error) {
	files := filepath.Join(dir, "files")
	if err := os.Mkdir(files, 0o700); err != nil {
		return "", err
	}
	return files, stageExport(filepath.Join(dir, "upload.zip"), files, lim)
}

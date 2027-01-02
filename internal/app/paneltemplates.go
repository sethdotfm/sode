package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/filestore"
)

// Templates of the panel editor: a saved layout, optionally with settings and cell contents (Sources, Destinations).
// Stored apart from panels, one YAML file per template under templates/everyone/ or
// templates/me/ beside the config (memory only with no config path). Docs: docs/panels-design.md.

const (
	templatesDir     = "templates"
	templateMe       = "me"
	templateEveryone = "everyone"
	templateMax      = 200
	templateUserMax  = 50 // of templateMax, Me and Everyone together, so one user leaves room for the others
	templateNameMax  = 60
)

var (
	tplIDRe        = regexp.MustCompile(`^t-[0-9a-f]{8}$`)
	errTemplateCap = &panelClientFail{http.StatusConflict, "conflict", "too many templates"}
	errTemplateOwn = &panelClientFail{http.StatusConflict, "conflict", fmt.Sprintf("you already have %d templates, the most a user can have: delete one first", templateUserMax)}
	errTemplateDup = &panelClientFail{http.StatusConflict, "conflict", "there is already a template with that name"}

	// contentKeys are what fills a cell after its type is set. A template leaves them out unless
	// asked, so a new show's Sources and Destinations are chosen afresh.
	contentKeys = []string{"n", "router", "scope", "id", "name", "caption"}
)

// Owner is a user id; as sent it is the live name. Contents is the old single flag: a file that sets it means both,
// and it is never stored.
type Template struct {
	ID       string      `yaml:"id" json:"id"`
	Name     string      `yaml:"name" json:"name"`
	Scope    string      `yaml:"scope" json:"scope"`
	Owner    string      `yaml:"owner" json:"owner"`
	Sources  bool        `yaml:"sources" json:"sources"`
	Dests    bool        `yaml:"dests" json:"dests"`
	Contents bool        `yaml:"contents,omitempty" json:"contents,omitempty"`
	Rows     int         `yaml:"rows" json:"rows"`
	Cols     int         `yaml:"cols" json:"cols"`
	Pages    []PanelPage `yaml:"pages" json:"pages"`
	// LegacyCells is a template from before Pages; migrate makes it one Page.
	LegacyCells []map[string]any `yaml:"cells,omitempty" json:"cells,omitempty"`
	Settings    map[string]any   `yaml:"settings,omitempty" json:"settings,omitempty"`
}

// keepsContents reports whether a cell of this kind keeps its Source, Destination or Preset and its
// caption. A Take, Clear, Undo or Current caption is layout, so either option keeps it. The text of a Heading is all that
// it has, so it always stays.
func (t *Template) keepsContents(c map[string]any) bool {
	switch c["kind"] {
	case "source", "preset":
		return t.Sources
	case "destination":
		return t.Dests
	}
	return t.Sources || t.Dests || isHeading(c)
}

// migrate turns the old single flag into the two it became, and an old grid into one Page.
func (t *Template) migrate() {
	if t.Contents {
		t.Sources, t.Dests = true, true
	}
	t.Contents = false
	t.Pages = normalPages(t.Pages, t.LegacyCells, t.ID)
	t.LegacyCells = nil
}

func validTemplateID(id string) bool { return tplIDRe.MatchString(id) }

// clean fits a template to what the store keeps. Artwork ids belong to the panel they came
// from, so they never travel; an icon does.
func (t *Template) clean() error {
	t.Name = cleanText(strings.TrimSpace(t.Name), templateNameMax)
	t.migrate()
	switch {
	case t.Name == "":
		return errors.New("a template needs a name")
	case t.Scope != templateMe && t.Scope != templateEveryone:
		return fmt.Errorf("scope is %q or %q", templateMe, templateEveryone)
	}
	if t.Rows == 0 {
		t.Rows = 4
	}
	if t.Cols == 0 {
		t.Cols = 8
	}
	if t.Rows < 1 || t.Rows > panelRowsMax || t.Cols < 1 || t.Cols > panelColsMax {
		return fmt.Errorf("rows and columns are 1 to %d and 1 to %d", panelRowsMax, panelColsMax)
	}
	pages, err := checkPages(t.Pages, t.Rows, t.Cols)
	if err != nil {
		return err
	}
	for i, g := range pages {
		cells := make([]map[string]any, 0, len(g.Cells))
		for _, c := range g.Cells {
			c = maps.Clone(c)
			if !t.keepsContents(c) {
				// The cell's levels are levels of its router, so the router stays with them.
				router, kept := c["router"]
				for _, k := range contentKeys {
					delete(c, k)
				}
				if _, lv := c[panelLevelsKey]; lv && kept {
					c["router"] = router
				}
			}
			dropArtwork(c, "art")
			cells = append(cells, c)
		}
		pages[i].Cells = cells
	}
	t.Pages = pages
	if t.Settings != nil {
		t.Settings = maps.Clone(t.Settings)
		dropArtwork(t.Settings, "backdrop")
		if !t.Dests {
			delete(t.Settings, panelFixedKey)
		}
		settings, err := cleanSettings(t.Settings)
		if err != nil {
			return err
		}
		t.Settings = settings
	}
	return nil
}

func dropArtwork(m map[string]any, key string) {
	s, _ := m[key].(string)
	if r, _ := parseArtRef(s); r.kind == artRefPanel {
		delete(m, key)
	}
}

type templateStore struct {
	filestore.YAMLDir[Template]
}

// loadTemplates runs one time, from New. A file that does not parse, or whose id or folder
// differs from what it holds, is logged and skipped.
func loadTemplates(cfgPath string) *templateStore {
	s := &templateStore{}
	s.Init(filestore.Spec[Template]{
		Prefix: "t-",
		IDOf:   func(t *Template) *string { return &t.ID },
		NameOf: func(t Template) string { return t.Name },
		PathOf: func(dir string, t Template) string { return filepath.Join(dir, t.Scope, t.ID+".yaml") },
	})
	if cfgPath == "" {
		return s
	}
	s.SetDir(filepath.Join(filepath.Dir(cfgPath), templatesDir))
	for _, scope := range []string{templateMe, templateEveryone} {
		err := s.LoadDir(filepath.Join(s.Dir(), scope), func(path, id string, b []byte, err error) (Template, bool) {
			var t Template
			if err == nil {
				err = yaml.Unmarshal(b, &t)
			}
			if err == nil {
				err = panelLayout{Pages: t.Pages, LegacyCells: t.LegacyCells, Settings: t.Settings}.noRouterProblem()
			}
			t.migrate()
			if err != nil || t.ID != id || !validTemplateID(id) || t.Scope != scope {
				log.Printf("templates: skipped %s: not a template of this folder (%v)", path, err)
				return t, false
			}
			return t, true
		})
		if err != nil && !os.IsNotExist(err) {
			log.Printf("templates: skipped %s: %v", s.Dir(), err)
		}
	}
	return s
}

func (s *templateStore) list() []Template { return s.Sorted(nil) }

// sameBucket: a name is used one time in each place it is listed, Everyone for all or Me for one owner.
func sameBucket(a, b Template) bool {
	return a.Scope == b.Scope && (a.Scope == templateEveryone || a.Owner == b.Owner)
}

func (s *templateStore) create(t Template) (Template, error) {
	vet := func(t Template) error {
		mine := 0
		for _, o := range s.AllLocked() {
			if o.Owner == t.Owner {
				mine++
			}
			if sameBucket(o, t) && strings.EqualFold(o.Name, t.Name) {
				return errTemplateDup
			}
		}
		if mine >= templateUserMax {
			return errTemplateOwn
		}
		return nil
	}
	return s.Insert(t, templateMax, errTemplateCap, vet, func(t *Template) error { return s.WriteLocked(*t) })
}

func (s *templateStore) put(t Template) (Template, error) {
	s.Lock()
	_, had := s.GetLocked(t.ID)
	if had {
		defer s.Unlock()
		return t, s.PutLocked(t)
	}
	s.Unlock()
	return s.InsertAs(t, templateMax, errTemplateCap, nil, func(t *Template) error { return s.WriteLocked(*t) })
}

func (s *templateStore) delete(id string) (bool, error) {
	return s.Remove(id, nil)
}

func init() {
	const read, manage = config.ScopePanels, config.ScopePanelsManage
	registerAPI(
		apiRoute{"GET", apiBase + "/panel-templates", read, (*App).apiTemplateList},
		apiRoute{"POST", apiBase + "/panel-templates", manage, (*App).apiTemplateCreate},
		apiRoute{"GET", apiBase + "/panel-templates/{id}", read, (*App).apiTemplateRead},
		apiRoute{"DELETE", apiBase + "/panel-templates/{id}", manage, (*App).apiTemplateDelete},
	)
}

// templateReach: a Me template is its owner's; an Everyone template is for every caller to
// use, and the owner or a Trusted user change it. Trusted is read live from the config. A panel's key uses none: its
// page runs one panel.
func (a *App) templateReach(cl *apiCtx, t Template) (read, edit bool) {
	if cl.Panel != "" {
		return false, false
	}
	trusted := cl.Actor.Kind == actorUser && a.trusted(cl.Actor.User)
	own := cl.Actor.Kind == actorUser && cl.Actor.User != "" && t.Owner == cl.Actor.User
	if t.Scope == templateMe {
		return own, own
	}
	return true, own || trusted
}

func (a *App) templateOut(cl *apiCtx, t Template) map[string]any {
	_, edit := a.templateReach(cl, t)
	lay := a.view(cl).hideNames(panelLayout{Pages: t.Pages, Settings: t.Settings})
	t.Pages, t.Settings = lay.Pages, lay.Settings
	b, _ := json.Marshal(t)
	m := map[string]any{}
	json.Unmarshal(b, &m)
	m["canEdit"] = edit
	m["owner"] = a.r().cfg.UserName(t.Owner)
	hideUserNames(m, cl)
	return m
}

func (a *App) apiTemplateList(w http.ResponseWriter, _ *http.Request, cl *apiCtx) {
	out := []map[string]any{}
	for _, t := range a.templates.list() {
		if read, _ := a.templateReach(cl, t); read {
			out = append(out, a.templateOut(cl, t))
		}
	}
	apiJSON(w, map[string]any{"templates": out})
}

func (a *App) templateFor(w http.ResponseWriter, r *http.Request, cl *apiCtx, needEdit bool) (Template, bool) {
	id := r.PathValue("id")
	t, ok := a.templates.Get(id)
	read, edit := false, false
	if ok && validTemplateID(id) {
		read, edit = a.templateReach(cl, t)
	}
	if a.refuseReach(w, r, cl, recordName("template", t.ID, t.Name), read, edit, needEdit, "no template "+id+" that this key can use",
		"this template is use only for this key: only its owner or a Trusted user can delete it") {
		return Template{}, false
	}
	return t, true
}

func (a *App) apiTemplateRead(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	if t, ok := a.templateFor(w, r, cl, false); ok {
		apiJSON(w, a.templateOut(cl, t))
	}
}

// Everyone templates and Checkpoint sets need a Trusted user or higher. A PIN in the body opens nothing.
func (a *App) mayEveryone(cl *apiCtx, msg string) error {
	if a.trusted(cl.Actor.User) {
		return nil
	}
	return &panelClientFail{http.StatusForbidden, "trusted_required", msg}
}

func (a *App) apiTemplateCreate(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	if cl.Actor.Kind != actorUser {
		apiFail(w, http.StatusForbidden, "user_required", "a template is owned by a user: use a user's key to save one")
		return
	}
	var t Template
	if !decodeBody(w, r, panelLayoutBodyMax, "template", "send a template as JSON: ", false, &t) {
		return
	}
	t.ID, t.Owner = "", cl.Actor.User
	err := a.blankLayoutRouter(panelLayout{Pages: t.Pages, LegacyCells: t.LegacyCells, Settings: t.Settings})
	if err == nil {
		err = t.clean()
	}
	if err == nil {
		t.Settings, err = levelsByRouter(t.Settings, a.blankRouter())
	}
	if err == nil {
		err = a.nameFixed(t.Settings)
	}
	if err != nil {
		failWith(w, err)
		return
	}
	t.Pages = a.refPages(t.Pages, cl.Actor.User)
	if t.Scope == templateEveryone {
		if err := a.mayEveryone(cl, "only a Trusted user can save a template to Everyone"); err != nil {
			failWith(w, err)
			return
		}
	}
	made, err := a.templates.create(t)
	if err != nil {
		failStore(w, err, "the template could not be saved")
		return
	}
	a.apiEvent(cl.Actor, "templateCreate", "ok", "template "+made.ID+" "+made.Name+" ("+made.Scope+")", nil)
	apiCreated(w, a.templateOut(cl, made))
}

func (a *App) apiTemplateDelete(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	t, ok := a.templateFor(w, r, cl, true)
	if !ok {
		return
	}
	if _, err := a.templates.delete(t.ID); err != nil {
		failStore(w, err, "the template could not be deleted")
		return
	}
	a.apiEvent(cl.Actor, "templateDelete", "ok", "template "+t.ID+" "+t.Name, nil)
	w.WriteHeader(http.StatusNoContent)
}

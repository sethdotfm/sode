package app

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/filestore"
)

// Panels: one YAML file per panel in panels/ beside the config (memory only with no config
// path, like the key store). Artwork sits in panels/<id>.art/. Docs: docs/panels-design.md.

const (
	panelsDir     = "panels"
	panelMax      = 500
	panelArtTotal = 64 << 20 // artwork bytes per panel; an image that many cells use is stored one time, by id
	panelArtBytes = 2 << 20  // 2 MB
	panelArtSide  = 1024     // longest raster side in pixels; SVG has no pixel size
	panelRowsMax  = 24
	panelColsMax  = 24
	panelNameMax  = 60
	panelBodyMax  = 256 << 10
	// A panel or template body: 16 Pages of up to 576 cells each.
	panelLayoutBodyMax = 4 << 20

	panelActsSession = "session"
	panelActsAPI     = "api"
	panelActsBoth    = "both"   // its own client when the page has a key, else Session mode
	panelActsPublic  = "public" // its own client, with a short-lived key for any page that asks (panelpublic.go)
	panelShareMe     = "me"
	panelShareNamed  = "named"
	panelShareAll    = "everyone"

	// panelAskNameKey is "Ask users to set an instance name"; missing means on, so old files keep asking.
	panelAskNameKey = "askInstanceName"
	// panelMultiviewKey turns on Multiview (ADR 0017); web/multiviewrules.js says when it is active.
	panelMultiviewKey = "multiview"
	// panelCellShapeKey is the shape of one grid square. web/cellshape.js says what a panel with none has.
	panelCellShapeKey = "cellShape"
	// newCellShape: keep in step with NEW_SHAPE in web/cellshape.js.
	newCellShape = "16:9"
	// panelUpdateNowKey is "Apply updates immediately": an open page applies a new copy with no countdown (panelupdate.js).
	panelUpdateNowKey = "updateNow"
	// panelModeKey is the take flow. Keep in step with modeOptions in web/editorpanel.js.
	panelModeKey = "mode"
)

// panelModes are the take flow values the pages know; missing or "" reads as take (web/panelmodel.js).
var panelModes = []string{"", "take", "takeOnly", "instant"}

// cellShapes: keep in step with CELL_SHAPES in web/cellshape.js.
var cellShapes = []string{"16:9", "4:3", "square"}

// multiviewOn: keep in step with multiviewOn in web/multiviewrules.js.
func multiviewOn(p Panel) bool {
	fixed, _ := fixedList(p.Settings[panelFixedKey])
	return p.Type != panelTypeGrid && p.Settings[panelMultiviewKey] == true && len(fixed) == 0
}

// pipsOf gives the pips that open a Page: a Destination cell whose Opens Page names an enabled Page.
func pipsOf(p Panel) []map[string]any {
	if !multiviewOn(p) {
		return nil
	}
	open := map[string]bool{}
	for _, g := range p.Pages {
		open[g.ID] = g.Enabled
	}
	var out []map[string]any
	for c := range allCells(p.Pages) {
		if to, _ := c["page"].(string); c["kind"] == "destination" && open[to] {
			out = append(out, c)
		}
	}
	return out
}

func validCellShape(v any) bool {
	s, isText := v.(string)
	return isText && slices.Contains(cellShapes, s)
}

// newShape gives an assistant's new Buttons panel its Cell shape. The editor sends its own (newPanel in
// web/editorrules.js). POST /panels adds none: a client that later puts the same body would reshape its panel.
func newShape(settings map[string]any) map[string]any {
	if _, set := settings[panelCellShapeKey]; set {
		return settings
	}
	out := map[string]any{panelCellShapeKey: newCellShape}
	maps.Copy(out, settings)
	return out
}

var (
	panelIDRe = regexp.MustCompile(`^p-[0-9a-f]{8}$`)
	// A slug is the panel's short name in /panels/<slug>. It never looks like an id or the editor's path.
	panelSlugRe = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,30}[a-z0-9])?$`)
	artIDRe     = regexp.MustCompile(`^a-[0-9a-f]{8}$`)

	errPanelCap   = &panelClientFail{http.StatusConflict, "conflict", "too many panels"}
	errSlugTaken  = &panelClientFail{http.StatusConflict, "conflict", "another panel already has that short name"}
	errPanelMoved = &panelClientFail{http.StatusConflict, "conflict", "this panel changed after you read it; read it again and save your change on the new copy"}
	errArtCap     = &panelClientFail{http.StatusConflict, "conflict", "this panel's artwork would pass the 64 MB total; delete some artwork first"}
)

// PanelShare: Mode is panelShareMe, panelShareNamed (Users) or panelShareAll. Everyone it
// reaches can use the panel, never change it.
type PanelShare struct {
	Mode  string   `yaml:"mode" json:"mode"`
	Users []string `yaml:"users,omitempty" json:"users,omitempty"`
}

// PanelArt is one stored artwork file. Type comes from the content when it was uploaded.
type PanelArt struct {
	ID   string `yaml:"id" json:"id"`
	Type string `yaml:"type" json:"type"`
	Size int    `yaml:"size" json:"size"`
}

// Panel is a file's content. Cells and Settings stay free-form here: their shape belongs to
// the panel page and editor. Extra keeps any field this version does not know, so an
// older Sode never drops what a newer one wrote.
type Panel struct {
	ID   string `yaml:"id" json:"id"`
	Name string `yaml:"name" json:"name"`
	// Type is panelTypeButtons or panelTypeGrid, fixed when the panel is made (ADR 0011).
	Type string `yaml:"type,omitempty" json:"type"`
	// Owner is the owning user's id. As sent, owner is that user's live name (panelOut).
	Owner  string `yaml:"owner" json:"owner"`
	Acts   string `yaml:"acts" json:"acts"`
	Client string `yaml:"client,omitempty" json:"client,omitempty"` // the API client of an api panel
	// Slug is the optional short name that opens the panel at /panels/<slug>. Unique across panels.
	Slug string `yaml:"slug,omitempty" json:"slug,omitempty"`
	// ClientRights rides the API only: sent by an editor, read from the client in the config,
	// never stored in the panel file.
	ClientRights *config.Rights `yaml:"-" json:"clientRights,omitempty"`
	Share        PanelShare     `yaml:"share" json:"share"`
	Rows         int            `yaml:"rows" json:"rows"`
	Cols         int            `yaml:"cols" json:"cols"`
	Pages        []PanelPage    `yaml:"pages" json:"pages"`
	// LegacyCells is the one grid of a file or body from before Pages; normalize moves it into Pages and it is never
	// written.
	LegacyCells []map[string]any `yaml:"cells,omitempty" json:"cells,omitempty"`
	Settings    map[string]any   `yaml:"settings" json:"settings"`
	Art         []PanelArt       `yaml:"art,omitempty" json:"art,omitempty"`
	// nil on a Buttons panel.
	Sources      *GridEdge `yaml:"sources,omitempty" json:"sources,omitempty"`
	Destinations *GridEdge `yaml:"destinations,omitempty" json:"destinations,omitempty"`
	// Rev is the server's: it counts stored changes, and an open panel updates when it moves.
	Rev int `yaml:"rev,omitempty" json:"rev"`
	// Broken and Moved as on config.Preset; brokencheck.go keeps them.
	Broken []config.Missing `yaml:"broken,omitempty" json:"broken,omitempty"`
	Moved  []config.Missing `yaml:"moved,omitempty" json:"moved,omitempty"`
	// TieLines is the tie line setting (panelties.go). It is not part of the layout.
	TieLines *PanelTies `yaml:"tieLines,omitempty" json:"tieLines,omitempty"`
	// HideFromDirectory leaves a Public panel out of /panels/public (paneldirectory.go). It goes with acts, not with the
	// layout, so a Push cannot list a hidden panel. Stored as true or not at all. As sent, nil is a body without it.
	HideFromDirectory *bool `yaml:"hideFromDirectory,omitempty" json:"hideFromDirectory,omitempty"`

	Extra map[string]any `yaml:",inline" json:"-"`
}

// panelKnown are the JSON names the struct owns plus every output-only field a read adds (panelOut, monFields,
// apiPanelRead). So a client that echoes a read back does not plant one in Extra. Keep in step with those.
var panelKnown = []string{"id", "name", "type", "sources", "destinations", "owner", "acts", "client", "slug", "share", "rows", "cols", "pages", "cells", "settings", "art", "rev", "broken", "moved", "canEdit", "clientRights", "hasKey", "clientNetworks", "online", "watching", "instances", "artDefaults", "keyless", "instancesOnline", "instancesKnown", "instancesLost", "hiddenInstances", "watchingInstances", "leftOutInstances", "rights", "artSkipped", "confirm", "tieLines", "hideFromDirectory"}

// extraOwnFields is extra without panelKnown names: old files, checkpoints and sets can hold one.
// A copy, since a stored panel can share extra.
func extraOwnFields(extra map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range extra {
		if !slices.Contains(panelKnown, k) {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

type panelPlain Panel // no methods, so the JSON hooks below do not recurse

func (p Panel) MarshalJSON() ([]byte, error) {
	b, err := json.Marshal(panelPlain(p))
	if err != nil || len(p.Extra) == 0 {
		return b, err
	}
	var m map[string]json.RawMessage
	json.Unmarshal(b, &m)
	for k, v := range p.Extra {
		if _, own := m[k]; !own {
			m[k], _ = json.Marshal(v)
		}
	}
	return json.Marshal(m)
}

func (p *Panel) UnmarshalJSON(b []byte) error {
	var plain panelPlain
	if err := json.Unmarshal(b, &plain); err != nil {
		return err
	}
	var m map[string]any
	json.Unmarshal(b, &m)
	for _, k := range panelKnown {
		delete(m, k)
	}
	*p = Panel(plain)
	p.Extra = nil
	if len(m) > 0 {
		p.Extra = m
	}
	return nil
}

// normalize fills defaults; it never fails, validatePanel judges the result.
func (p *Panel) normalize() {
	if p.Type == "" {
		p.Type = panelTypeButtons
	}
	if p.Acts == "" {
		p.Acts = panelActsSession
	}
	if p.Share.Mode == "" {
		p.Share.Mode = panelShareMe
	}
	if p.Settings == nil {
		p.Settings = map[string]any{}
	}
	if !p.hidden() {
		p.HideFromDirectory = nil
	}
	if p.Type == panelTypeGrid {
		p.normalGrid()
		return
	}
	if p.Rows == 0 {
		p.Rows = 4
	}
	if p.Cols == 0 {
		p.Cols = 8
	}
	p.Pages = normalPages(p.Pages, p.LegacyCells, p.ID)
	p.LegacyCells = nil
}

func validatePanel(p *Panel) error {
	p.Name = cleanText(strings.TrimSpace(p.Name), panelNameMax)
	switch {
	case p.Name == "":
		return errors.New("a panel needs a name")
	case p.Slug != "" && !validPanelSlug(p.Slug):
		return errors.New("a short name has 1 to 32 lowercase letters, digits and dashes. It starts and ends with a letter or digit")
	case p.Type != panelTypeGrid && (p.Rows < 1 || p.Rows > panelRowsMax || p.Cols < 1 || p.Cols > panelColsMax):
		return fmt.Errorf("rows and columns are 1 to %d and 1 to %d", panelRowsMax, panelColsMax)
	case p.Acts != panelActsSession && !actsHasClient(p.Acts):
		return fmt.Errorf("acts is %q, %q, %q or %q", panelActsSession, panelActsAPI, panelActsBoth, panelActsPublic)
	case !slices.Contains([]string{panelShareMe, panelShareNamed, panelShareAll}, p.Share.Mode):
		return fmt.Errorf("share mode is %q, %q or %q", panelShareMe, panelShareNamed, panelShareAll)
	case len(p.Share.Users) > config.MaxUsers:
		return errors.New("too many named users")
	}
	if err := checkGrid(p); err != nil {
		return err
	}
	if p.Type != panelTypeGrid {
		pages, err := checkPages(p.Pages, p.Rows, p.Cols)
		if err != nil {
			return err
		}
		p.Pages = pages
	}
	settings, err := cleanSettings(p.Settings)
	if err != nil {
		return err
	}
	p.Settings = settings
	if p.Share.Mode != panelShareNamed {
		p.Share.Users = nil
	}
	return nil
}

// cleanSettings checks the settings Sode reads itself; the rest belong to the page and editor.
func cleanSettings(settings map[string]any) (map[string]any, error) {
	for _, key := range []string{panelAskNameKey, panelUpdateNowKey} {
		if v, ok := settings[key]; ok {
			if _, isBool := v.(bool); !isBool {
				return nil, errors.New(key + " is true or false")
			}
		}
	}
	if v, ok := settings[panelMultiviewKey]; ok {
		if _, isBool := v.(bool); !isBool {
			return nil, errors.New(panelMultiviewKey + " is true or false")
		}
	}
	if v, ok := settings[panelCellShapeKey]; ok && !validCellShape(v) {
		return nil, fmt.Errorf("the Cell shape (settings.%s) is %s", panelCellShapeKey, strings.Join(cellShapes, ", "))
	}
	if v, ok := settings[panelModeKey]; ok && v != nil {
		if m, isText := v.(string); !isText || !slices.Contains(panelModes, m) {
			return nil, errors.New("the take flow (settings.mode) is take, takeOnly or instant")
		}
	}
	return cleanFixedDests(settings)
}

// asksName: the page asks for an instance name. Keep in step with askInstanceName in web/panelrun.js.
func asksName(p Panel) bool { v, set := p.Settings[panelAskNameKey]; return !set || v != false }

func validPanelID(id string) bool { return panelIDRe.MatchString(id) }

// actsHasClient: the panel owns an API client and holds keys. Keep in step with hasClient in web/panelsrules.js.
func actsHasClient(acts string) bool {
	return acts == panelActsAPI || acts == panelActsBoth || acts == panelActsPublic
}

// panelPageNames are the pages beside /panels/<slug>. Keep in step with PAGE_NAMES in web/slugrules.js.
var panelPageNames = []string{"editor", panelDirectoryPage}

// validPanelSlug leaves out panelPageNames and anything shaped like an id, so a slug never shadows either.
func validPanelSlug(s string) bool {
	return len(s) <= 32 && panelSlugRe.MatchString(s) && !slices.Contains(panelPageNames, s) && !validPanelID(s)
}

func (p Panel) hidden() bool { return p.HideFromDirectory != nil && *p.HideFromDirectory }

func (s *panelStore) slugTakenLocked(slug, id string) bool {
	if slug == "" {
		return false
	}
	for _, q := range s.AllLocked() {
		if q.Slug == slug && q.ID != id {
			return true
		}
	}
	return false
}

func (s *panelStore) bySlug(slug string) (Panel, bool) {
	s.Lock()
	defer s.Unlock()
	if slug != "" {
		for _, q := range s.AllLocked() {
			if q.Slug == slug {
				return q, true
			}
		}
	}
	return Panel{}, false
}

// panelStore: Panel values held here are never mutated in place; every change stores a new
// one, so a copy returned by Get stays valid. Never change a panel with App.mu held: changes write files under
// the lock of filestore.YAMLDir. Get and list only read memory.
type panelStore struct {
	filestore.YAMLDir[Panel]
	art   filestore.BlobDir // "<id>.art/<artID>" under the panels folder
	probs []string
	// skipped holds ids of panel files on disk that failed to load; dirFailed is set when the
	// folder itself could not be read. Startup keeps their clients (dropOrphanPanelClients).
	skipped   map[string]bool
	dirFailed bool
	cps       map[string][]panelCheckpoint // checkpoints read so far, see panelpush.go
	sets      *panelSetStore
}

// loadPanels runs one time, from New. A missing folder is empty. A file that does not parse, or
// whose id differs from its name, is logged, kept in problems and skipped.
func loadPanels(cfgPath string) *panelStore {
	s := &panelStore{skipped: map[string]bool{}, sets: loadPanelSets(cfgPath)}
	s.Init(filestore.Spec[Panel]{
		Prefix: "p-",
		IDOf:   func(p *Panel) *string { return &p.ID },
		NameOf: func(p Panel) string { return p.Name },
		PathOf: func(dir string, p Panel) string { return filepath.Join(dir, p.ID+".yaml") },
	})
	if cfgPath == "" {
		return s
	}
	s.SetDir(filepath.Join(filepath.Dir(cfgPath), panelsDir))
	s.art.SetDir(s.Dir())
	slugSeen := map[string]bool{}
	err := s.LoadDir(s.Dir(), func(path, id string, b []byte, err error) (Panel, bool) {
		var p Panel
		if err != nil {
			s.skip(id, "%s: %v", path, err)
			return p, false
		}
		if err := yaml.Unmarshal(b, &p); err != nil {
			s.skip(id, "%s: not valid YAML: %v", path, err)
			return p, false
		}
		if p.ID != id || !validPanelID(id) {
			s.skip(id, "%s: the file name and its id %q differ", path, p.ID)
			return p, false
		}
		l := layoutOf(p)
		l.LegacyCells = p.LegacyCells
		if err := l.noRouterProblem(); err != nil {
			s.skip(id, "%s: %v", path, err)
			return p, false
		}
		p.Extra = extraOwnFields(p.Extra)
		p.normalize()
		// In memory the list is always []config.Ref; load drops a bad hand-edited list.
		if settings, err := cleanFixedDests(p.Settings); err != nil {
			s.problem("%s: %v, so the fixed destinations were dropped", path, err)
			delete(p.Settings, panelFixedKey)
		} else {
			p.Settings = settings
		}
		// Art ids name files under <id>.art, so a hand-edited one must not reach a path.
		p.Art = slices.DeleteFunc(p.Art, func(a PanelArt) bool {
			if artIDRe.MatchString(a.ID) {
				return false
			}
			s.problem("%s: artwork id %q is not valid, so it was dropped", path, a.ID)
			return true
		})
		// A slug from before the directory had this address. The panel still opens by its id.
		if p.Slug == panelDirectoryPage {
			s.problem("%s: %q is now the address of the public directory, so this short name was dropped; use /panels/%s", path, p.Slug, id)
			p.Slug = ""
		}
		if p.Slug != "" && (!validPanelSlug(p.Slug) || slugSeen[p.Slug]) {
			s.problem("%s: short name %q is not valid or is used by an earlier panel, so it was dropped", path, p.Slug)
			p.Slug = ""
		}
		slugSeen[p.Slug] = true
		return p, true
	})
	if err != nil && !os.IsNotExist(err) {
		s.dirFailed = true
		s.problem("%s: %v; every panel's API client was kept", s.Dir(), err)
	}
	return s
}

func (s *panelStore) skip(id, format string, args ...any) {
	s.skipped[id] = true
	s.problem(format+"; its API client, if any, was kept", args...)
}

func (s *panelStore) problem(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("panels: skipped %s", msg)
	s.probs = append(s.probs, msg)
}

func (s *panelStore) list() []Panel { return s.Sorted(nil) }

// writeLocked saves p before the map changes, so a failed write leaves memory as the file is.
// Every change that an editor's save could undo moves Rev. Open panels poll it to know they are out of date.
func (s *panelStore) writeLocked(p *Panel) error {
	p.Rev++
	return s.writeQuietLocked(p)
}

// writeQuietLocked keeps Rev. It is for the fields that a save never sets and an open panel never draws: Art and Owner.
func (s *panelStore) writeQuietLocked(p *Panel) error {
	p.Extra = extraOwnFields(p.Extra)
	return s.YAMLDir.WriteLocked(*p)
}

// Callers validate first.
func (s *panelStore) create(p Panel) (Panel, error) {
	return s.Insert(p, panelMax, errPanelCap, s.vetNewLocked, s.writeNewLocked)
}

func (s *panelStore) vetNewLocked(p Panel) error {
	if s.slugTakenLocked(p.Slug, "") {
		return errSlugTaken
	}
	return s.tieClashErrLocked(p)
}

func (s *panelStore) writeNewLocked(p *Panel) error {
	p.normalize()
	return s.writeLocked(p)
}

// createAs is create, but an imported panel keeps its id when nobody holds it, so its links still work.
func (s *panelStore) createAs(p Panel) (Panel, error) {
	if !panelIDRe.MatchString(p.ID) {
		p.ID = ""
	}
	return s.InsertAs(p, panelMax, errPanelCap, s.vetNewLocked, s.writeNewLocked)
}

func (s *panelStore) replace(p Panel) (bool, error) {
	s.Lock()
	defer s.Unlock()
	return s.replaceLocked(p)
}

// replaceBody stores an editor's save. Artwork, owner and Rev come from the stored copy under the lock.
// So an upload or a new owner that landed after the caller read the panel is kept.
// from is the rev that the save was made on, and 0 is not known. When the panel moved since, the save is refused,
// or it would undo the other change. again lets one through that asks for what is stored: a client whose first answer
// was lost sends the same save twice.
func (s *panelStore) replaceBody(p Panel, from int, again bool) (bool, error) {
	s.Lock()
	defer s.Unlock()
	if cur, ok := s.GetLocked(p.ID); ok {
		if from != 0 && from != cur.Rev {
			if again && sameSaved(p, cur) {
				return true, nil
			}
			return true, errPanelMoved
		}
		p.Art, p.Owner, p.Rev = cur.Art, cur.Owner, cur.Rev
		// An editor sends no marks; the Broken check keeps them.
		if p.Broken == nil {
			p.Broken = cur.Broken
		}
		if p.Moved == nil {
			p.Moved = cur.Moved
		}
	}
	return s.replaceLocked(p)
}

// sameSaved compares the fields that a save sets. Compared as stored, since a body and a file give one value as two Go types.
func sameSaved(a, b Panel) bool {
	file := func(p Panel) string {
		p.Art, p.Owner, p.Rev, p.Broken, p.Moved, p.Extra = nil, "", 0, nil, nil, extraOwnFields(p.Extra)
		b, err := yaml.Marshal(p)
		if err != nil {
			return "" // equal to nothing
		}
		return string(b)
	}
	x := file(a)
	return x != "" && x == file(b)
}

func (s *panelStore) replaceLocked(p Panel) (bool, error) {
	if _, ok := s.GetLocked(p.ID); !ok {
		return false, nil
	}
	if s.slugTakenLocked(p.Slug, p.ID) {
		return true, errSlugTaken
	}
	if err := s.tieClashErrLocked(p); err != nil {
		return true, err
	}
	if err := s.writeLocked(&p); err != nil {
		return true, err
	}
	s.SetLocked(p.ID, p)
	return true, nil
}

// renames and removed use lowercased names. Owner is an id, so a Users save does not touch it (moveOwners moves a
// removed owner's panels).
func (s *panelStore) followUsers(renames map[string]string, removed map[string]bool) (int, error) {
	s.Lock()
	defer s.Unlock()
	n := 0
	var first error
	for id, p := range s.AllLocked() {
		q := p
		changed := false
		if len(p.Share.Users) > 0 {
			users := make([]string, 0, len(p.Share.Users))
			for _, u := range p.Share.Users {
				k := strings.ToLower(u)
				if removed[k] {
					changed = true
					continue
				}
				if to, ok := renames[k]; ok && to != u {
					u, changed = to, true
				}
				users = append(users, u)
			}
			q.Share.Users = users
		}
		if !changed {
			continue
		}
		if err := s.writeLocked(&q); err != nil {
			first = cmp.Or(first, err)
			continue
		}
		s.SetLocked(id, q)
		n++
	}
	return n, first
}

func (s *panelStore) ownedBy(user string) int {
	return len(s.Sorted(func(p Panel) bool { return user != "" && p.Owner == user }))
}

// A failed write skips that panel; the first error is returned.
func (s *panelStore) moveOwners(to map[string]string) (int, error) {
	if len(to) == 0 {
		return 0, nil
	}
	s.Lock()
	defer s.Unlock()
	n := 0
	var first error
	for id, p := range s.AllLocked() {
		nw, ok := to[p.Owner]
		if !ok {
			continue
		}
		q := p
		q.Owner = nw
		if err := s.writeQuietLocked(&q); err != nil {
			first = cmp.Or(first, err)
			continue
		}
		s.SetLocked(id, q)
		n++
	}
	return n, first
}

func (s *panelStore) delete(id string) (bool, error) {
	return s.Remove(id, func(Panel) {
		if panelIDRe.MatchString(id) { // as dropCheckpoints
			s.art.DelPrefix(id + ".art")
		}
		s.dropCheckpoints(id)
	})
}

func (s *panelStore) rewrite(fn func(*Panel) bool) error { return s.rewriteEach(fn, func() {}) }

// rewriteEach calls wrote after each panel that is written.
func (s *panelStore) rewriteEach(fn func(*Panel) bool, wrote func()) error {
	s.Lock()
	defer s.Unlock()
	var first error
	for id, p := range s.AllLocked() {
		if !fn(&p) {
			continue
		}
		if err := s.writeLocked(&p); err != nil {
			first = cmp.Or(first, err)
			continue
		}
		s.SetLocked(id, p)
		wrote()
	}
	return first
}

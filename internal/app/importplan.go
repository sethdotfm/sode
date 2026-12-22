package app

import (
	"cmp"
	"errors"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// Add import and Replace import (docs/agents/profiles.md): planImport works out what a checked export file does to this
// install, item by item. The check route answers the plan with the preselected choices. The apply route
// plans again under cfgMu with the page's choices and writes that plan.

const (
	importAdd     = "add"
	importReplace = "replace" // empties each ticked category first (importreplace.go)
)

const (
	useNew     = "new"
	useCurrent = "current"
	useSkip    = "skip"
	useRename  = "rename"
)

// importReq is the apply route's plan part. Categories none means every category in the file except
// Routers, which a file brings for its references and which changes the router only when ticked. Choices
// is by category, then by item key.
type importReq struct {
	Mode       string                       `json:"mode"`
	Categories []string                     `json:"categories"`
	Pick       map[string][]string          `json:"pick"`
	Sections   []string                     `json:"sections"`
	Choices    map[string]map[string]string `json:"choices"`
	// KeepAdmins is Keep current Administrators, for Replace import; left out means ticked.
	KeepAdmins *bool `json:"keepAdmins,omitempty"`
	// Routers: file router UID → target UID, "" for none. A file router left out gets its default target.
	Routers map[string]string `json:"routers,omitempty"`
	// Names: remapRef key → the target numbers it moves to. Two are Add both (destinations only); none is Skip.
	Names map[string][]int `json:"names,omitempty"`
	// Filters: remapSet key → the page's text for a set on a moved router, its number and range terms decided.
	Filters map[string]remapFilter `json:"filters,omitempty"`
	// restore: setup restore, which replaces the install. A router with no names keeps the file's references as they
	// are. No live store waits for them, and the Broken check runs after the first names read.
	restore bool
}

// importItem is one file item. Key is the key in pick and choices. Users, presets and panels use the hidden
// id, filter sets and API clients the name. Settings use the section name, Routers the UID, and Everyone
// bookmarks its category name.
type importItem struct {
	Key    string           `json:"key"`
	Name   string           `json:"name"`
	Clash  string           `json:"clash,omitempty"` // the live item's name
	Choice string           `json:"choice,omitempty"`
	Same   bool             `json:"same,omitempty"` // equal to the live item: nothing is written
	As     string           `json:"as,omitempty"`   // the name it imports as, when not Name
	Broken []config.Missing `json:"broken,omitempty"`
	Note   string           `json:"note,omitempty"`
	Kind   string           `json:"kind,omitempty"` // panels: panel, template, checkpointSet; artwork: icon, default
	// NoRename: this clash has no Rename, as a tie line with the same two ends as its twin.
	NoRename bool `json:"noRename,omitempty"`
	// Refused: why this item alone is not imported; the others of its category are.
	Refused string `json:"refused,omitempty"`
	// Remove: a live item that Replace import removes, since the file does not hold it.
	Remove bool `json:"remove,omitempty"`
	Size   int  `json:"size,omitempty"` // bytes of the file item before compression, images included
}

func (it importItem) writes() bool {
	return !it.Same && !it.Remove && it.Refused == "" && (it.Clash == "" || it.Choice == useNew || it.Choice == useRename)
}

func (it importItem) overwrites() bool { return it.writes() && it.Clash != "" && it.Choice == useNew }

type importCat struct {
	Items   []importItem `json:"items"`
	Refused string       `json:"refused,omitempty"`
}

type importPlan struct {
	SameInstall bool                  `json:"sameInstall"`
	Critical    bool                  `json:"critical"`
	Categories  map[string]*importCat `json:"categories"`
	// Refused: why the whole import is refused; the apply writes nothing.
	Refused string     `json:"refused,omitempty"`
	Remap   *remapInfo `json:"remap,omitempty"`
}

func (p importPlan) writes(cat string) bool {
	c := p.Categories[cat]
	return c != nil && c.Refused == "" && slices.ContainsFunc(c.Items, importItem.writes)
}

// written counts the items that write, less the panels in failed.
func (p importPlan) written(failed map[string]string) int {
	n := 0
	for name, cat := range p.Categories {
		for _, it := range cat.Items {
			if cat.Refused == "" && it.writes() && !(name == catPanels && failed[it.Key] != "") {
				n++
			}
		}
	}
	return n
}

// plannedPanel is a panel write that waits for the config commit. Live is the panel it replaces, if any.
type plannedPanel struct {
	P      Panel
	FileID string
	Live   *Panel
	Cps    []panelCheckpoint // the file's Push checkpoints, added to the panel's
}

// planBase is what the import planner and the Inbox card planner share.
type planBase struct {
	live, next config.Config
	req        importReq
	same       bool // a file from this install: matched by hidden id, Use new preselected
	replace    bool
	check      *refCheck
	// waits: with no names at all, the items that hold references, by category and key, to their names.
	waits map[string]map[string]string
	plan  importPlan
}

// names: every live router's names.
func newPlanBase(live config.Config, names liveNameSet, req importReq, same bool) planBase {
	check := newRefCheck(live, names)
	check.trust = req.restore
	return planBase{live: live, next: live.Clone(), req: req, same: same, check: check,
		plan: importPlan{SameInstall: same, Categories: map[string]*importCat{}}}
}

// step plans one category on a copy of next and keeps the copy unless the category is refused. inConfig: its items
// are in the config, which must still validate.
func (p *planBase) step(name string, inConfig bool, run func(*config.Config, *importCat) error) (*importCat, error) {
	cat := &importCat{Items: []importItem{}}
	p.plan.Categories[name] = cat
	cand := p.next.Clone()
	p.check.waited = false
	err := run(&cand, cat)
	if err == nil && p.check.waited {
		err = errors.New("router names not read yet: try again after the re-read")
	}
	if err == nil && inConfig {
		cand.Normalize()
		err = validateSave(p.live, cand)
	}
	if err != nil {
		cat.Refused = err.Error()
		return cat, err
	}
	p.next = cand
	return cat, nil
}

func (p *planBase) picked(cat, key string) bool {
	if _, waits := p.waits[cat][key]; waits {
		return false
	}
	return picked(p.req.Pick, cat, key)
}

// choice is the page's choice for a clashing item, when it is a valid one. Else a file from this install, or a kind
// with no Rename, gets Use new and the rest Rename. Replace import always uses the file's item.
func (p *planBase) choice(cat, key string, rename bool) string {
	c := p.req.Choices[cat][key]
	switch {
	case p.replace:
		return useNew
	case c == useNew || c == useCurrent || c == useSkip || c == useRename && rename:
		return c
	case p.same || !rename:
		return useNew
	}
	return useRename
}

type settled int

const (
	keepLive  settled = iota // Same, Use current or Skip: the item writes nothing
	overwrite                // Use new: the file item takes its live twin's place
	addItem                  // no twin, or Rename to it.As
)

// settle decides a file item whose live twin is named clash. taken tests a name for Rename; nil is a kind with no
// Rename.
func (p *planBase) settle(it *importItem, cat, clash string, same bool, taken func(string) bool) settled {
	it.Clash = clash
	if same {
		it.Same = true
		return keepLive
	}
	it.Choice = p.choice(cat, it.Key, taken != nil)
	switch it.Choice {
	case useNew:
		return overwrite
	case useRename:
		it.As = nextName(it.Name, taken)
		return addItem
	}
	return keepLive
}

func (it importItem) liveID(twin string) string {
	if it.Choice == useSkip {
		return ""
	}
	return twin
}

func namesIn[T any](list []T, nameOf func(T) string) func(string) bool {
	return func(n string) bool {
		return slices.ContainsFunc(list, func(x T) bool { return strings.EqualFold(nameOf(x), n) })
	}
}

func presetName(x config.Preset) string { return x.Name }
func setName(x config.FilterSet) string { return x.Name }
func panelName(x Panel) string          { return x.Name }

type importPlanner struct {
	planBase
	b          *exportBundle
	keepAdmins bool
	noHashes   bool   // no file user carries a PIN hash, so the importing Administrator stays
	noAdmin    bool   // the Users step would leave no Administrator with a PIN: the whole import is refused
	actor      string // the importing user's id; "" with no users
	secure     bool
	liveNames  liveNameSet
	// routers: file router UID → its target here, "" for none (importrouters.go). drops: item → the titles of the
	// routers with no target that it names.
	routers routerMap
	// clash: the final map puts two file routers on one target (planRemap). The check and the apply refuse it.
	clash      error
	drops      map[string][]string
	livePanels []Panel
	removed    importRemovals
	users      map[string]string // file user id → live id, "" when skipped
	presets    map[string]string // file preset id → live id, "" when skipped
	sets       map[string]string // file filter set id → live id, "" when skipped
	icons      map[string]string // file icon id → live id, "" when skipped
	panelIDs   map[string]string // file panel id → live id; a new panel's is added when it is stored
	ties       map[string]string // file tie line id → live id, "" when skipped
	panels     []plannedPanel
	// movedDefaults: Default artwork index → where the remap step moves its reference.
	movedDefaults map[int]config.Ref

	liveTemplates  []Template
	liveSets       []PanelSet
	liveIcons      []LibIcon
	liveDefaults   []ArtDefault
	liveIconFile   func(id string) ([]byte, LibIcon, bool)
	iconWrites     []plannedIcon
	defaultWrites  []plannedDefault
	templateWrites []plannedTemplate
	setWrites      []plannedSet

	written    []string // config keys the commit copies from next
	pending    []string // keys the step being planned adds to written when its category is accepted
	overwrites []string // the names of the items Use new writes over: they make the import Critical
}

func planImport(live config.Config, names liveNameSet, lv importLive, b *exportBundle, req importReq, actor string, secure bool) *importPlanner {
	p := &importPlanner{
		planBase: newPlanBase(live, names, req, b.Manifest.Install != "" && b.Manifest.Install == live.InstallUID),
		b:        b, actor: actor, secure: secure,
		liveNames: names, livePanels: lv.Panels, users: map[string]string{}, presets: map[string]string{}, sets: map[string]string{},
		icons: map[string]string{}, panelIDs: map[string]string{}, ties: map[string]string{},
		liveTemplates: lv.Templates, liveSets: lv.Sets, liveIcons: lv.Icons, liveDefaults: lv.Defaults, liveIconFile: lv.IconFile,
	}
	p.replace = req.Mode == importReplace
	p.keepAdmins = req.KeepAdmins == nil || *req.KeepAdmins
	p.noHashes = !slices.ContainsFunc(b.Users, fileHash)
	p.removed.users = map[string]bool{}
	if p.liveIconFile == nil {
		p.liveIconFile = func(string) ([]byte, LibIcon, bool) { return nil, LibIcon{}, false }
	}
	p.planRemap()
	p.waits = p.itemsWithRefs()
	steps := []struct {
		cat  string
		keys []string
		run  func(*config.Config, *importCat) error
	}{
		{catSettings, nil, p.planSettings},
		{catRouters, nil, p.planRouters},
		{catTieLines, []string{"tieLines"}, p.planTieLines},            // after Routers, so a tie line checks against them
		{catPresets, []string{"presets", "presetKeys"}, p.planPresets}, // before Users and API clients, whose Rights map preset ids
		{catUsers, []string{"users"}, p.planUsers},
		{catFilterSets, []string{"filterSets"}, p.planFilterSets},
		{catBookmarks, []string{"bookmarks"}, p.planBookmarks}, // after Presets, whose ids its keys can hold
		{catAPIClients, []string{"apiClients"}, p.planAPIClients},
		{catArtwork, nil, p.planArtwork},
		{catPanels, nil, p.planPanelsAll},
		{catBrowser, nil, p.planBrowser},
	}
	for _, s := range steps {
		if !p.wanted(s.cat) {
			continue
		}
		p.pending = nil
		run := s.run
		if p.replace {
			run = func(cand *config.Config, cat *importCat) error {
				if err := s.run(cand, cat); err != nil {
					return err
				}
				return p.emptyRest(s.cat, cand, cat)
			}
		}
		cat, err := p.step(s.cat, !slices.Contains([]string{catPanels, catArtwork, catBrowser}, s.cat), run)
		if err != nil {
			p.noAdmin = p.noAdmin || errors.Is(err, errNoAdministrator)
			p.refused(s.cat)
			continue
		}
		for _, key := range slices.Sorted(maps.Keys(p.waits[s.cat])) {
			if picked(p.req.Pick, s.cat, key) {
				it := importItem{Key: key, Name: p.waits[s.cat][key], Refused: waitsForNames}
				if s.cat == catPanels {
					it.Kind = kindPanel
				}
				cat.Items = append(cat.Items, it)
			}
		}
		p.check.setLevels(p.next)
		if s.cat == catUsers {
			p.actor = p.adminFor(p.next)
		}
		p.written = append(p.written, p.pending...)
		if slices.ContainsFunc(cat.Items, func(it importItem) bool { return it.writes() || it.Remove }) {
			p.written = append(p.written, s.keys...)
		}
	}
	for _, c := range p.plan.Categories {
		if c.Refused != "" {
			continue
		}
		for _, it := range c.Items {
			if it.overwrites() {
				p.overwrites = append(p.overwrites, it.Name)
			}
		}
	}
	slices.Sort(p.overwrites)
	if p.replace && len(p.overwrites) == 0 {
		p.overwrites = []string{"Replace import"}
	}
	p.plan.Critical = p.replace || len(p.overwrites) > 0
	if p.noAdmin {
		p.plan.Refused = errNoAdministrator.Error()
	}
	return p
}

// refused undoes what a refused category would have mapped, so later categories see its items as missing.
func (p *importPlanner) refused(cat string) {
	switch cat {
	case catUsers:
		p.users = map[string]string{}
		p.removed.users = map[string]bool{}
	case catPresets:
		p.presets = map[string]string{}
	case catTieLines:
		p.ties = map[string]string{}
	case catFilterSets:
		p.sets = map[string]string{}
	case catArtwork:
		p.icons, p.iconWrites, p.defaultWrites = map[string]string{}, nil, nil
		p.removed.icons, p.removed.defaults = nil, nil
	case catPanels:
		p.panels, p.templateWrites, p.setWrites = nil, nil, nil
		p.removed.panels, p.removed.templates, p.removed.sets = nil, nil, nil
	}
}

func (p *importPlanner) wanted(cat string) bool {
	if !slices.Contains(p.b.Manifest.Categories, cat) {
		return false
	}
	if len(p.req.Categories) == 0 {
		return cat != catRouters && cat != catBrowser
	}
	return slices.Contains(p.req.Categories, cat)
}

// presetTo and setTo give the id here of a file preset or filter set, as this import maps it. Else a file from this
// install keeps the id and another gets "".
func (p *importPlanner) presetTo(id string) string { return p.idHere(p.presets, id) }
func (p *importPlanner) setTo(id string) string    { return p.idHere(p.sets, id) }

func (p *importPlanner) idHere(m map[string]string, id string) string {
	to, mapped := m[id]
	if !mapped && p.same {
		to = id
	}
	return to
}

const waitsForNames = "it holds router references; import it after Sode reads the router names"

// itemsWithRefs: the items with a reference on a live router that has no names at all.
func (p *importPlanner) itemsWithRefs() map[string]map[string]string {
	held := map[string]bool{}
	refWalk(p.b, func(_ string, r config.Ref, _ refUse, item string) []config.Ref {
		held[item] = held[item] || p.check.unknown(r.Router)
		return nil
	})
	out := map[string]map[string]string{catUsers: {}, catPresets: {}, catPanels: {}}
	for _, s := range p.b.Presets {
		if held["/"+s.ID] {
			out[catPresets][s.ID] = s.Name
		}
	}
	for _, u := range p.b.Users {
		key := cmp.Or(u.ID, u.Name)
		if held["user/"+key] || slices.ContainsFunc(u.Profile.Presets, func(s config.Preset) bool { return held[u.ID+"/"+s.ID] }) {
			out[catUsers][key] = u.Name
		}
	}
	for _, fp := range p.b.Panels.Panels {
		if held["panel/"+fp.ID] {
			out[catPanels][fp.ID] = fp.Name
		}
	}
	return out
}

// configFieldsByYAML: top-level Config fields by yaml key, for copying a Settings section.
func configFieldsByYAML() map[string][]int {
	out := map[string][]int{}
	for _, f := range reflect.VisibleFields(reflect.TypeFor[config.Config]()) {
		if f.Anonymous || len(f.Index) != 1 {
			continue
		}
		if name, _, _ := strings.Cut(f.Tag.Get("yaml"), ","); name != "" && name != "-" {
			out[name] = f.Index
		}
	}
	return out
}

func copyConfigKey(dst, src *config.Config, idx []int) {
	reflect.ValueOf(dst).Elem().FieldByIndex(idx).Set(reflect.ValueOf(src).Elem().FieldByIndex(idx))
}

// overlaySetting copies key k from the file. Of a nested key it takes the fields the file has or leaves out when
// empty. So an older file keeps the live value of a newer field.
func (p *importPlanner) overlaySetting(dst *config.Config, k string, idx []int) {
	to, from := reflect.ValueOf(dst).Elem().FieldByIndex(idx), reflect.ValueOf(p.b.Settings).Elem().FieldByIndex(idx)
	if to.Kind() != reflect.Struct {
		to.Set(from)
		return
	}
	for i := range to.NumField() {
		name, opts, _ := strings.Cut(to.Type().Field(i).Tag.Get("yaml"), ",")
		if name == "" || p.b.SettingKeys[k+"."+name] || strings.Contains(opts, "omitempty") {
			to.Field(i).Set(from.Field(i))
		}
	}
}

// planSettings copies each file section's keys over live. A section that changes something is a Use new
// clash on global settings; Skip or Use current leaves it.
func (p *importPlanner) planSettings(cand *config.Config, cat *importCat) error {
	if p.b.Settings == nil {
		return nil
	}
	fields := configFieldsByYAML()
	for _, sec := range exportSections {
		if !slices.Contains(p.b.Sections, sec.Name) || len(p.req.Sections) > 0 && !slices.Contains(p.req.Sections, sec.Name) {
			continue
		}
		it := importItem{Key: sec.Name, Name: sectionNames[sec.Name]}
		keys := slices.DeleteFunc(slices.Clone(sec.Keys), func(k string) bool { _, ok := fields[k]; return !ok || !p.b.SettingKeys[k] })
		one := cand.Clone()
		for _, k := range keys {
			p.overlaySetting(&one, k, fields[k])
		}
		one.Normalize()
		changed := slices.ContainsFunc(keys, func(k string) bool {
			return !reflect.DeepEqual(reflect.ValueOf(one).FieldByIndex(fields[k]).Interface(), reflect.ValueOf(*cand).FieldByIndex(fields[k]).Interface())
		})
		if !changed {
			it.Same = true
			cat.Items = append(cat.Items, it)
			continue
		}
		it.Clash, it.Choice = it.Name, p.choice(catSettings, sec.Name, false)
		cat.Items = append(cat.Items, it)
		if it.Choice != useNew {
			continue
		}
		// Require HTTPS set from a connection that is not secure locks this page out (ADR 0005).
		if one.RequireHTTPS && !p.live.RequireHTTPS && !p.secure {
			return errInsecureSave
		}
		for _, k := range keys {
			copyConfigKey(cand, &one, fields[k])
		}
		p.pending = append(p.pending, keys...)
	}
	return nil
}

// planRouters: each file router goes over its target and keeps the target's UID. An import does not add or remove
// routers, so a file router with no target writes nothing.
func (p *importPlanner) planRouters(cand *config.Config, cat *importCat) error {
	for _, r := range p.b.Routers {
		it := importItem{Key: r.UID, Name: cmp.Or(r.Title, r.Prefix)}
		to, ok := p.routers.to(r.UID)
		i := slices.Index(cand.RouterUIDs(), to)
		if !ok || i < 0 {
			it.Choice, it.Note = useSkip, "no target here: an import does not add routers"
			cat.Items = append(cat.Items, it)
			continue
		}
		lr := cand.Routers[i]
		r.UID, r.Extra = lr.UID, lr.Extra
		it.Clash = cmp.Or(lr.Title, lr.Prefix)
		if sameYAML(r, lr) {
			it.Same = true
		} else {
			it.Choice = p.choice(catRouters, it.Key, false)
		}
		cat.Items = append(cat.Items, it)
		if it.Same || it.Choice != useNew {
			continue
		}
		cand.Routers = slices.Clone(cand.Routers)
		cand.Routers[i] = r
		if !slices.Contains(p.pending, "router") {
			p.pending = append(p.pending, "router")
		}
	}
	return nil
}

// planUsers: a user with a PIN hash in the file brings it. A new user without one is PIN needed and keeps the
// Role. Use new on a live user keeps that user's PIN.
func (p *importPlanner) planUsers(cand *config.Config, cat *importCat) error {
	for _, u := range p.b.Users {
		key := cmp.Or(u.ID, u.Name)
		if !p.picked(catUsers, key) {
			continue
		}
		u.Rights = p.mapRightsPresets(u.Rights)
		var clipped string
		u.Rights, clipped = clipLevels(u.Rights, *cand)
		drops := joinNotes(p.rightsNote("user/"+key), clipped)
		u.Profile, drops = p.dropMine(u.ID, u.Profile, drops)
		u.Profile.Presets = p.check.checked(u.Profile.Presets)
		for i := range u.Profile.FilterSets {
			u.Profile.FilterSets[i].Broken = p.check.filterSetBroken(u.Profile.FilterSets[i])
		}
		it := importItem{Key: key, Name: u.Name}
		hashed, role := fileHash(u), u.Role
		out := addItem
		if i := matchUser(p.same, cand.Users, u); i >= 0 {
			lu := cand.Users[i]
			// The importer's own PIN changes only with Change my PIN, which asks for the current PIN.
			keptOwn := hashed && lu.ID == p.actor && u.Pin != lu.Pin
			if !hashed || lu.ID == p.actor {
				u.Pin, u.Len, u.PinNeeded = lu.Pin, lu.Len, lu.PinNeeded
			}
			if p.noHashes && lu.ID == p.actor {
				u.Role = lu.Role // an import without hashes keeps the importing Administrator
			}
			u.ID = lu.ID
			switch out = p.settle(&it, catUsers, lu.Name, sameYAML(u, lu), func(s string) bool { _, ok := cand.FindUserByName(s); return ok }); out {
			case keepLive:
				p.users[key] = it.liveID(lu.ID)
			case overwrite:
				cand.Users[i] = u
				if hashed && u.Pin != lu.Pin {
					it.Note = "Ends " + lu.Name + "'s keys and sessions"
				}
				p.users[key] = lu.ID
			case addItem:
				u.Name, u.Role = it.As, role
			}
			if keptOwn && out != addItem {
				it.Note = "Keeps your own PIN. Change it in My user."
			}
		}
		if out == addItem {
			if _, taken := cand.FindUserByID(u.ID); u.ID == "" || taken || it.Choice == useRename {
				u.ID = config.NewUserID()
			}
			if !hashed {
				u.Pin, u.Len, u.PinNeeded = "", 0, true
			}
			cand.Users = append(cand.Users, u)
			p.users[key] = u.ID
		}
		it.Note = joinNotes(it.Note, drops)
		cat.Items = append(cat.Items, it)
	}
	return nil
}

// mapRightsPresets moves preset ids as this import moves the presets. A skipped preset leaves the list.
func (p *importPlanner) mapRightsPresets(r config.Rights) config.Rights {
	if r.Presets == nil {
		return r
	}
	ids := []string{}
	for _, id := range *r.Presets {
		if to, ok := p.presets[id]; ok {
			id = to
		}
		if id != "" {
			ids = append(ids, id)
		}
	}
	r.Presets = &ids
	return r
}

func (p *importPlanner) planPresets(cand *config.Config, cat *importCat) error {
	picked := slices.DeleteFunc(slices.Clone(p.b.Presets), func(s config.Preset) bool { return !p.picked(catPresets, s.ID) })
	for _, s := range p.check.checked(picked) {
		fileID := s.ID
		it := importItem{Key: s.ID, Name: s.Name, Broken: s.Broken}
		if it.Refused = p.dropNote("/" + fileID); it.Refused != "" {
			it.Broken, p.presets[fileID] = nil, ""
			cat.Items = append(cat.Items, it)
			continue
		}
		out := addItem
		if i := matchPreset(p.same, cand.Presets, s); i >= 0 {
			lp := cand.Presets[i]
			s.ID = lp.ID
			switch out = p.settle(&it, catPresets, lp.Name, sameYAML(s, lp), namesIn(cand.Presets, presetName)); out {
			case keepLive:
				p.presets[fileID] = it.liveID(lp.ID)
			case overwrite:
				cand.Presets[i], p.presets[fileID] = s, lp.ID
			}
		}
		if out == addItem {
			s.Name = cmp.Or(it.As, s.Name)
			if s.ID == "" || it.Choice == useRename || slices.ContainsFunc(cand.Presets, func(x config.Preset) bool { return x.ID == s.ID }) {
				s.ID = config.NewPresetID()
			}
			cand.Presets = append(cand.Presets, s)
			p.presets[fileID] = s.ID
		}
		cat.Items = append(cat.Items, it)
	}
	p.presetKeysHere(cand)
	return nil
}

// presetKeysHere puts the file's Everyone keys in for the presets that this import brings. A key goes in where it is
// free here: no entry, or an entry on a preset that is not here. Replace import puts the file's key over the live one.
// A preset that has a key here keeps it.
func (p *importPlanner) presetKeysHere(cand *config.Config) {
	here := map[string]bool{}
	for _, s := range cand.Presets {
		here["preset:global:"+s.ID] = true
	}
	for _, k := range p.b.PresetKeys {
		id, ok := strings.CutPrefix(k.Preset, "preset:global:")
		if !ok || p.presets[id] == "" {
			continue
		}
		ref := "preset:global:" + p.presets[id]
		if slices.ContainsFunc(cand.PresetKeys, func(x config.PresetKey) bool { return x.Preset == ref }) {
			continue
		}
		switch at := slices.IndexFunc(cand.PresetKeys, func(x config.PresetKey) bool { return x.Key == k.Key }); {
		case at < 0:
			cand.PresetKeys = append(cand.PresetKeys, config.PresetKey{Key: k.Key, Preset: ref})
		case p.replace || !here[cand.PresetKeys[at].Preset]:
			cand.PresetKeys[at].Preset = ref
		}
	}
}

func (p *importPlanner) planFilterSets(cand *config.Config, cat *importCat) error {
	for _, s := range p.b.FilterSets {
		if !p.picked(catFilterSets, s.ID) {
			continue
		}
		fileID := s.ID
		s.Broken = p.check.filterSetBroken(s)
		it := importItem{Key: s.ID, Name: s.Name, Broken: s.Broken}
		if it.Refused = p.dropNote("filterSet//" + fileID); it.Refused != "" {
			it.Broken, p.sets[fileID] = nil, ""
			cat.Items = append(cat.Items, it)
			continue
		}
		out := addItem
		if i := matchSet(p.same, cand.FilterSets, s); i >= 0 {
			lf := cand.FilterSets[i]
			s.Extra = lf.Extra
			if sameName(s.Name, lf.Name) { // keep the live spelling
				s.Name = lf.Name
			}
			s.ID = lf.ID
			p.removed.keep(lf.ID)
			switch out = p.settle(&it, catFilterSets, lf.Name, sameYAML(s, lf), namesIn(cand.FilterSets, setName)); out {
			case keepLive:
				p.sets[fileID] = it.liveID(lf.ID)
			case overwrite:
				cand.FilterSets[i], p.sets[fileID] = s, lf.ID
			}
		}
		if out == addItem {
			s.Name = cmp.Or(it.As, s.Name)
			if s.ID == "" || it.Choice == useRename || slices.ContainsFunc(cand.FilterSets, func(x config.FilterSet) bool { return x.ID == s.ID }) {
				s.ID = config.NewFilterSetID()
			}
			cand.FilterSets = append(cand.FilterSets, s)
			p.removed.keep(s.ID)
			p.sets[fileID] = s.ID
		}
		cat.Items = append(cat.Items, it)
	}
	return nil
}

// ownerFor maps a file user id to the user who owns the item here. When the import leaves the owner out,
// or the owner has no PIN, the importing Administrator gets the item. So no item is dropped.
func (p *importPlanner) ownerFor(cfg config.Config, fileID string, needPin bool) string {
	id, ok := p.users[fileID]
	if !ok && p.same {
		id = fileID
	}
	u, found := cfg.FindUserByID(id)
	if !found || needPin && !u.HasPin() {
		return p.actor
	}
	return id
}

// planAPIClients: keys never travel. A panel's own client stays with its panel, which needs a new key link.
func (p *importPlanner) planAPIClients(cand *config.Config, cat *importCat) error {
	for _, c := range p.b.APIClients {
		if !p.picked(catAPIClients, c.Name) {
			continue
		}
		if c.Panel != "" {
			cat.Items = append(cat.Items, importItem{Key: c.Name, Name: c.Name, Refused: "a panel's own client: the panel needs a new key link"})
			continue
		}
		if c.Owner != "" {
			c.Owner = p.ownerFor(*cand, c.Owner, true)
		}
		c.Rights = p.mapRightsPresets(c.Rights)
		var clipped string
		c.Rights, clipped = clipLevels(c.Rights, *cand)
		it := importItem{Key: c.Name, Name: c.Name, Note: joinNotes(p.rightsNote("client/"+c.Name), clipped)}
		out := addItem
		if i := matchIdx(false, cand.APIClients, "", c.Name, nil, func(x config.APIClient) string { return x.Name }); i >= 0 {
			lc := cand.APIClients[i]
			c.Name, c.Extra, c.Networks = lc.Name, lc.Extra, lc.Networks
			taken := func(n string) bool { _, ok := cand.FindAPIClient(n); return ok }
			switch out = p.settle(&it, catAPIClients, lc.Name, sameYAML(c, lc), taken); out {
			case overwrite:
				cand.APIClients[i] = c
			case addItem:
				it.As, c.Networks = nextName(lc.Name, taken), nil // the live spelling
			}
		}
		if out == addItem {
			c.Name = cmp.Or(it.As, c.Name)
			cand.APIClients = append(cand.APIClients, c)
		}
		cat.Items = append(cat.Items, it)
	}
	return nil
}

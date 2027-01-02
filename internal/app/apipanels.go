package app

import (
	"encoding/json"
	"errors"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// Panels over REST (docs/panels-design.md). A panel the caller is not allowed to use is answered 404, as if it did
// not exist.

func init() {
	const read, manage = config.ScopePanels, config.ScopePanelsManage
	registerAPI(
		apiRoute{"GET", apiBase + "/panels", read, (*App).apiPanelList},
		apiRoute{"POST", apiBase + "/panels", manage, (*App).apiPanelCreate},
		apiRoute{"GET", apiBase + "/panels/people", read, (*App).apiPanelPeople},
		apiRoute{"GET", apiBase + "/panels/{id}", read, (*App).apiPanelRead},
		apiRoute{"PUT", apiBase + "/panels/{id}", manage, (*App).apiPanelUpdate},
		apiRoute{"DELETE", apiBase + "/panels/{id}", manage, (*App).apiPanelDelete},
		apiRoute{"POST", apiBase + "/panels/{id}/copy", manage + " " + read, (*App).apiPanelCopy},
		apiRoute{"POST", apiBase + "/panels/{id}/artwork", manage, (*App).apiArtUpload},
		apiRoute{"GET", apiBase + "/panels/{id}/artwork/{art}", read, (*App).apiArtGet},
		apiRoute{"DELETE", apiBase + "/panels/{id}/artwork/{art}", manage, (*App).apiArtDelete},
	)
}

// A user's key never acts above Trusted user: an Administrator-only change is made in Settings (apiAdminOnly).
func keyRole(owner string) string {
	if config.RoleAtLeast(owner, config.RoleTrusted) {
		return config.RoleTrusted
	}
	return owner
}

// Read live, so a demotion applies at once.
func (a *App) trusted(id string) bool {
	u, ok := a.r().cfg.FindUserByID(id)
	role, _ := a.r().cfg.ActsAs(u)
	return ok && keyRole(role) == config.RoleTrusted
}

// A user owns a panel by id, and a Trusted user (read live) reaches all. A panel's own API client reaches that panel
// only, whatever the others share. Any other client reaches the panels shared with Everyone.
// Keep in step with the Assign to warning in web/panelassignrules.js, which repeats the user part.
func (a *App) panelReach(cl *apiCtx, p Panel) (read, edit bool) {
	name := cl.Actor.Name
	if cl.Panel != "" {
		return p.ID == cl.Panel && p.Client != "" && strings.EqualFold(p.Client, name), false
	}
	if cl.Actor.Kind == actorUser {
		if cl.Actor.User != "" && p.Owner == cl.Actor.User {
			return true, true
		}
		if a.trusted(cl.Actor.User) {
			return true, true
		}
		for _, n := range p.Share.Users {
			if p.Share.Mode == panelShareNamed && strings.EqualFold(n, name) {
				return true, false
			}
		}
	}
	return p.Share.Mode == panelShareAll, false
}

func (a *App) panelOut(cl *apiCtx, p Panel, edit bool) map[string]any {
	v := a.view(cl)
	c, hasClient := clientOfPanel(a.r().cfg, p)
	if hasClient && edit {
		r := c.Rights.Clone()
		v.hideRightsNames(&r)
		p.ClientRights = &r
	}
	p = p.withLayout(v.hideNames(layoutOf(p)))
	p.Broken, p.Moved = v.hideMissing(p.Broken), v.hideMissing(p.Moved)
	b, _ := json.Marshal(p)
	m := map[string]any{}
	json.Unmarshal(b, &m)
	m["canEdit"] = edit
	m["hideFromDirectory"] = p.hidden()
	m["owner"] = a.r().cfg.UserName(p.Owner) // the id stays inside Sode
	if s, _ := m["settings"].(map[string]any); s != nil {
		s[panelAskNameKey] = asksName(p)
	}
	if edit && hasClient {
		m["hasKey"] = a.keys.holds(keyOwner{Kind: actorClient, Name: c.Name})
		m["clientNetworks"] = append([]string{}, c.Networks...)
	}
	return m
}

// User names never reach a caller who entered no PIN (AGENTS.md): Guest, API client, Public key.
func hideUserNames(m map[string]any, cl *apiCtx) {
	if cl.Actor.Kind == actorUser {
		return
	}
	m["owner"] = ""
	if s, _ := m["share"].(map[string]any); s != nil {
		delete(s, "users")
	}
}

// 404 for a missing id or one cl cannot read; 403 not_owner when needEdit and cl is allowed only to use it.
func (a *App) panelFor(w http.ResponseWriter, r *http.Request, cl *apiCtx, needEdit bool) (Panel, bool) {
	id := r.PathValue("id")
	p, read, edit := a.reachPanel(cl, id)
	if a.refuseReach(w, r, cl, recordName("panel", p.ID, p.Name), read, edit, needEdit, "no panel "+id+" that this key can use",
		"this panel is use only for this key: only its owner or a Trusted user can change it") {
		return Panel{}, false
	}
	return p, true
}

func (a *App) reachPanel(cl *apiCtx, id string) (p Panel, read, edit bool) {
	p, ok := a.panels.Get(id)
	if !ok || !validPanelID(id) {
		return Panel{}, false, false
	}
	read, edit = a.panelReach(cl, p)
	return p, read, edit
}

// 404 for a record cl is not allowed to use, so the answer does not say that it exists. With needEdit, 403 not_owner
// for one cl is allowed only to use. Returns true when it refused. name is for the row of a refused change. It is ""
// for a record that does not exist, since that id is only what the caller typed.
func (a *App) refuseReach(w http.ResponseWriter, r *http.Request, cl *apiCtx, name string, read, edit, needEdit bool, noRead, noEdit string) bool {
	if read && (edit || !needEdit) {
		return false
	}
	if name != "" && needEdit && r.Method != http.MethodGet && r.Method != http.MethodHead {
		a.apiEvent(cl.Actor, "refused", "refused", r.Method+" "+name, errors.New("only its owner or a Trusted user can change it"))
	}
	if !read {
		apiFail(w, http.StatusNotFound, "not_found", noRead)
	} else {
		apiFail(w, http.StatusForbidden, "not_owner", noEdit)
	}
	return true
}

// recordName is a stored record for a row, or "" when there is none.
func recordName(kind, id, name string) string {
	if id == "" {
		return ""
	}
	return strings.TrimSpace(kind + " " + id + " " + name)
}

func readPanelBody(w http.ResponseWriter, r *http.Request, allowEmpty bool) (Panel, bool) {
	var p Panel
	if !decodeBody(w, r, panelLayoutBodyMax, "panel", "send a panel as JSON: ", allowEmpty, &p) {
		return Panel{}, false
	}
	if p.Pages != nil && p.LegacyCells != nil {
		apiFail(w, http.StatusBadRequest, "bad_request", "send pages, or cells for Page 1 alone, not both")
		return Panel{}, false
	}
	return p, true
}

const panelSaveFail = "the panel could not be saved"

func (a *App) checkPanel(w http.ResponseWriter, cl *apiCtx, p *Panel) bool {
	err := a.blankLayoutRouter(layoutOf(*p))
	if err == nil {
		err = validatePanel(p)
	}
	if err == nil {
		p.Settings, err = levelsByRouter(p.Settings, a.blankRouter())
	}
	if err == nil {
		err = a.nameFixed(p.Settings)
	}
	if err == nil {
		err = a.checkPanelTies(cl, p)
	}
	if err != nil {
		failWith(w, err)
	}
	return err == nil
}

func (a *App) apiPanelList(w http.ResponseWriter, _ *http.Request, cl *apiCtx) {
	out := []map[string]any{}
	for _, p := range a.panels.list() {
		if read, edit := a.panelReach(cl, p); read {
			m := a.panelOut(cl, p, edit)
			a.monFields(m, cl, p, edit)
			hideUserNames(m, cl)
			out = append(out, m)
		}
	}
	apiJSON(w, map[string]any{"panels": out})
}

// Names only, never PINs or flags, and only for a user's key, so an API client or Guest cannot list people.
// "people" is not a panel id (validPanelID), so this route hides no panel.
func (a *App) apiPanelPeople(w http.ResponseWriter, _ *http.Request, cl *apiCtx) {
	if cl.Actor.Kind != actorUser {
		apiFail(w, http.StatusForbidden, "user_required", "the list of people is for a user's key")
		return
	}
	users := []map[string]string{}
	for _, u := range a.r().cfg.Users {
		users = append(users, map[string]string{"name": u.Name})
	}
	apiJSON(w, map[string]any{"users": users})
}

func (a *App) apiPanelRead(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	// The refusal names the segment as sent, never the id a short name resolved to.
	seg := r.PathValue("id")
	p, read, edit := a.reachPanel(cl, a.panelIDOf(seg))
	if a.refuseReach(w, r, cl, "", read, edit, false, "no panel "+seg+" that this key can use", "") {
		return
	}
	out := a.panelOut(cl, p, edit)
	a.monFields(out, cl, p, edit)
	hideUserNames(out, cl)
	// The page copies these before it arms a take; the server still enforces them.
	out["rights"] = cl.Rights.Clone()
	out["artDefaults"] = a.panelArtDefaults(cl, p)
	// The take confirm on a panel page reads these here: its socket hello can be late or never come.
	cfg := a.r().cfg
	out["confirm"] = map[string]any{"lockoutMs": cfg.ConfirmLockoutMs, "enter": cfg.ConfirmEnter}
	apiJSONTaggedBy(w, r, out, readTagOf(out))
}

// The panel read without the fields that move with the clock alone: Seen (each keepalive) and the end of the uptime
// window.
// A change of Online or uptime still moves the tag.
func readTagOf(out map[string]any) map[string]any {
	tag := maps.Clone(out)
	if rows, ok := out["instances"].([]instOut); ok {
		still := make([]instOut, len(rows))
		for i, o := range rows {
			o.Seen, o.Uptime.From, o.Uptime.To = time.Time{}, 0, 0
			still[i] = o
		}
		tag["instances"] = still
	}
	if rows, ok := out["keyless"].([]keylessOut); ok {
		still := make([]keylessOut, len(rows))
		for i, o := range rows {
			o.Seen = time.Time{}
			still[i] = o
		}
		tag["keyless"] = still
	}
	return tag
}

// Anything that is not a short name comes back as given, so an unknown name fails as an id nobody is allowed to use
// does.
func (a *App) panelIDOf(seg string) string {
	if validPanelID(seg) {
		return seg
	}
	if p, ok := a.panels.bySlug(seg); ok {
		return p.ID
	}
	return seg
}

// A panel needs a user to own it.
func ownerOnly(w http.ResponseWriter, cl *apiCtx) bool {
	if cl.Actor.Kind != actorUser || cl.Actor.User == "" {
		apiFail(w, http.StatusForbidden, "user_required", "a panel is owned by a user: use a user's key to create or copy one")
		return false
	}
	return true
}

func (a *App) apiPanelCreate(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	if !ownerOnly(w, cl) {
		return
	}
	p, ok := readPanelBody(w, r, false)
	if !ok {
		return
	}
	want := p.ClientRights
	p.ID, p.Owner, p.Client, p.Art, p.ClientRights, p.Rev = "", cl.Actor.User, "", nil, nil, 0
	p.normalize()
	if p.Type == panelTypeGrid {
		a.refEdges(&p, nil)
	}
	if !a.checkPanel(w, cl, &p) {
		return
	}
	if p.Type == panelTypeButtons {
		p.Pages = a.refPages(p.Pages, cl.Actor.User)
	}
	if p.Acts == panelActsPublic && !a.r().cfg.PublicPanels {
		failWith(w, errPublicOff)
		return
	}
	var rights config.Rights
	if actsHasClient(p.Acts) {
		var err error
		if rights, _, err = a.clientRightsFor(cl, want, nil); err != nil {
			failWith(w, err)
			return
		}
	}
	made, err := a.createPanelWithClient(cl.Actor, p, &rights, nil)
	if err != nil {
		failStore(w, err, panelSaveFail)
		return
	}
	a.apiEvent(cl.Actor, "panelCreate", "ok", "panel "+made.ID+" "+made.Name, nil)
	apiCreated(w, a.panelOut(cl, made, true))
}

func (a *App) apiPanelUpdate(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	old, ok := a.panelFor(w, r, cl, true)
	if !ok {
		return
	}
	p, want, ok := a.readPanelUpdate(w, r, cl, old)
	if !ok {
		return
	}
	if !a.assistantMayStore(w, r, cl, old, p) {
		return
	}
	if cl.Actor.Assistant {
		// The check above is against old, so the write must find old: a body with no rev replaces any copy.
		if p.Rev != 0 && p.Rev != old.Rev && !sameSaved(p, old) {
			failStore(w, errPanelMoved, panelSaveFail)
			return
		}
		p.Rev = old.Rev
	}
	putClient, ok := a.panelClientChange(w, cl, old, &p, want)
	if !ok {
		return
	}
	// The panel is written before the client changes: a removed client's keys cannot come back, a file can.
	if _, err := a.panels.replaceBody(p, p.Rev, putClient == nil); err != nil {
		failStore(w, err, panelSaveFail)
		return
	}
	if putClient != nil {
		if err := putClient(); err != nil {
			if _, rerr := a.panels.replaceBody(old, 0, false); rerr != nil {
				log.Printf("panels: %s not put back after a refused client change: %v", p.ID, rerr)
			}
			failWith(w, err)
			return
		}
	}
	// After the write: an ask that read the panel as Public before it would get a key that outlives the switch.
	if old.Acts == panelActsPublic && p.Acts != panelActsPublic {
		a.endPublicKeys(p.ID)
	}
	if old.Acts != panelActsPublic && p.Acts == panelActsPublic {
		a.publicAgain(p.ID)
	}
	p, _ = a.panels.Get(p.ID) // carries the new Rev
	a.apiEvent(cl.Actor, "panelUpdate", "ok", "panel "+p.ID+" "+p.Name+": "+panelChanges(old, p, putClient != nil), nil)
	apiJSON(w, a.panelOut(cl, p, true))
}

// Id, owner, client and artwork are the server's. Rev stays as sent, for replaceBody. An unknown stored field that the body leaves out is kept.
func (a *App) readPanelUpdate(w http.ResponseWriter, r *http.Request, cl *apiCtx, old Panel) (Panel, *config.Rights, bool) {
	p, ok := readPanelBody(w, r, false)
	if !ok {
		return p, nil, false
	}
	want := p.ClientRights
	p.ID, p.Owner, p.Client, p.Art, p.ClientRights = old.ID, old.Owner, old.Client, old.Art, nil
	// ADR 0011: a body with no type keeps the stored one, so a client that does not know types still saves.
	if p.Type == "" {
		p.Type = old.Type
	}
	if p.Type != old.Type {
		apiFail(w, http.StatusConflict, "conflict", "a panel's type is fixed when the panel is made")
		return p, nil, false
	}
	// A client that does not know the setting must not list a hidden panel with its save.
	if p.HideFromDirectory == nil {
		p.HideFromDirectory = old.HideFromDirectory
	}
	if p.Type == panelTypeButtons && p.Pages == nil && p.LegacyCells != nil {
		// A body with cells and no Pages changes Page 1 only, so a client that does not know Pages still saves.
		p.Pages = slices.Clone(old.Pages)
		p.Pages[0].Cells, p.LegacyCells = p.LegacyCells, nil
	}
	merged := maps.Clone(old.Extra)
	if merged == nil {
		merged = map[string]any{}
	}
	maps.Copy(merged, p.Extra)
	if p.Extra = merged; len(merged) == 0 {
		p.Extra = nil
	}
	p.normalize()
	if v := a.view(cl); v.Hidden() {
		p = p.withLayout(v.keepNames(layoutOf(p), layoutOf(old)))
		if c, has := clientOfPanel(a.r().cfg, old); has && want != nil {
			keepRightsNames(want, c.Rights)
		}
	}
	if p.Type == panelTypeGrid {
		a.refEdges(&p, &old)
	}
	if !a.checkPanel(w, cl, &p) {
		return p, nil, false
	}
	if p.Type == panelTypeButtons {
		p.Pages = a.refPages(p.Pages, cl.Actor.User)
	}
	return p, want, true
}

// panelClientChange sets p.Client and returns the client change to make after the panel write, or nil for none.
func (a *App) panelClientChange(w http.ResponseWriter, cl *apiCtx, old Panel, p *Panel, want *config.Rights) (func() error, bool) {
	cur, had := clientOfPanel(a.r().cfg, old)
	p.Client = ""
	if !actsHasClient(p.Acts) {
		if had {
			return func() error { return a.putPanelClient(cl.Actor, p.ID, nil, nil) }, true
		}
		return nil, true
	}
	var curRights *config.Rights
	if had {
		curRights = &cur.Rights
	}
	// A change to Public checks the caller even when the Rights stay as stored.
	if p.Acts == panelActsPublic && old.Acts != panelActsPublic {
		if !a.r().cfg.PublicPanels {
			failWith(w, errPublicOff)
			return nil, false
		}
		if want == nil && had {
			want = &cur.Rights
		}
		curRights = nil
	}
	rights, changed, err := a.clientRightsFor(cl, want, curRights)
	if err != nil {
		failWith(w, err)
		return nil, false
	}
	p.Client = panelClientName(p.ID)
	if had && !changed {
		return nil, true
	}
	return func() error { return a.putPanelClient(cl.Actor, p.ID, &rights, nil) }, true
}

func (a *App) apiPanelDelete(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	p, ok := a.panelFor(w, r, cl, true)
	if !ok {
		return
	}
	if _, err := a.panels.delete(p.ID); err != nil {
		failStore(w, err, panelSaveFail)
		return
	}
	a.mon.forget(p.ID, true)
	a.endPublicKeys(p.ID)
	if err := a.putPanelClient(cl.Actor, p.ID, nil, nil); err != nil {
		log.Printf("panels: client of deleted panel %s not removed: %v", p.ID, err)
	}
	a.apiEvent(cl.Actor, "panelDelete", "ok", "panel "+p.ID+" "+p.Name, nil)
	w.WriteHeader(http.StatusNoContent)
}

// The copy is private and the caller owns it.
func (a *App) apiPanelCopy(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	if !ownerOnly(w, cl) {
		return
	}
	src, ok := a.panelFor(w, r, cl, false)
	if !ok {
		return
	}
	in, ok := readPanelBody(w, r, true)
	if !ok {
		return
	}
	c := src
	c.Owner, c.Client, c.Share = cl.Actor.User, "", PanelShare{Mode: panelShareMe}
	// A Public source while the switch is off: the copy acts as a user, as a new panel does.
	if c.Acts == panelActsPublic && !a.r().cfg.PublicPanels {
		c.Acts = panelActsSession
	}
	c.Name = in.Name
	if strings.TrimSpace(c.Name) == "" {
		c.Name = cleanText(src.Name, panelNameMax-len(" copy")) + " copy"
	}
	// The copy is no Reserve: one tie line is Reserved by one panel only.
	c.Art, c.Rev, c.Slug, c.TieLines = nil, 0, "", nil
	if !a.checkPanel(w, cl, &c) {
		return
	}
	var rights config.Rights
	var nets []string
	if actsHasClient(c.Acts) {
		err := a.noPinFail(cl)
		if err == nil {
			err = panelScopeFail(cl, config.PanelClientScopes)
		}
		if err != nil {
			failWith(w, err)
			return
		}
		if srcClient, ok := clientOfPanel(a.r().cfg, src); ok {
			rights, nets = srcClient.Rights.Intersect(cl.Rights), srcClient.Networks
		} else {
			rights = cl.Rights.Clone()
		}
	}
	made, err := a.createPanelWithClient(cl.Actor, c, &rights, nets)
	if err != nil {
		failStore(w, err, panelSaveFail)
		return
	}
	skipped := a.panels.copyArt(src, made.ID)
	made, _ = a.panels.Get(made.ID)
	a.apiEvent(cl.Actor, "panelCopy", "ok", "panel "+made.ID+" copied from "+src.ID, nil)
	out := a.panelOut(cl, made, true)
	if len(skipped) > 0 {
		out["artSkipped"] = skipped
	}
	apiCreated(w, out)
}

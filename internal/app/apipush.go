package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// Push, checkpoints and checkpoint sets over REST (docs/panels-design.md). A Push needs the right to change the source
// panel and every target, and changes nothing unless every target is allowed.

func init() {
	const read, manage = config.ScopePanels, config.ScopePanelsManage
	registerAPI(
		apiRoute{"POST", apiBase + "/panels/{id}/push", manage, (*App).apiPanelPush},
		apiRoute{"GET", apiBase + "/panels/{id}/checkpoints", read, (*App).apiCheckpointList},
		apiRoute{"POST", apiBase + "/panels/{id}/checkpoints/{cp}/restore", manage, (*App).apiCheckpointRestore},
		apiRoute{"GET", apiBase + "/panel-sets", read, (*App).apiSetList},
		apiRoute{"POST", apiBase + "/panel-sets", manage, (*App).apiSetCreate},
		apiRoute{"PUT", apiBase + "/panel-sets/{sid}", manage, (*App).apiSetUpdate},
		apiRoute{"DELETE", apiBase + "/panel-sets/{sid}", manage, (*App).apiSetDelete},
		apiRoute{"POST", apiBase + "/panel-sets/{sid}/push", manage, (*App).apiSetPush},
	)
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	return decodeBody(w, r, panelBodyMax, "request", "send JSON: ", true, v)
}

// decodeBody answers 400 with hint before the parse error. With empty, a blank body leaves v as it is.
func decodeBody(w http.ResponseWriter, r *http.Request, limit int64, what, hint string, empty bool, v any) bool {
	body, ok := readBody(w, r, limit, what)
	if !ok {
		return false
	}
	if empty && len(strings.TrimSpace(string(body))) == 0 {
		return true
	}
	if err := json.Unmarshal(body, v); err != nil {
		apiFail(w, http.StatusBadRequest, "bad_request", hint+err.Error())
		return false
	}
	return true
}

// Refuses the whole request if any id is missing or not visible to cl (404), or use only (403). Duplicates are folded.
func (a *App) editable(w http.ResponseWriter, r *http.Request, cl *apiCtx, ids []string) ([]Panel, bool) {
	var out []Panel
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		p, read, edit := a.reachPanel(cl, id)
		if a.refuseReach(w, r, cl, recordName("panel", p.ID, p.Name), read, edit, true, "no panel "+id+" that this key can use",
			"panel "+id+" is use only for this key: only its owner or a Trusted user can change it") {
			return nil, false
		}
		out = append(out, p)
	}
	return out, true
}

type pushedOne struct {
	Panel      string `json:"panel"`
	Rev        int    `json:"rev"`
	Checkpoint string `json:"checkpoint"`
	// Artwork ids that did not fit under the target's 64 MB total.
	ArtSkipped []string `json:"artSkipped,omitempty"`
}

type skippedOne struct {
	Panel  string `json:"panel"`
	Reason string `json:"reason"`
}

func (a *App) apiPanelPush(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	src, ok := a.panelFor(w, r, cl, true)
	if !ok {
		return
	}
	var in struct {
		Targets []string `json:"targets"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if len(in.Targets) == 0 {
		apiFail(w, http.StatusBadRequest, "bad_request", "name the panels to push to in targets")
		return
	}
	if slices.Contains(in.Targets, src.ID) {
		apiFail(w, http.StatusBadRequest, "bad_request", "a panel cannot be pushed to itself")
		return
	}
	targets, ok := a.editable(w, r, cl, in.Targets)
	if !ok {
		return
	}
	// ADR 0011: a layout of the other type would replace the cells or lists of the target with nothing.
	for _, t := range targets {
		if t.Type != src.Type {
			apiFail(w, http.StatusConflict, "conflict", "panel "+t.ID+" is of the other type, and a Push needs a panel of the same type")
			return
		}
	}
	for _, t := range targets {
		if !a.assistantMayStore(w, r, cl, t, t.withLayout(layoutOf(src))) {
			return
		}
	}
	why := "Push from " + src.ID + " " + src.Name
	refer := a.layoutRefer()
	lay := refer(layoutOf(src), src.Owner)
	var done []pushedOne
	for _, t := range targets {
		skipped := a.panels.copyArt(src, t.ID)
		p, cp, err := a.panels.pushLayout(t.ID, lay, cl.Actor.Name, why, refer)
		if err != nil {
			a.apiEvent(cl.Actor, "panelPush", "error", pushNote(src, targets[:len(done)])+", stopped at "+t.ID+" "+t.Name, errors.New(panelSaveFail))
			failPush(w, err, done, t.ID)
			return
		}
		done = append(done, pushedOne{t.ID, p.Rev, cp.ID, skipped})
	}
	a.apiEvent(cl.Actor, "panelPush", "ok", pushNote(src, targets), nil)
	apiJSON(w, map[string]any{"pushed": done})
}

// failPush answers a Push that stopped part way: the panels before the failed one have changed, so it names them.
func failPush(w http.ResponseWriter, err error, done []pushedOne, failed string) {
	status, code, msg := storeFail(err, panelSaveFail)
	if done == nil {
		done = []pushedOne{}
	}
	jsonAnswer(status, struct {
		apiErrBody
		Pushed []pushedOne `json:"pushed"`
		Failed string      `json:"failed"`
	}{apiErrBody{apiErr{Code: code, Message: msg}}, done, failed}).write(w, false)
}

func pushNote(src Panel, to []Panel) string {
	out := make([]string, len(to))
	for i, p := range to {
		out[i] = p.ID + " " + p.Name
	}
	if len(out) == 0 {
		out = []string{"no panel"}
	}
	return "panel " + src.ID + " " + src.Name + " to " + strings.Join(out, ", ")
}

func checkpointOut(c panelCheckpoint) map[string]any {
	cells, pages := pageCellCount(c.Layout.Pages, c.Layout.LegacyCells)
	return map[string]any{"id": c.ID, "at": c.At, "by": c.By, "why": c.Why, "rows": c.Layout.Rows, "cols": c.Layout.Cols, "cells": cells, "pages": pages}
}

// Newest first.
func (a *App) apiCheckpointList(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	p, ok := a.panelFor(w, r, cl, true)
	if !ok {
		return
	}
	cps, err := a.panels.checkpoints(p.ID)
	if err != nil {
		apiFail(w, http.StatusInternalServerError, "internal", err.Error())
		return
	}
	out := make([]map[string]any, 0, len(cps))
	for i := len(cps) - 1; i >= 0; i-- {
		out = append(out, checkpointOut(cps[i]))
	}
	apiJSON(w, map[string]any{"checkpoints": out})
}

func (a *App) apiCheckpointRestore(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	p, ok := a.panelFor(w, r, cl, true)
	if !ok {
		return
	}
	cp := r.PathValue("cp")
	if cl.Actor.Assistant {
		// With an error, the restore below reads them again and answers it.
		cps, _ := a.panels.checkpoints(p.ID)
		if i := slices.IndexFunc(cps, func(c panelCheckpoint) bool { return c.ID == cp }); i >= 0 && !a.assistantMayStore(w, r, cl, p, p.withLayout(cps[i].Layout)) {
			return
		}
	}
	made, found, err := a.panels.restoreCheckpoint(p.ID, cp, cl.Actor.Name, a.layoutRefer())
	switch {
	case err != nil:
		failStore(w, err, panelSaveFail)
	case !found:
		apiFail(w, http.StatusNotFound, "not_found", "no checkpoint "+cp+" on this panel")
	default:
		a.apiEvent(cl.Actor, "panelRestore", "ok", "panel "+p.ID+" "+p.Name+" from "+cp, nil)
		apiJSON(w, a.panelOut(cl, made, true))
	}
}

// Use: every user for an Everyone set, the owner for a Me set. Change: the owner, or a Trusted user for an Everyone
// set.
func (a *App) setReach(cl *apiCtx, set PanelSet) (use, change bool) {
	if cl.Actor.Kind != actorUser {
		return false, false
	}
	if cl.Actor.User != "" && set.Owner == cl.Actor.User {
		return true, true
	}
	if set.Scope != panelShareAll {
		return false, false
	}
	return true, a.trusted(cl.Actor.User)
}

func setOut(cfg config.Config, set PanelSet, change bool) map[string]any {
	entries := make([]map[string]any, len(set.Entries))
	for i, e := range set.Entries {
		cells, pages := pageCellCount(e.Pages, e.LegacyCells)
		entries[i] = map[string]any{"panel": e.Panel, "name": e.Name, "rows": e.Rows, "cols": e.Cols, "cells": cells, "pages": pages}
	}
	return map[string]any{"id": set.ID, "name": set.Name, "scope": set.Scope, "owner": cfg.UserName(set.Owner), "entries": entries, "canEdit": change}
}

const setEveryoneMsg = "only a Trusted user can save or change a checkpoint set for Everyone"

// refuseSet answers as refuseReach does. A missing set is the zero PanelSet, which setReach gives to no one.
func (a *App) refuseSet(w http.ResponseWriter, r *http.Request, cl *apiCtx, id string, set PanelSet, needChange bool) bool {
	use, change := a.setReach(cl, set)
	return a.refuseReach(w, r, cl, recordName("checkpoint set", set.ID, set.Name), use, change, needChange, "no checkpoint set "+id+" that this key can use",
		"this checkpoint set is use only for this key: only its owner or a Trusted user can change it")
}

func (a *App) setFor(w http.ResponseWriter, r *http.Request, cl *apiCtx, needChange bool) (PanelSet, bool) {
	id := r.PathValue("sid")
	set, _ := a.panels.sets.Get(id)
	return set, !a.refuseSet(w, r, cl, id, set, needChange)
}

func (a *App) apiSetList(w http.ResponseWriter, _ *http.Request, cl *apiCtx) {
	out := []map[string]any{}
	if cl.Actor.Kind == actorUser {
		for _, s := range a.panels.sets.visible(cl.Actor.User) {
			_, change := a.setReach(cl, s)
			out = append(out, setOut(a.r().cfg, s, change))
		}
	}
	apiJSON(w, map[string]any{"sets": out})
}

func (a *App) capture(ps []Panel) []PanelSetEntry {
	refer := a.layoutRefer()
	out := make([]PanelSetEntry, len(ps))
	for i, p := range ps {
		out[i] = PanelSetEntry{Panel: p.ID, Name: p.Name, panelLayout: refer(layoutOf(p), p.Owner)}
	}
	return out
}

func cleanSetName(w http.ResponseWriter, name string) (string, bool) {
	name = cleanText(strings.TrimSpace(name), panelNameMax)
	if name == "" {
		apiFail(w, http.StatusBadRequest, "bad_request", "a checkpoint set needs a name")
	}
	return name, name != ""
}

func (a *App) apiSetCreate(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	if !ownerOnly(w, cl) {
		return
	}
	var in struct {
		Name   string   `json:"name"`
		Scope  string   `json:"scope"`
		Panels []string `json:"panels"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Scope == "" {
		in.Scope = panelShareMe
	}
	name, ok := cleanSetName(w, in.Name)
	if !ok {
		return
	}
	if in.Scope != panelShareMe && in.Scope != panelShareAll {
		apiFail(w, http.StatusBadRequest, "bad_request", `scope is "me" or "everyone"`)
		return
	}
	if len(in.Panels) == 0 {
		apiFail(w, http.StatusBadRequest, "bad_request", "name the panels whose layouts the set keeps in panels")
		return
	}
	if in.Scope == panelShareAll {
		if err := a.mayEveryone(cl, setEveryoneMsg); err != nil {
			failWith(w, err)
			return
		}
	}
	ps, ok := a.editable(w, r, cl, in.Panels)
	if !ok {
		return
	}
	made, err := a.panels.sets.create(PanelSet{Name: name, Scope: in.Scope, Owner: cl.Actor.User, Entries: a.capture(ps)})
	if err != nil {
		failStore(w, err, "the checkpoint set could not be saved")
		return
	}
	a.apiEvent(cl.Actor, "panelSetCreate", "ok", "set "+made.ID+" "+made.Name, nil)
	apiCreated(w, setOut(a.r().cfg, made, true))
}

// With panels in the body, their current layouts replace the set's entries.
func (a *App) apiSetUpdate(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	set, ok := a.setFor(w, r, cl, false)
	if !ok {
		return
	}
	var in struct {
		Name   *string  `json:"name"`
		Panels []string `json:"panels"`
	}
	if !readJSON(w, r, &in) || a.refuseSet(w, r, cl, set.ID, set, true) {
		return
	}
	if in.Name != nil {
		if set.Name, ok = cleanSetName(w, *in.Name); !ok {
			return
		}
	}
	if in.Panels != nil {
		if len(in.Panels) == 0 {
			apiFail(w, http.StatusBadRequest, "bad_request", "a checkpoint set keeps at least one panel")
			return
		}
		ps, ok := a.editable(w, r, cl, in.Panels)
		if !ok {
			return
		}
		set.Entries = a.capture(ps)
	}
	if err := a.panels.sets.replace(set); err != nil {
		failStore(w, err, "the checkpoint set could not be saved")
		return
	}
	a.apiEvent(cl.Actor, "panelSetUpdate", "ok", "set "+set.ID+" "+set.Name, nil)
	apiJSON(w, setOut(a.r().cfg, set, true))
}

func (a *App) apiSetDelete(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	set, ok := a.setFor(w, r, cl, true)
	if !ok {
		return
	}
	if err := a.panels.sets.delete(set.ID); err != nil {
		failStore(w, err, "the checkpoint set could not be saved")
		return
	}
	a.apiEvent(cl.Actor, "panelSetDelete", "ok", "set "+set.ID+" "+set.Name, nil)
	w.WriteHeader(http.StatusNoContent)
}

// targets narrows the Push to some of the set's panels. A panel that is gone is skipped and reported.
func (a *App) apiSetPush(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	set, ok := a.setFor(w, r, cl, false)
	if !ok {
		return
	}
	var in struct {
		Targets []string `json:"targets"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	entries := set.Entries
	if len(in.Targets) > 0 {
		entries = nil
		for _, id := range in.Targets {
			i := slices.IndexFunc(set.Entries, func(e PanelSetEntry) bool { return e.Panel == id })
			if i < 0 {
				apiFail(w, http.StatusBadRequest, "bad_request", "panel "+id+" is not in this set")
				return
			}
			entries = append(entries, set.Entries[i])
		}
	}
	var live []PanelSetEntry
	var ids []string
	var skipped []skippedOne
	for _, e := range entries {
		if _, ok := a.panels.Get(e.Panel); ok {
			live = append(live, e)
			ids = append(ids, e.Panel)
		} else {
			skipped = append(skipped, skippedOne{e.Panel, "the panel no longer exists"})
		}
	}
	if _, ok := a.editable(w, r, cl, ids); !ok {
		return
	}
	// Check every entry first, so a refused one leaves all panels as they were.
	for _, e := range live {
		// A panel deleted since the check above is applyLayout's to refuse, as not found.
		cur, ok := a.panels.Get(e.Panel)
		if !ok {
			continue
		}
		if layoutType(e.Type) != layoutType(cur.Type) {
			failStore(w, errLayoutType, panelSaveFail)
			return
		}
		if !a.assistantMayStore(w, r, cl, cur, cur.withLayout(e.panelLayout)) {
			return
		}
	}
	why := "Checkpoint set " + set.ID + " " + set.Name
	refer := a.layoutRefer()
	done := []pushedOne{}
	for _, e := range live {
		p, cp, err := a.panels.applyLayout(e.Panel, e.panelLayout, cl.Actor.Name, why, refer)
		if err != nil {
			a.apiEvent(cl.Actor, "panelSetPush", "error", fmt.Sprintf("set %s %s: %d of %d panels changed, stopped at %s", set.ID, set.Name, len(done), len(live), e.Panel), errors.New(panelSaveFail))
			failPush(w, err, done, e.Panel)
			return
		}
		done = append(done, pushedOne{e.Panel, p.Rev, cp.ID, nil})
	}
	if skipped == nil {
		skipped = []skippedOne{}
	}
	a.apiEvent(cl.Actor, "panelSetPush", "ok", "set "+set.ID+" "+set.Name+" to "+strings.Join(ids, ", "), nil)
	apiJSON(w, map[string]any{"pushed": done, "skipped": skipped})
}

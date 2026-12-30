package app

import (
	"net/http"
	"slices"
	"time"
)

// The public directory (/panels/public): the Public panels that the caller can open, for a page with no sign-in. It is
// the owner's exception to ADR 0008 (its addendum), and only for these panels. So it says nothing about any other panel,
// not even that one was left out.

const (
	panelDirectoryPage = "public"
	// Reads per address per minute, counted apart from publicAskMax, so an open directory costs no panel page its key.
	directoryMax = 120
)

// Not under /panels/, where a call for a panel by a short name would get a list.
func init() {
	registerAPI(apiRoute{Method: "GET", Path: apiBase + "/public-panels", Scope: scopeOpen, Handle: (*App).apiPanelDirectory})
}

// directoryPanel is all that a tile needs. The JSON names are the panel read's, so one set of web rules draws both.
type directoryPanel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
	// The picture of a Buttons panel: its size, and the place and kind of each cell that Page 1 draws.
	Rows    int             `json:"rows,omitempty"`
	Cols    int             `json:"cols,omitempty"`
	Picture []directoryCell `json:"picture,omitempty"`
	// The picture of a Grid panel: how many names each edge holds. No count: the edge follows the router.
	Sources      *directoryEdge `json:"sources,omitempty"`
	Destinations *directoryEdge `json:"destinations,omitempty"`
	// Only the settings that a panel chip or the picture reads.
	Settings map[string]any `json:"settings"`
}

type directoryCell struct {
	R    int    `json:"r"`
	C    int    `json:"c"`
	RS   int    `json:"rs,omitempty"`
	CS   int    `json:"cs,omitempty"`
	Kind string `json:"kind"`
}

type directoryEdge struct {
	Count *int `json:"count,omitempty"`
}

// apiPanelDirectory writes nothing to disk and no log row, since anyone can ask.
func (a *App) apiPanelDirectory(w http.ResponseWriter, r *http.Request, _ *apiCtx) {
	rt := a.r()
	ip := clientIP(r, rt.proxies)
	now := time.Now()
	w.Header().Set("Cache-Control", "no-store")
	// An address that waits after failed keys gets no Public key, so no panel would open. The read sends no key, so it
	// does not count as one more failure.
	if wait := a.authWait(ip, now); wait > 0 {
		apiRetry(w, wait, "too many failed attempts from this address; wait before trying again")
		return
	}
	if !a.apiRateOK(w, "pubdir:"+ip, openLimit(rt.cfg, directoryMax), now) {
		return
	}
	out := []directoryPanel{}
	for _, p := range a.panels.list() {
		if _, open := publicClient(rt.cfg, p, ip); open && !p.hidden() {
			out = append(out, directoryOut(p))
		}
	}
	apiJSON(w, map[string]any{"panels": out})
}

func directoryOut(p Panel) directoryPanel {
	d := directoryPanel{ID: p.ID, Name: p.Name, Type: p.Type, Settings: directorySettings(p.Settings)}
	if p.Type == panelTypeGrid {
		d.Sources, d.Destinations = directoryEdgeOf(p.Sources), directoryEdgeOf(p.Destinations)
		return d
	}
	d.Rows, d.Cols, d.Picture = p.Rows, p.Cols, []directoryCell{}
	if len(p.Pages) == 0 {
		return d
	}
	for _, c := range p.Pages[0].Cells {
		kind, _ := c["kind"].(string)
		if !drawnCell(kind, c) {
			continue
		}
		at := directoryCell{Kind: kind}
		at.R, _ = cellInt(c["r"])
		at.C, _ = cellInt(c["c"])
		at.RS, _ = cellInt(c["rs"])
		at.CS, _ = cellInt(c["cs"])
		d.Picture = append(d.Picture, at)
	}
	return d
}

// directoryKinds is KINDS in web/panelrules.js. A kind is free text in a stored panel, so an unknown one stays inside.
var directoryKinds = []string{"source", "destination", "take", "preset", "clear", "undo", "current", "panelName", "instanceName", "pageName", "info", "goToPage", "nextPage", "previousPage", "backToMultiview"}

// drawnCell is the contents half of cellsIn in web/panelrules.js, which the page cannot do: it does not get the contents.
func drawnCell(kind string, c map[string]any) bool {
	text := func(k string) string { s, _ := c[k].(string); return s }
	switch kind {
	case "source", "destination":
		_, ok := cellInt(c["n"])
		return ok
	case "preset":
		return (text("scope") == "everyone" || text("scope") == "me") && (text("name") != "" || text("id") != "")
	case "goToPage":
		return text("page") != ""
	}
	return slices.Contains(directoryKinds, kind)
}

func directoryEdgeOf(e *GridEdge) *directoryEdge {
	if e == nil || e.Members.All {
		return &directoryEdge{}
	}
	n := len(e.Members.List)
	return &directoryEdge{Count: &n}
}

// Settings are free-form, so only a value that a chip or the picture knows goes out. Keep in step with PANEL_CHIPS in
// web/panelchips.js.
func directorySettings(s map[string]any) map[string]any {
	out := map[string]any{}
	for _, k := range []string{"kiosk", "fullscreen", "landscape", "wake"} {
		if s[k] == true {
			out[k] = true
		}
	}
	if s[panelModeKey] == "instant" {
		out[panelModeKey] = "instant"
	}
	// The picture asks web/cellshape.js, which needs these two. A Fixed destination ends Multiview, and the page is not
	// told of one.
	if v := s[panelCellShapeKey]; validCellShape(v) {
		out[panelCellShapeKey] = v
	}
	if fixed, _ := fixedList(s[panelFixedKey]); s[panelMultiviewKey] == true && len(fixed) == 0 {
		out[panelMultiviewKey] = true
	}
	return out
}

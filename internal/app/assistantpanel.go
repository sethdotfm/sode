package app

import (
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// An assistant key keeps or narrows who can open a panel that exists; a person widens it (ADR 0016, third addendum).
// What the panel can do is the matter of clientRightsFor and panelScopeFail.

// refuseAssistant is the answer and the row for what no assistant key can do.
func (a *App) refuseAssistant(w http.ResponseWriter, r *http.Request, cl *apiCtx, msg string) {
	a.apiEvent(cl.Actor, "refused", "refused", r.Method+" "+r.URL.Path, errors.New(msg))
	apiFail(w, http.StatusForbidden, "assistant_key_refused", msg)
}

// actsReach orders the acts by who can open the panel. Session is the lowest: it gives nobody a key.
var actsReach = map[string]int{panelActsSession: 0, panelActsAPI: 1, panelActsBoth: 2, panelActsPublic: 3}

// panelWidens names the access setting that lets more people in with now than with was, or "". nets are the allowed
// networks of the panel's API client, which go with the client.
func panelWidens(was, now Panel, nets []string) string {
	switch {
	case actsReach[now.Acts] > actsReach[was.Acts]:
		return "acts"
	case len(nets) > 0 && !actsHasClient(now.Acts):
		return "its allowed networks, which go when it acts as the signed-in user"
	case shareWidens(was.Share, now.Share):
		return "share"
	case was.hidden() && !now.hidden():
		return "hideFromDirectory"
	case kioskSet(was.Settings) && !kioskSet(now.Settings):
		return "settings.kiosk"
	}
	return ""
}

func shareWidens(was, now PanelShare) bool {
	switch {
	case now.Mode == panelShareMe || was.Mode == panelShareAll:
		return false
	case now.Mode == panelShareAll || was.Mode != panelShareNamed:
		return true
	}
	return slices.ContainsFunc(now.Users, func(u string) bool {
		return !slices.ContainsFunc(was.Users, func(o string) bool { return strings.EqualFold(o, u) })
	})
}

// kioskSet reads the setting as kioskOf in web/panelrules.js does: any value that JavaScript takes as true.
func kioskSet(settings map[string]any) bool {
	switch v := settings["kiosk"].(type) {
	case nil:
		return false
	case bool:
		return v
	case string:
		return v != ""
	case int:
		return v != 0
	case float64:
		return v != 0
	}
	return true
}

// networksWiden: some address can use now and not was. Each entry must be inside one entry of was, so two entries that
// only together cover a new one count as wider.
func networksWiden(was, now []string) bool {
	if len(was) == 0 {
		return false
	}
	return len(now) == 0 || slices.ContainsFunc(now, func(n string) bool {
		p, err := netip.ParsePrefix(n)
		return err != nil || !slices.ContainsFunc(was, func(o string) bool {
			q, err := netip.ParsePrefix(o)
			return err == nil && q.Bits() <= p.Bits() && q.Contains(p.Addr())
		})
	})
}

func widensMsg(what string) string {
	return "an assistant key cannot widen who can open a panel (" + what + "); a person does it in Sode"
}

// assistantMayStore answers and gives false when an assistant key would widen the access of a panel with now.
func (a *App) assistantMayStore(w http.ResponseWriter, r *http.Request, cl *apiCtx, was, now Panel) bool {
	if !cl.Actor.Assistant {
		return true
	}
	var nets []string
	if c, ok := clientOfPanel(a.r().cfg, was); ok {
		nets = c.Networks
	}
	what := panelWidens(was, now, nets)
	if what != "" {
		a.refuseAssistant(w, r, cl, widensMsg(what))
	}
	return what == ""
}

var errNetworksWiden = errors.New(widensMsg("its allowed networks"))

// assistantMayNetworks runs in the commit, so it compares with the live list.
func assistantMayNetworks(cl *apiCtx, c config.APIClient, nets []string) error {
	if cl.Actor.Assistant && networksWiden(c.Networks, nets) {
		return errNetworksWiden
	}
	return nil
}

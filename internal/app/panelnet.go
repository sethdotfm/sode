package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// Allowed networks: an optional CIDR list on a panel's API client. A key from an address outside
// it is refused with network_not_allowed, so a link that leaks does not work from outside the
// building. A bare address is a single-host entry (/32 or /128). Stored masked and canonical.
// Docs: docs/panels-design.md, docs/persisted-names.md.

const panelNetworksMax = 16

func init() {
	registerAPI(apiRoute{Method: "PUT", Path: apiBase + "/panels/{id}/networks", Scope: config.ScopePanelsManage, Handle: (*App).apiPanelNetworks})
}

// parseNetworks drops blank entries.
func parseNetworks(in []string) ([]string, error) {
	out := []string{}
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			a, aerr := netip.ParseAddr(s)
			if aerr != nil {
				return nil, fmt.Errorf("%q is not an address or a CIDR such as 192.168.1.0/24", s)
			}
			p = netip.PrefixFrom(a, a.BitLen())
		}
		p = p.Masked()
		if str := p.String(); !slices.Contains(out, str) {
			out = append(out, str)
		}
	}
	if len(out) > panelNetworksMax {
		return nil, fmt.Errorf("at most %d networks", panelNetworksMax)
	}
	return out, nil
}

// networkAllowed: an empty list allows any address. An entry that does not parse allows nothing,
// so a hand-edited config.yaml cannot open the list by mistake.
func networkAllowed(nets []string, ip string) bool {
	if len(nets) == 0 {
		return true
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	addr = addr.Unmap()
	for _, n := range nets {
		if p, err := netip.ParsePrefix(n); err == nil && p.Contains(addr) {
			return true
		}
	}
	return false
}

// keyNetworkOK: ip is inside the allowed networks of the API client that o names. A user's key has no such list.
func keyNetworkOK(cfg config.Config, o keyOwner, ip string) bool {
	if o.Kind != actorClient {
		return true
	}
	c, ok := cfg.FindAPIClient(o.Name)
	return !ok || networkAllowed(c.Networks, ip)
}

// refuseNetwork refuses a key or setup link that works, from outside its panel's allowed networks. It can be a copied
// key, so each address and client gives one `networkRefused` row per window.
func (a *App) refuseNetwork(w http.ResponseWriter, ip, client string, now time.Time) {
	s := &a.apiS
	s.mu.Lock()
	if s.outside == nil {
		s.outside = map[outsideUse]*authFail{}
	}
	k := outsideUse{ip, client}
	if _, ok := s.outside[k]; !ok && len(s.outside) >= apiTrackMax {
		k = outsideUse{ip: "other"}
	}
	f := s.outside[k]
	if f != nil && now.Sub(f.start) >= apiWindow {
		a.writeOutside(k, f)
		f = nil
	}
	if f == nil {
		f = &authFail{start: now}
		s.outside[k] = f
	}
	f.n++
	s.mu.Unlock()
	apiFail(w, http.StatusForbidden, "network_not_allowed", "this key is not allowed to be used from "+ip+": the panel's allowed networks do not include it")
}

// outsideUse: client is blank in the one count that takes the rest, past apiTrackMax.
type outsideUse struct{ ip, client string }

func (a *App) writeOutside(k outsideUse, f *authFail) {
	note := fmt.Sprintf("%d %s in a minute with a key or a setup link", f.n, plural(f.n, "call", "calls"))
	if k.client != "" {
		note += " of " + k.client
	}
	a.apiEvent(Actor{Kind: actorAddress, Name: k.ip}, "networkRefused", "refused", note, nil)
}

// apiPanelNetworks replaces the list; an empty one lifts the limit. The caller's own address is
// not checked: it is possible that the owner sets this from elsewhere.
func (a *App) apiPanelNetworks(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	p, _, ok := a.panelKeyFor(w, r, cl)
	if !ok {
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
	var req struct {
		Networks []string `json:"networks"`
	}
	if err == nil {
		err = json.Unmarshal(body, &req)
	}
	if err != nil {
		apiFail(w, http.StatusBadRequest, "bad_request", `send {"networks":["192.168.1.0/24"]}`)
		return
	}
	nets, err := parseNetworks(req.Networks)
	if err != nil {
		apiFail(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	a.cfgMu.Lock()
	was := a.r().cfg
	err = a.commit(func(cur *config.Config) error {
		cur.APIClients = slices.Clone(cur.APIClients)
		for i := range cur.APIClients {
			if cur.APIClients[i].Panel == p.ID {
				if err := assistantMayNetworks(cl, cur.APIClients[i], nets); err != nil {
					return err
				}
				cur.APIClients[i].Networks = nets
			}
		}
		return nil
	}, commitOpts{})
	a.cfgMu.Unlock()
	if errors.Is(err, errNetworksWiden) {
		a.refuseAssistant(w, r, cl, errNetworksWiden.Error())
		return
	}
	if err != nil {
		apiFail(w, http.StatusInternalServerError, "internal", "the networks could not be saved: "+err.Error())
		return
	}
	a.apiEvent(cl.Actor, "panelNetworks", "ok", "panel "+p.ID+" "+p.Name, nil)
	var fields []logstore.SavedField
	for _, old := range was.APIClients {
		if old.Panel == p.ID {
			fields = append(fields, clientChanges(was, a.r().cfg, old.Name)...)
		}
	}
	a.recordSave(cl.Actor, "api", fields, false)
	apiJSON(w, map[string]any{"networks": nets})
}

package app

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// A panel that acts as an API client has one in the config (ADR 0006), found by its Panel id.
// It is made and removed with the panel. It keeps the panel's name for life, so History rows
// and keys never point at a renamed client. Docs: docs/panels-design.md.

func panelClientName(id string) string { return "Panel " + id }

func clientOfPanel(cfg config.Config, p Panel) (config.APIClient, bool) {
	if p.Client == "" {
		return config.APIClient{}, false
	}
	c, ok := cfg.FindAPIClient(p.Client)
	return c, ok && c.Panel == p.ID
}

// panelClients lists a user's panels that have a client, for the Rights change notice. Wider
// means the client now grants more than the user's own Rights do.
type panelClientNote struct {
	Client string `json:"client"`
	Panel  string `json:"panel"`
	Name   string `json:"name"` // the panel's name
	Wider  bool   `json:"wider,omitempty"`
}

func (a *App) panelClientsOf(cfg config.Config, u config.User) []panelClientNote {
	var out []panelClientNote
	for _, p := range a.panels.list() {
		if p.Owner != u.ID {
			continue
		}
		if c, ok := clientOfPanel(cfg, p); ok {
			out = append(out, panelClientNote{Client: c.Name, Panel: p.ID, Name: p.Name, Wider: !c.Rights.Within(u.Rights)})
		}
	}
	return out
}

type panelClientFail struct {
	status int
	code   string
	msg    string
}

func (f *panelClientFail) Error() string { return f.msg }

// failStore answers a store's sentinel (a *panelClientFail, maybe wrapped) with its status and anything else as a
// disk fault. Unlike failWith it keeps the wrapped detail and never answers 400 by default.
func failStore(w http.ResponseWriter, err error, prefix string) {
	status, code, msg := storeFail(err, prefix)
	apiFail(w, status, code, msg)
}

// storeFail is the answer to a store error. The reason of a failed write names a file on the server, so it goes to the
// server log only.
func storeFail(err error, prefix string) (status int, code, msg string) {
	var f *panelClientFail
	if errors.As(err, &f) {
		return f.status, f.code, err.Error()
	}
	log.Printf("panels: %s: %v", prefix, err)
	return http.StatusInternalServerError, "internal", prefix
}

func failWith(w http.ResponseWriter, err error) {
	var f *panelClientFail
	if errors.As(err, &f) {
		apiFail(w, f.status, f.code, f.msg)
		return
	}
	if errors.Is(err, errRouterNeeded) {
		apiFail(w, http.StatusBadRequest, "router_needed", bodyRouterNeeded)
		return
	}
	apiFail(w, http.StatusBadRequest, "bad_request", err.Error())
}

// clientRightsFor decides the Rights a panel's client ends up with, or why not. cur is nil for
// a new client. A request that leaves them out or repeats the stored ones changes nothing, so a
// save never fails over Rights an Administrator widened. Anything else needs the key of a user
// who can edit the panel (any Role, ADR 0006) and must be within the caller's own Rights. A new client, or wider
// Rights, also needs a caller with the client's scopes.
func (a *App) clientRightsFor(cl *apiCtx, want *config.Rights, cur *config.Rights) (config.Rights, bool, error) {
	cfg := a.r().cfg
	var wantRights config.Rights
	if want != nil {
		var err error
		if wantRights, err = clean(*want, cfg); err != nil {
			return config.Rights{}, false, err
		}
	}
	if cur != nil && (want == nil || reflect.DeepEqual(wantRights, *cur)) {
		return *cur, false, nil
	}
	if cl.Actor.Kind != actorUser {
		return config.Rights{}, false, &panelClientFail{http.StatusForbidden, "user_required", "a panel's API client is made with a user's key"}
	}
	if err := a.noPinFail(cl); err != nil {
		return config.Rights{}, false, err
	}
	r := cl.Rights.Clone()
	if want != nil {
		r = wantRights
	}
	if !r.Within(cl.Rights) {
		return config.Rights{}, false, apiAdminOnly("rights wider than your own")
	}
	if cur == nil || !r.Within(*cur) {
		if err := panelScopeFail(cl, config.PanelClientScopes); err != nil {
			return config.Rights{}, false, err
		}
	}
	return r, true, nil
}

// noPinFail: a user without a PIN holds no lasting keys, since any browser makes that sign-in. So their session key
// makes no panel client and no key for one.
func (a *App) noPinFail(cl *apiCtx) error {
	if u, ok := a.r().cfg.FindUserByID(cl.Actor.User); cl.Actor.Kind == actorUser && ok && !u.HasPin() {
		return &panelClientFail{http.StatusForbidden, "pin_required", "a user without a PIN makes no panel API client or key"}
	}
	return nil
}

// panelScopeFail: a caller gives a panel no scope that it cannot use itself now. A person's key has them all, and an
// assistant key can lack some.
func panelScopeFail(cl *apiCtx, scopes []string) error {
	if s := cl.missing(strings.Join(scopes, " ")); s != "" {
		return &panelClientFail{http.StatusForbidden, "scope", fmt.Sprintf(
			"the panel would get the %q scope, which this key cannot use. Use acts \"session\", or a person changes the panel in the panel editor", s)}
	}
	return nil
}

// lastingKeyFail: whether cl can make a key or setup link for client c by hand. The caller sees that key and it
// outlives their session, so a session key also needs a PIN recheck on its page first.
func (a *App) lastingKeyFail(cl *apiCtx, c config.APIClient) error {
	if err := a.clientKeyFail(cl, c); err != nil {
		return err
	}
	if cl.Key != nil {
		if sess := a.keys.sessionOf(cl.Key.ID); sess != "" && !a.sessionRechecked(sess) {
			return &panelClientFail{http.StatusForbidden, "recheck", recheckErr{}.Error()}
		}
	}
	return nil
}

// clientKeyFail: whether cl can cause a key for client c. The client's Rights must be within the caller's (a key never
// acts as an Administrator), and so must its scopes. Only Assign uses it with no PIN recheck (owner decision). Its key
// goes only down the stream of an open instance and never to the caller.
func (a *App) clientKeyFail(cl *apiCtx, c config.APIClient) error {
	if err := a.noPinFail(cl); err != nil {
		return err
	}
	if err := panelScopeFail(cl, c.Scopes); err != nil {
		return err
	}
	if r, err := clean(c.Rights, a.r().cfg); err != nil || !r.Within(cl.Rights) {
		return apiAdminOnly("a key for a client with rights wider than your own")
	}
	return nil
}

// sessionRechecked: tokenRechecked for a session key, which knows its token only by hash.
func (a *App) sessionRechecked(hash string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	for c := range a.clients {
		if tok := c.u.tokenMu(); tok != "" && tokenKey(tok) == hash && a.recheckedMu(c) {
			return true
		}
	}
	return false
}

// apiAdminOnly refuses an Administrator-only change: a key never acts as an Administrator (keyRole).
func apiAdminOnly(what string) error {
	return &panelClientFail{http.StatusForbidden, "administrator_only",
		what + " need an Administrator, and a key never acts as one: an Administrator makes this change in Settings"}
}

// clean fills the router of references and levels with no router (fillBlankRouters), so Within compares them. With two
// or more routers a blank is errRouterNeeded. The answer has the stored form (Tidy), so it compares with stored Rights.
func clean(r config.Rights, cfg config.Config) (config.Rights, error) {
	r = r.Clone()
	if err := fillBlankRouters(cfg, []*config.Rights{&r}, nil); err != nil {
		return config.Rights{}, err
	}
	return r.Tidy(), nil
}

// putPanelClient adds, replaces the rights of, or (rights nil) removes the client of panel id. Removing it ends its
// keys and open streams through the config commit. nets: a new client's allowed networks (Save a copy keeps its
// source's).
func (a *App) putPanelClient(by Actor, id string, rights *config.Rights, nets []string) error {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	return a.putPanelClientLocked(by, id, rights, nets)
}

// createPanelWithClient writes p, then its API client when its acts need one; a refused client deletes the panel
// again. A fault after the panel write answers 400 unless it carries its own status, as failWith does.
func (a *App) createPanelWithClient(by Actor, p Panel, rights *config.Rights, nets []string) (Panel, error) {
	made, err := a.panels.create(p)
	if err != nil || !actsHasClient(made.Acts) {
		return made, err
	}
	made.Client = panelClientName(made.ID)
	err = a.putPanelClient(by, made.ID, rights, nets)
	if err == nil {
		_, err = a.panels.replace(made)
	}
	if err == nil {
		// The second write moved Rev, and the caller's next save needs the stored one.
		if now, ok := a.panels.Get(made.ID); ok {
			made = now
		}
		return made, nil
	}
	a.panels.delete(made.ID)
	a.putPanelClient(by, made.ID, nil, nil)
	var f *panelClientFail
	if !errors.As(err, &f) {
		f = &panelClientFail{http.StatusBadRequest, "bad_request", err.Error()}
	}
	return Panel{}, f
}

// Caller holds cfgMu.
func (a *App) putPanelClientLocked(by Actor, id string, rights *config.Rights, nets []string) error {
	name := panelClientName(id)
	was := a.r().cfg
	defer func() { a.recordSave(by, "api", clientChanges(was, a.r().cfg, name), false) }()
	return a.commit(func(cur *config.Config) error {
		cur.APIClients = slices.Clone(cur.APIClients)
		i := slices.IndexFunc(cur.APIClients, func(c config.APIClient) bool { return strings.EqualFold(c.Name, name) })
		switch {
		case rights == nil && i >= 0 && cur.APIClients[i].Panel == id:
			cur.APIClients = slices.Delete(cur.APIClients, i, i+1)
		case rights == nil:
		case i >= 0 && cur.APIClients[i].Panel == id:
			cur.APIClients[i].Rights = rights.Clone()
		case i >= 0:
			return errors.New("an API client is already named " + name)
		default:
			cur.APIClients = append(cur.APIClients, config.APIClient{Name: name, Scopes: slices.Clone(config.PanelClientScopes), Rights: rights.Clone(), Panel: id, Networks: slices.Clone(nets)})
		}
		return nil
	}, commitOpts{})
}

// dropOrphanPanelClients removes clients of panels that no longer exist (a panel file deleted
// by hand, or a config imported without its panels). It also removes clients that a loaded
// panel no longer names. A panel file that is on disk but failed to load keeps its client.
// A repair of the file then brings the panel back still signed in. Without this, key reconcile
// would end its keys.
func dropOrphanPanelClients(cfg *config.Config, panels *panelStore) {
	if panels.dirFailed {
		return
	}
	cfg.APIClients = slices.DeleteFunc(slices.Clone(cfg.APIClients), func(c config.APIClient) bool {
		if c.Panel == "" {
			return false
		}
		if p, ok := panels.Get(c.Panel); ok {
			return !strings.EqualFold(p.Client, c.Name)
		}
		return !panels.skipped[c.Panel]
	})
}

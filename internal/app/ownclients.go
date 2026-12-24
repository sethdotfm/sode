package app

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// API clients a user makes from My user. The user owns the client (config.APIClient.Owner). It
// saves at once and needs no Administrator while it stays within the user's own Rights.
// resolveKey caps it live by those Rights, and it is deleted with the user. Settings > Access >
// API stays Administrator only.

// ownClientScopes: what the owner's own key has, less `panelsmanage`, since a client owns nothing.
var ownClientScopes = slices.DeleteFunc(slices.Clone(userKeyScopes), func(s string) bool { return s == config.ScopePanelsManage })

type myClientReq struct {
	Name   string   `json:"name"`
	Scopes []string `json:"scopes"`
	// Rights: nil keeps the stored ones, or for a new client copies the owner's.
	Rights *config.Rights `json:"rights"`
}

type myClientView struct {
	Name   string        `json:"name"`
	Scopes []string      `json:"scopes"`
	Rights config.Rights `json:"rights"`
}

type myClientsMsg struct {
	T       string         `json:"t"` // "myClientsResult"
	ID      int            `json:"id"`
	OK      bool           `json:"ok"`
	Err     string         `json:"err,omitempty"`
	Clients []myClientView `json:"clients"`
	Keys    []apiKey       `json:"keys"`
}

// ownMaker is c's live user, if they can own API clients: signed in, not under the Lock, with a
// PIN. A user without a PIN holds no lasting keys.
func (a *App) ownMaker(c *client) (config.User, error) {
	u, err := a.ownUser(c)
	if err != nil {
		return u, err
	}
	if u.Pin == "" {
		return u, errors.New("set a PIN before you make an API client")
	}
	return u, nil
}

// ownedBy: a client of user id, found by name ignoring case.
func ownedBy(cfg config.Config, id, name string) (config.APIClient, bool) {
	cl, ok := cfg.FindAPIClient(name)
	return cl, ok && id != "" && cl.Owner == id
}

func (a *App) serveMyClients(c *client, m *inMsg) {
	res := myClientsMsg{T: "myClientsResult", ID: m.ID, Clients: []myClientView{}, Keys: []apiKey{}}
	u, err := a.ownUser(c)
	if err != nil {
		res.Err = err.Error()
		a.reply(c, res)
		return
	}
	res.OK = true
	cfg := a.r().cfg
	for _, cl := range cfg.APIClients {
		if cl.Owner == u.ID {
			res.Clients = append(res.Clients, myClientView{cl.Name, slices.Clone(cl.Scopes), cl.Rights.Clone()})
			for _, k := range a.keys.list() {
				if k.Owner.is(keyOwner{Kind: actorClient, Name: cl.Name}) {
					res.Keys = append(res.Keys, k)
				}
			}
		}
	}
	a.reply(c, res)
}

// SaveOwnClient adds or changes one of c's user's clients. The name is the client: a new name
// makes a new one, so a rename never ends keys by surprise.
func (a *App) SaveOwnClient(c *client, req myClientReq) error {
	for _, s := range req.Scopes {
		if !slices.Contains(ownClientScopes, s) {
			return fmt.Errorf("your API clients cannot have the %q scope", s)
		}
	}
	name := strings.TrimSpace(req.Name)
	if err := userNameRefusal(name); err != nil {
		return err
	}
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	u, err := a.ownMaker(c) // under cfgMu, so a Rights edit cannot slip between check and save
	if err != nil {
		return err
	}
	return a.commit(func(cur *config.Config) error {
		cur.APIClients = slices.Clone(cur.APIClients)
		i := slices.IndexFunc(cur.APIClients, func(o config.APIClient) bool { return strings.EqualFold(o.Name, name) })
		if i >= 0 && cur.APIClients[i].Owner != u.ID {
			return fmt.Errorf("an API client or panel is already named %q", name)
		}
		var stored *config.Rights
		if i >= 0 {
			stored = &cur.APIClients[i].Rights
		}
		rights, err := ownClientRights(u, req.Rights, stored, *cur)
		if err != nil {
			return err
		}
		scopes := slices.Clone(req.Scopes)
		if scopes == nil {
			scopes = []string{}
		}
		if i >= 0 {
			cur.APIClients[i].Scopes, cur.APIClients[i].Rights = scopes, rights
			return nil
		}
		cur.APIClients = append(cur.APIClients, config.APIClient{Name: name, Scopes: scopes, Rights: rights, Owner: u.ID})
		return nil
	}, commitOpts{})
}

// ownClientRights is clientRightsFor for a user's own client. Unchanged Rights stay, so a save
// never fails over Rights an Administrator widened. New ones must be within the user's.
// cfg: the settings whose routers resolve a request's references and levels with no router (clean).
func ownClientRights(u config.User, want, stored *config.Rights, cfg config.Config) (config.Rights, error) {
	switch {
	case want == nil && stored != nil:
		return *stored, nil
	case want == nil:
		return u.Rights.Clone(), nil
	}
	r, err := clean(*want, cfg)
	if err != nil {
		return config.Rights{}, err
	}
	if stored != nil && reflect.DeepEqual(r, *stored) {
		return *stored, nil
	}
	if !r.Within(u.Rights) {
		return config.Rights{}, errors.New("an API client's Rights must not be wider than yours")
	}
	return r, nil
}

// The client's keys end through the config commit.
func (a *App) DeleteOwnClient(c *client, name string) error {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	u, err := a.ownUser(c)
	if err != nil {
		return err
	}
	if _, ok := ownedBy(a.r().cfg, u.ID, name); !ok {
		return errors.New("you have no API client of that name")
	}
	return a.commit(func(cur *config.Config) error {
		cur.APIClients = slices.DeleteFunc(slices.Clone(cur.APIClients), func(o config.APIClient) bool {
			return o.Owner == u.ID && strings.EqualFold(o.Name, name)
		})
		return nil
	}, commitOpts{})
}

// CreateOwnClientKey makes a key for one of c's user's clients. It asks the user's PIN, as
// CreateOwnKey does. The key does not end with that PIN: it is the client's.
func (a *App) CreateOwnClientKey(c *client, client, pin, keyName string, expiresMs int64) (string, apiKey, error) {
	u, err := a.ownMaker(c)
	if err != nil {
		return "", apiKey{}, err
	}
	if err := a.provePin(c, nil, &u, pin); err != nil {
		return "", apiKey{}, err
	}
	exp, err := keyExpiry(expiresMs, time.Now())
	if err != nil {
		return "", apiKey{}, err
	}
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	cur := a.r().cfg
	cl, ok := ownedBy(cur, u.ID, client)
	if !ok {
		return "", apiKey{}, errors.New("you have no API client of that name")
	}
	return a.keys.createCapped(keyOwner{Kind: actorClient, Name: cl.Name}, keyName, exp, clientKeyMax, "")
}

// RevokeOwnClientKey ends a key of one of c's user's clients; any other key reads as no such key.
func (a *App) RevokeOwnClientKey(c *client, id string) (apiKey, error) {
	u, err := a.ownUser(c)
	if err != nil {
		return apiKey{}, err
	}
	cfg := a.r().cfg
	gone := a.keys.dropWhere(func(r keyRec) bool {
		_, mine := ownedBy(cfg, u.ID, r.Owner.Name)
		return r.ID == id && r.Owner.Kind == actorClient && mine
	})
	if len(gone) == 0 {
		return apiKey{}, errors.New("no such key")
	}
	a.endStreams(gone, "key revoked")
	return gone[0], nil
}

func (a *App) serveMyClientSave(c *client, m *inMsg) {
	err, note := errors.New("nothing to save"), ""
	if m.MyClient != nil {
		was := a.r().cfg
		err = a.SaveOwnClient(c, *m.MyClient)
		note = ownClientNote(was, a.r().cfg, cleanText(strings.TrimSpace(m.MyClient.Name), config.MaxUserName), err)
	}
	a.apiEvent(connActor(c), "myClientSave", outcome(err), note, err)
	a.reply(c, opResultFor("myClientSave", &m.ID, err))
}

// ownClientNote names the client and the parts that changed. The values stay out: scopes and Rights are Access values,
// which only an Administrator reads in the Settings saves.
func ownClientNote(was, now config.Config, name string, err error) string {
	if err != nil {
		return name
	}
	o, had := was.FindAPIClient(name)
	n, _ := now.FindAPIClient(name)
	if !had {
		return name + ": made"
	}
	var parts []string
	if !sameSet(o.Scopes, n.Scopes) {
		parts = append(parts, "Scopes")
	}
	if !reflect.DeepEqual(o.Rights, n.Rights) {
		parts = append(parts, "Rights")
	}
	if len(parts) == 0 {
		return name + ": no change"
	}
	return name + ": " + strings.Join(parts, ", ") + " changed"
}

func (a *App) serveMyClientDelete(c *client, m *inMsg) {
	err := a.DeleteOwnClient(c, m.Name)
	a.apiEvent(connActor(c), "myClientDelete", outcome(err), m.Name, err)
	a.reply(c, opResultFor("myClientDelete", &m.ID, err))
}

func (a *App) serveMyClientKey(c *client, m *inMsg) {
	secret, rec, err := a.CreateOwnClientKey(c, m.Name, m.Pin, m.KeyName, m.Expires)
	a.replyKeyCreate(c, "myClientKeyResult", m.ID, secret, rec, err)
}

func (a *App) serveMyClientKeyRevoke(c *client, m *inMsg) {
	k, err := a.RevokeOwnClientKey(c, m.KeyID)
	a.logKeyRevoked(connActor(c), []apiKey{k}, err)
	a.reply(c, opResultFor("myClientKeyRevoke", &m.ID, err))
}

// dropOwnerless removes API clients whose owner is gone or has no PIN. It runs in the same
// commit, so pruneKeys ends their keys with it.
func dropOwnerless(cfg *config.Config) {
	cfg.APIClients = slices.DeleteFunc(slices.Clone(cfg.APIClients), func(c config.APIClient) bool {
		u, ok := cfg.FindUserByID(c.Owner)
		return c.Owner != "" && (!ok || !u.HasPin())
	})
}

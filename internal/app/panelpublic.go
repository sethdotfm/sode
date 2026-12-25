package app

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"net/netip"
	"slices"
	"sync"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// A Public panel (`acts: public`) hands a short-lived key for its own client to any page that
// asks with the panel id alone. So the plain URL opens it. The client's long-lived keys never
// reach that request. Why the route has this shape: ADR 0008.

const (
	publicKeyTTL = 15 * time.Minute
	publicKeyMax = 64 // per panel; past it the address with the most keys loses its oldest (issue)
	// Asks per address per minute, whatever the id and the API rate limit. Twice the key cap, so a
	// wall of tablets behind one address that all reopen at once still gets its keys.
	publicAskMax = 2 * publicKeyMax
	// Dropped keys remembered so their pages hear "ended" uncounted; the oldest go first.
	publicEndedMax = 4096
	// '.' is outside base64url, so no other key carries this prefix (as with sessionKeyPrefix).
	publicKeyPrefix = keyPrefix + "pub."
	publicKeyName   = "Public"
)

func init() {
	registerAPI(apiRoute{Method: "POST", Path: apiBase + "/panels/{id}/public", Scope: scopeOpen, Handle: (*App).apiPanelPublic})
}

func newPublicSecret() string { return newShapedSecret(publicKeyPrefix) }

// addrShare is ip as the limits per address count it. A network gives one device a whole IPv6 /64, so that is one
// address.
func addrShare(ip string) string {
	a, err := netip.ParseAddr(ip)
	if err != nil {
		return ip
	}
	if a = a.Unmap().WithZone(""); a.Is4() {
		return a.String()
	}
	p, _ := a.Prefix(64)
	return p.String()
}

// isPublicShape: a secret only newPublicSecret makes.
func isPublicShape(secret string) bool { return hasShape(secret, publicKeyPrefix) }

type publicRec struct {
	keyRec
	addr string // the address that asked (addrShare), for the share of each address past the cap
}

// publicKeys holds the Public panels' keys in memory only. An unauthenticated request must not
// cost a disk write, and keys.json, the instance cap and the key lists never see them.
type publicKeys struct {
	mu      sync.Mutex
	recs    []publicRec // creation order
	ended   map[string]bool
	endedAt []string // hashes in the order they ended
}

func (s *publicKeys) noteEndedMu(hash string, expired bool) {
	if s.ended == nil {
		s.ended = map[string]bool{}
	}
	if _, ok := s.ended[hash]; ok {
		return
	}
	s.ended[hash] = expired
	s.endedAt = append(s.endedAt, hash)
	if n := len(s.endedAt) - publicEndedMax; n > 0 {
		for _, h := range s.endedAt[:n] {
			delete(s.ended, h)
		}
		s.endedAt = slices.Delete(s.endedAt, 0, n)
	}
}

// issue returns the new key and any key it pushed out past the cap. That is the oldest key of the address with the most
// keys, so one busy address never costs another page its key. When several have the most, the asker is the one, else the
// one with the oldest key.
func (s *publicKeys) issue(o keyOwner, addr string, now time.Time) (string, apiKey, []apiKey) {
	addr = addrShare(addr)
	secret := newPublicSecret()
	id := make([]byte, 6)
	rand.Read(id)
	k := apiKey{ID: hex.EncodeToString(id), Owner: o, Name: publicKeyName, Created: now.UTC(), Expires: now.Add(publicKeyTTL).UTC(), public: true}
	s.mu.Lock()
	defer s.mu.Unlock()
	n, by := 0, map[string]int{}
	for _, r := range s.recs {
		if r.Owner.is(o) {
			n++
			by[r.addr]++
		}
	}
	var out []apiKey
	if n >= publicKeyMax {
		busy := addr
		for _, r := range s.recs {
			if r.Owner.is(o) && by[r.addr] > by[busy] {
				busy = r.addr
			}
		}
		gone := slices.IndexFunc(s.recs, func(r publicRec) bool { return r.Owner.is(o) && r.addr == busy })
		out = append(out, s.recs[gone].apiKey)
		s.noteEndedMu(s.recs[gone].Hash, false)
		s.recs = slices.Delete(s.recs, gone, gone+1)
	}
	s.recs = append(s.recs, publicRec{keyRec: keyRec{apiKey: k, Hash: keyHash(secret)}, addr: addr})
	return secret, k, out
}

func (s *publicKeys) find(secret string, now time.Time) (k apiKey, expired, ok bool) {
	if !isPublicShape(secret) {
		return apiKey{}, false, false
	}
	h := keyHash(secret)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.recs {
		if subtle.ConstantTimeCompare([]byte(r.Hash), []byte(h)) == 1 {
			if !now.Before(r.Expires) {
				return apiKey{}, true, false
			}
			return r.apiKey, false, true
		}
	}
	return apiKey{}, false, false
}

func (s *publicKeys) alive(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.ContainsFunc(s.recs, func(r publicRec) bool { return r.ID == id })
}

// endedAs says whether secret is a public key this Sode handed out and has since dropped.
func (s *publicKeys) endedAs(secret string) (expired, ended bool) {
	if !isPublicShape(secret) {
		return false, false
	}
	h := keyHash(secret)
	s.mu.Lock()
	defer s.mu.Unlock()
	expired, ended = s.ended[h]
	return expired, ended
}

func (s *publicKeys) dropWhere(gone func(keyRec) bool, expired bool) []apiKey {
	var out []apiKey
	s.mu.Lock()
	s.recs = slices.DeleteFunc(s.recs, func(r publicRec) bool {
		if gone(r.keyRec) {
			out = append(out, r.apiKey)
			s.noteEndedMu(r.Hash, expired)
			return true
		}
		return false
	})
	s.mu.Unlock()
	return out
}

func (s *publicKeys) expire(now time.Time) []apiKey {
	return s.dropWhere(func(r keyRec) bool { return !now.Before(r.Expires) }, true)
}

// endPublicKeys ends the panel's public keys and the streams they hold. The panel left Public
// or went, and a key it handed out must not live out its TTL.
func (a *App) endPublicKeys(id string) {
	o := keyOwner{Kind: actorClient, Name: panelClientName(id)}
	a.endStreams(a.public.dropWhere(func(r keyRec) bool { return r.Owner.is(o) }, false), "the panel is no longer Public")
}

var errPublicOff = &panelClientFail{http.StatusForbidden, "public_panels_off",
	"Public panels are off (Settings > Access > Panels)"}

// endEveryPublicKey: Public panels allowed went off. Each panel keeps its mode, so it opens again when the switch is
// back on.
func (a *App) endEveryPublicKey() {
	a.endStreams(a.public.dropWhere(func(keyRec) bool { return true }, false), "Public panels are off")
}

// publicClient is the client whose key p hands to a page at ip, and whether it hands one out. The public directory lists
// by it too, so it never shows a panel that would not open.
func publicClient(cfg config.Config, p Panel, ip string) (config.APIClient, bool) {
	c, has := clientOfPanel(cfg, p)
	return c, has && p.Acts == panelActsPublic && cfg.PublicPanels && networkAllowed(c.Networks, ip)
}

// openLimit is the requests a minute for a route with no key: limit, or the API rate limit if that is lower.
func openLimit(cfg config.Config, limit int) int {
	if rl := cfg.API.RateLimit; rl > 0 && rl < limit {
		return rl
	}
	return limit
}

// apiPanelPublic answers a keyless page. Every keyless open of any panel asks here first (the page
// cannot read the mode without a key). So nothing here counts as a failed key. Every answer but a
// key is the same whatever the id, and the cap counts every ask. So the route says nothing about
// which ids exist.
func (a *App) apiPanelPublic(w http.ResponseWriter, r *http.Request, _ *apiCtx) {
	rt := a.r()
	ip := clientIP(r, rt.proxies)
	now := time.Now()
	w.Header().Set("Cache-Control", "no-store")
	if wait := a.authWait(ip, now); wait > 0 {
		a.authFailed(r, ip, now)
		apiRetry(w, wait, "too many failed attempts from this address; wait before trying again")
		return
	}
	if !a.apiRateOK(w, "pub:"+ip, openLimit(rt.cfg, publicAskMax), now) {
		return
	}
	p, ok := a.panels.Get(a.panelIDOf(r.PathValue("id")))
	c, open := publicClient(rt.cfg, p, ip)
	// A plain 200 also keeps the browser from logging every keyless open as an error.
	if !ok || !open {
		apiJSON(w, map[string]any{"public": false})
		return
	}
	secret, k, gone := a.public.issue(keyOwner{Kind: actorClient, Name: c.Name}, ip, now)
	a.endStreams(gone, "key ended: the panel handed out too many keys")
	// back: the page asks after a public line (publicback.go). Only a key handed out writes a row, so asks cannot
	// fill the Log.
	if r.URL.Query().Get("back") == "1" {
		a.apiEvent(Actor{Kind: actorAddress, Name: ip}, "publicBack", "ok", panelTag(p, "")+" is Public again", nil)
	}
	apiCreated(w, map[string]any{"public": true, "key": secret, "expires": k.Expires, "panel": p.ID})
}

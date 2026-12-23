package app

import (
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// Assistant keys (ADR 0016): a user's own key for an AI assistant. It acts as the user, so panels it makes are the
// user's, but it holds only the scopes the user ticked. Take also needs Settings > Access > API > Assistant takes.
// It never has protect, and it never deletes a panel. History entries and `api` rows it causes carry `assistant`.

// assistantKeyScopes: all that an assistant key can hold. A user's key also has protect.
var assistantKeyScopes = slices.DeleteFunc(slices.Clone(userKeyScopes), func(s string) bool { return s == config.ScopeProtect })

// assistantDefaultScopes: read everything a studio setup needs and change panels. No take.
var assistantDefaultScopes = []string{
	config.ScopeNames, config.ScopeTally, config.ScopeProtected, config.ScopeStatus, config.ScopePresets,
	config.ScopeHistory, config.ScopeLayouts, config.ScopePanels, config.ScopePanelsManage,
}

// assistantLiveScopes: the scopes that act on the router now. They also need AssistantTakes.
var assistantLiveScopes = []string{config.ScopeTake}

type assistantReq struct {
	// Scopes: nil gives assistantDefaultScopes.
	Scopes []string `json:"scopes"`
}

// scopes is nil for a plain key (r nil).
func (r *assistantReq) scopes() ([]string, error) {
	if r == nil {
		return nil, nil
	}
	if r.Scopes == nil {
		return slices.Clone(assistantDefaultScopes), nil
	}
	out := []string{}
	for _, s := range r.Scopes {
		if !slices.Contains(assistantKeyScopes, s) {
			return nil, fmt.Errorf("an assistant key cannot have the %q scope", s)
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out, nil
}

// assistantScopes: what an assistant key can use now. The stored list is cut to assistantKeyScopes, so a key made
// with a scope that assistant keys lost later (protect) does not get it.
func assistantScopes(stored []string, takes bool) []string {
	out := []string{}
	for _, s := range assistantKeyScopes {
		if !slices.Contains(stored, s) || (!takes && slices.Contains(assistantLiveScopes, s)) {
			continue
		}
		out = append(out, s)
	}
	return out
}

// The record is complete before the secret goes back, so the key never works without its limits.
func (s *keyStore) createAssistant(o keyOwner, name string, expires time.Time, max int, fp string, scopes []string) (string, apiKey, error) {
	secret := newKeySecret()
	return s.createWithRec(secret, o, name, expires, max, fp, "", func(k *apiKey) {
		k.Assistant, k.Scopes = true, slices.Clone(scopes)
	})
}

// refuseAssistant answers a call that no assistant key can make, whatever its scopes are. It writes the row that
// apiWrap writes for a missing scope. Returns true when it refused.
func (a *App) refuseAssistant(w http.ResponseWriter, r *http.Request, cl *apiCtx, msg string) bool {
	if !cl.Actor.Assistant {
		return false
	}
	a.apiEvent(cl.Actor, "refused", "refused", r.Method+" "+r.URL.Path, fmt.Errorf("%s", msg))
	apiFail(w, http.StatusForbidden, "assistant_key_refused", msg)
	return true
}

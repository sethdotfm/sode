package app

import (
	"fmt"
	"slices"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// Assistant keys (ADR 0016): a user's own key for an AI assistant. It acts as the user, so panels it makes are the
// user's, but it holds only the scopes the user ticked. Take and protect also need Settings > Access > API >
// Assistant takes. History entries and `api` rows it causes carry `assistant`.

// assistantDefaultScopes: read everything a studio setup needs and change panels. No take, protect or log.
var assistantDefaultScopes = []string{
	config.ScopeNames, config.ScopeTally, config.ScopeProtected, config.ScopeStatus, config.ScopePresets,
	config.ScopeHistory, config.ScopeLayouts, config.ScopePanels, config.ScopePanelsManage,
}

// assistantLiveScopes: the scopes that act on the router now. They also need AssistantTakes.
var assistantLiveScopes = []string{config.ScopeTake, config.ScopeProtect}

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
		if !slices.Contains(userKeyScopes, s) {
			return nil, fmt.Errorf("an assistant key cannot have the %q scope", s)
		}
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out, nil
}

// assistantScopes: what an assistant key may use now. The stored list is cut to a user key's scopes, so a scope a
// user key loses later is gone here too.
func assistantScopes(stored []string, takes bool) []string {
	out := []string{}
	for _, s := range userKeyScopes {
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

package app

import (
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

// hstsHeader: short on purpose, browsers keep it after Require HTTPS goes off (ADR 0005).
const hstsHeader = "max-age=3600"

func inPrefixes(a netip.Addr, prefixes []netip.Prefix) bool {
	return slices.ContainsFunc(prefixes, func(p netip.Prefix) bool { return p.Contains(a) })
}

// trustedPeer returns the connecting address and whether it is one of the trusted proxies,
// the only peers whose forwarding headers count.
func trustedPeer(r *http.Request, trusted []netip.Prefix) (host string, ok bool) {
	host, _, _ = net.SplitHostPort(r.RemoteAddr)
	a, err := netip.ParseAddr(host)
	return host, err == nil && inPrefixes(a.Unmap(), trusted)
}

// secureRequest: only a trusted proxy's X-Forwarded-Proto counts (ADR 0005); anyone else
// can send the header.
func secureRequest(r *http.Request, trusted []netip.Prefix) bool {
	if _, ok := trustedPeer(r, trusted); !ok {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}

// httpsGate refuses insecure requests on every route but the health endpoints while
// Require HTTPS is on.
func (a *App) httpsGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rt := a.r()
		if !rt.cfg.RequireHTTPS || r.URL.Path == "/healthz" || r.URL.Path == "/api/health" {
			next.ServeHTTP(w, r)
			return
		}
		if !secureRequest(r, rt.proxies) {
			if isAPIPath(r.URL.Path) {
				apiFail(w, http.StatusForbidden, "https_required", "HTTPS required: Require HTTPS is on, and this request did not arrive over HTTPS through a trusted proxy")
				return
			}
			http.Error(w, "HTTPS required: Require HTTPS is on, and this request did not arrive over HTTPS through a trusted proxy", http.StatusForbidden)
			return
		}
		w.Header().Set("Strict-Transport-Security", hstsHeader)
		next.ServeHTTP(w, r)
	})
}

// SetAllowedHosts: the lower-case names from config.ParseAllowedHosts; nil answers any host.
func (a *App) SetAllowedHosts(hosts []string) { a.allowedHosts = hosts }

// hostGate refuses a Host that is not in allowedHosts, against DNS rebinding. It reads the Host header only, never
// X-Forwarded-Host, so a proxy must pass the original Host. The health checks stay open, as in httpsGate.
func (a *App) hostGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(a.allowedHosts) == 0 || r.URL.Path == "/healthz" || r.URL.Path == "/api/health" || a.hostAllowed(r.Host) {
			next.ServeHTTP(w, r)
			return
		}
		const why = "this host name is not in SODE_ALLOWED_HOSTS: open Sode at one of its own names"
		if isAPIPath(r.URL.Path) {
			apiFail(w, http.StatusForbidden, "host_not_allowed", why)
			return
		}
		http.Error(w, why, http.StatusForbidden)
	})
}

func (a *App) hostAllowed(host string) bool {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(host, "["), "]"))
	return slices.Contains(a.allowedHosts, host)
}

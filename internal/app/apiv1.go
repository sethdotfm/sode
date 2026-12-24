package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// Each area's file adds its routes to apiRoutes from init (registerAPI). mountAPI wraps each in the same steps:
// Bearer auth (apiAuth), rate limit, scope, optional read row. Numbers on the wire are the router's own (0-based;
// add numberOffset to show them) and levels are UI levels. Keep openapi.yaml in step.

const apiBase = "/api/v1"

// apiAuth resolves it one time. Actor goes in History and the log. The take path reads the Actor and the Rights
// through its caller (caller.go).
type apiCtx struct {
	Actor  Actor
	Rights config.Rights
	Scopes []string
	Key    *apiKey // nil for a keyless Guest call
	Panel  string  // "" unless this is a panel's own API client
	IP     string

	// page: the browser connection that a main page tieTake runs for (tiepage.go). Its take is recorded as a take of
	// that page, not of an API caller.
	page *client
	// planOnly: the page's Tie line picker (tiePlan) or an API caller (POST /takes/plan) asks for the plan. Sode
	// answers the 409 of the plan and never takes or writes a Communication Log row.
	planOnly bool
	// preset and presetID: the preset that a page's tieTake fires (presetties.go), for History and the preset right.
	preset, presetID string
}

func (c *apiCtx) has(scope string) bool { return slices.Contains(c.Scopes, scope) }

// "" when the caller has every scope of the space-separated list.
func (c *apiCtx) missing(scopes string) string {
	for _, s := range strings.Fields(scopes) {
		if !c.has(s) {
			return s
		}
	}
	return ""
}

type apiHandler func(a *App, w http.ResponseWriter, r *http.Request, cl *apiCtx)

// Scope "" means any authenticated caller. Several scopes are separated by spaces, and the caller needs all of them.
type apiRoute struct {
	Method, Path, Scope string
	Handle              apiHandler
}

// scopeOpen skips the key check, so the handler gets a nil apiCtx. The setup-link exchange (throttled by authWait) and
// the ask for a Public key (panelpublic.go) use it. So do the public directory (paneldirectory.go) and the keyless
// announcement (panelkeyless.go, bounded by keylessMax), which grant nothing.
const scopeOpen = "none"

var apiRoutes []apiRoute

func registerAPI(rs ...apiRoute) { apiRoutes = append(apiRoutes, rs...) }

type apiErrBody struct {
	Error apiErr `json:"error"`
}

type apiErr struct {
	Code    string `json:"code"` // machine-readable reason, listed in openapi.yaml
	Message string `json:"message"`
	Suggest string `json:"suggest,omitempty"` // name_taken only: a free name to send instead
}

func apiFail(w http.ResponseWriter, status int, code, msg string) {
	(&apiProblem{Status: status, Code: code, Msg: msg}).write(w)
}

func apiJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(v)
}

// The ETag hashes the body the caller would get, so a change of Rights or Default artwork moves it.
func apiJSONTagged(w http.ResponseWriter, r *http.Request, v any) {
	apiJSONTaggedBy(w, r, v, nil)
}

// tagOf, when not nil, is v without the fields that move with time alone, so an unchanged read still gets 304.
func apiJSONTaggedBy(w http.ResponseWriter, r *http.Request, v, tagOf any) {
	body, err := json.Marshal(v)
	if err != nil {
		apiFail(w, http.StatusInternalServerError, "internal", "the answer could not be built")
		return
	}
	tagged := body
	if tagOf != nil {
		if tagged, err = json.Marshal(tagOf); err != nil {
			apiFail(w, http.StatusInternalServerError, "internal", "the answer could not be built")
			return
		}
	}
	apiWriteTagged(w, r, body, etagOf(tagged))
}

func etagOf(b []byte) string {
	sum := sha256.Sum256(b)
	return `"` + hex.EncodeToString(sum[:16]) + `"`
}

func apiWriteTagged(w http.ResponseWriter, r *http.Request, body []byte, tag string) {
	w.Header().Set("ETag", tag)
	w.Header().Set("Cache-Control", "no-store")
	if tagMatches(r.Header.Get("If-None-Match"), tag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(body)
	w.Write([]byte{'\n'})
}

// RFC 9110: for If-None-Match a weak tag equals its strong form.
func tagMatches(header, tag string) bool {
	for _, t := range strings.Split(header, ",") {
		t = strings.TrimPrefix(strings.TrimSpace(t), "W/")
		if t == "*" || t == tag {
			return true
		}
	}
	return false
}

// Headers must precede the status line.
func apiCreated(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(v)
}

// what names the body in the 413 message.
func readBody(w http.ResponseWriter, r *http.Request, limit int64, what string) ([]byte, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, limit))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			apiFail(w, http.StatusRequestEntityTooLarge, "too_large", fmt.Sprintf("the %s is over %d KiB", what, limit>>10))
		} else {
			apiFail(w, http.StatusBadRequest, "bad_request", "the body could not be read")
		}
		return nil, false
	}
	return body, true
}

func isAPIPath(p string) bool { return strings.HasPrefix(p, apiBase+"/") }

// Unknown paths and wrong methods are answered as JSON. v1 sets no CORS headers.
func (a *App) mountAPI(mux *http.ServeMux) {
	mux.HandleFunc("GET "+apiBase+"/openapi.yaml", serveOpenAPI)
	for _, rt := range apiRoutes {
		mux.HandleFunc(rt.Method+" "+rt.Path, a.apiWrap(rt))
	}
	mux.HandleFunc(apiBase+"/", func(w http.ResponseWriter, r *http.Request) {
		var allow []string
		for _, rt := range apiRoutes {
			if pathMatches(rt.Path, r.URL.Path) && !slices.Contains(allow, rt.Method) {
				allow = append(allow, rt.Method)
			}
		}
		if len(allow) > 0 {
			w.Header().Set("Allow", strings.Join(allow, ", "))
			apiFail(w, http.StatusMethodNotAllowed, "method_not_allowed", "use "+strings.Join(allow, " or ")+" on this path")
			return
		}
		apiFail(w, http.StatusNotFound, "not_found", "no such API path; see "+apiBase+"/openapi.yaml")
	})
}

// The router parameter is the router UID, never a prefix, since a prefix can change. An unknown UID is refused here.
// No router passes: a call about every router needs none, and a call about one router refuses it (apiReadUnit).
func (a *App) routerOK(w http.ResponseWriter, r *http.Request) bool {
	uid := r.URL.Query().Get("router")
	if _, err := routerUIDOf(a.r().cfg, uid); !errors.Is(err, errNoSuchRouter) {
		return true
	}
	apiUnknownRouter(w, uid)
	return false
}

func apiUnknownRouter(w http.ResponseWriter, uid string) {
	apiFail(w, http.StatusNotFound, "unknown_router", fmt.Sprintf("no router with UID %q; GET %s/routers lists them", uid, apiBase))
}

// A {name} segment matches any one segment.
func pathMatches(pattern, path string) bool {
	ps, qs := strings.Split(pattern, "/"), strings.Split(path, "/")
	if len(ps) != len(qs) {
		return false
	}
	for i, p := range ps {
		if p != qs[i] && !(strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") && qs[i] != "") {
			return false
		}
	}
	return true
}

// crossSite: a call with no key that a browser could send for another site. A form post as text/plain needs no
// preflight, and a keyless take acts as the Guest. The Origin rule is coder/websocket's own for /ws.
func crossSite(r *http.Request) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	if r.Header.Get("Authorization") != "" {
		return false
	}
	if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		return true
	}
	if o := r.Header.Get("Origin"); o != "" {
		if u, err := url.Parse(o); err != nil || !strings.EqualFold(u.Host, r.Host) {
			return true
		}
	}
	if r.ContentLength == 0 {
		return false
	}
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	return err != nil || mt != "application/json"
}

func (a *App) apiWrap(rt apiRoute) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if a.setupPending() {
			apiFail(w, http.StatusServiceUnavailable, "setup_pending", errSetup.Error())
			return
		}
		if crossSite(r) {
			apiFail(w, http.StatusForbidden, "cross_site", "a call with no key must send Content-Type: application/json from this site or an app")
			return
		}
		if rt.Scope == scopeOpen {
			if a.routerOK(w, r) {
				rt.Handle(a, w, r, nil)
			}
			return
		}
		cl, ok := a.apiAuth(w, r)
		if !ok || !a.routerOK(w, r) {
			return
		}
		if missing := cl.missing(rt.Scope); missing != "" {
			msg := fmt.Sprintf("this key lacks the %q scope", missing)
			a.apiEvent(cl.Actor, "refused", "refused", rt.Method+" "+r.URL.Path, fmt.Errorf("%s", msg))
			apiFail(w, http.StatusForbidden, "scope", msg)
			return
		}
		if cl.Actor.Assistant && assistantNever(rt) {
			const msg = "an assistant key cannot delete this; a person deletes it in Sode"
			a.apiEvent(cl.Actor, "refused", "refused", rt.Method+" "+r.URL.Path, errors.New(msg))
			apiFail(w, http.StatusForbidden, "assistant_key_refused", msg)
			return
		}
		if rt.Method == http.MethodGet && a.r().cfg.API.LogReads && r.URL.Path != apiBase+"/stream" { // the stream writes streamConnect
			a.apiEvent(cl.Actor, "read", "ok", r.URL.Path, nil)
		}
		rt.Handle(a, w, r, cl)
	}
}

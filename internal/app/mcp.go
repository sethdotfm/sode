package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// The MCP endpoint (ADR 0016): Model Context Protocol over Streamable HTTP, JSON answers only, no server stream.
// Only an assistant key can use it. Each tool is one call to a /api/v1 route with the same key, so the route's
// scope, Rights and rate checks apply unchanged. The tool list follows the key's scopes only to keep the
// assistant from offering what Sode would refuse.

const mcpPath = apiBase + "/mcp"

// mcpVersions: protocol revisions this endpoint speaks, newest first.
var mcpVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// mcpBodyMax: a panel body with every cell filled is far below this.
const mcpBodyMax = 1 << 20

type mcpReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpErr struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpResp struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpErr         `json:"error,omitempty"`
}

// JSON-RPC 2.0 error codes.
const (
	rpcParse    = -32700
	rpcInvalid  = -32600
	rpcNoMethod = -32601
	rpcParams   = -32602
)

type mcpTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	scope       string
	call        func(a *App, r *http.Request, args map[string]any) (int, []byte)
}

func init() {
	registerAPI(apiRoute{"POST", mcpPath, "", (*App).serveMCP})
}

func (a *App) serveMCP(w http.ResponseWriter, r *http.Request, cl *apiCtx) {
	if !cl.Actor.Assistant {
		apiFail(w, http.StatusForbidden, "assistant_key_needed", "the MCP endpoint needs an assistant key; make one in My user")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, mcpBodyMax+1))
	if err != nil || len(body) > mcpBodyMax {
		apiFail(w, http.StatusRequestEntityTooLarge, "too_large", "the MCP message is too large")
		return
	}
	var req mcpReq
	if err := json.Unmarshal(body, &req); err != nil {
		writeMCP(w, mcpResp{ID: json.RawMessage("null"), Error: &mcpErr{rpcParse, "not a JSON-RPC message (Sode takes no batches)"}})
		return
	}
	if len(req.ID) == 0 { // a notification or an answer: nothing to say back
		w.WriteHeader(http.StatusAccepted)
		return
	}
	res := mcpResp{ID: req.ID}
	switch {
	case req.JSONRPC != "2.0":
		res.Error = &mcpErr{rpcInvalid, `jsonrpc must be "2.0"`}
	case req.Method == "initialize":
		res.Result = mcpInit(req.Params)
	case req.Method == "ping":
		res.Result = struct{}{}
	case req.Method == "tools/list":
		res.Result = map[string]any{"tools": toolsFor(cl)}
	case req.Method == "tools/call":
		res.Result, res.Error = a.mcpCall(r, cl, req.Params)
	default:
		res.Error = &mcpErr{rpcNoMethod, "Sode has no MCP method " + req.Method}
	}
	writeMCP(w, res)
}

func writeMCP(w http.ResponseWriter, res mcpResp) {
	res.JSONRPC = "2.0"
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func mcpInit(params json.RawMessage) map[string]any {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	json.Unmarshal(params, &p)
	v := mcpVersions[0]
	if slices.Contains(mcpVersions, p.ProtocolVersion) {
		v = p.ProtocolVersion
	}
	return map[string]any{
		"protocolVersion": v,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": "sode", "version": Version},
		"instructions":    mcpInstructions,
	}
}

const mcpInstructions = `Sode controls one or more SW-P-08 video routers. You hold an assistant key: you act as its user, ` +
	`with only the scopes that user gave you. Look up names with sode_names before you build a panel; never guess numbers. ` +
	`An item is a router reference {"router": "<uid>", "n": <number>}. Item numbers in the API start at 0. ` +
	`Tell the user what you will change before you change a panel that already exists. ` +
	`Takes and Protects change live video. Use sode_take only when the user asks for that route by name. ` +
	`Say what it will change first.`

func toolsFor(cl *apiCtx) []mcpTool {
	out := []mcpTool{}
	for _, t := range mcpTools {
		if cl.missing(t.scope) == "" {
			out = append(out, t)
		}
	}
	return out
}

func toolNamed(name string) (mcpTool, bool) {
	i := slices.IndexFunc(mcpTools, func(t mcpTool) bool { return t.Name == name })
	if i < 0 {
		return mcpTool{}, false
	}
	return mcpTools[i], true
}

// A refusal from Sode is a tool result with isError, so the assistant reads the reason. A JSON-RPC error is only
// for a call that names no tool or sends no object.
func (a *App) mcpCall(r *http.Request, cl *apiCtx, params json.RawMessage) (any, *mcpErr) {
	var p struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	}
	if err := json.Unmarshal(params, &p); err != nil {
		return nil, &mcpErr{rpcParams, "params must be {name, arguments}"}
	}
	t, ok := toolNamed(p.Name)
	if !ok {
		return nil, &mcpErr{rpcParams, "Sode has no tool " + p.Name}
	}
	if p.Arguments == nil {
		p.Arguments = map[string]any{}
	}
	code, body := t.call(a, r, p.Arguments)
	text := string(body)
	if code >= 300 {
		text = fmt.Sprintf("Sode answered %d: %s", code, body)
	}
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": code >= 300}, nil
}

// apiInner sends one /api/v1 request with the MCP request's key and address, through the same route table.
func (a *App) apiInner(outer *http.Request, method, path string, query url.Values, body any) (int, []byte) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return http.StatusBadRequest, []byte(err.Error())
		}
		rd = bytes.NewReader(b)
	}
	target := apiBase + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	r, err := http.NewRequestWithContext(outer.Context(), method, target, rd)
	if err != nil {
		return http.StatusBadRequest, []byte(err.Error())
	}
	r.RemoteAddr = outer.RemoteAddr
	r.Host = outer.Host
	for _, h := range []string{"Authorization", "X-Forwarded-For", "X-Forwarded-Proto", "X-Real-Ip"} {
		if v := outer.Header.Get(h); v != "" {
			r.Header.Set(h, v)
		}
	}
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	rec := &innerWriter{h: http.Header{}, code: http.StatusOK}
	a.apiMux().ServeHTTP(rec, r)
	return rec.code, rec.buf.Bytes()
}

type innerWriter struct {
	h    http.Header
	code int
	buf  bytes.Buffer
	sent bool
}

func (w *innerWriter) Header() http.Header { return w.h }
func (w *innerWriter) Write(b []byte) (int, error) {
	w.sent = true
	return w.buf.Write(b)
}
func (w *innerWriter) WriteHeader(code int) {
	if !w.sent {
		w.code, w.sent = code, true
	}
}

// apiMux: the /api/v1 routes alone, without the MCP route, so a tool never calls back into it.
func (a *App) apiMux() http.Handler {
	a.mcpOnce.Do(func() {
		mux := http.NewServeMux()
		for _, rt := range apiRoutes {
			if rt.Path != mcpPath {
				mux.HandleFunc(rt.Method+" "+rt.Path, a.apiWrap(rt))
			}
		}
		a.mcpMux = mux
	})
	return a.mcpMux
}

// Argument helpers. A missing or wrong-typed argument reads as empty, and the route refuses it.
func argStr(args map[string]any, k string) string {
	s, _ := args[k].(string)
	return strings.TrimSpace(s)
}

func routerQuery(args map[string]any) url.Values {
	q := url.Values{}
	if u := argStr(args, "router"); u != "" {
		q.Set("router", u)
	}
	return q
}

func obj(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

var (
	routerArg = map[string]any{"type": "string", "description": "Router UID from sode_routers. Needed when Sode has two or more routers."}
	panelArg  = map[string]any{"type": "string", "description": "Panel id (p-xxxxxxxx) or its slug"}
)

func mcpGet(path string, q func(map[string]any) url.Values) func(*App, *http.Request, map[string]any) (int, []byte) {
	return func(a *App, r *http.Request, args map[string]any) (int, []byte) {
		var qs url.Values
		if q != nil {
			qs = q(args)
		}
		return a.apiInner(r, http.MethodGet, path, qs, nil)
	}
}

// panelID: slugs read on GET only (panelIDOf), so a write first turns a slug into the id.
func (a *App) panelID(r *http.Request, ref string) (string, int, []byte) {
	if validPanelID(ref) {
		return ref, 0, nil
	}
	code, body := a.apiInner(r, http.MethodGet, "/panels/"+url.PathEscape(ref), nil, nil)
	if code != http.StatusOK {
		return "", code, body
	}
	var p struct {
		ID string `json:"id"`
	}
	json.Unmarshal(body, &p)
	return p.ID, 0, nil
}

var mcpTools = []mcpTool{
	{
		Name: "sode_status", scope: config.ScopeStatus,
		Description: "Sode's state and the link state of each router.",
		InputSchema: obj(map[string]any{}),
		call:        mcpGet("/status", nil),
	},
	{
		Name: "sode_routers", scope: "",
		Description: "The routers Sode controls, each with its UID, prefix and title.",
		InputSchema: obj(map[string]any{}),
		call:        mcpGet("/routers", nil),
	},
	{
		Name: "sode_names", scope: config.ScopeNames,
		Description: "Source and destination names of one router, with their numbers (from 0). Use them to find items such as cameras or monitors by name.",
		InputSchema: obj(map[string]any{"router": routerArg}),
		call:        mcpGet("/names", routerQuery),
	},
	{
		Name: "sode_tally", scope: config.ScopeTally,
		Description: "What each destination of one router is routed from now, per level, and the router's levels.",
		InputSchema: obj(map[string]any{"router": routerArg}),
		call:        mcpGet("/tally", routerQuery),
	},
	{
		Name: "sode_presets", scope: config.ScopePresets,
		Description: "The presets this key can see.",
		InputSchema: obj(map[string]any{}),
		call:        mcpGet("/presets", nil),
	},
	{
		Name: "sode_history", scope: config.ScopeHistory,
		Description: "Recent History entries (takes, Protects and changes seen on the router), newest first.",
		InputSchema: obj(map[string]any{"limit": map[string]any{"type": "integer", "minimum": 1, "maximum": 200}}),
		call: mcpGet("/history", func(args map[string]any) url.Values {
			q := url.Values{}
			if n, ok := args["limit"].(float64); ok {
				q.Set("limit", fmt.Sprint(int(n)))
			}
			return q
		}),
	},
	{
		Name: "sode_list_panels", scope: config.ScopePanels,
		Description: "The panels this key's user owns or can use.",
		InputSchema: obj(map[string]any{}),
		call:        mcpGet("/panels", nil),
	},
	{
		Name: "sode_get_panel", scope: config.ScopePanels,
		Description: "One panel in full: its pages and cells, settings, mode and slug.",
		InputSchema: obj(map[string]any{"panel": panelArg}, "panel"),
		call: func(a *App, r *http.Request, args map[string]any) (int, []byte) {
			return a.apiInner(r, http.MethodGet, "/panels/"+url.PathEscape(argStr(args, "panel")), nil, nil)
		},
	},
	{
		Name: "sode_create_panel", scope: config.ScopePanelsManage,
		Description: "Make a panel owned by this key's user. Send the body of POST /api/v1/panels. " +
			`Its fields: {"name", "slug", "acts": "session"|"api"|"both"|"public", "rows", "cols", "settings": {"mode": "instant"|"take"}, "pages"}. ` +
			`Each page: {"name", "cells": [{"r", "c", "kind": "source"|"destination"|"preset", "n", "router"}]}. ` +
			`Cell rows (r) and columns (c) start at 1. ` +
			`settings.mode "instant" routes on one press with no confirmation; "take" needs a Take press. ` +
			`acts "public" opens for anyone with the link and no sign-in. GET /api/v1/openapi.yaml has the full shape.`,
		InputSchema: obj(map[string]any{"panel": map[string]any{"type": "object", "description": "The panel body"}}, "panel"),
		call: func(a *App, r *http.Request, args map[string]any) (int, []byte) {
			return a.apiInner(r, http.MethodPost, "/panels", nil, args["panel"])
		},
	},
	{
		Name: "sode_update_panel", scope: config.ScopePanelsManage,
		Description: "Replace a panel with the PUT /api/v1/panels/{id} body. Read it with sode_get_panel first and send it back changed.",
		InputSchema: obj(map[string]any{"panel": panelArg, "body": map[string]any{"type": "object"}}, "panel", "body"),
		call: func(a *App, r *http.Request, args map[string]any) (int, []byte) {
			id, code, body := a.panelID(r, argStr(args, "panel"))
			if id == "" {
				return code, body
			}
			return a.apiInner(r, http.MethodPut, "/panels/"+id, nil, args["body"])
		},
	},
	{
		Name: "sode_panel_link", scope: config.ScopePanels,
		Description: "The address of a panel to give to a person. Pass base, the address that phones and tablets use to reach Sode, when Sode is opened here as localhost.",
		InputSchema: obj(map[string]any{"panel": panelArg, "base": map[string]any{"type": "string", "description": "For example https://sode.studio.lan"}}, "panel"),
		call: func(a *App, r *http.Request, args map[string]any) (int, []byte) {
			code, body := a.apiInner(r, http.MethodGet, "/panels/"+url.PathEscape(argStr(args, "panel")), nil, nil)
			if code != http.StatusOK {
				return code, body
			}
			var p struct {
				ID, Slug, Acts string
			}
			json.Unmarshal(body, &p)
			short := p.Slug
			if short == "" {
				short = p.ID
			}
			base := strings.TrimRight(argStr(args, "base"), "/")
			if base == "" {
				base = outerBase(r)
			}
			out, _ := json.Marshal(map[string]string{"link": base + "/panels/" + short, "acts": p.Acts})
			return http.StatusOK, out
		},
	},
	{
		Name: "sode_take", scope: config.ScopeTake,
		Description: "Route sources to destinations now, on the live router. Only when the user asks for this route. " +
			`The body is the POST /api/v1/takes body: {"routes": [{"src": {"router", "n"}, "dst": {"router", "n"}, "levels": [1]}]}.`,
		InputSchema: obj(map[string]any{"take": map[string]any{"type": "object"}}, "take"),
		call: func(a *App, r *http.Request, args map[string]any) (int, []byte) {
			return a.apiInner(r, http.MethodPost, "/takes", nil, args["take"])
		},
	},
}

// outerBase: the address the MCP request came to. Behind the user's proxy, its forwarded scheme counts.
func outerBase(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

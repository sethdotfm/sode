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
)

// The MCP endpoint (ADR 0016): Model Context Protocol over Streamable HTTP, JSON answers only, no server stream.
// Only an assistant key can use it. A tool sends one or more calls to /api/v1 routes with the same key, so each
// route's scope, Rights and rate checks apply unchanged. A tool filters, joins and cuts only what those routes
// answered. The tool list follows the key's scopes only to keep the assistant from offering what Sode would refuse.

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
	Title       string         `json:"title"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
	Annotations mcpHints       `json:"annotations"`
	scope       string         // as apiRoute.Scope: "" or one or more, separated by spaces
	call        func(x *mcpRun, args map[string]any) (any, error)
}

// mcpHints: the client's defaults are the unsafe ones (destructive, open world), so every hint is always sent.
type mcpHints struct {
	ReadOnly    bool `json:"readOnlyHint"`
	Destructive bool `json:"destructiveHint"`
	Idempotent  bool `json:"idempotentHint"`
	OpenWorld   bool `json:"openWorldHint"`
}

var mcpReads = mcpHints{ReadOnly: true, Idempotent: true}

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
	`with only the scopes that user gave you. sode_whoami says what this key can do. ` +
	`Find items by name with sode_names; never guess a number. Send the name in panels and takes, and Sode checks it. ` +
	`"router" is a router UID from sode_routers, never a title. "n" is the router number and starts at 0. ` +
	`"shown" is the number that people see. Use it when you talk to the user, and never send it as n. ` +
	`For levels, send "level", never "label". ` +
	`When a name fits two or more items, ask the user which one. ` +
	`When an answer has "more", it is not complete: narrow the search as its note says. ` +
	`To see what feeds a destination or where a source goes, use sode_tally. ` +
	`Tell the user what you will change before you change a panel that already exists. ` +
	`sode_take, sode_take_preset and sode_undo change live video. ` + mcpAskFirst +
	`You can never set or free Protects, delete a panel or change settings. A person does that in Sode.`

// mcpAskFirst is in the instructions and in each live tool, since an AI app can show the assistant only one of them.
// It is guidance: Sode cannot know if the assistant asked (ADR 0016, second addendum).
const mcpAskFirst = `Ask first: before you call it, tell the user exactly what will change. ` +
	`Say the source, the destination, the levels and what is on the destination now (sode_tally). ` +
	`Then wait for the yes of the user. A request to take is not yet that yes. ` +
	`If the user told you that you need not ask, go on. `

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
	x := &mcpRun{a: a, r: r, cl: cl, tool: t}
	out, err := x.run(p.Arguments)
	text, isErr := mcpText(t, out, err)
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": isErr}, nil
}

// mcpRun is one tools/call. It reads the router list and each name list one time.
type mcpRun struct {
	a       *App
	r       *http.Request
	cl      *apiCtx
	tool    mcpTool
	routers []apiRouter
	names   map[string]*mcpNames
	tallies map[string]*tallyBy // by router UID
	links   map[string]string   // link state by router UID
	lines   []apiTieLine        // nil until tieLines reads them
}

func (x *mcpRun) run(args map[string]any) (any, error) {
	if missing := x.cl.missing(x.tool.scope); missing != "" {
		// The row that apiWrap writes for a route.
		x.a.apiEvent(x.cl.Actor, "refused", "refused", http.MethodPost+" "+mcpPath+" "+x.tool.Name, fmt.Errorf("this key lacks the %q scope", missing))
		return nil, x.scopeRefusal(strings.Fields(x.tool.scope)...)
	}
	if err := checkArgs(x.tool.InputSchema, args); err != nil {
		return nil, err
	}
	return x.tool.call(x, args)
}

// send gives the body of a 2xx answer, else the refusal in the words of the tools.
func (x *mcpRun) send(method, path string, query url.Values, body any) ([]byte, error) {
	rec := x.a.apiInner(x.r, method, path, query, body)
	if rec.code >= 300 {
		return nil, x.refusalOf(rec)
	}
	return rec.buf.Bytes(), nil
}

func (x *mcpRun) get(path string, query url.Values, into any) error {
	b, err := x.send(http.MethodGet, path, query, nil)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, into)
}

// apiInner sends one /api/v1 request with the MCP request's key and address, through the same route table.
func (a *App) apiInner(outer *http.Request, method, path string, query url.Values, body any) *innerWriter {
	rd := io.Reader(http.NoBody) // a handler reads the body also when there is none
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return innerFail(err)
		}
		rd = bytes.NewReader(b)
	}
	target := apiBase + path
	if len(query) > 0 {
		target += "?" + query.Encode()
	}
	r, err := http.NewRequestWithContext(outer.Context(), method, target, rd)
	if err != nil {
		return innerFail(err)
	}
	r.RemoteAddr = outer.RemoteAddr
	r.Host = outer.Host
	for _, h := range []string{"Authorization", "X-Forwarded-For", "X-Forwarded-Proto", "X-Real-Ip", "User-Agent"} {
		if v := outer.Header.Get(h); v != "" {
			r.Header.Set(h, v)
		}
	}
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	rec := &innerWriter{h: http.Header{}, code: http.StatusOK}
	a.apiMux().ServeHTTP(rec, r)
	return rec
}

func innerFail(err error) *innerWriter {
	w := &innerWriter{h: http.Header{}}
	apiFail(w, http.StatusBadRequest, "bad_request", err.Error())
	return w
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

func obj(props map[string]any, required ...string) map[string]any {
	s := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func strArg(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

func intArg(low, high int, desc string) map[string]any {
	m := map[string]any{"type": "integer", "minimum": low, "description": desc}
	if high > 0 {
		m["maximum"] = high
	}
	return m
}

// limitArg names its default in the schema only: limitOf reads it from there.
func limitArg(high, def int) map[string]any {
	m := intArg(1, high, "Most rows in a list")
	m["default"] = def
	return m
}

func arrArg(items map[string]any, desc string) map[string]any {
	return map[string]any{"type": "array", "items": items, "description": desc}
}

var (
	routerArg = strArg("Router UID from sode_routers. Leave it out to search every router.")
	panelArg  = strArg("Panel id (p-xxxxxxxx) or its slug, from sode_list_panels")
)

// mcpTools in the order that tools/list gives.
var mcpTools = slices.Concat(mcpBasicTools, mcpNameTools, mcpTallyTools, mcpHistoryTools, mcpPanelTools, mcpTakeTools, mcpPresetTakeTools, mcpUndoTools)

// outerBase: the address the MCP request came to. Behind the user's proxy, its forwarded scheme counts.
func outerBase(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

package app

import (
	"encoding/json"
	"strings"
	"testing"
)

func mcpSend(t *testing.T, a *App, key, method string, params any) map[string]any {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params})
	rec := apiSend(a, "POST", mcpPath, key, string(b))
	if rec.Code != 200 {
		t.Fatalf("%s: %d %s", method, rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out["error"] != nil {
		t.Fatalf("%s: %v", method, out["error"])
	}
	return out["result"].(map[string]any)
}

func toolText(t *testing.T, res map[string]any) (string, bool) {
	t.Helper()
	c := res["content"].([]any)[0].(map[string]any)
	return c["text"].(string), res["isError"] == true
}

// mcpTry gives the decoded answer of one tool call, and the refusal code ("" for none).
func mcpTry(t *testing.T, a *App, key, tool string, args map[string]any) (map[string]any, string) {
	t.Helper()
	text, isErr := toolText(t, mcpSend(t, a, key, "tools/call", map[string]any{"name": tool, "arguments": args}))
	if len(text) > mcpAnswerMax {
		t.Fatalf("%s: answer of %d bytes", tool, len(text))
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(text), &m); err != nil {
		t.Fatalf("%s: %v: %s", tool, err, text)
	}
	code := ""
	if isErr {
		code, _ = m["error"].(string)
	}
	return m, code
}

func mcpDo(t *testing.T, a *App, key, tool string, args map[string]any) map[string]any {
	t.Helper()
	m, code := mcpTry(t, a, key, tool, args)
	if code != "" {
		t.Fatalf("%s %v: %v", tool, args, m)
	}
	return m
}

func mcpRefused(t *testing.T, a *App, key, tool, want string, args map[string]any) map[string]any {
	t.Helper()
	m, code := mcpTry(t, a, key, tool, args)
	if code != want {
		t.Fatalf("%s %v: got %q %v, want %s", tool, args, code, m, want)
	}
	return m
}

func TestMCPNeedsAnAssistantKey(t *testing.T) {
	a := panelsApp(t)
	if rec := apiSend(a, "POST", mcpPath, userKey(t, a, "Cy"), `{"jsonrpc":"2.0","id":1,"method":"ping"}`); rec.Code != 403 ||
		!strings.Contains(rec.Body.String(), "assistant_key_needed") {
		t.Fatalf("user key: %d %s", rec.Code, rec.Body.String())
	}
	if rec := apiSend(a, "POST", mcpPath, "", `{"jsonrpc":"2.0","id":1,"method":"ping"}`); rec.Code != 401 {
		t.Fatalf("no key: %d", rec.Code)
	}
}

func TestMCPMakesTheDirectorPanel(t *testing.T) {
	a := panelsApp(t)
	key := assistantKey(t, a, "Cy", nil)
	init := mcpSend(t, a, key, "initialize", map[string]any{"protocolVersion": "2025-03-26"})
	if init["protocolVersion"] != "2025-03-26" {
		t.Fatalf("version %v", init["protocolVersion"])
	}
	if rec := apiSend(a, "POST", mcpPath, key, `{"jsonrpc":"2.0","method":"notifications/initialized"}`); rec.Code != 202 {
		t.Fatalf("notification: %d", rec.Code)
	}
	var names []string
	for _, tl := range mcpSend(t, a, key, "tools/list", nil)["tools"].([]any) {
		names = append(names, tl.(map[string]any)["name"].(string))
	}
	if strings.Contains(strings.Join(names, ","), "sode_take") || !strings.Contains(strings.Join(names, ","), "sode_create_panel") {
		t.Fatalf("tools %v", names)
	}
	var body map[string]any
	json.Unmarshal([]byte(directorPanel), &body)
	text, isErr := toolText(t, mcpSend(t, a, key, "tools/call", map[string]any{"name": "sode_create_panel", "arguments": map[string]any{"panel": body}}))
	if isErr || !strings.Contains(text, `"slug":"director"`) || !strings.Contains(text, `"name":"CAM 1"`) {
		t.Fatalf("create: %s", text)
	}
	text, isErr = toolText(t, mcpSend(t, a, key, "tools/call", map[string]any{"name": "sode_panel_link",
		"arguments": map[string]any{"panel": "director", "base": "https://sode.studio.lan/"}}))
	if isErr || !strings.Contains(text, `"link":"https://sode.studio.lan/panels/director"`) || !strings.Contains(text, `"acts":"session"`) {
		t.Fatalf("link: %s", text)
	}
	out := mcpDo(t, a, key, "sode_update_panel", map[string]any{"panel": "director", "set": map[string]any{"name": "Director 2"}})
	if out["name"] != "Director 2" || out["slug"] != "director" {
		t.Fatalf("update: %v", out)
	}
}

func TestMCPToolCannotTakeWithoutTheScope(t *testing.T) {
	a := panelsApp(t)
	key := assistantKey(t, a, "Cy", nil)
	text, isErr := toolText(t, mcpSend(t, a, key, "tools/call", map[string]any{"name": "sode_take",
		"arguments": map[string]any{"take": map[string]any{"routes": []any{map[string]any{"src": 1, "dst": 2}}}}}))
	if !isErr || !strings.Contains(text, `"error":"scope"`) || !strings.Contains(text, "My API keys") {
		t.Fatalf("take: %s", text)
	}
}

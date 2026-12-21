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
	if isErr || !strings.Contains(text, `"link":"https://sode.studio.lan/panels/director"`) || !strings.Contains(text, `"acts":"public"`) {
		t.Fatalf("link: %s", text)
	}
	text, isErr = toolText(t, mcpSend(t, a, key, "tools/call", map[string]any{"name": "sode_update_panel",
		"arguments": map[string]any{"panel": "director", "body": map[string]any{"name": "Director 2", "slug": "director", "acts": "public", "rows": 2, "cols": 4}}}))
	if isErr || !strings.Contains(text, "Director 2") {
		t.Fatalf("update: %s", text)
	}
}

func TestMCPToolCannotTakeWithoutTheScope(t *testing.T) {
	a := panelsApp(t)
	key := assistantKey(t, a, "Cy", nil)
	text, isErr := toolText(t, mcpSend(t, a, key, "tools/call", map[string]any{"name": "sode_take",
		"arguments": map[string]any{"take": map[string]any{"routes": []any{map[string]any{"src": 1, "dst": 2}}}}}))
	if !isErr || !strings.Contains(text, "403") {
		t.Fatalf("take: %s", text)
	}
}

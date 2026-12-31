package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// browser reads pages. It has no way to send a key.
type browser interface {
	find(url string) (id string, err error)
	eval(id, js string) (string, error) // js gives a string
	version() string
}

func startBrowser(name, exe string, urls []string) (browser, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	dir, err := os.MkdirTemp("", "winkeys")
	if err != nil {
		return nil, err
	}
	debug := fmt.Sprintf("--remote-debugging-port=%d", port)
	var args []string
	if name == "firefox" {
		// remote.prefs.recommended off: else the remote agent changes the browser's own settings.
		prefs := map[string]any{
			"remote.prefs.recommended":                       false,
			"browser.aboutwelcome.enabled":                   false,
			"browser.preonboarding.enabled":                  false,
			"termsofuse.bypassNotification":                  true,
			"browser.shell.checkDefaultBrowser":              false,
			"browser.tabs.warnOnOpen":                        false,
			"datareporting.policy.dataSubmissionEnabled":     false,
			"datareporting.policy.firstRunURL":               "",
			"browser.startup.homepage_override.mstone":       "ignore",
			"browser.startup.firstrunSkipsHomepage":          true,
			"toolkit.telemetry.reportingpolicy.firstRun":     false,
			"browser.messaging-system.whatsNewPanel.enabled": false,
		}
		js := ""
		for k, v := range prefs {
			b, _ := json.Marshal(v)
			js += fmt.Sprintf("user_pref(%q, %s);\n", k, b)
		}
		if err := os.WriteFile(filepath.Join(dir, "user.js"), []byte(js), 0o644); err != nil {
			return nil, err
		}
		args = []string{"-no-remote", "-profile", dir, debug}
	} else {
		args = []string{"--user-data-dir=" + dir, debug, "--no-first-run", "--no-default-browser-check", "--start-maximized"}
	}
	cmd := exec.Command(exe, append(args, urls...)...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	end := time.Now().Add(45 * time.Second)
	for {
		var b browser
		if name == "firefox" {
			b, err = dialBiDi(addr)
		} else {
			b, err = dialDevTools(addr)
		}
		if err == nil {
			return b, nil
		}
		if time.Now().After(end) {
			return nil, fmt.Errorf("%s does not answer: %w", name, err)
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// socket sends a command and waits for its answer. Events between them do not count.
type socket struct {
	ws *websocket.Conn
	id int
}

func dial(url string) (*socket, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		return nil, err
	}
	ws.SetReadLimit(8 << 20)
	return &socket{ws: ws}, nil
}

func (s *socket) call(method string, params, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	s.id++
	if err := wsjson.Write(ctx, s.ws, map[string]any{"id": s.id, "method": method, "params": params}); err != nil {
		return err
	}
	for {
		var m struct {
			ID      int             `json:"id"`
			Result  json.RawMessage `json:"result"`
			Error   json.RawMessage `json:"error"`
			Message string          `json:"message"`
		}
		if err := wsjson.Read(ctx, s.ws, &m); err != nil {
			return err
		}
		if m.ID != s.id {
			continue
		}
		if m.Error != nil {
			return fmt.Errorf("%s: %s %s", method, m.Error, m.Message)
		}
		return json.Unmarshal(m.Result, out)
	}
}

type devTools struct {
	addr string
	tabs map[string]*socket
}

type devToolsTab struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	URL  string `json:"url"`
	WS   string `json:"webSocketDebuggerUrl"`
}

func (d *devTools) get(path string, out any) error {
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Get("http://" + d.addr + path)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}

func dialDevTools(addr string) (browser, error) {
	d := &devTools{addr: addr, tabs: map[string]*socket{}}
	if d.version() == "" {
		return nil, errors.New("no DevTools yet")
	}
	return d, nil
}

func (d *devTools) version() string {
	var v struct{ Browser string }
	d.get("/json/version", &v)
	return v.Browser
}

func (d *devTools) find(url string) (string, error) {
	var tabs []devToolsTab
	if err := d.get("/json/list", &tabs); err != nil {
		return "", err
	}
	for _, t := range tabs {
		if t.Type == "page" && sameURL(t.URL, url) {
			if d.tabs[t.ID] == nil {
				s, err := dial(t.WS)
				if err != nil {
					return "", err
				}
				d.tabs[t.ID] = s
			}
			return t.ID, nil
		}
	}
	return "", nil
}

func (d *devTools) eval(id, js string) (string, error) {
	var r struct {
		Result           struct{ Value string }
		ExceptionDetails json.RawMessage
	}
	if err := d.tabs[id].call("Runtime.evaluate", map[string]any{"expression": js, "returnByValue": true}, &r); err != nil {
		return "", err
	}
	if r.ExceptionDetails != nil {
		return "", fmt.Errorf("script: %s", r.ExceptionDetails)
	}
	return r.Result.Value, nil
}

type biDi struct {
	s   *socket
	ver string
}

func dialBiDi(addr string) (browser, error) {
	s, err := dial("ws://" + addr + "/session")
	if err != nil {
		return nil, err
	}
	var r struct {
		Capabilities struct{ BrowserName, BrowserVersion string }
	}
	if err := s.call("session.new", map[string]any{"capabilities": map[string]any{}}, &r); err != nil {
		return nil, err
	}
	return &biDi{s: s, ver: r.Capabilities.BrowserName + "/" + r.Capabilities.BrowserVersion}, nil
}

func (b *biDi) version() string { return b.ver }

func (b *biDi) find(url string) (string, error) {
	var r struct {
		Contexts []struct{ Context, URL string }
	}
	if err := b.s.call("browsingContext.getTree", map[string]any{"maxDepth": 0}, &r); err != nil {
		return "", err
	}
	for _, c := range r.Contexts {
		if sameURL(c.URL, url) {
			return c.Context, nil
		}
	}
	return "", nil
}

func (b *biDi) eval(id, js string) (string, error) {
	var r struct {
		Type             string
		Result           struct{ Value string }
		ExceptionDetails struct{ Text string }
	}
	if err := b.s.call("script.evaluate", map[string]any{"expression": js, "target": map[string]any{"context": id}, "awaitPromise": false}, &r); err != nil {
		return "", err
	}
	if r.Type == "exception" {
		return "", errors.New("script: " + r.ExceptionDetails.Text)
	}
	return r.Result.Value, nil
}

func sameURL(a, b string) bool { return strings.TrimSuffix(a, "/") == strings.TrimSuffix(b, "/") }

func presetName(n int) string { return fmt.Sprintf("Studio plan %d", n) }
func srcName(n int) string    { return fmt.Sprintf("CAM %dK", n) }
func dstName(n int) string    { return fmt.Sprintf("MON %dK", n) }

// seedPresets saves n presets for Everyone, as the page does. Sode then has no config file and no users, so each browser
// is an Administrator.
func seedPresets(url string, n int) error {
	s, err := dial("ws" + strings.TrimPrefix(url, "http") + "ws")
	if err != nil {
		return err
	}
	defer s.ws.CloseNow()
	var list []any
	for i := 1; i <= n; i++ {
		list = append(list, map[string]any{
			"id": fmt.Sprintf("key%d", i), "name": presetName(i),
			"items": []any{map[string]any{"src": map[string]any{"n": i}, "dsts": []any{map[string]any{"n": i}}, "levels": []int{1}}},
		})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, s.ws, map[string]any{"t": "presets", "id": 1, "presets": list}); err != nil {
		return err
	}
	for {
		var m struct {
			T       string
			Presets []json.RawMessage
			Error   string
		}
		if err := wsjson.Read(ctx, s.ws, &m); err != nil {
			return fmt.Errorf("saving the presets: %w", err)
		}
		if m.Error != "" {
			return errors.New("saving the presets: " + m.Error)
		}
		if m.T == "presets" && len(m.Presets) == n {
			return nil
		}
	}
}

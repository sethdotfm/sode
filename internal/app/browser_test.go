package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// Browser seam: headless Chrome driven over the DevTools protocol against the real Handler and a
// swp08sim router. How to run and add a check: docs/agents/browser-checks.md.

// chromePath returns a Chrome or Chromium binary, or "" when none is installed.
func chromePath() string {
	if p := os.Getenv("SODE_CHROME"); p != "" {
		return p
	}
	// Chrome for Testing first: it has its own bundle ID, so a leaked headless one never stands in for the
	// user's Chrome. macOS activates a running instance of the same app instead of opening a window.
	for _, p := range []string{
		"/Applications/Google Chrome for Testing.app/Contents/MacOS/Google Chrome for Testing",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	for _, n := range []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser", "chrome"} {
		if p, err := exec.LookPath(n); err == nil {
			return p
		}
	}
	return ""
}

// watchChrome kills Chrome when this test binary is gone. t.Cleanup never runs after a -timeout panic or
// a kill, and macOS has no parent-death signal. The returned func ends the watch; call it after Chrome
// has exited so a reused pid is never killed.
func watchChrome(pid int) (stop func()) {
	if goruntime.GOOS == "windows" {
		return func() {}
	}
	w := exec.Command("/bin/sh", "-c",
		`while kill -0 "$0" 2>/dev/null && kill -0 "$1" 2>/dev/null; do sleep 1; done
kill -0 "$0" 2>/dev/null && exit 0
kill -TERM "$1" 2>/dev/null; sleep 2; kill -KILL "$1" 2>/dev/null`,
		strconv.Itoa(os.Getpid()), strconv.Itoa(pid))
	if w.Start() != nil {
		return func() {}
	}
	return func() { _ = w.Process.Kill(); _ = w.Wait() }
}

type cdpReply struct {
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// tab is one page target. Console errors, uncaught exceptions and failed loads collect in
// problems, which check() turns into a test failure.
type tab struct {
	t       *testing.T
	conn    *websocket.Conn
	mu      sync.Mutex
	next    int
	pending map[int]chan cdpReply
	errs    []string
	leave   atomic.Bool // answer the page's leave warning with Leave; else it holds the next navigation
	warned  atomic.Bool // the leave warning is open
	// patience is more time for each answer and each wait. It costs nothing on a page that answers.
	patience time.Duration
	quit     func() // stops Chrome, also one that no longer answers
}

// startBrowser skips the test when no Chrome is installed.
// flags are more Chrome flags, such as mouseFlags.
func startBrowser(t *testing.T, flags ...string) *tab {
	t.Helper()
	browserTest(t)
	bin := chromePath()
	if bin == "" {
		browserSkip(t, "browser checks skipped: no Chrome or Chromium found (install one or set SODE_CHROME)")
	}
	// Chrome sometimes exits at start-up when other Chrome processes are busy, so a missing port gets a fresh
	// profile and process, up to three times.
	var port string
	var quit func()
	var ctx context.Context
	var cancel context.CancelFunc
	for try := 0; try < 3 && port == ""; try++ {
		// Chrome's helper processes can still write to the profile after the main one exits. That makes
		// t.TempDir's single RemoveAll fail with "directory not empty" on a slow runner.
		dir := settledTempDir(t)
		noPasswordServices(t, dir)
		ctx, cancel = context.WithCancel(context.Background())
		args := append([]string{"--headless=new", "--remote-debugging-port=0", "--user-data-dir=" + dir,
			"--no-first-run", "--no-default-browser-check", "--disable-gpu", "--window-size=1280,800"}, flags...)
		cmd := exec.CommandContext(ctx, bin, append(args, "about:blank")...)
		if err := cmd.Start(); err != nil {
			cancel()
			browserSkip(t, fmt.Sprintf("browser checks skipped: cannot start %s: %v", bin, err))
		}
		c := cancel
		stopWatch := watchChrome(cmd.Process.Pid)
		exited := make(chan struct{})
		go func() { _ = cmd.Wait(); close(exited) }()
		quit = func() { c(); <-exited }
		t.Cleanup(func() { quit(); stopWatch() })

		// Chrome writes the port it chose into the profile directory. A first start on a fresh CI runner can last more than 6 s. Each retry is cold again, so a try stops early only when Chrome exits.
		started := time.Now()
		for deadline := started.Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
			select {
			case <-exited:
				deadline = time.Now()
				continue
			default:
			}
			if b, err := os.ReadFile(filepath.Join(dir, "DevToolsActivePort")); err == nil {
				port = strings.SplitN(string(b), "\n", 2)[0]
				break
			}
		}
		if d := time.Since(started); d > 6*time.Second {
			t.Logf("Chrome start try %d: %v, port %q", try+1, d.Round(time.Millisecond), port)
		}
		if port == "" {
			c()
		}
	}
	if port == "" {
		t.Fatalf("%s did not report a DevTools port after 3 tries", bin)
	}
	var ws string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline) && ws == ""; time.Sleep(50 * time.Millisecond) {
		res, err := http.Get("http://127.0.0.1:" + port + "/json/list")
		if err != nil {
			continue
		}
		var list []struct{ Type, WebSocketDebuggerURL string }
		_ = json.NewDecoder(res.Body).Decode(&list)
		res.Body.Close()
		for _, x := range list {
			if x.Type == "page" {
				ws = x.WebSocketDebuggerURL
			}
		}
	}
	if ws == "" {
		t.Fatal("no page target in the browser")
	}
	conn, _, err := websocket.Dial(ctx, ws, nil)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetReadLimit(32 << 20)
	b := &tab{t: t, conn: conn, pending: map[int]chan cdpReply{}, quit: quit}
	t.Cleanup(func() { conn.CloseNow() })
	go b.read(ctx)
	// Page.bringToFront: since Chrome 157 a background tab's requestFullscreen fails "not granted", even
	// with a user gesture.
	for _, m := range []string{"Page.enable", "Runtime.enable", "Log.enable", "Page.bringToFront"} {
		b.call(m, nil)
	}
	b.call("Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": inputTrace})
	return b
}

// noPasswordServices turns off Chrome's own password services in a new profile. After a sign-in Chrome asks a Google service
// if the PIN is a known leaked password. When the service answers, its warning takes all input from the page.
func noPasswordServices(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "Default"), 0o700); err != nil {
		t.Fatal(err)
	}
	prefs := `{"credentials_enable_service":false,"profile":{"password_manager_enabled":false,"password_manager_leak_detection":false}}`
	if err := os.WriteFile(filepath.Join(dir, "Default", "Preferences"), []byte(prefs), 0o600); err != nil {
		t.Fatal(err)
	}
}

// inputTrace keeps the last real presses, keys and pointer moves that reached the page, for the message of a timeout. An
// event from a script is not one.
const inputTrace = `(() => {
	const seen = (window.__input = []);
	for (const type of ['pointerdown', 'pointerup', 'click', 'keydown', 'keyup', 'pointermove'])
		window.addEventListener(type, (e) => {
			if (!e.isTrusted) return;
			const place = e.key ?? Math.round(e.clientX) + ',' + Math.round(e.clientY);
			if (type === 'pointermove' && seen.at(-1)?.type === type) seen.pop();
			seen.push({ type, at: Math.round(performance.now()), text: type + ' ' + place + ' ' + (e.target.id || e.target.className || e.target.nodeName) });
			if (seen.length > 8) seen.shift();
		}, { capture: true, passive: true });
})()`

// pageState says what a page is doing when a wait ends with no result: whether it shows, has the focus and draws frames.
// It also gives the last input that the page got, with the age of each event.
const pageState = `new Promise((ok) => {
	const t0 = performance.now();
	const say = (frame) => ok(document.visibilityState + ', focus ' + document.hasFocus() + ', ' + frame + ', input: '
		+ ((window.__input || []).map((x) => x.text + ' ' + Math.round(t0 - x.at) + ' ms ago').join('; ') || 'none'));
	requestAnimationFrame(() => say('a frame after ' + Math.round(performance.now() - t0) + ' ms'));
	setTimeout(() => say('no frame in 2 s'), 2000);
})`

func (b *tab) read(ctx context.Context) {
	for {
		_, data, err := b.conn.Read(ctx)
		if err != nil {
			return
		}
		var m struct {
			ID     int             `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
			cdpReply
		}
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		if m.Method != "" {
			b.event(m.Method, m.Params)
			continue
		}
		b.mu.Lock()
		ch := b.pending[m.ID]
		delete(b.pending, m.ID)
		b.mu.Unlock()
		if ch != nil {
			ch <- m.cdpReply
		}
	}
}

func (b *tab) event(method string, params json.RawMessage) {
	var p struct {
		Type string `json:"type"`
		Args []struct {
			Value       any
			Description string
		} `json:"args"`
		ExceptionDetails struct {
			Text      string                       `json:"text"`
			Exception struct{ Description string } `json:"exception"`
		} `json:"exceptionDetails"`
		Entry struct{ Level, Text, URL string } `json:"entry"`
	}
	_ = json.Unmarshal(params, &p)
	var msg string
	switch method {
	case "Page.javascriptDialogOpening":
		if b.leave.Load() {
			b.warned.Store(true)
			// One lost reply would hold the page, and each call after it, for good.
			go func() {
				for try := 0; try < 60 && b.warned.Load(); try++ {
					b.post("Page.handleJavaScriptDialog", map[string]any{"accept": true})
					time.Sleep(500 * time.Millisecond)
				}
			}()
		}
		return
	case "Page.javascriptDialogClosed":
		b.warned.Store(false)
		return
	case "Runtime.exceptionThrown":
		msg = "exception: " + p.ExceptionDetails.Text + " " + p.ExceptionDetails.Exception.Description
	case "Runtime.consoleAPICalled":
		if p.Type != "error" {
			return
		}
		var parts []string
		for _, a := range p.Args {
			parts = append(parts, fmt.Sprint(a.Value, a.Description))
		}
		msg = "console.error: " + strings.Join(parts, " ")
	case "Log.entryAdded":
		// Chrome says this when a test that never pressed leaves staged routes. A person always pressed.
		if p.Entry.Level != "error" || strings.HasPrefix(p.Entry.Text, "Blocked attempt to show a 'beforeunload'") {
			return
		}
		msg = "log: " + p.Entry.Text + " " + p.Entry.URL
	default:
		return
	}
	b.mu.Lock()
	b.errs = append(b.errs, msg)
	b.mu.Unlock()
}

func (b *tab) call(method string, params any) json.RawMessage {
	b.t.Helper()
	r, err := b.send(method, params)
	if err != "" {
		b.t.Fatalf("%s: %s", method, err)
	}
	return r
}

// send reports a CDP error as a string instead of failing the test.
func (b *tab) send(method string, params any) (json.RawMessage, string) {
	b.t.Helper()
	b.mu.Lock()
	b.next++
	id := b.next
	ch := make(chan cdpReply, 1)
	b.pending[id] = ch
	b.mu.Unlock()
	data, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second+b.patience)
	defer cancel()
	if err := b.conn.Write(ctx, websocket.MessageText, data); err != nil {
		b.t.Fatalf("%s: %v", method, err)
	}
	select {
	case r := <-ch:
		if r.Error != nil {
			return nil, r.Error.Message
		}
		return r.Result, ""
	case <-ctx.Done():
		b.t.Fatalf("%s: no answer", method)
	}
	return nil, ""
}

// post sends a command and drops its answer, so it is safe outside the test's goroutine, where Fatalf is not.
func (b *tab) post(method string, params any) {
	b.mu.Lock()
	b.next++
	id := b.next
	b.mu.Unlock()
	data, _ := json.Marshal(map[string]any{"id": id, "method": method, "params": params})
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_ = b.conn.Write(ctx, websocket.MessageText, data)
}

// The test leaves the page here, so a leave warning (staged routes, unsaved changes) gets Leave.
func (b *tab) open(url string) {
	b.t.Helper()
	defer b.leave.Store(b.leave.Swap(true))
	b.call("Page.navigate", map[string]any{"url": url})
}

// reload reloads the page and waits for the new document. The old document stays until the navigation starts,
// so a wait right after location.reload() can pass on it. The next step then runs on a half-parsed page.
func (b *tab) reload() {
	b.t.Helper()
	defer b.leave.Store(b.leave.Swap(true))
	b.eval(`window.sodeBeforeReload = true; location.reload(); true`)
	b.waitFor("the page reloads", `!window.sodeBeforeReload && document.readyState !== 'loading'`)
}

// eval awaits a promise and returns the JSON value of the expression.
func (b *tab) eval(expr string) any {
	b.t.Helper()
	v, err := b.evalTry(expr)
	if err != "" {
		b.t.Fatalf("eval %q: %s", expr, err)
	}
	return v
}

// padName types a user's name into the sign-in pad's name box, as a person would before the PIN. It
// replaces a remembered name, and does nothing where the box is hidden (a held Lock resumes by PIN).
func (b *tab) padName(name string) {
	b.t.Helper()
	q, _ := json.Marshal(name)
	b.eval(`(() => {
		const i = document.getElementById('lock-name');
		if (!i || i.closest('[hidden]')) return;
		i.focus();
		i.value = ` + string(q) + `;
		i.dispatchEvent(new Event('input', { bubbles: true }));
		i.blur();
	})()`)
}

// pageImport finds import('./core.js') in a check. The page's modules have versioned addresses (static.go), so the
// plain address would load a second copy with its own state.
var pageImport = regexp.MustCompile(`import\(['"]\.?/([\w-]+\.js)['"]\)`)

// evalTry reports a page exception or a CDP error as a string instead of failing the test. Page.navigate answers
// before the old document goes, so an evaluate right after it can get "Inspected target navigated or closed".
func (b *tab) evalTry(expr string) (any, string) {
	b.t.Helper()
	expr = pageImport.ReplaceAllString(expr, `import(new URL('$1', document.querySelector('script[type=module]').src).href)`)
	raw, err := b.send("Runtime.evaluate", map[string]any{"expression": expr, "returnByValue": true, "awaitPromise": true})
	if err != "" {
		return nil, err
	}
	var r struct {
		Result           struct{ Value any }
		ExceptionDetails *struct {
			Text      string
			Exception struct{ Description string }
		}
	}
	_ = json.Unmarshal(raw, &r)
	if r.ExceptionDetails != nil {
		// Text is only "Uncaught"; the description carries the message and the stack.
		if d := r.ExceptionDetails.Exception.Description; d != "" {
			return nil, r.ExceptionDetails.Text + " " + d
		}
		return nil, r.ExceptionDetails.Text
	}
	return r.Result.Value, ""
}

// waitFor polls a JS expression until it is truthy. A miss fails the test and names the check and any page errors.
func (b *tab) waitFor(what, expr string) {
	b.t.Helper()
	var last string
	for deadline := time.Now().Add(15*time.Second + b.patience); time.Now().Before(deadline); time.Sleep(50 * time.Millisecond) {
		// A poll that lands mid-navigation throws or gets a CDP error; keep polling.
		v, exc := b.evalTry(expr)
		if exc != "" {
			last = exc
			continue
		}
		if truthy(v) {
			return
		}
	}
	state, exc := b.evalTry(pageState)
	b.shot("timeout")
	b.t.Fatalf("timed out waiting for %s (%s); last exception %q; page errors: %v; page: %v%s", what, expr, last, b.problems(), state, exc)
}

// truthy is JavaScript's truthiness for a value that Runtime.evaluate returned by value. NaN and undefined
// arrive as nil.
func truthy(v any) bool {
	return v != nil && v != false && v != "" && v != 0.0
}

// waitSaved waits for the panel editor's state slot to read Saved. Use it after a save, and to assert
// nothing is unsaved. Not the Save button's disabled state: docs/agents/browser-checks.md.
func (b *tab) waitSaved(what string) {
	b.t.Helper()
	b.waitFor(what, `document.getElementById('ed-state').textContent === 'Saved'`)
}

func (b *tab) problems() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.errs...)
}

func (b *tab) check() {
	b.t.Helper()
	for _, e := range b.problems() {
		b.t.Errorf("page error: %s", e)
	}
}

// shot saves a PNG into SODE_BROWSER_SHOTS when that directory is set.
func (b *tab) shot(name string) {
	dir := os.Getenv("SODE_BROWSER_SHOTS")
	if dir == "" {
		return
	}
	var r struct{ Data []byte }
	_ = json.Unmarshal(b.call("Page.captureScreenshot", map[string]any{"format": "png"}), &r)
	_ = os.MkdirAll(dir, 0o755)
	_ = os.WriteFile(filepath.Join(dir, strings.ReplaceAll(b.t.Name(), "/", "_")+"-"+name+".png"), r.Data, 0o644)
}

// metrics reads CDP Performance.getMetrics by name (call Performance.enable first). Durations are in seconds.
func (b *tab) metrics() map[string]float64 {
	var r struct {
		Metrics []struct {
			Name  string
			Value float64
		}
	}
	_ = json.Unmarshal(b.call("Performance.getMetrics", nil), &r)
	m := map[string]float64{}
	for _, x := range r.Metrics {
		m[x.Name] = x.Value
	}
	return m
}

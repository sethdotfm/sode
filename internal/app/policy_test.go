package app

import (
	"context"
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/sethdotfm/sode/internal/config"
)

// The table is the dispatch: every rule has a handler.
func TestPolicyCoversEveryMessage(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no internal/app/*.go files: %v", err)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sw, ok := n.(*ast.SwitchStmt); ok {
				if sel, ok := sw.Tag.(*ast.SelectorExpr); ok && sel.Sel.Name == "T" {
					t.Errorf("%s switches on the message type; add a rule to policy instead", file)
				}
			}
			return true
		})
	}
	if len(policy) == 0 {
		t.Fatal("empty policy table")
	}
	for m, r := range policy {
		if r.handle == nil {
			t.Errorf("policy lists %q without a handler", m)
		}
		switch r.role {
		case roleAnyone, config.RoleStandard, config.RoleTrusted, config.RoleAdministrator:
		default:
			t.Errorf("policy rule %q names no Role (%q)", m, r.role)
		}
	}
	webMsgTypes(t, func(name string) {
		if _, ok := policy[name]; !ok && webNotMessage[name] == "" {
			t.Errorf("web sends t: %q, which is no policy rule; add a rule or allowlist it", name)
		}
	})
	seen := map[string]bool{}
	webMsgTypes(t, func(name string) { seen[name] = true })
	for m := range policy {
		if !seen[m] && noPageSends[m] == "" {
			t.Errorf("policy rule %q is sent by no web/*.js file", m)
		}
	}
}

// Rules no page sends any more, with why the rule stays.
var noPageSends = map[string]string{}

// Literals that look like a message type in web/*.js but never reach the socket.
var webNotMessage = map[string]string{
	"save": "exportfmt.js size probe, never sent",
}

// webMsgTypes calls fn for each t: '<name>' literal in web/*.js. The messages are built in
// several files (globalsave.js, lock.js, plans.js too), not only inside wsSend.
func webMsgTypes(t *testing.T, fn func(name string)) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(repoRoot(), "web", "*.js"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no web/*.js files: %v", err)
	}
	re := regexp.MustCompile(`\bt: '([A-Za-z]+)'`)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			fn(m[1])
		}
	}
}

// Refusals are answered the same way everywhere: the lock state or the PIN
// prompt, and a failed result for a message that has one. An unlisted type
// is ignored.
func TestRefusalReplies(t *testing.T) {
	a := userApp(t, true)
	srv := httptest.NewServer(a.Handler(fstest.MapFS{}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	ws.SetReadLimit(1 << 24)
	send := func(m map[string]any) {
		b, _ := json.Marshal(m)
		if err := ws.Write(ctx, websocket.MessageText, b); err != nil {
			t.Fatal(err)
		}
	}
	until := func(typ string) map[string]any {
		for {
			_, b, err := ws.Read(ctx)
			if err != nil {
				t.Fatalf("waiting for %s: %v", typ, err)
			}
			var m map[string]any
			json.Unmarshal(b, &m)
			if m["t"] == typ {
				return m
			}
		}
	}
	send(map[string]any{"t": "hi", "page": "main"})
	until("lockState")

	send(map[string]any{"t": "nonsense"}) // dropped, never dispatched
	send(map[string]any{"t": "take", "items": []map[string]any{{"id": 7, "src": 1, "dst": 1, "levels": []int{1}}}})
	if m := until("takeResult"); m["ok"] == true || m["id"] != float64(7) || m["err"] == "" {
		t.Fatalf("refused batch: %v", m)
	}
	// A Guest under the page lock: refused with the lock state, and no PIN prompt.
	send(map[string]any{"t": "presets", "id": 3})
	if m := until("presetsResult"); m["ok"] == true || m["id"] != float64(3) {
		t.Fatalf("refused presets: %v", m)
	}
	until("lockState")
	send(map[string]any{"t": "settingsSave", "id": 5, "fields": map[string]any{}})
	if m := until("settingsSaveResult"); m["ok"] == true || m["id"] != float64(5) {
		t.Fatalf("refused settingsSave: %v", m)
	}
}

func TestClearHistoryNeedsBoth(t *testing.T) {
	a := userApp(t, true)
	c := &client{ip: "10.0.0.1"}
	r := policy["clearHistory"]
	if err := a.admit(c, r); !errors.Is(err, errPageLocked) {
		t.Fatalf("nothing unlocked: %v", err)
	}
	if err := a.UserUnlock(c, "1234"); err != nil {
		t.Fatal(err)
	}
	if err := a.admit(c, r); !isRoleErr(err) {
		t.Fatalf("user only: %v", err)
	}
	if err := a.UserUnlock(c, "2468"); err != nil {
		t.Fatal(err)
	}
	if err := a.admit(c, r); err != nil {
		t.Fatalf("both: %v", err)
	}
}

// docs/agents/users-locks.md lists the messages of each Role. Each one that it names has that Role in the table.
func TestPolicyRolesMatchTheDoc(t *testing.T) {
	b, err := os.ReadFile("../../docs/agents/users-locks.md")
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for head, role := range map[string]string{"  - `roleAnyone`:": roleAnyone, "  - Standard user, ": config.RoleStandard, "  - Trusted user: ": config.RoleTrusted, "  - Administrator: ": config.RoleAdministrator} {
		_, line, ok := strings.Cut(string(b), "\n"+head)
		if !ok {
			t.Errorf("no line %q", head)
			continue
		}
		line, _, _ = strings.Cut(line, "\n")
		for i, name := range strings.Split(line, "`") {
			if r, ok := policy[name]; ok && i%2 == 1 {
				seen++
				if r.role != role {
					t.Errorf("the doc lists %s under %q, the table has %q", name, role, r.role)
				}
			}
		}
	}
	if seen < 20 {
		t.Errorf("only %d messages found in the doc", seen)
	}
}

package app

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A read of the Save button's disabled state, by id or by selector. Why it is banned:
// docs/agents/browser-checks.md.
var saveDisabledWait = regexp.MustCompile(
	`(?:getElementById\(\s*['"]ed-save['"]\s*\)|querySelector\(\s*['"]#ed-save['"]\s*\))\s*\??\.disabled`)

type waitForCall struct {
	line int
	text string
}

// waitsOnSaveDisabled reports whether a waitFor call reads the disabled state. A single `!` is waiting
// for enabled before a click and passes; `!!` is a disabled wait.
func waitsOnSaveDisabled(call string) bool {
	for _, loc := range saveDisabledWait.FindAllStringIndex(call, -1) {
		before := strings.TrimSuffix(call[:loc[0]], "document.")
		if strings.HasSuffix(before, "!") && !strings.HasSuffix(before, "!!") {
			continue
		}
		return true
	}
	return false
}

// waitForCalls returns each `.waitFor(` call up to its closing paren. It ignores parens inside quotes.
func waitForCalls(src string) []waitForCall {
	var out []waitForCall
	for from := 0; ; {
		i := strings.Index(src[from:], ".waitFor(")
		if i < 0 {
			return out
		}
		start := from + i
		depth, quote := 0, byte(0)
		end := len(src)
	scan:
		for k := start + len(".waitFor"); k < len(src); k++ {
			c := src[k]
			switch {
			case quote != 0:
				if c == '\\' && quote != '`' {
					k++
				} else if c == quote {
					quote = 0
				}
			case c == '"' || c == '`' || c == '\'':
				quote = c
			case c == '(':
				depth++
			case c == ')':
				depth--
				if depth == 0 {
					end = k + 1
					break scan
				}
			}
		}
		out = append(out, waitForCall{strings.Count(src[:start], "\n") + 1, src[start:end]})
		from = end
	}
}

func TestBrowserChecksWaitForSaved(t *testing.T) {
	files, err := filepath.Glob("*browser*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no browser check files found: %v", err)
	}
	for _, f := range files {
		if f == "browserwaits_test.go" {
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range waitForCalls(string(raw)) {
			if waitsOnSaveDisabled(c.text) {
				t.Errorf("%s:%d waits on the Save button's disabled state, which is true before the save reply arrives; use b.waitSaved(what) (browser_test.go)", f, c.line)
			}
		}
	}
}

func TestSaveDisabledWaitPattern(t *testing.T) {
	for call, want := range map[string]bool{
		"b.waitFor(\"x\", `document.getElementById('ed-save').disabled`)":                 true,
		"b.waitFor(\"x\", `document.getElementById(\"ed-save\").disabled`)":               true,
		"b.waitFor(\"x\", `document.querySelector('#ed-save').disabled`)":                 true,
		"b.waitFor(\"x\", `document.querySelector(\"#ed-save\").disabled`)":               true,
		"b.waitFor(\"x\", `a && document.getElementById('ed-save').disabled && b`)":       true,
		"b.waitFor(\"x\", `!!document.getElementById('ed-save').disabled`)":               true,
		"b.waitFor(\"x\", `!!document.querySelector('#ed-save').disabled`)":               true,
		"b.waitFor(\"x\",\n\t`a &&\n\tdocument.getElementById('ed-save').disabled`)":      true,
		"b.waitFor(\n\t\"x\",\n\t`document.getElementById('ed-save').disabled`,\n)":       true,
		"b.waitFor(\"x\", `!document.getElementById('ed-save').disabled`)":                false,
		"b.waitFor(\"x\", `!document.querySelector('#ed-save').disabled`)":                false,
		"b.waitFor(\"x\", `document.getElementById('ed-state').textContent === 'Saved'`)": false,
	} {
		calls := waitForCalls(call)
		if len(calls) != 1 {
			t.Fatalf("%q: found %d waitFor calls", call, len(calls))
		}
		if got := waitsOnSaveDisabled(calls[0].text); got != want {
			t.Errorf("%q: got %v, want %v", call, got, want)
		}
	}
}

// A JSON number from Runtime.evaluate is a float64, so a count of 0 must not end a wait.
func TestWaitForTruthy(t *testing.T) {
	for _, c := range []struct {
		v    any
		want bool
	}{
		{nil, false}, {false, false}, {"", false}, {0.0, false},
		{true, true}, {"0", true}, {1.0, true}, {-1.0, true}, {0.5, true},
		{map[string]any{}, true}, {[]any{}, true},
	} {
		if got := truthy(c.v); got != c.want {
			t.Errorf("truthy(%#v) = %v, want %v", c.v, got, c.want)
		}
	}
}

// emptyWaitAllow names waitFor calls ("file:first line of the call") that can pass on a missing element,
// with the reason. Each one must have a positive wait directly before it.
var emptyWaitAllow = map[string]string{}

// A wait that passes when its element is missing proves nothing. An `.every(` over a list from
// querySelectorAll is true for an empty list, `!a?.b` is true when a is missing, and so is `a?.b !== x`.
func TestBrowserChecksWaitOnPresentElements(t *testing.T) {
	files, err := filepath.Glob("*browser*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no browser check files found: %v", err)
	}
	used := map[string]bool{}
	for _, f := range files {
		if f == "browserwaits_test.go" {
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range waitForCalls(string(raw)) {
			key := fmt.Sprintf("%s:%d", f, c.line)
			found := append(unguardedEvery(c.text), missingPasses(c.text)...)
			if len(found) == 0 {
				continue
			}
			if _, ok := emptyWaitAllow[key]; ok {
				used[key] = true
				continue
			}
			for _, s := range found {
				t.Errorf("%s passes when its element is missing: %s (guard it with a length or a positive check, docs/agents/browser-checks.md)", key, s)
			}
		}
	}
	for k := range emptyWaitAllow {
		if !used[k] {
			t.Errorf("emptyWaitAllow has %s, which finds no such wait; remove it", k)
		}
	}
}

// operandStart walks back from i over a member chain (names, dots, `?.` and bracketed groups) and
// returns where the chain starts.
func operandStart(s string, i int) int {
	for i > 0 {
		c := s[i-1]
		switch {
		case c == ')' || c == ']':
			open := byte('(')
			if c == ']' {
				open = '['
			}
			depth := 0
			k := i - 1
			for ; k >= 0; k-- {
				if s[k] == c {
					depth++
				} else if s[k] == open {
					depth--
					if depth == 0 {
						break
					}
				}
			}
			if k < 0 {
				return i
			}
			i = k
		case c == '.' || c == '?' || c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9':
			i--
		default:
			return i
		}
	}
	return i
}

// operandEnd walks forward from i over a member chain and returns where it ends.
func operandEnd(s string, i int) int {
	for i < len(s) {
		c := s[i]
		switch {
		case c == '(' || c == '[':
			close := byte(')')
			if c == '[' {
				close = ']'
			}
			depth := 0
			k := i
			for ; k < len(s); k++ {
				if s[k] == c {
					depth++
				} else if s[k] == close {
					depth--
					if depth == 0 {
						break
					}
				}
			}
			if k >= len(s) {
				return i
			}
			i = k + 1
		case c == '.' || c == '?' && i+1 < len(s) && s[i+1] == '.' || c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9':
			i++
		default:
			return i
		}
	}
	return i
}

var (
	falseGuard  = regexp.MustCompile(`^\s*\)\s*return\s+(false|null)\b`)
	notNothing  = regexp.MustCompile(`^\s*!==?\s*(undefined|null)\b`)
	notEqual    = regexp.MustCompile(`^\s*!==?`)
	notShown    = regexp.MustCompile(`\?\.(offsetParent|getClientRects\(\)\.length)$`)
	everyRecv   = regexp.MustCompile(`^[A-Za-z_$][\w$]*$`)
	spreadQuery = regexp.MustCompile(`^\[\s*\.\.\.[^,]*querySelectorAll\(`)
)

// missingPasses lists each optional chain in a waitFor call that is true when its element is missing.
// These are `!a?.b`, and `a?.b !== x` where x is not undefined or null. `if (!a?.b) return false` is a guard.
// `!a?.offsetParent` and `!a?.getClientRects().length` wait for a closed or removed element, so a
// missing one is what they wait for.
func missingPasses(call string) []string {
	var out []string
	seen := map[int]bool{}
	for from := 0; ; {
		i := strings.Index(call[from:], "?.")
		if i < 0 {
			return out
		}
		i += from
		from = i + 2
		start, end := operandStart(call, i), operandEnd(call, i)
		if seen[start] {
			continue
		}
		seen[start] = true
		chain := call[start:end]
		rest := call[end:]
		if start > 0 && call[start-1] == '!' && (start < 2 || call[start-2] != '!') && !falseGuard.MatchString(rest) && !notShown.MatchString(chain) {
			out = append(out, "!"+chain)
		}
		if notEqual.MatchString(rest) && !notNothing.MatchString(rest) {
			out = append(out, chain+" !==")
		}
	}
}

// unguardedEvery lists each `.every(` in a waitFor call over a list from querySelectorAll with no guard.
// A guard is a length test of the list, or a `.some(` on it.
func unguardedEvery(call string) []string {
	var out []string
	for from := 0; ; {
		i := strings.Index(call[from:], ".every(")
		if i < 0 {
			return out
		}
		i += from
		from = i + len(".every(")
		recv := call[operandStart(call, i):i]
		switch {
		case spreadQuery.MatchString(recv):
			// An anonymous list: the same query with a length test elsewhere in the call guards it.
			q := recv[strings.Index(recv, "querySelectorAll("):]
			q = q[:operandEnd(q, len("querySelectorAll"))]
			if !regexp.MustCompile(regexp.QuoteMeta(q) + `\]?\.length\s*(>|===?\s*[1-9])`).MatchString(call) {
				out = append(out, recv+".every(")
			}
		case everyRecv.MatchString(recv):
			def := regexp.MustCompile(`\b` + regexp.QuoteMeta(recv) + `\s*=\s*`).FindStringIndex(call)
			if def == nil || !spreadQuery.MatchString(call[def[1]:]) {
				continue
			}
			guard := regexp.MustCompile(`\b` + regexp.QuoteMeta(recv) + `(\.length\s*(>|===?\s*[1-9])|\.some\()`)
			if !guard.MatchString(call) {
				out = append(out, recv+".every(")
			}
		}
	}
}

func TestEmptyWaitPattern(t *testing.T) {
	for expr, want := range map[string]bool{
		"[...document.querySelectorAll('.a')].every((n) => n.hidden)":                                        true,
		"document.querySelectorAll('.a').length > 0 && [...document.querySelectorAll('.a')].every((n) => n)": false,
		"document.querySelectorAll('.a').length === 0 && [...document.querySelectorAll('.a')].every(f)":      true,
		"[...m.querySelectorAll('.a')].filter(f).every(g)":                                                   true,
		"(() => { const l = [...document.querySelectorAll('.a')]; return l.every(f); })()":                   true,
		"(() => { const l = [...document.querySelectorAll('.a')]; return l.length === 2 && l.every(f); })()": false,
		"(() => { const l = [...document.querySelectorAll('.a')]; return l.some(g) && l.every(f); })()":      false,
		"['a', 'b'].every((id) => document.getElementById(id).hidden)":                                       false,
		"document.getAnimations().every((a) => a.playState !== 'running')":                                   false,
		"!document.querySelector('.a')?.hidden":                                                              true,
		"!document.querySelector('.a')?.disabled":                                                            true,
		"!sq(1, 2)?.textContent.includes('x')":                                                               true,
		"document.querySelector('.a')?.textContent !== ''":                                                   true,
		"document.querySelector('.a')?.textContent !== undefined":                                            false,
		"document.querySelector('.a')?.hidden === false":                                                     false,
		"!!document.querySelector('.a')?.textContent":                                                        false,
		"!document.querySelector('.a')?.offsetParent":                                                        false,
		"!head?.getClientRects().length":                                                                     false,
		"(() => { const d = document.getElementById('a'); if (!d?.hidden) return false; return 1; })()":      false,
	} {
		calls := waitForCalls("b.waitFor(\"x\", `" + expr + "`)")
		if len(calls) != 1 {
			t.Fatalf("%q: found %d waitFor calls", expr, len(calls))
		}
		got := len(unguardedEvery(calls[0].text))+len(missingPasses(calls[0].text)) > 0
		if got != want {
			t.Errorf("%q: flagged %v, want %v", expr, got, want)
		}
	}
}

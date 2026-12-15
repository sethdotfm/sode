package app

import (
	"os"
	"path/filepath"
	"regexp"
	"regexp/syntax"
	"strings"
	"sync"
	"testing"
	"unicode"
	"unicode/utf8"
)

// Shared work of the vocabulary and STE scans. Each repo file is read once per test binary, and
// each scan regexp gets a list of literals that every match must hold. A line without one of
// them cannot match, so the scans skip the slow regexp on it. The literals are only a filter:
// a line that holds one still goes through the full regexp, so the scans find what they found before.

var repoFiles sync.Map // rel path -> repoFileResult

type repoFileResult struct {
	text string
	err  error
}

// readRepo reads a repo file once per test binary.
func readRepo(t *testing.T, rel string) string {
	t.Helper()
	v, ok := repoFiles.Load(rel)
	if !ok {
		b, err := os.ReadFile(filepath.Join(repoRoot(), rel))
		v, _ = repoFiles.LoadOrStore(rel, repoFileResult{string(b), err})
	}
	r := v.(repoFileResult)
	if r.err != nil {
		t.Fatal(r.err)
	}
	return r.text
}

// scanFold is the case fold of the filter. It changes ASCII letters to lower case. (?i) also
// matches two non-ASCII runes to an ASCII letter: long s and the Kelvin sign. It changes them to that letter.
func scanFold(s string) string {
	ascii := true
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			ascii = false
			break
		}
	}
	if ascii {
		return strings.ToLower(s)
	}
	return strings.Map(foldRune, s)
}

func foldRune(r rune) rune {
	switch {
	case r >= 'A' && r <= 'Z':
		return r + 'a' - 'A'
	case r == 'ſ':
		return 's'
	case r == 'K':
		return 'k'
	}
	return r
}

// litSet is what a regexp node tells of the text it matches. With exact set, that text is,
// after scanFold, one of strs. Without it, that text holds one of strs. A nil litSet tells nothing.
type litSet struct {
	strs  []string
	exact bool
}

const maxLits = 256

var litCache sync.Map // *regexp.Regexp -> []string

// requiredLits returns folded strings such that each match of re holds one of them, or nil
// when the regexp gives no such list.
func requiredLits(re *regexp.Regexp) []string {
	if v, ok := litCache.Load(re); ok {
		return v.([]string)
	}
	var out []string
	if tree, err := syntax.Parse(re.String(), syntax.Perl); err == nil {
		if s := nodeLits(tree.Simplify()); s != nil && minLen(s.strs) > 0 {
			out = shortestLits(s.strs)
		}
	}
	litCache.Store(re, out)
	return out
}

// mayMatch is false only when re cannot match the text whose scanFold is folded.
func mayMatch(re *regexp.Regexp, folded string) bool {
	lits := requiredLits(re)
	if lits == nil {
		return true
	}
	for _, l := range lits {
		if strings.Contains(folded, l) {
			return true
		}
	}
	return false
}

// shortestLits drops each string that holds another one of the list: a text that holds it
// holds the other one too.
func shortestLits(strs []string) []string {
	var out []string
	for i, s := range strs {
		keep := true
		for j, o := range strs {
			if i != j && strings.Contains(s, o) && (len(o) < len(s) || j < i) {
				keep = false
				break
			}
		}
		if keep {
			out = append(out, s)
		}
	}
	return out
}

func minLen(strs []string) int {
	n := -1
	for _, s := range strs {
		if n < 0 || len(s) < n {
			n = len(s)
		}
	}
	return max(n, 0)
}

func exactOf(strs ...string) *litSet { return &litSet{strs: strs, exact: true} }

func nodeLits(re *syntax.Regexp) *litSet {
	switch re.Op {
	case syntax.OpEmptyMatch, syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText,
		syntax.OpEndText, syntax.OpWordBoundary, syntax.OpNoWordBoundary:
		return exactOf("")
	case syntax.OpLiteral:
		var b strings.Builder
		for _, r := range re.Rune {
			// A folded non-ASCII rune other than the two of foldRune could match a rune foldRune keeps.
			if re.Flags&syntax.FoldCase != 0 && r >= utf8.RuneSelf && unicode.SimpleFold(r) != r {
				return nil
			}
			b.WriteRune(foldRune(r))
		}
		return exactOf(b.String())
	case syntax.OpCharClass:
		seen := map[string]bool{}
		var strs []string
		for i := 0; i+1 < len(re.Rune); i += 2 {
			if re.Rune[i+1]-re.Rune[i] > 16 {
				return nil
			}
			for r := re.Rune[i]; r <= re.Rune[i+1]; r++ {
				if s := string(foldRune(r)); !seen[s] {
					seen[s] = true
					strs = append(strs, s)
				}
			}
			if len(strs) > 16 {
				return nil
			}
		}
		if len(strs) == 0 {
			return nil
		}
		return exactOf(strs...)
	case syntax.OpCapture:
		return nodeLits(re.Sub[0])
	case syntax.OpQuest:
		if s := nodeLits(re.Sub[0]); s != nil && s.exact {
			return exactOf(append([]string{""}, s.strs...)...)
		}
		return nil
	case syntax.OpPlus:
		if s := nodeLits(re.Sub[0]); s != nil {
			return &litSet{strs: s.strs}
		}
		return nil
	case syntax.OpRepeat:
		if s := nodeLits(re.Sub[0]); s != nil && re.Min >= 1 {
			return &litSet{strs: s.strs}
		}
		return nil
	case syntax.OpAlternate:
		out := &litSet{exact: true}
		for _, sub := range re.Sub {
			s := nodeLits(sub)
			if s == nil {
				return nil
			}
			out.exact = out.exact && s.exact
			out.strs = append(out.strs, s.strs...)
		}
		return out
	case syntax.OpConcat:
		return concatLits(re.Sub)
	}
	return nil
}

// concatLits joins runs of exact neighbours into the strings they spell, and keeps the
// candidate list with the longest shortest string.
func concatLits(subs []*syntax.Regexp) *litSet {
	var cands [][]string
	run := []string{""}
	whole := true
	endRun := func() {
		if len(run) > 0 {
			cands = append(cands, run)
		}
		run = []string{""}
	}
	for _, sub := range subs {
		s := nodeLits(sub)
		if s == nil || !s.exact {
			whole = false
			endRun()
			if s != nil {
				cands = append(cands, s.strs)
			}
			continue
		}
		if len(run)*len(s.strs) > maxLits {
			whole = false
			endRun()
		}
		next := make([]string, 0, len(run)*len(s.strs))
		for _, a := range run {
			for _, b := range s.strs {
				next = append(next, a+b)
			}
		}
		run = next
	}
	if whole {
		return exactOf(run...)
	}
	endRun()
	var best []string
	for _, c := range cands {
		if best == nil || minLen(c) > minLen(best) {
			best = c
		}
	}
	if minLen(best) == 0 {
		return nil
	}
	return &litSet{strs: best}
}

// Each scan must still fail on a bad word planted in its scope. A word spelled with a fold rune
// must also fail.
func TestScansFailOnPlantedWords(t *testing.T) {
	mentions := func(problems []string, want ...string) bool {
		for _, p := range problems {
			ok := true
			for _, w := range want {
				ok = ok && strings.Contains(p, w)
			}
			if ok {
				return true
			}
		}
		return false
	}
	docs := append(append([]*preparedText{}, docsPrepared(t)...), prepareText("docs/planted.md", "Intro.\nSave it as a BATCH.\n"))
	if !mentions(scopeProblems("the docs", func(w retiredWord) string { return w.Docs }, docs), `"batch"`, "docs/planted.md:2") {
		t.Error("the docs scan missed a planted batch")
	}
	ui := append(append([]*preparedText{}, uiPrepared(t)...), prepareText("web/planted.js", "Clear Recent"))
	if !mentions(scopeProblems("the UI strings", func(w retiredWord) string { return w.UI }, ui), `"Recent"`, "web/planted.js:1") {
		t.Error("the UI scan missed a planted Recent")
	}
	idents := prepareIdents(map[string]string{"web/planted.js": jsCode("let a;\nfunction sendBatch() {}\n")}, []string{"web/planted.js", "web/folder-tree.js"})
	got := identProblems(idents)
	if !mentions(got, `"batch"`, "web/planted.js:2") {
		t.Error("the identifier scan missed a planted sendBatch")
	}
	if !mentions(got, `"folder"`, "web/folder-tree.js:0") {
		t.Error("the identifier scan missed a planted file name")
	}
	if !mentions(unusedAllows("vocab", []allowEntry{{"batch", "docs/none.md", ".", "planted"}}), "exempts nothing", "docs/none.md") {
		t.Error("the allowlist check missed an entry that exempts nothing")
	}
	unlock := retiredWords[retiredRow(t, "unlock")].Re
	if len(scanLines("unlock", "a.md", "unlocK it", unlock, nil)) == 0 {
		t.Error("the filter dropped unlock spelled with the Kelvin sign")
	}
	for text, rule := range map[string]string{
		"We utilize it.":                     "utilize",
		"ſimply send it.":                    "simply",
		"It’s sent.":                         "contraction",
		"Sent via the panel.":                "via",
		strings.Repeat("word ", 30) + "end.": "length 31>25",
	} {
		hits := steCheck("docs", steUnit{"docs/planted.md", 1, text}, steDescriptiveMax)
		if len(hits) == 0 || hits[0].Rule != rule {
			t.Errorf("STE check of %q: %+v, want rule %s", text, hits, rule)
		}
	}
}

func retiredRow(t *testing.T, term string) int {
	t.Helper()
	for i, w := range retiredWords {
		if w.Terms[0] == term {
			return i
		}
	}
	t.Fatalf("no row for %q", term)
	return -1
}

func TestRequiredLits(t *testing.T) {
	for expr, want := range map[string]string{
		`(?i)salvos?`:               "salvo",
		`Recent`:                    "recent",
		`(?i)(?:hand|soft)[ -]lock`: "hand lock|hand-lock|soft lock|soft-lock",
		`a.*b`:                      "a|b",
		`\w+`:                       "",
		`(?i)é`:                     "",
		`x?`:                        "",
	} {
		got := strings.Join(requiredLits(regexp.MustCompile(expr)), "|")
		if expr == `a.*b` {
			// Either side is a necessary literal; the filter keeps one of them.
			if got != "a" && got != "b" {
				t.Errorf("%s: %q", expr, got)
			}
			continue
		}
		if got != want {
			t.Errorf("%s: %q, want %q", expr, got, want)
		}
	}
	if scanFold("ſALVO K") != "salvo k" {
		t.Errorf("scanFold = %q", scanFold("ſALVO K"))
	}
}

package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Sode's help is the Docs (GLOSSARY.md). This scan fails on the old name in an address, in words and in a code name.
// The adjective ("manual control", "manually") stays.
var (
	// An address, and the help's name in words.
	oldHelpText = regexp.MustCompile(`(?i)/manual\b|\bmanual/|\b(?:the|user|sode|offline|this) manual\b|['"` + "`" + `>]Manual['"` + "`" + `<]|\bManual (?:link|icon|row|button|page)s?\b`)
	// A name in code or markup: manualrules, sodeManual, TestChromeManual, SODE_MANUAL_SHOTS, sode-manual, data-manual.
	oldHelpName = regexp.MustCompile(`\b[Mm]anual(?:[A-Z_]\w*|-(?:sode|go|pages|menu|find|search|found|none|list|text|hit)\b|\.(?:js|css)\b)|\w(?:Manual|_MANUAL)\w*|\b(?:sode|data)[-_]+manual|\bmanual(?:rules|key|link|frame|topics|help)\w*|\.manual\b|\bmanual:`)
)

// The adjective, before a noun that it describes.
var oldHelpAdjective = regexp.MustCompile(`(?i)manually|manual (?:control|take|backup)s?`)

// Each entry keeps the old name for a reason. File is a path suffix, and Line a regexp.
var oldHelpAllow = []allowEntry{
	{"", "internal/app/docsname_test.go", `.`, "the scan"},
	{"", "internal/app/http.go", `manual`, "the redirect from the old address"},
	{"", "internal/app/docsredirect_test.go", `manual`, "checks the redirect from the old address"},
	{"", "web/test/docsframe.mjs", `OLD|manual/|also: 'manual'`, "the redirect from the old GitHub Pages address, and the search word"},
	{"", ".github/workflows/pages.yml", `old /manual/`, "says what the redirect pages are for"},
	{"", "web/palettecatalogue.js", `words: \['manual'\]`, "a search for the old name finds the Docs row"},
	{"", "internal/app/docs_browser_test.go", `docsSearch\(b, "manual"`, "checks that search"},
	{"", "web/test/docstopics.test.mjs", `first\('manual'\)`, "checks that search"},
	{"", "web/docsrules.js", `'index\.html': 'manual'`, "a search for the old name finds the front page"},
	{"", "web/docs/search.js", `"also":"manual"`, "a search for the old name finds the front page"},
	{"", "internal/app/vocabulary_test.go", `"manual"`, "the glossary scan names the old word"},
	{"", "docs/agents/web-layout.md", `old address`, "records the redirect"},
	{"", "changelog.d/docs.md", `/manual/`, "tells a person that the old address still works"},
}

var oldHelpSkip = regexp.MustCompile(`^(?:\.git|\.scratch|\.claude/worktrees|web/vendor|docs/research|docs/superpowers|data|bin)(?:/|$)|^CHANGELOG\.md$|\.(?:webp|png|jpg|woff2|ttf)$|^(?:sode|swp08sim)$`)

func oldHelpHit(line string) bool {
	line = oldHelpAdjective.ReplaceAllString(line, "")
	return !strings.HasPrefix(line, "_Avoid_:") && (oldHelpText.MatchString(line) || oldHelpName.MatchString(line))
}

func TestHelpIsCalledDocs(t *testing.T) {
	used := map[int]bool{}
	var hits []vocabHit
	err := filepath.WalkDir(repoRoot(), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(repoRoot(), p)
		rel = filepath.ToSlash(rel)
		if rel != "." && oldHelpSkip.MatchString(rel) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasPrefix(strings.ToLower(d.Name()), "manual") {
			hits = append(hits, vocabHit{rel, 0, "file name"})
		}
		if d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(b), "\n") {
			if !oldHelpHit(line) {
				continue
			}
			ok := false
			for k, a := range oldHelpAllow {
				if strings.HasSuffix(rel, a.File) && regexp.MustCompile(a.Line).MatchString(line) {
					used[k], ok = true, true
					break
				}
			}
			if !ok {
				hits = append(hits, vocabHit{rel, i + 1, strings.TrimSpace(line[:min(len(line), 160)])})
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) > 0 {
		t.Errorf("Sode's help is the Docs (GLOSSARY.md), and the address is /docs/:%s", hitReport(hits))
	}
	for k, a := range oldHelpAllow {
		if !used[k] {
			t.Errorf("oldHelpAllow entry %q %q exempts nothing: drop it", a.File, a.Line)
		}
	}
}

func TestHelpNameScan(t *testing.T) {
	for line, want := range map[string]bool{
		`<a href="manual/take.html">`:       true,
		"Read the manual.":                  true,
		"The user manual":                   true,
		"label: 'Manual',":                  true,
		"import './manualkey.js';":          true,
		"func TestChromeManualPhone(t":      true,
		`class="sode-manual__bar"`:          true,
		"window.sodeManual":                 true,
		"a manual control of the router":    false,
		"the manual control of a route":     false,
		"Type it manually.":                 false,
		"a Lock, manual or idle":            false,
		"**Manual**: control by a person.":  false,
		"_Avoid_: manual, user manual":      false,
		"Open the Docs at /docs/take.html.": false,
	} {
		if got := oldHelpHit(line); got != want {
			t.Errorf("%q: got %v, want %v", line, got, want)
		}
	}
}

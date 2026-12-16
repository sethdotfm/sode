package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The old UI kit's names, built from parts so that this file does not hold them. A class (and its sprite ids and
// keyframes), a token, a data attribute, its dataset name and the old vendor folder.
var oldKitName = regexp.MustCompile(`(?:^|[^A-Za-z0-9_-])(?:--|data-)?` + "p" + `b-[A-Za-z0-9]|\b` + "p" + `b(?:Tip|Layout)\b|vendor/` + "patch" + `bay`)

func oldKitHits(text string) []string {
	var hits []string
	for i, line := range strings.Split(text, "\n") {
		if oldKitName.MatchString(line) {
			hits = append(hits, strings.TrimSpace(line)+" (line "+strconv.Itoa(i+1)+")")
		}
	}
	return hits
}

func TestOldKitNamesFindAPlantedName(t *testing.T) {
	old := "p" + "b-"
	for _, planted := range []string{
		`<button class="bl-btn ` + old + `btn">`,
		`color: var(--` + old + `accent);`,
		`<span data-` + old + `tip="x">`,
		`el.dataset.` + "p" + `bTip = 'x';`,
		`<use href="#` + old + `i-check">`,
		`<link href="vendor/` + "patch" + `bay/css/x.css">`,
	} {
		if len(oldKitHits(planted)) != 1 {
			t.Errorf("not found: %s", planted)
		}
	}
	for _, fine := range []string{`<button class="bl-btn">`, "stepback", "clipboard", "sode__chipbtn", "PBKDF2", "isLoopback", "--bl-space-2"} {
		if hits := oldKitHits(fine); len(hits) != 0 {
			t.Errorf("found in %q: %v", fine, hits)
		}
	}
}

// Sode moved to Belay Lab UI (ADR 0014): no web file, web test or internal/app file names the old kit. The kit's own
// files in web/vendor are not Sode's.
func TestNoOldKitNames(t *testing.T) {
	var bad []string
	for _, dir := range []string{"web", filepath.Join("internal", "app")} {
		root := filepath.Join(repoRoot(), dir)
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if p == filepath.Join(repoRoot(), "web", "vendor") {
					return filepath.SkipDir
				}
				return nil
			}
			switch filepath.Ext(p) {
			case ".js", ".mjs", ".css", ".html", ".go", ".svg", ".json", ".md", ".webmanifest":
			default:
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for _, h := range oldKitHits(string(b)) {
				bad = append(bad, p+": "+h)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, b := range bad {
		t.Error(b)
	}
}

package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// An export made before v2 removed Bookmarks has bookmarks.yaml, "bookmarks" in its manifest categories and a
// bookmarks list in browser.yaml. It still imports: the check names bookmarks.yaml as dropped and the rest applies.
func TestOldExportWithLinkListsImports(t *testing.T) {
	a, _, tok := importApp(t)
	lifeCommit(t, a, func(cfg *config.Config) { cfg.Presets = []config.Preset{showPreset(*cfg, "Show", "MON 4")} })
	files := map[string]string{}
	for name, b := range unzipAll(t, exported(t, a, tok, exportReq{Categories: []string{catPresets, catBrowser},
		Browser: []byte(`{"theme":"dark"}`)})) {
		files[name] = string(b)
	}
	files["manifest.yaml"] = strings.Replace(files["manifest.yaml"], "    - presets\n", "    - presets\n    - bookmarks\n", 1)
	files["bookmarks.yaml"] = "bookmarks:\n  - {key: \"preset:global:pr-1\", label: Show}\n"
	files["browser.yaml"] += "bookmarks: [{url: \"https://example.com/\", label: Docs}]\n"
	if !strings.Contains(files["manifest.yaml"], "- bookmarks") {
		t.Fatalf("manifest:\n%s", files["manifest.yaml"])
	}
	file := zipOf(t, files)
	lifeCommit(t, a, func(cfg *config.Config) { cfg.Presets = nil })

	check := postCheck(t, a, tok, file, importReq{Mode: importAdd, Categories: []string{catPresets}})
	if !slices.Contains(check.Unknown, "bookmarks.yaml") {
		t.Errorf("unknown %q: want bookmarks.yaml", check.Unknown)
	}
	if !slices.Contains(check.Categories, catPresets) {
		t.Errorf("categories %q", check.Categories)
	}
	applied(t, postApply(t, a, tok, file, importReq{Mode: importAdd, Categories: []string{catPresets}}))
	if _, ok := presetNamed(t, a, "Show"); !ok {
		t.Fatalf("the preset did not import: %+v", a.r().cfg.Presets)
	}
}

package app

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/web"
)

// The editor's clipboard and the assistant's panel tools each list the keys of a cell. A key that one list lacks is
// lost there with no word. The assistant's toPage stands for page.
func TestCellKeysMatchTheClipboard(t *testing.T) {
	b, err := web.FS.ReadFile("gridclip.js")
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(b), "const CELL_FIELDS = {\n")
	body, _, end := strings.Cut(body, "\n};")
	if !ok || !end {
		t.Fatal("no CELL_FIELDS in web/gridclip.js")
	}
	var clip []string
	for _, m := range regexp.MustCompile(`(?m)^  (\w+)[:,]`).FindAllStringSubmatch(body, -1) {
		clip = append(clip, m[1])
	}
	want := slices.Clone(mcpCellKeys)
	want[slices.Index(want, "toPage")] = "page"
	slices.Sort(clip)
	slices.Sort(want)
	if !slices.Equal(clip, want) {
		t.Errorf("CELL_FIELDS has %v, mcpCellKeys has %v", clip, want)
	}
}

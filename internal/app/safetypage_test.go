package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// docs/safety.md says which test holds each promise. A test that is renamed or removed must not leave a promise behind
// that nothing holds.
func TestSafetyPageNamesRealTests(t *testing.T) {
	page, err := os.ReadFile("../../docs/safety.md")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	decl := regexp.MustCompile(`(?m)^func (Test\w+)\(`)
	err = filepath.WalkDir("..", func(path string, _ fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		for _, m := range decl.FindAllSubmatch(src, -1) {
			have[string(m[1])] = true
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range strings.Split(string(page), "\n") {
		named := regexp.MustCompile("`(Test\\w+)`").FindAllStringSubmatch(row, -1)
		for _, m := range named {
			if !have[m[1]] {
				t.Errorf("no test %s: %s", m[1], row)
			}
		}
		if strings.HasPrefix(row, "| ") && !strings.HasPrefix(row, "| Promise") && !strings.HasPrefix(row, "| ---") && len(named) == 0 {
			t.Errorf("a promise with no test: %s", row)
		}
	}
}

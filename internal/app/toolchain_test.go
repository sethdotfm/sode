package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// CI reads the Go version from go.mod, so a mismatch with the Dockerfile
// means CI tests a different toolchain than the image ships.
func TestDockerfileGoMatchesGoMod(t *testing.T) {
	mod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatalf("no go.mod to compare: %v", err)
	}
	docker, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatalf("no Dockerfile to compare: %v", err)
	}
	m := regexp.MustCompile(`(?m)^go (\d+\.\d+)(?:\.\d+)?\s*$`).FindSubmatch(mod)
	if m == nil {
		t.Fatal("go.mod has no go directive")
	}
	d := regexp.MustCompile(`(?m)^FROM\s.*golang:(\d+\.\d+)`).FindSubmatch(docker)
	if d == nil {
		t.Fatal("Dockerfile has no golang:X.Y base image")
	}
	if string(m[1]) != string(d[1]) {
		t.Errorf("go.mod says go %s but the Dockerfile builds with golang:%s", m[1], d[1])
	}
}

// One commit builds one image: a tag alone names another base image after each upstream build.
func TestDockerfilePinsBaseImages(t *testing.T) {
	docker, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	from := regexp.MustCompile(`(?m)^FROM .*$`).FindAllString(string(docker), -1)
	if len(from) == 0 {
		t.Fatal("Dockerfile has no FROM line")
	}
	pinned := regexp.MustCompile(`\S+:\S+@sha256:[0-9a-f]{64} AS `)
	for _, line := range from {
		if !pinned.MatchString(line) {
			t.Errorf("%q has no tag with a digest", line)
		}
	}
}

// dockerignored tells if the image build does not get the file. As in Docker, the last pattern that matches the file or
// a folder that holds it decides. A pattern with ! keeps the file.
func dockerignored(patterns []string, file string) bool {
	out := false
	for _, p := range patterns {
		p, keep := strings.CutPrefix(p, "!")
		re := regexp.QuoteMeta(strings.Trim(p, "/"))
		re = strings.NewReplacer(`\*\*/`, "(.*/)?", `\*\*`, ".*", `\*`, "[^/]*", `\?`, "[^/]").Replace(re)
		if regexp.MustCompile("^" + re + "(/|$)").MatchString(file) {
			out = !keep
		}
	}
	return out
}

// The image build gets only what .dockerignore keeps. No PR builds the image, so a file that the build needs and does
// not get would show only on main. go list gives the Go files and what each go:embed pattern matches.
func TestDockerignoreKeepsWhatTheBuildNeeds(t *testing.T) {
	b, err := os.ReadFile("../../.dockerignore")
	if err != nil {
		t.Fatal(err)
	}
	patterns := strings.Fields(regexp.MustCompile(`(?m)^#.*$`).ReplaceAllString(string(b), ""))
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "list", "-deps", "-f",
		"{{if .Module}}{{if .Module.Main}}{{$d := .Dir}}{{range .GoFiles}}{{$d}}/{{.}}\n{{end}}{{range .EmbedFiles}}{{$d}}/{{.}}\n{{end}}{{end}}{{end}}", "./cmd/sode", "./cmd/swp08sim")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	need := []string{"go.mod", "go.sum"}
	for _, f := range strings.Fields(string(out)) {
		need = append(need, strings.TrimPrefix(filepath.ToSlash(f), filepath.ToSlash(root)+"/"))
	}
	for _, f := range []string{"cmd/sode/main.go", "internal/app/openapi.yaml", "web/core.js", "web/vendor/belay-ui/css/bl.css"} {
		if !slices.Contains(need, f) {
			t.Errorf("go list does not name %s, so this test looks at too little", f)
		}
	}
	lost := func(patterns []string) []string {
		return slices.DeleteFunc(slices.Clone(need), func(f string) bool { return !dockerignored(patterns, f) })
	}
	if l := lost(patterns); len(l) > 0 {
		t.Errorf("the image build needs %d files that .dockerignore leaves out: %q", len(l), l)
	}
	for _, f := range []string{".git/config", "docs/reference.md", "data/config.yaml", ".env", "web/test/all.mjs", "internal/app/app_test.go"} {
		if !dockerignored(patterns, f) {
			t.Errorf(".dockerignore sends %s", f)
		}
	}
	// A later pattern takes an embedded file away.
	for _, p := range []string{"web/vendor", "**/*.svg", "internal/app/*.yaml", "web/m*"} {
		if len(lost(append(slices.Clone(patterns), p))) == 0 {
			t.Errorf("this test does not see that %s takes a file away", p)
		}
	}
}

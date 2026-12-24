package app

import (
	"os"
	"os/exec"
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

// The image build gets only what .dockerignore names. No PR builds the image, so a folder that the build needs and
// the file does not name would show only on main.
func TestDockerignoreKeepsWhatTheBuildNeeds(t *testing.T) {
	b, err := os.ReadFile("../../.dockerignore")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Fields(regexp.MustCompile(`(?m)^#.*$`).ReplaceAllString(string(b), ""))
	if len(lines) == 0 || lines[0] != "*" {
		t.Fatalf("the first pattern is not *: %q", lines)
	}
	cmd := exec.Command("go", "list", "-deps", "-f", "{{if .Module}}{{if .Module.Main}}{{.ImportPath}}{{end}}{{end}}", "./cmd/sode", "./cmd/swp08sim")
	cmd.Dir = "../.."
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	need := []string{"go.mod", "go.sum"}
	for _, pkg := range strings.Fields(string(out)) {
		top, _, _ := strings.Cut(strings.TrimPrefix(pkg, "github.com/sethdotfm/sode/"), "/")
		need = append(need, top)
	}
	if len(need) < 5 {
		t.Fatalf("go list found too little: %q", need)
	}
	for _, n := range need {
		if !slices.Contains(lines, "!"+n) {
			t.Errorf(".dockerignore does not keep %s, which the build needs", n)
		}
	}
}

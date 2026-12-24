package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// People follow the image tag `rc`, so it names only a candidate that is scanned and signed, and never an older
// one than before (RELEASING.md). Runs the step's own script with a docker that only prints its arguments.
func TestRcTagMovesLastAndForward(t *testing.T) {
	b, err := os.ReadFile("../../.github/workflows/rc.yml")
	if err != nil {
		t.Fatal(err)
	}
	var wf struct {
		Jobs map[string]struct {
			Steps []struct {
				Name, Uses, Run string
				With            map[string]any
			}
		}
	}
	if err := yaml.Unmarshal(b, &wf); err != nil {
		t.Fatal(err)
	}
	steps := wf.Jobs["rc"].Steps
	sign, move := -1, -1
	for i, s := range steps {
		if tags, _ := s.With["tags"].(string); slices.Contains(strings.Fields(strings.ReplaceAll(tags, "}}", "}} ")), ":rc") {
			t.Errorf("step %d (%s) pushes rc with the build", i, s.Uses)
		}
		if strings.Contains(s.Run, "cosign sign") {
			sign = i
		}
		if strings.Contains(s.Run, `"$IMAGE:rc"`) {
			move = i
		}
	}
	if sign < 0 || move < sign {
		t.Fatalf("the sign step is %d and the step that moves rc is %d, want rc after the signature", sign, move)
	}

	for _, tc := range []struct {
		tag   string
		moves bool
	}{
		{"v1.5.0-rc.10", true},
		{"v1.5.0-rc.9", false},
		{"v1.4.9-rc.1", false},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			dir := t.TempDir()
			sh := func(name string, args ...string) {
				cmd := exec.Command(name, args...)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s %v: %v\n%s", name, args, err, out)
				}
			}
			sh("git", "init", "-q")
			sh("git", "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-q", "--allow-empty", "-m", "one")
			for _, tag := range []string{"v1.4.8", "v1.4.9-rc.1", "v1.5.0-rc.2", "v1.5.0-rc.9", "v1.5.0-rc.10"} {
				sh("git", "-c", "tag.gpgSign=false", "tag", tag)
			}
			if err := os.WriteFile(filepath.Join(dir, "docker"), []byte("#!/bin/sh\necho docker \"$@\"\n"), 0o755); err != nil {
				t.Fatal(err)
			}
			// GitHub runs a step with bash -e.
			cmd := exec.Command("bash", "-e", "-c", steps[move].Run)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "GITHUB_REF_NAME="+tc.tag, "IMAGE=img", "DIGEST=sha256:1")
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			if got := strings.Contains(string(out), "docker buildx imagetools create -t img:rc img@sha256:1"); got != tc.moves {
				t.Errorf("moves rc %t, want %t:\n%s", got, tc.moves, out)
			}
		})
	}
}

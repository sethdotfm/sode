package app

import (
	"fmt"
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
			Needs any
			Steps []struct {
				Name, Uses, Run string
				With            map[string]any
			}
		}
	}
	if err := yaml.Unmarshal(b, &wf); err != nil {
		t.Fatal(err)
	}
	needs := fmt.Sprint(wf.Jobs["rc"].Needs)
	for job := range wf.Jobs {
		if job != "rc" && !slices.Contains(strings.Fields(strings.Trim(needs, "[]")), job) {
			t.Errorf("the image does not wait for the job %s", job)
		}
	}
	steps := wf.Jobs["rc"].Steps
	at := map[string]int{}
	for i, s := range steps {
		if tags, _ := s.With["tags"].(string); slices.Contains(strings.Fields(strings.ReplaceAll(tags, "}}", "}} ")), ":rc") {
			t.Errorf("step %d (%s) pushes rc with the build", i, s.Uses)
		}
		for what, mark := range map[string]string{"build": "docker/build-push-action@", "scan": "aquasecurity/trivy@", "attestation": "actions/attest-build-provenance@",
			"signature": "cosign sign ", "pre-release": "gh release create ", "move": `create -t "$IMAGE:rc"`} {
			if strings.Contains(s.Uses+s.Run, mark) {
				if _, two := at[what]; two {
					t.Errorf("two steps have %q", mark)
				}
				at[what] = i
			}
		}
	}
	order := []string{"build", "scan", "attestation", "signature", "pre-release", "move"}
	for i, what := range order {
		if _, ok := at[what]; !ok {
			t.Fatalf("no step for the %s", what)
		}
		if i > 0 && at[what] < at[order[i-1]] {
			t.Errorf("the %s comes before the %s", what, order[i-1])
		}
	}

	if _, err := exec.LookPath("jq"); err != nil {
		browserSkip(t, "no jq")
	}
	const moved = "docker buildx imagetools create -t img:rc img@sha256:1"
	held := func(v string) string {
		one := fmt.Sprintf(`{"architecture":"x","config":{"Labels":{"org.opencontainers.image.version":%q}}}`, v)
		return `echo '{"linux/amd64":` + one + `,"linux/arm64":` + one + `}'`
	}
	for _, tc := range []struct {
		name, tag, inspect string
		ok                 bool
		says               string
	}{
		{"a higher number", "v1.5.0-rc.10", held("1.5.0-rc.9"), true, moved},
		{"a higher version", "v1.6.0-rc.1", held("1.5.0-rc.9"), true, moved},
		{"a lower number", "v1.5.0-rc.9", held("1.5.0-rc.10"), true, "rc stays at 1.5.0-rc.10"},
		{"an older version", "v1.4.9-rc.1", held("1.5.0-rc.4"), true, "rc stays at 1.5.0-rc.4"},
		{"no rc yet", "v1.5.0-rc.1", "echo 'ERROR: img:rc: not found' >&2; exit 1", true, moved},
		{"the registry does not answer", "v1.5.0-rc.1", "echo 'ERROR: 503 Service Unavailable' >&2; exit 1", false, "503"},
		{"an image with no version", "v1.5.0-rc.1", `echo '{"config":{}}'`, false, "cannot read which candidate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			fake := "#!/bin/sh\nif [ \"$3\" = inspect ]; then\n" + tc.inspect + "\nexit\nfi\necho docker \"$@\"\n"
			if err := os.WriteFile(filepath.Join(dir, "docker"), []byte(fake), 0o755); err != nil {
				t.Fatal(err)
			}
			// GitHub runs a step with bash -e.
			cmd := exec.Command("bash", "-e", "-c", steps[at["move"]].Run)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "GITHUB_REF_NAME="+tc.tag, "IMAGE=img", "DIGEST=sha256:1")
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.ok || !strings.Contains(string(out), tc.says) {
				t.Errorf("exit %v, want ok %t and %q in:\n%s", err, tc.ok, tc.says, out)
			}
			if tc.says != moved && strings.Contains(string(out), moved) {
				t.Errorf("rc moved:\n%s", out)
			}
		})
	}
}

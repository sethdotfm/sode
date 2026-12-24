package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The browser and leak jobs go green only if each check of the shard ended. Runs the CI script on a small module
// with fake checks. FIRST is a file that the first run makes, so a check can do something else on the rerun.
func TestBrowserChecksScript(t *testing.T) {
	slowTest(t)
	if _, err := exec.LookPath("jq"); err != nil {
		browserSkip(t, "no jq")
	}
	script, err := os.ReadFile("../../.github/scripts/browser-checks.sh")
	if err != nil {
		t.Fatal(err)
	}
	short := strings.ReplaceAll(string(script), "-timeout 20m", "-timeout 2s")
	if short == string(script) {
		t.Fatal("the script has no -timeout 20m to make short")
	}
	const pass = "func TestChromeA(t *testing.T) {}\n"
	const failC = "func TestChromeC(t *testing.T) { t.Fatal(\"C is broken\") }\n"
	const passC = "func TestChromeC(t *testing.T) {}\n"
	for _, tc := range []struct {
		name, checks string
		ok           bool
		says         string
	}{
		{"all pass", pass + passC, true, ""},
		{"a check fails", pass + failC, false, "C is broken"},
		{"a flaky check", pass + "func TestChromeB(t *testing.T) { if first() { t.Fatal(\"once\") } }\n" + passC, true, "::warning::flaky (failed, then passed on rerun): TestChromeB\n"},
		{"a panic hides a failure", pass + "func TestChromeB(t *testing.T) { if first() { panic(\"once\") } }\n" + failC, false, "C is broken"},
		{"a panic, then all pass", pass + "func TestChromeB(t *testing.T) { if first() { panic(\"once\") } }\n" + passC, true, "did not run before the stop, then passed: TestChromeC\n"},
		{"a failed subtest", pass + "func TestChromeB(t *testing.T) { t.Run(\"x/y\", func(t *testing.T) { if first() { t.Fatal(\"once\") } }) }\n", true, "passed on rerun): TestChromeB\n"},
		{"a timeout", pass + "func TestChromeB(t *testing.T) { if first() { time.Sleep(time.Minute) } }\n" + failC, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			app := filepath.Join(dir, "internal", "app")
			if err := os.MkdirAll(app, 0o755); err != nil {
				t.Fatal(err)
			}
			for path, text := range map[string]string{
				filepath.Join(dir, "go.mod"):    "module fake\n\ngo 1.27\n",
				filepath.Join(dir, "checks.sh"): short,
				filepath.Join(app, "x_test.go"): `package app

import (
	"os"
	"testing"
	"time"
)

var _ = time.Now

func first() bool {
	_, err := os.Stat(os.Getenv("FIRST"))
	_ = os.WriteFile(os.Getenv("FIRST"), nil, 0o644)
	return err != nil
}

` + tc.checks,
			} {
				if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command("bash", "checks.sh", "0", "1", "^TestChrome")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "FIRST="+filepath.Join(dir, "first"))
			out, err := cmd.CombinedOutput()
			if (err == nil) != tc.ok || !strings.Contains(string(out), tc.says) {
				t.Errorf("exit %v, want ok %t and %q in:\n%s", err, tc.ok, tc.says, out)
			}
			if tc.name == "all pass" && regexp.MustCompile("rerun|::").Match(out) {
				t.Errorf("a clean run reruns or warns:\n%s", out)
			}
		})
	}
}

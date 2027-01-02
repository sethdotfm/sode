package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// config.yaml lost its users and has no end mark to miss. The first browser does not get the install.
func TestLostUsersShutSetup(t *testing.T) {
	for _, sign := range []string{"prev", "takes", "none"} {
		t.Run(sign, func(t *testing.T) {
			dir := settledTempDir(t)
			a := dataApp(t, dir)
			path := filepath.Join(dir, "config.yaml")
			whole, _ := os.ReadFile(path)
			a.record(&logstore.Entry{Src: 1, Dst: 2, Levels: []int{1}, Prev: [][2]int{}, OK: true, Ext: sign != "takes"})
			os.WriteFile(path, []byte("format: 2\n"), 0o600)
			if sign == "prev" {
				os.WriteFile(path+".prev", whole[:strings.Index(string(whole), "\nend:")+1], 0o600)
			}
			a = dataApp(t, dir)
			c := &client{ip: "203.0.113.7"}
			registerAll(a, c)
			err := a.setupClaim(c, true, "")
			_, ferr := a.setupFinish(c, setupReq{Name: "Mallory", Pin: "9999", Router: "127.0.0.1:1", Levels: 1, LevelNumbering: "1",
				Preset: "standard", FireMode: "sequential", SalvoGroup: 1, ProtectDevice: 1})
			_, kerr := a.setupRestoreKey(c)
			if sign == "none" {
				if err != nil || ferr != nil || a.setupSeenProblem() != "" {
					t.Fatalf("a new install: %v, %v, %q", err, ferr, a.setupSeenProblem())
				}
				return
			}
			if err != errSetupShut || ferr != errSetupShut || kerr != errSetupShut || !a.setupHelloFor(a.r().cfg).Shut {
				t.Fatalf("claim %v, finish %v, restore %v", err, ferr, kerr)
			}
			if p := a.setupSeenProblem(); !strings.Contains(p, "Setup is shut") || !strings.Contains(p, "config.yaml.prev") {
				t.Fatalf("problem %q", p)
			}
			a.SetSetupCode("blue-door")
			if err := a.setupClaim(c, false, "blue-door"); err != nil || a.setupHelloFor(a.r().cfg).Shut {
				t.Fatalf("with the setup code: %v", err)
			}
			if sign == "prev" && !config.PrevHasUsers(path) {
				t.Fatal("the copy with the users is gone")
			}
		})
	}
}

package stress

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// The destinations of each router (0-based). Each operator has one destination of its own from firstOwn, so the last
// take there is not in doubt. All operators fight for the shared ones.
const (
	sharedDsts = 12
	lockedDst  = 12 // the simulator starts with a Router lock here
	firstTie   = 13 // A only: the upstream ends of the tie lines
	ties       = 3
	firstGuard = 16 // three destinations that Trusted users Protect and free
	guards     = 3
	offDst     = 19 // outside the Rights of each limited operator, and nobody else routes it
	firstOwn   = 20

	sources    = 200
	takeSrcs   = 99  // operators take the sources below this
	tieSrc     = 100 // B only: the downstream ends of the tie lines
	offSrc     = 199 // as offDst
	uidA       = "a1a1a1a1"
	uidB       = "b2b2b2b2"
	tieLevels  = 4 // a hop on A switches every level of A
	panelCount = 3
)

// The caps are Sode's: 12 users and 12 API clients. More operators share them, as two browsers of one user do.
const (
	operators   = 11 // users that route, beside the Administrator
	trusted     = 3  // the first ones are Trusted users
	limitedFrom = 8  // operators from here have Rights
	clients     = 8
	limitedApps = 2 // the last API clients have Rights
)

func userName(i int) string { return fmt.Sprintf("Operator %02d", i+1) }
func appName(i int) string  { return fmt.Sprintf("Automation %02d", i+1) }

const chief = "Chief"

type rig struct {
	t       *testing.T
	dir     string
	base    string
	probe   string
	routers []*router
	ops     int
	pins    map[string]string
	server  *exec.Cmd
	logs    *os.File
	exited  chan error
	stopped bool
	ids     atomic.Int64 // of requests and Idempotency-Keys, never used again
}

// nextPort is where freePort looks next. The start is by PID, so two runs on one machine do not ask for one port.
var nextPort = 18140 + os.Getpid()%60

// freePort gives a free port of this test's own range.

func freePort(t *testing.T) string {
	t.Helper()
	for range 60 {
		addr := fmt.Sprintf("127.0.0.1:%d", nextPort)
		if nextPort++; nextPort > 18199 {
			nextPort = 18140
		}
		if ln, err := net.Listen("tcp", addr); err == nil {
			ln.Close()
			return addr
		}
	}
	t.Fatal("no free port from 18140 to 18199")
	return ""
}

func buildSim(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "swp08sim")
	cmd := exec.Command("go", "build", "-o", bin, "github.com/sethdotfm/sode/cmd/swp08sim")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build swp08sim: %v\n%s", err, out)
	}
	return bin
}

func startSim(t *testing.T, bin string, dsts, levels int) string {
	t.Helper()
	addr := freePort(t)
	_, port, _ := net.SplitHostPort(addr)
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "SIM_PORT="+port, fmt.Sprintf("SIM_SOURCES=%d", sources), fmt.Sprintf("SIM_DESTS=%d", dsts), fmt.Sprintf("SIM_LEVELS=%d", levels-1))
	logs, err := cmd.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	ready := make(chan bool, 1)
	go func() {
		sc := bufio.NewScanner(logs)
		for sc.Scan() {
			if strings.Contains(sc.Text(), "swp08sim on ") {
				ready <- true
				break
			}
		}
		_, _ = io.Copy(io.Discard, logs)
		_ = cmd.Wait()
		ready <- false
	}()
	t.Cleanup(func() { _ = cmd.Process.Kill() })
	select {
	case ok := <-ready:
		if !ok {
			t.Fatal("swp08sim ended at the start")
		}
	case <-time.After(20 * time.Second):
		t.Fatal("swp08sim did not start")
	}
	return addr
}

// rightsWithout is every source and destination but the off-limits ones, on both routers.
func rightsWithout(dsts int) config.Rights {
	var ss, ds []config.Ref
	for _, uid := range []string{uidA, uidB} {
		for n := range sources {
			if n != offSrc {
				ss = append(ss, config.Ref{Router: uid, N: n})
			}
		}
		for n := range dsts {
			if n != offDst {
				ds = append(ds, config.Ref{Router: uid, N: n})
			}
		}
	}
	return config.Rights{Sources: &ss, Dsts: &ds}
}

func (g *rig) config() config.Config {
	c := config.Defaults()
	a := c.DefaultRouter()
	a.UID, a.Prefix, a.Title, a.Address = uidA, "A", "Main", g.routers[0].addr
	a.Levels, a.ProtectDevice = g.routers[0].levels, 100
	b := a
	b.UID, b.Prefix, b.Title, b.Address, b.Levels = uidB, "B", "Annex", g.routers[1].addr, g.routers[1].levels
	c.Routers = []config.Router{a, b}
	for i := range ties {
		c.TieLines = append(c.TieLines, config.TieLine{ID: fmt.Sprintf("t%d", i+1), Name: fmt.Sprintf("TIE %d", i+1),
			From: config.Ref{Router: uidA, N: firstTie + i}, To: config.Ref{Router: uidB, N: tieSrc + i}})
	}
	c.TrustedProxies = []string{"127.0.0.1"}
	c.API.AssistantTakes = true
	limited := rightsWithout(g.routers[0].dsts)
	user := func(name, role string, rt config.Rights) {
		pin := fmt.Sprintf("%06d", rand.IntN(1_000_000))
		h, err := config.HashPin(pin)
		if err != nil {
			g.t.Fatal(err)
		}
		g.pins[name] = pin
		c.Users = append(c.Users, config.User{ID: "u-" + strings.ReplaceAll(strings.ToLower(name), " ", "-"), Name: name, Pin: h, Len: len(pin), Role: role, Rights: rt})
	}
	user(chief, config.RoleAdministrator, config.Rights{})
	for i := range operators {
		role, rt := config.RoleStandard, config.Rights{}
		if i < trusted {
			role = config.RoleTrusted
		}
		if i >= limitedFrom {
			rt = limited
		}
		user(userName(i), role, rt)
	}
	for i := range clients {
		cl := config.APIClient{Name: appName(i), Scopes: []string{config.ScopeNames, config.ScopeTally, config.ScopeStatus, config.ScopeHistory, config.ScopeTake}}
		if i >= clients-limitedApps {
			cl.Rights = limited
		}
		c.APIClients = append(c.APIClients, cl)
	}
	// The guests are limited too, so a guest is a caller with Rights and no name.
	c.GuestRights = limited
	c.Normalize()
	if err := c.Validate(); err != nil {
		g.t.Fatal(err)
	}
	return c
}

// newRig starts two simulators, a tap before each, and Sode in a process of its own. ops is the number of operators
// that it has room for.
func newRig(t *testing.T, bin string, ops int, paced bool) *rig {
	t.Helper()
	dir, err := os.MkdirTemp("", "sode-stress-")
	if err != nil {
		t.Fatal(err)
	}
	if raceOn {
		// The race detector makes a PIN check about ten times slower. The hashes keep their own cost, so Sode gets it too.
		config.UseTestCosts()
	}
	g := &rig{t: t, dir: dir, ops: ops, pins: map[string]string{}, exited: make(chan error, 1)}
	t.Cleanup(func() {
		g.kill()
		if t.Failed() || os.Getenv("SODE_STRESS_KEEP") != "" {
			t.Logf("the files of this run stay in %s", dir)
			return
		}
		_ = os.RemoveAll(dir)
	})
	for i, uid := range []string{uidA, uidB} {
		r := &router{uid: uid, prefix: string(rune('A' + i)), idx: i, levels: []int{tieLevels, 2}[i], dsts: firstOwn + ops, paced: paced}
		r.sim, r.addr = startSim(t, bin, r.dsts, r.levels), freePort(t)
		r.listen(t)
		g.routers = append(g.routers, r)
	}
	if err := config.Save(filepath.Join(dir, "config.yaml"), g.config()); err != nil {
		t.Fatal(err)
	}
	web, probe := freePort(t), freePort(t)
	g.base, g.probe = "http://"+web, "http://"+probe
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if g.logs, err = os.Create(filepath.Join(dir, "sode.log")); err != nil {
		t.Fatal(err)
	}
	g.server = exec.Command(exe)
	g.server.Env = append(os.Environ(), serveDir+"="+dir, serveAddr+"="+web, serveProbe+"="+probe)
	g.server.Stdout, g.server.Stderr = g.logs, g.logs
	if err := g.server.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { g.exited <- g.server.Wait() }()
	if !g.healthy(30 * time.Second) {
		t.Fatalf("Sode did not come up:\n%s", g.log())
	}
	return g
}

func (g *rig) log() string {
	b, _ := os.ReadFile(g.logs.Name())
	return string(b)
}

// healthy waits until Sode says that both router links are up.
func (g *rig) healthy(limit time.Duration) bool {
	for end := time.Now().Add(limit); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if g.up() {
			return true
		}
	}
	return false
}

func (g *rig) up() bool {
	res, err := http.Get(g.base + "/api/health")
	if err != nil {
		return false
	}
	res.Body.Close()
	return res.StatusCode == http.StatusOK
}

func (g *rig) mem() probeOut {
	var out probeOut
	hc := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	res, err := hc.Get(g.probe + "/mem")
	if err != nil {
		g.t.Fatalf("probe: %v\n%s", err, g.log())
	}
	defer res.Body.Close()
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		g.t.Fatal(err)
	}
	return out
}

func (g *rig) stacks() string {
	res, err := http.Get(g.probe + "/stacks")
	if err != nil {
		return err.Error()
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return string(b)
}

// stop ends Sode as a container stop does, so the files are complete. It gives the exit error.
func (g *rig) stop() error {
	g.stopped = true
	_ = g.server.Process.Signal(syscall.SIGTERM)
	select {
	case err := <-g.exited:
		return err
	case <-time.After(30 * time.Second):
		return fmt.Errorf("Sode did not stop in 30 s")
	}
}

func (g *rig) kill() {
	if !g.stopped && g.server != nil && g.server.Process != nil {
		_ = g.server.Process.Kill()
	}
}

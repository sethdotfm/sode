package stress

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/app"
	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/web"
)

// The test binary is also the server: TestMain runs Sode when serveDir is set. So Sode has a process of its own, and
// its memory, goroutines and data races are not those of the load. A build with -race covers it too.
const (
	serveDir   = "SODE_STRESS_SERVE_DIR"
	serveAddr  = "SODE_STRESS_SERVE_ADDR"
	serveProbe = "SODE_STRESS_SERVE_PROBE"
)

func TestMain(m *testing.M) {
	if dir := os.Getenv(serveDir); dir != "" {
		serve(dir, os.Getenv(serveAddr), os.Getenv(serveProbe))
		return
	}
	os.Exit(m.Run())
}

// probeOut is what the server process says of itself, after a garbage collection.
type probeOut struct {
	Goroutines int
	Heap       uint64
	RSS        uint64
	CPU        time.Duration
}

func rss() uint64 {
	b, _ := os.ReadFile("/proc/self/statm")
	var size, res uint64
	fmt.Sscan(string(b), &size, &res)
	return res * uint64(os.Getpagesize())
}

// serve is cmd/sode's main with fixed paths, and the probe beside it.
func serve(dir, addr, probe string) {
	at := func(name string) string { return filepath.Join(dir, name) }
	fail := func(what string, err error) {
		if err != nil {
			log.Fatalf("stress server: %s: %v", what, err)
		}
	}
	cfg, _, err := config.Load(at("config.yaml"))
	fail("config", err)
	hist, err := logstore.OpenHistory(at("history.jsonl"))
	fail("history", err)
	// A cap that no run reaches, so no row leaves the file before the checks read it.
	sent, err := logstore.OpenSentLog(at("commlog.jsonl"), 8<<30)
	fail("communication log", err)
	up, err := logstore.OpenUptime(at("uptime.jsonl"))
	fail("uptime", err)
	saves, err := logstore.OpenSaveLog(at("saves.jsonl"))
	fail("settings saves", err)
	a, err := app.New(cfg, at("config.yaml"), hist, sent, false)
	fail("new", err)
	a.SetUptime(up)
	a.SetSettingsSaves(saves)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM)
	defer stop()
	ran := make(chan struct{})
	go func() { a.Run(ctx); close(ran) }()

	mux := http.NewServeMux()
	mux.HandleFunc("/mem", func(w http.ResponseWriter, _ *http.Request) {
		runtime.GC()
		debug.FreeOSMemory()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		var ru syscall.Rusage
		_ = syscall.Getrusage(syscall.RUSAGE_SELF, &ru)
		cpu := time.Duration(ru.Utime.Nano() + ru.Stime.Nano())
		_ = json.NewEncoder(w).Encode(probeOut{runtime.NumGoroutine(), ms.HeapAlloc, rss(), cpu})
	})
	mux.HandleFunc("/stacks", func(w http.ResponseWriter, _ *http.Request) { _ = pprof.Lookup("goroutine").WriteTo(w, 1) })
	go func() { fail("probe", http.ListenAndServe(probe, mux)) }()

	srv := &http.Server{Addr: addr, Handler: a.Handler(web.FS), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_ = srv.Shutdown(sctx)
	}()
	ln, err := net.Listen("tcp", addr)
	fail("listen", err)
	if err := srv.Serve(app.KeepAliveListener(ln)); err != nil && !strings.Contains(err.Error(), "Server closed") {
		fail("serve", err)
	}
	select {
	case <-ran:
	case <-time.After(8 * time.Second):
	}
}

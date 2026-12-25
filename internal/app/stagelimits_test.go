package app

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"github.com/sethdotfm/sode/web"
)

func setStage[T any](t *testing.T, v *T, to T) {
	t.Helper()
	was := *v
	*v = to
	t.Cleanup(func() { *v = was })
}

// fullBackup is a server, a session of its Administrator and a Back up everything file.
func fullBackup(t *testing.T) (a *App, srv *httptest.Server, tok string, file []byte) {
	t.Helper()
	_, file = backupOf(t, true)
	a, _, tok = importApp(t)
	srv = httptest.NewServer(a.Handler(web.FS))
	t.Cleanup(srv.Close)
	return a, srv, tok, file
}

// sendCheck sends body to the import check. A plain reader gives no Content-Length.
func sendCheck(t *testing.T, srv *httptest.Server, tok string, body io.Reader) (int, string) {
	t.Helper()
	r, _ := http.NewRequest("POST", srv.URL+"/api/import", body)
	r.Header.Set("Content-Type", "application/zip")
	r.Header.Set(sessionHeader, tok)
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(b)
}

func TestLargeImportsRunOneAtATime(t *testing.T) {
	a, srv, tok, file := fullBackup(t)
	setStage(t, &stageWait, 100*time.Millisecond)
	pr, pw := io.Pipe()
	first := make(chan int, 1)
	go func() { code, _ := sendCheck(t, srv, tok, pr); first <- code }()
	pw.Write(file[:10])
	for i := 0; len(a.stageSlot) == 0 && i < 100; i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if code, body := sendCheck(t, srv, tok, bytes.NewReader(file)); code != 409 || !strings.Contains(body, `"busy"`) {
		t.Errorf("a second import: %d %s", code, body)
	}
	pw.Write(file[10:])
	pw.Close()
	if code := <-first; code != 200 {
		t.Errorf("the first import: %d", code)
	}
	if code, body := sendCheck(t, srv, tok, bytes.NewReader(file)); code != 200 {
		t.Errorf("after the first: %d %s", code, body)
	}
}

func TestLargeImportNeedsRoomOnTheDisk(t *testing.T) {
	_, srv, tok, file := fullBackup(t)
	for name, c := range map[string]struct {
		free int64
		body func() io.Reader
		want int
	}{
		"length, no room":    {stageReserve + int64(len(file)), func() io.Reader { return bytes.NewReader(file) }, 507},
		"length, room":       {stageReserve + 3*int64(len(file)), func() io.Reader { return bytes.NewReader(file) }, 200},
		"no length, no room": {stageReserve - 1, func() io.Reader { return iotest.OneByteReader(bytes.NewReader(file)) }, 507},
		"no length, room":    {stageReserve, func() io.Reader { return iotest.DataErrReader(bytes.NewReader(file)) }, 200},
	} {
		setStage(t, &stageFree, func(string) (int64, bool) { return c.free, true })
		if code, body := sendCheck(t, srv, tok, c.body()); code != c.want {
			t.Errorf("%s: %d %.200s, want %d", name, code, body, c.want)
		}
	}
}

// The disk can fill while the file comes, also from its unpacked files.
func TestLargeImportStopsWhenTheDiskFills(t *testing.T) {
	a, _, _, file := fullBackup(t)
	for stop := range 3 {
		looks := 0
		setStage(t, &stageFree, func(string) (int64, bool) {
			looks++
			if looks > stop {
				return 0, true
			}
			return 1 << 40, true
		})
		_, done, err := a.stageImport(bytes.NewReader(file))
		done()
		if err == nil || !strings.Contains(err.Error(), "free space") {
			t.Errorf("full at look %d: %v", stop+1, err)
		}
	}
}

func TestLargeImportEndsWhenNoDataComes(t *testing.T) {
	_, srv, tok, file := fullBackup(t)
	setStage(t, &stageIdle, 300*time.Millisecond)
	pr, pw := io.Pipe()
	go pw.Write(file[:10])
	at := time.Now()
	if code, body := sendCheck(t, srv, tok, pr); code != 408 || time.Since(at) > 5*time.Second {
		t.Errorf("a file that stops: %d %s after %v", code, body, time.Since(at))
	}
	pw.Close()

	// A slow file that goes on takes longer than the limit.
	setStage(t, &stageStep, 100)
	pr, pw = io.Pipe()
	go func() {
		part := len(file) / 8
		for i := range 8 {
			time.Sleep(80 * time.Millisecond)
			pw.Write(file[i*part : (i+1)*part])
		}
		pw.Write(file[8*part:])
		pw.Close()
	}()
	at = time.Now()
	if code, body := sendCheck(t, srv, tok, pr); code != 200 || time.Since(at) < stageIdle {
		t.Errorf("a slow file: %d %.200s after %v", code, body, time.Since(at))
	}
}

// The restore in the setup wizard and a Sode with no config file use the same limits.
func TestEveryLargeImportHasTheLimits(t *testing.T) {
	_, srv, tok, file := fullBackup(t)
	fresh := setupApp(t)
	_, key := restoreKey(t, fresh)
	fsrv := httptest.NewServer(fresh.Handler(web.FS))
	defer fsrv.Close()
	// SODE_CONFIG not set.
	cfg := config.Defaults()
	cfg.Normalize()
	hist, _ := logstore.OpenHistory("")
	env, err := New(cfg, "", hist, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	esrv := httptest.NewServer(env.Handler(web.FS))
	defer esrv.Close()
	setStage(t, &stageFree, func(string) (int64, bool) { return 0, true })
	for name, c := range map[string]struct{ url, header, key string }{
		"check": {srv.URL + "/api/import", sessionHeader, tok}, "apply": {srv.URL + "/api/import/apply", sessionHeader, tok},
		"restore":   {fsrv.URL + "/api/setup/restore", setupKeyHeader, key},
		"env check": {esrv.URL + "/api/import", sessionHeader, ""}, "env apply": {esrv.URL + "/api/import/apply", sessionHeader, ""},
	} {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		plan, _ := mw.CreateFormField("plan")
		json.NewEncoder(plan).Encode(importReq{Mode: importAdd})
		f, _ := mw.CreateFormFile("file", "export.zip")
		f.Write(file)
		mw.Close()
		r, _ := http.NewRequest("POST", c.url, &buf)
		r.Header.Set("Content-Type", mw.FormDataContentType())
		r.Header.Set(c.header, c.key)
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 507 {
			t.Errorf("%s: %d %.200s", name, res.StatusCode, b)
		}
	}
}

func TestNewestRestoreUploadGetsTheSlot(t *testing.T) {
	_, _, _, file := fullBackup(t)
	a := setupApp(t)
	owner, key := restoreKey(t, a)
	srv := httptest.NewServer(a.Handler(web.FS))
	defer srv.Close()
	setStage(t, &stageWait, 3*time.Second)
	type answer struct {
		code int
		body string
	}
	send := func(key string, file io.Reader) answer {
		pr, pw := io.Pipe()
		mw := multipart.NewWriter(pw)
		go func() {
			plan, _ := mw.CreateFormField("plan")
			json.NewEncoder(plan).Encode(restoreReq{})
			f, _ := mw.CreateFormFile("file", "backup.zip")
			io.Copy(f, file)
			mw.Close()
			pw.Close()
		}()
		r, _ := http.NewRequest("POST", srv.URL+"/api/setup/restore", pr)
		r.Header.Set("Content-Type", mw.FormDataContentType())
		r.Header.Set(setupKeyHeader, key)
		res, err := http.DefaultClient.Do(r)
		if err != nil {
			return answer{0, err.Error()}
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return answer{res.StatusCode, string(b)}
	}
	// slow starts an upload that stops after some bytes, and returns when it has the slot.
	slow := func(key string) chan answer {
		was := a.restoring.Load()
		pr, pw := io.Pipe()
		t.Cleanup(func() { pw.Close() })
		out := make(chan answer, 1)
		go func() { out <- send(key, pr) }()
		pw.Write(file[:10])
		for i := 0; (a.restoring.Load() == was || len(a.stageSlot) == 0) && i < 200; i++ {
			time.Sleep(10 * time.Millisecond)
		}
		return out
	}
	ended := func(what string, c chan answer) {
		t.Helper()
		select {
		case got := <-c:
			// The client can see the closed connection before the answer, since it still sends.
			if got.code != 0 && (got.code != 409 || !strings.Contains(got.body, "upload_ended")) {
				t.Errorf("%s: %d %s", what, got.code, got.body)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%s: the first upload goes on", what)
		}
	}
	first := slow(key)
	if got := send("wrong", bytes.NewReader(file)); got.code != 403 {
		t.Errorf("a wrong key: %d %s", got.code, got.body)
	}
	if len(first) != 0 {
		t.Error("a request with a wrong key ended the upload")
	}
	second := slow(key)
	ended("a newer upload", first)

	taker := &client{ip: "10.0.0.8", send: make(chan []byte, 4096)}
	register(a, taker)
	if err := a.setupClaim(taker, true, ""); err != nil {
		t.Fatal(err)
	}
	ended("Take control", second)
	key, err := a.setupRestoreKey(taker)
	if err != nil {
		t.Fatal(err)
	}
	third := slow(key)
	a.setupLeft(taker)
	ended("a browser that left", third)

	if key, err = a.setupRestoreKey(owner); err != nil {
		t.Fatal(err)
	}
	fourth := slow(key)
	if got := send(key, bytes.NewReader(file)); got.code != 200 {
		t.Errorf("the newest: %d %.200s", got.code, got.body)
	}
	ended("the last restore", fourth)
}

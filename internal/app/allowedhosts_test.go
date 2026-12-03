package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

// A DNS rebinding page reaches Sode under its own host name. With allowed hosts set, Sode answers only its own names.
func TestAllowedHostsRefuseOtherHostNames(t *testing.T) {
	a := newTestApp(t)
	a.SetAllowedHosts([]string{"sode.example", "::1"})
	h := a.Handler(fstest.MapFS{"index.html": {Data: []byte("sode")}})
	do := func(host, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	for _, c := range []struct {
		host, path string
		code       int
	}{
		{"sode.example", "/", http.StatusOK},
		{"SODE.example:8080", "/", http.StatusOK},
		{"[::1]:8080", "/", http.StatusOK},
		{"evil.example", "/", http.StatusForbidden},
		{"evil.example:8080", "/ws", http.StatusForbidden},
		{"evil.example", "/api/v1/status", http.StatusForbidden},
		{"evil.example", "/healthz", http.StatusOK},
		{"evil.example", "/api/health", http.StatusServiceUnavailable}, // open, and no router link in this test
	} {
		if w := do(c.host, c.path); w.Code != c.code {
			t.Errorf("%s%s: %d, want %d (%s)", c.host, c.path, w.Code, c.code, strings.TrimSpace(w.Body.String()))
		}
	}
	if w := do("evil.example", "/api/v1/status"); !strings.Contains(w.Body.String(), `"host_not_allowed"`) {
		t.Errorf("API refusal body %s", w.Body.String())
	}

	open := newTestApp(t).Handler(fstest.MapFS{"index.html": {Data: []byte("sode")}})
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Host = "any.example"
	w := httptest.NewRecorder()
	open.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Errorf("no allowed hosts refused any.example: %d", w.Code)
	}
}


package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A Push that stops part way has changed the panels before the failed one. The error names them.
func TestPushStoppedPartWayNamesThePanelsItChanged(t *testing.T) {
	a := panelsApp(t)
	ana := userKey(t, a, "Ana")
	src := makePanel(t, a, ana, `{"name":"Source","rows":2,"cols":2,"cells":[{"r":1,"c":1,"kind":"take"}]}`)
	first := makePanel(t, a, ana, `{"name":"First"}`)
	second := makePanel(t, a, ana, `{"name":"Second"}`)
	last := makePanel(t, a, ana, `{"name":"Last"}`)
	set := apiBody(t, apiSend(a, "POST", "/api/v1/panel-sets", ana, `{"name":"All","scope":"me","panels":["`+first+`","`+second+`","`+last+`"]}`))["id"].(string)

	// A directory in place of the file: the write of this panel fails.
	file := filepath.Join(filepath.Dir(a.cfgPath), "panels", second+".yaml")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(file, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ path, body string }{
		{"/api/v1/panels/" + src + "/push", `{"targets":["` + first + `","` + second + `","` + last + `"]}`},
		{"/api/v1/panel-sets/" + set + "/push", ``},
	} {
		was, lastWas := mustPanel(t, a, first).Rev, mustPanel(t, a, last).Rev
		rec := apiSend(a, "POST", c.path, ana, c.body)
		if rec.Code != 500 {
			t.Fatalf("%s: %d %s", c.path, rec.Code, rec.Body)
		}
		got := apiBody(t, rec)
		pushed, _ := got["pushed"].([]any)
		if len(pushed) != 1 || got["failed"] != second || got["error"].(map[string]any)["code"] != "internal" || strings.Contains(rec.Body.String(), ".yaml") {
			t.Fatalf("%s: %s", c.path, rec.Body)
		}
		one := pushed[0].(map[string]any)
		if now := mustPanel(t, a, first); one["panel"] != first || one["rev"] != float64(now.Rev) || now.Rev != was+1 || one["checkpoint"] == "" {
			t.Errorf("%s: pushed %v, the panel has rev %d (was %d)", c.path, one, now.Rev, was)
		}
		if mustPanel(t, a, last).Rev != lastWas {
			t.Errorf("%s: went on after the failure", c.path)
		}
	}
}

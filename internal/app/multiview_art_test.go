package app

import (
	"encoding/json"
	"fmt"
	"testing"
)

// A pip shows the artwork of any source that is on it, so the panel read has the Default artwork of every source.
func TestMultiviewReadHasEverySourceDefault(t *testing.T) {
	a := panelsApp(t)
	ana, cy := userKey(t, a, "Ana"), userKey(t, a, "Cy")
	for _, d := range []string{`{"kind":"source","n":9,"art":"icon:mic"}`, `{"kind":"destination","n":3,"art":"icon:tv"}`} {
		if rec := apiSend(a, "PUT", "/api/v1/default-artwork", cy, d); rec.Code != 200 {
			t.Fatalf("set %s: %d %s", d, rec.Code, rec.Body.String())
		}
	}
	for _, c := range []struct {
		name, multiview, page string
		want                  int
	}{
		{"a pip", "true", `,"page":"cams"`, 1},
		{"Multiview off", "false", `,"page":"cams"`, 0},
		{"no pip", "true", ``, 0},
	} {
		id := makePanel(t, a, ana, fmt.Sprintf(`{"name":"Wall","settings":{"multiview":%s},"pages":[
			{"id":"wall","cells":[{"kind":"destination","n":1,"r":1,"c":1%s}]},{"id":"cams","cells":[]}]}`, c.multiview, c.page))
		ds := apiBody(t, apiDo(a, "GET", "/api/v1/panels/"+id, ana, nil))["artDefaults"].([]any)
		if len(ds) != c.want {
			got, _ := json.Marshal(ds)
			t.Errorf("%s: %s", c.name, got)
		} else if c.want == 1 && ds[0].(map[string]any)["art"] != "icon:mic" {
			t.Errorf("%s: %v", c.name, ds[0])
		}
	}
}

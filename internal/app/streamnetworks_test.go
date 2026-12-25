package app

import (
	"net/http"
	"testing"
	"time"
)

// An open stream of a panel's key ends when the panel's allowed networks no longer have its address.
func TestStreamEndsOutsideItsNetworks(t *testing.T) {
	a, _ := clientApp(t)
	cy := userKey(t, a, "Cy")
	id := makePanel(t, a, cy, apiPanel+`}`)
	key := apiTestKey(t, a, keyOwner{Kind: actorClient, Name: panelClientName(id)}, "Wall", time.Time{})
	srv := strmServer(t, a)
	s := strmDial(t, srv, key, "status")
	s.next()
	mine := strmDial(t, srv, cy, "status")
	mine.next()
	held := &apiCtx{IP: "10.1.1.1", Panel: id}
	k, _, _ := a.keys.find(key, time.Now())
	held.Key = &k

	nets := func(list string) {
		t.Helper()
		if rec := apiSend(a, "PUT", "/api/v1/panels/"+id+"/networks", cy, `{"networks":[`+list+`]}`); rec.Code != http.StatusOK {
			t.Fatalf("networks: %d %s", rec.Code, rec.Body)
		}
	}
	nets(`"127.0.0.0/8","10.1.1.0/24"`)
	if m := s.next(); m.T != "snapshot" && m.T != "status" {
		t.Fatalf("frame %+v", m)
	}
	if !a.streamKeyLive(held) {
		t.Error("the instance stream ends inside the networks")
	}
	nets(`"192.0.2.0/24"`)
	rvkClosed(t, s)
	if a.streamKeyLive(held) {
		t.Error("the instance stream goes on outside the networks")
	}
	select {
	case _, ok := <-mine.in:
		if !ok {
			t.Error("a user's stream closed too")
		}
	default:
	}
}

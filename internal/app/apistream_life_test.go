package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

func lifeCommit(t *testing.T, a *App, mut func(*config.Config)) {
	t.Helper()
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	if err := a.commit(func(c *config.Config) error { mut(c); return nil }, commitOpts{}); err != nil {
		t.Fatal(err)
	}
}

func lifeTally(t *testing.T, a *App, topics string) *strmConn {
	t.Helper()
	s := strmDial(t, strmServer(t, a), botKey(t, a), topics)
	s.next() // hello
	for range strings.Split(topics, ",") {
		s.next()
	}
	return s
}

// broadcast needs a.mu, as its production callers hold it.
func lifeBroadcast(a *App, v any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.broadcast(v)
}

func TestStreamFollowsRightsChange(t *testing.T) {
	a, _ := apiTestApp(t, nil)
	s := lifeTally(t, a, "tally")
	lifeBroadcast(a, deltaMsg{T: "tally", U: []routeChange{{7, 1, 5}}})
	strmWantType(t, s.next(), "tally", "tally")

	lifeCommit(t, a, func(c *config.Config) { c.APIClients[0].Rights = viewRights(config.VisHidden) })
	lifeBroadcast(a, deltaMsg{T: "tally", U: []routeChange{{7, 1, 5}}})
	s.quiet(300 * time.Millisecond)
	lifeBroadcast(a, deltaMsg{T: "tally", U: []routeChange{{2, 1, 1}}})
	strmWantType(t, s.next(), "tally", "tally")
}

func lifeEnded(t *testing.T, a *App, s *strmConn, want string) {
	t.Helper()
	rvkClosed(t, s)
	deadline := time.Now().Add(5 * time.Second * raceSlowdown)
	for time.Now().Before(deadline) {
		for _, e := range logged(t, a) {
			if e.Why == "streamDisconnect" && strings.Contains(e.Note, want) {
				return
			}
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no streamDisconnect row mentioning %q: %+v", want, logged(t, a))
}

func TestStreamEndsWhenScopeLost(t *testing.T) {
	a, _ := apiTestApp(t, nil)
	defer startLog(t, a)()
	s := lifeTally(t, a, "tally")
	lifeCommit(t, a, func(c *config.Config) { c.APIClients[0].Scopes = []string{config.ScopeNames} })
	lifeEnded(t, a, s, "scopes changed")
}

func TestStreamEndsWhenLogScopeRemoved(t *testing.T) {
	a, _ := apiTestApp(t, func(c *config.Config) {
		c.APIClients[0].Scopes = append(c.APIClients[0].Scopes, config.ScopeLog)
	})
	defer startLog(t, a)()
	s := lifeTally(t, a, "status")
	lifeCommit(t, a, func(c *config.Config) {
		c.APIClients[0].Scopes = []string{config.ScopeNames, config.ScopeTally, config.ScopeStatus}
	})
	lifeEnded(t, a, s, "scopes changed")
}

func TestStreamEndsWhenGuestOff(t *testing.T) {
	a, _ := apiTestApp(t, func(c *config.Config) {
		c.API.GuestEnabled = true
		c.GuestAPIScopes = []string{config.ScopeTally}
	})
	defer startLog(t, a)()
	s := strmDial(t, strmServer(t, a), "", "tally")
	s.next()
	s.next()
	lifeCommit(t, a, func(c *config.Config) { c.API.GuestEnabled = false })
	lifeEnded(t, a, s, "the keyless API is off")
}

func TestStreamSlowDropSaysWhy(t *testing.T) {
	a, _ := apiTestApp(t, nil)
	defer startLog(t, a)()
	s := lifeTally(t, a, "tally")
	// The writer drains the queue without mu, so no fixed burst is sure to outrun it.
	deadline := time.Now().Add(5 * time.Second * raceSlowdown)
	for dropped := false; !dropped; {
		if time.Now().After(deadline) {
			t.Fatal("the stream kept up with every burst and was never dropped")
		}
		a.mu.Lock()
		for range 1000 {
			a.broadcast(deltaMsg{T: "tally", U: []routeChange{{2, 1, 1}}})
		}
		dropped = len(a.streams) == 0
		a.mu.Unlock()
	}
	lifeEnded(t, a, s, "too slow")
}

func lifeWantOver(t *testing.T, a *App, key string) {
	t.Helper()
	_, resp, _, cancel, err := strmDialRaw(strmServer(t, a), key, "tally")
	defer cancel()
	if err == nil || resp == nil || resp.StatusCode != 429 {
		t.Fatalf("want 429 over the cap, got %v %v", resp, err)
	}
}

func TestStreamCapsPerKey(t *testing.T) {
	a, _ := apiTestApp(t, nil)
	srv := strmServer(t, a)
	old := apiStreamMaxPerAddr
	apiStreamMaxPerAddr = 100
	defer func() { apiStreamMaxPerAddr = old }()
	key := botKey(t, a)
	for range apiStreamMaxPerKey {
		strmDial(t, srv, key, "tally")
	}
	lifeWantOver(t, a, key)
	strmDial(t, srv, botKey(t, a), "tally") // another key is not held back
}

// A names stream on a router that is then removed ends, and says why.
func TestStreamEndsWhenItsRouterIsRemoved(t *testing.T) {
	a, _ := apiTestApp(t, nil)
	defer startLog(t, a)()
	addRouter(t, a, fileRouterB, "B", map[int]string{1: "B CAM"}, map[int]string{})
	s := strmDial(t, strmServer(t, a), botKey(t, a), "names&router="+fileRouterB)
	strmWantType(t, s.next(), "hello", "")
	strmWantType(t, s.next(), "snapshot", "names")
	a.cfgMu.Lock()
	err := a.commit(func(c *config.Config) error { c.Routers = c.Routers[:1]; return nil }, commitOpts{})
	a.cfgMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	lifeEnded(t, a, s, "router was removed")
}

// History covers every router, so with two routers its hello carries no one numberOffset.
func TestStreamHelloOffsetOnlyForOneRouter(t *testing.T) {
	a, _ := apiTestApp(t, nil)
	key := botKey(t, a)
	srv := strmServer(t, a)
	hello := func(topics string) map[string]any {
		s := strmDial(t, srv, key, topics)
		m := s.next()
		strmWantType(t, m, "hello", "")
		var d map[string]any
		if err := json.Unmarshal(m.Data, &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	if _, ok := hello("history")["numberOffset"]; !ok {
		t.Error("one router: history hello lost numberOffset")
	}
	addRouter(t, a, fileRouterB, "B", nil, nil)
	if d := hello("history"); d["numberOffset"] != nil {
		t.Errorf("two routers: history hello carries numberOffset %v", d["numberOffset"])
	}
	if _, ok := hello("names&router=" + fileRouterB)["numberOffset"]; !ok {
		t.Error("two routers: names hello lost numberOffset")
	}
}

func TestStreamCapsPerAddress(t *testing.T) {
	a, _ := apiTestApp(t, nil)
	srv := strmServer(t, a)
	for range apiStreamMaxPerAddr {
		strmDial(t, srv, botKey(t, a), "tally")
	}
	lifeWantOver(t, a, botKey(t, a))
}

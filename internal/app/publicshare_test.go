package app

import (
	"fmt"
	"testing"
	"time"
)

// Past the cap of Public keys, the address with the most keys loses one. A page with one key keeps it.
func TestPastTheCapTheBusiestAddressLosesAKey(t *testing.T) {
	a, _ := clientApp(t)
	id := makePanel(t, a, userKey(t, a, "Cy"), publicPanel+`}`)
	ask := func(peer string) string {
		t.Helper()
		rec := askPublic(a, peer, id)
		if rec.Code != 201 {
			t.Fatalf("ask: %d %s", rec.Code, rec.Body)
		}
		return apiBody(t, rec)["key"].(string)
	}
	page := ask("10.1.1.1:5000")
	first := ask("10.1.1.2:5000")
	for range publicKeyMax - 2 {
		ask("10.1.1.2:5000")
	}
	again := ask("10.1.1.1:5000") // the page renews
	ask("10.1.1.3:5000")
	for what, k := range map[string]string{"first": page, "renewed": again} {
		if rec := apiSend(a, "GET", "/api/v1/panels/"+id, k, ""); rec.Code != 200 {
			t.Errorf("the page's %s key: %d %s", what, rec.Code, rec.Body)
		}
	}
	wantErr(t, apiSend(a, "GET", "/api/v1/panels/"+id, first, ""), 401, "key_revoked")
}

func beatAll(t *testing.T, m *panelMon, id, addr, prefix string, n int) (ok int) {
	t.Helper()
	for i := range n {
		if _, err := m.beat(id, fmt.Sprintf("%s%d", prefix, i), fmt.Sprintf("%s-key%d", prefix, i/monPublicPerKey), addr); err == nil {
			ok++
		}
	}
	return ok
}

func known(m *panelMon, id, device string) bool {
	for _, in := range m.instances(id) {
		if in.Device == device {
			return true
		}
	}
	return false
}

func TestPublicSlotsAreSharedBetweenAddresses(t *testing.T) {
	a, _ := monApp(t)
	m := a.mon
	const id = "p-00000001"
	if n := beatAll(t, m, id, "10.0.0.1", "x", monPublicMax+5); n != monPublicMax {
		t.Fatalf("%d Public instances", n)
	}
	if _, err := m.beat(id, "Lobby", "lobby-key", "10.0.0.2"); err != nil {
		t.Fatalf("another address gets no slot: %v", err)
	}
	if n := beatAll(t, m, id, "10.0.0.1", "y", 5); n != 0 || !known(m, id, "Lobby") {
		t.Fatalf("the busy address took %d slots back; Lobby known: %v", n, known(m, id, "Lobby"))
	}
}

func TestLostPublicInstanceGivesItsSlot(t *testing.T) {
	a, clk := monApp(t)
	m := a.mon
	const id = "p-00000001"
	for i := range monPublicMax {
		if _, err := m.beat(id, fmt.Sprintf("v%d", i), fmt.Sprintf("k%d", i), fmt.Sprintf("10.0.1.%d", i)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.beat(id, "Lobby", "lobby-key", "10.0.0.2"); err == nil {
		t.Fatal("a live instance lost its slot to an address with as many")
	}
	if err := m.setWatchInst("Cy", id, "v0", true); err != nil {
		t.Fatal(err)
	}
	clk.advance(monMiss + time.Second)
	m.sweep(clk.now())
	if _, err := m.beat(id, "Lobby", "lobby-key", "10.0.0.2"); err != nil {
		t.Fatalf("no slot of a lost instance: %v", err)
	}
	if !known(m, id, "v0") {
		t.Error("a watched instance lost its slot")
	}
}

func TestPublicInstancesLeaveTheOthersTheirSlots(t *testing.T) {
	a, _ := monApp(t)
	m := a.mon
	const id = "p-00000001"
	beatAll(t, m, id, "10.0.0.1", "x", monPublicMax)
	for i := range monDevices {
		if _, err := m.beat(id, fmt.Sprintf("k%d", i), "", "10.0.0.3"); err != nil {
			t.Fatalf("signed-in instance %d: %v", i, err)
		}
	}
	if _, err := m.beat(id, "more", "", "10.0.0.3"); err == nil {
		t.Error("no cap for signed-in instances")
	}
	// A signed-in page under a name that a Public page used is a signed-in instance from then on.
	b, _ := monApp(t)
	b.mon.beat(id, "Lobby", "key", "10.0.0.1")
	b.mon.beat(id, "Lobby", "", "10.0.0.3")
	if n := b.mon.liveCount(id, true); n != 1 {
		t.Errorf("%d signed-in instances", n)
	}
}

// The streams of Public pages do not use up the streams of a panel's own keys at the same address.
func TestPublicStreamsAreCountedApart(t *testing.T) {
	was := apiStreamMaxPanelPerAddr
	apiStreamMaxPanelPerAddr = 1
	t.Cleanup(func() { apiStreamMaxPanelPerAddr = was })
	a, _ := clientApp(t)
	id := makePanel(t, a, userKey(t, a, "Cy"), publicPanel+`}`)
	srv := strmServer(t, a)
	pub := strmDial(t, srv, publicKeyOf(t, a, id), "status")
	pub.next()
	key := apiTestKey(t, a, keyOwner{Kind: actorClient, Name: panelClientName(id)}, "Wall", time.Time{})
	if m := strmDial(t, srv, key, "status").next(); m.T != "hello" {
		t.Fatalf("frame %+v", m)
	}
}

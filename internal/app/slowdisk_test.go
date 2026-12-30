package app

import (
	"testing"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/swp08"
)

// A disk that does not answer holds only the write itself. The hello, the tick, router messages and the send of a take
// need App.mu. So no reader under App.mu waits for a store that is in its write.
func TestSlowDiskStopsNoTake(t *testing.T) {
	a, f := protectApp(t)
	defer startLog(t, a)()
	uid := a.firstUnit().uid()
	if err := a.protects.put(protectRec{Router: uid, Dst: 3, Levels: []int{1}}); err != nil {
		t.Fatal(err)
	}
	p, err := a.panels.Insert(Panel{Name: "Desk"}, 10, nil, nil, func(*Panel) error { return nil })
	if err != nil {
		t.Fatal(err)
	}

	// Each store as it is while its write waits, with the next change behind it.
	silent := make(chan struct{})
	a.protects.fileMu.Lock()
	a.mon.fileMu.Lock()
	a.panels.Lock()
	a.inbox.Lock()
	go a.disk.Do(func() { <-silent })
	ended := make(chan struct{}, 3)
	go func() { a.protects.put(protectRec{Router: uid, Dst: 4, Levels: []int{1}}); ended <- struct{}{} }()
	go func() { a.mon.setWatchInst("ana", p.ID, "", true); ended <- struct{}{} }()
	go func() { a.panels.replace(p); ended <- struct{}{} }()

	done := make(chan struct{})
	go func() {
		defer close(done)
		page := a.readHello()
		a.mu.Lock()
		a.hello(page)
		a.mon.watchersOf(p.ID, "", false)
		a.panels.Get(p.ID)
		a.panels.list()
		a.inbox.cards(nil)
		a.mu.Unlock()
		f.seed(3, 7, 0)
		a.tieChanges.set("t1", time.Now(), false)
		for range 5 {
			a.flush()
		}
		if _, err := a.sendTracked(f.u, f.u.ext, swp08.ExtConnect(0, 0, 3, 5), swp08.Why{Reason: swp08.ReasonTake}); err != nil {
			t.Errorf("send: %v", err)
		}
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("a take waits for the disk")
	}
	a.inbox.Unlock()
	a.panels.Unlock()
	a.mon.fileMu.Unlock()
	a.protects.fileMu.Unlock()
	close(silent)
	for range 3 {
		<-ended
	}
	<-done
	if _, ok := a.protects.get(uid, 4); !ok || !a.mon.watching("ana", p.ID) {
		t.Error("a change that waited for the disk is lost")
	}
}

// Tie line changes go on during a write, and a failed write runs again later, not on each tick.
func TestTieChangesWriteAgainAfterAFailure(t *testing.T) {
	cfgPath := t.TempDir() + "/config.yaml"
	s := loadTieChanges(cfgPath)
	path := s.path
	ties := []config.TieLine{{ID: "t1"}, {ID: "t2"}}
	s.set("t1", time.Now(), false)
	if !s.due() || s.due() {
		t.Fatal("want one write at a time")
	}
	s.path = "/dev/null/no/x.yaml"
	s.write(ties)
	if s.due() {
		t.Fatal("a failed write runs again at once")
	}
	s.retry = time.Time{}
	s.path = path
	if !s.due() {
		t.Fatal("a failed write is forgotten")
	}
	s.write(ties)
	if _, ok := loadTieChanges(cfgPath).stamp["t1"]; !ok || s.due() {
		t.Fatal("the later write did not save t1, or there is one more to do")
	}
}

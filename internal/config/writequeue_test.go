package config

import (
	"testing"
	"time"
)

func TestWriteQueueLetsCallersGoOn(t *testing.T) {
	var w WriteQueue
	free := make(chan struct{})
	var got []int
	if w.Do(func() { <-free; got = append(got, 0) }) {
		t.Fatal("a write that did not end reads as done")
	}
	start := time.Now()
	for i := 1; i < 20; i++ {
		w.Do(func() { got = append(got, i) })
	}
	if d := time.Since(start); d > diskWait {
		t.Fatalf("19 more writes waited %v", d)
	}
	close(free)
	for !w.Do(func() {}) {
		time.Sleep(time.Millisecond)
	}
	for i, n := range got {
		if i != n {
			t.Fatalf("order %v", got)
		}
	}
	if len(got) != 20 {
		t.Fatalf("%d writes ran, want 20", len(got))
	}
}

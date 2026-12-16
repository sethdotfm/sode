package filestore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type rec struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
}

func newRecs(dir string) *YAMLDir[rec] {
	d := &YAMLDir[rec]{}
	d.Init(Spec[rec]{
		Prefix: "r-",
		IDOf:   func(r *rec) *string { return &r.ID },
		NameOf: func(r rec) string { return r.Name },
		PathOf: func(dir string, r rec) string { return filepath.Join(dir, r.ID+".yaml") },
	})
	d.SetDir(dir)
	return d
}

func TestYAMLDirRoundTrip(t *testing.T) {
	dir := t.TempDir()
	d := newRecs(dir)
	full := errors.New("full")
	save := func(r *rec) error { return d.WriteLocked(*r) }
	b, err := d.Insert(rec{Name: "b"}, 2, full, nil, save)
	if err != nil || !strings.HasPrefix(b.ID, "r-") {
		t.Fatalf("insert %v %v", b, err)
	}
	if _, err := d.InsertAs(rec{ID: "r-0000000a", Name: "A"}, 2, full, nil, save); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Insert(rec{Name: "c"}, 2, full, nil, save); err != full {
		t.Fatalf("over the limit: %v", err)
	}
	if got := d.Sorted(nil); len(got) != 2 || got[0].Name != "A" || got[1].Name != "b" {
		t.Fatalf("sorted %v", got)
	}

	again := newRecs(dir)
	if err := again.LoadDir(dir, func(_, id string, _ []byte, err error) (rec, bool) {
		return rec{ID: id}, err == nil
	}); err != nil {
		t.Fatal(err)
	}
	again.Lock()
	n := again.LenLocked()
	again.Unlock()
	if n != 2 {
		t.Fatalf("loaded %d", n)
	}

	if ok, err := d.Remove(b.ID, nil); !ok || err != nil {
		t.Fatalf("remove %v %v", ok, err)
	}
	if _, err := os.Stat(d.Path(b)); !os.IsNotExist(err) {
		t.Fatalf("file stays: %v", err)
	}
	if _, ok := d.Get(b.ID); ok {
		t.Fatal("record stays in memory")
	}
}

// Package filestore holds the file plumbing that Sode's stores share: YAMLDir keeps one YAML file
// per record, and BlobDir keeps named bytes. File names, id formats and which files a store skips
// stay with each store.
//
// The lock rule of YAMLDir: a store runs several steps under its one lock with Lock and Unlock.
// Between the two calls, it calls only the methods whose names end in Locked, and Dir and Path.
// Dir and Path take no lock, so they are safe with or without it. Init, SetDir and LoadDir are for
// loading only. Every other method takes the lock itself, so never call one of them with the lock
// held. A store that is still loading, before any other goroutine can see it, can call the Locked
// methods without the lock.
//
// Get and Sorted take only the lock of the memory, which is never held for the disk. So they are safe with App.mu held,
// and during a write they give the record from before it. Never call another method that takes a lock with App.mu held.
//
// BlobDir's lock guards only its memory map, so a store can write bytes outside its own lock.
package filestore

import (
	"iter"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/sethdotfm/sode/internal/config"
	"gopkg.in/yaml.v3"
)

// Spec is what a store tells its YAMLDir about the records.
type Spec[T any] struct {
	Prefix string // id prefix, such as "p-"
	IDOf   func(*T) *string
	NameOf func(T) string
	// PathOf is the file of a record. A store that keeps several records to a file leaves it nil
	// and does not call the methods that write or remove one record's file.
	PathOf func(dir string, v T) string
}

// YAMLDir is what the panel, template, inbox and Checkpoint set stores share. That is a mutex, a
// directory ("" means memory only), the records by id, and the file work. Its zero value is not
// ready: call Init first.
type YAMLDir[T any] struct {
	mu   sync.Mutex   // held for a whole change, with its file work
	mem  sync.RWMutex // held to change by, after mu, and by a reader that does not hold mu. Never held for the disk.
	dir  string
	by   map[string]T
	spec Spec[T]
}

// Init gives the records their spec and an empty memory. The directory stays "" until SetDir.
func (d *YAMLDir[T]) Init(s Spec[T]) {
	d.spec = s
	d.by = map[string]T{}
}

// SetDir is for loading only, before the store is shared.
func (d *YAMLDir[T]) SetDir(dir string) { d.dir = dir }

// Dir is "" for a memory-only store.
func (d *YAMLDir[T]) Dir() string { return d.dir }

// Path is the file of v. It is "" for a memory-only store.
func (d *YAMLDir[T]) Path(v T) string {
	if d.dir == "" {
		return ""
	}
	return d.spec.PathOf(d.dir, v)
}

func (d *YAMLDir[T]) Lock()   { d.mu.Lock() }
func (d *YAMLDir[T]) Unlock() { d.mu.Unlock() }

func (d *YAMLDir[T]) Get(id string) (T, bool) {
	d.mem.RLock()
	defer d.mem.RUnlock()
	return d.GetLocked(id)
}

func (d *YAMLDir[T]) GetLocked(id string) (T, bool) {
	v, ok := d.by[id]
	return v, ok
}

func (d *YAMLDir[T]) LenLocked() int { return len(d.by) }

// AllLocked is the records in map order. The loop body can set or delete records, as in a range
// over a map.
func (d *YAMLDir[T]) AllLocked() iter.Seq2[string, T] {
	return func(yield func(string, T) bool) {
		for id, v := range d.by {
			if !yield(id, v) {
				return
			}
		}
	}
}

// SetLocked changes memory only. It writes no file.
func (d *YAMLDir[T]) SetLocked(id string, v T) {
	d.mem.Lock()
	d.by[id] = v
	d.mem.Unlock()
}

// DeleteLocked changes memory only. It removes no file.
func (d *YAMLDir[T]) DeleteLocked(id string) {
	d.mem.Lock()
	delete(d.by, id)
	d.mem.Unlock()
}

// Sorted is the records keep accepts, by lowercase name and then id.
func (d *YAMLDir[T]) Sorted(keep func(T) bool) []T {
	d.mem.RLock()
	out := make([]T, 0, len(d.by))
	for _, v := range d.by {
		if keep == nil || keep(v) {
			out = append(out, v)
		}
	}
	d.mem.RUnlock()
	slices.SortFunc(out, func(a, b T) int {
		if c := strings.Compare(strings.ToLower(d.spec.NameOf(a)), strings.ToLower(d.spec.NameOf(b))); c != 0 {
			return c
		}
		return strings.Compare(*d.spec.IDOf(&a), *d.spec.IDOf(&b))
	})
	return out
}

// LoadDir is for loading only, before the store is shared. accept gets the read error too, and
// decides whether to keep the record. The return value is the ReadDir error.
func (d *YAMLDir[T]) LoadDir(dir string, accept func(path, id string, raw []byte, readErr error) (T, bool)) error {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range ents {
		id, ok := strings.CutSuffix(e.Name(), ".yaml")
		if !ok || e.IsDir() {
			continue
		}
		path := filepath.Join(dir, e.Name())
		b, rerr := os.ReadFile(path)
		if v, ok := accept(path, id, b, rerr); ok {
			d.by[id] = v
		}
	}
	return nil
}

func (d *YAMLDir[T]) NewIDLocked() string {
	for {
		id := d.spec.Prefix + config.RandomHexID(4)
		if _, taken := d.by[id]; !taken {
			return id
		}
	}
}

// Insert gives v a new id. vet runs with the lock held. save must write the file and can change v.
func (d *YAMLDir[T]) Insert(v T, limit int, full error, vet func(T) error, save func(*T) error) (T, error) {
	var zero T
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.by) >= limit {
		return zero, full
	}
	if vet != nil {
		if err := vet(v); err != nil {
			return zero, err
		}
	}
	*d.spec.IDOf(&v) = d.NewIDLocked()
	if err := save(&v); err != nil {
		return zero, err
	}
	d.SetLocked(*d.spec.IDOf(&v), v)
	return v, nil
}

// InsertAs keeps v's id when it is free. Callers check the id's form.
func (d *YAMLDir[T]) InsertAs(v T, limit int, full error, vet func(T) error, save func(*T) error) (T, error) {
	var zero T
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(d.by) >= limit {
		return zero, full
	}
	if vet != nil {
		if err := vet(v); err != nil {
			return zero, err
		}
	}
	if _, taken := d.by[*d.spec.IDOf(&v)]; taken || *d.spec.IDOf(&v) == "" {
		*d.spec.IDOf(&v) = d.NewIDLocked()
	}
	if err := save(&v); err != nil {
		return zero, err
	}
	d.SetLocked(*d.spec.IDOf(&v), v)
	return v, nil
}

// PutLocked writes v and keeps it. A record that moves to another file leaves the old one.
func (d *YAMLDir[T]) PutLocked(v T) error {
	old, had := d.by[*d.spec.IDOf(&v)]
	if err := d.WriteLocked(v); err != nil {
		return err
	}
	if had && d.dir != "" && d.spec.PathOf != nil && d.spec.PathOf(d.dir, old) != d.spec.PathOf(d.dir, v) {
		os.Remove(d.spec.PathOf(d.dir, old))
	}
	d.SetLocked(*d.spec.IDOf(&v), v)
	return nil
}

// WriteLocked writes the file only; memory does not change. Memory-only stores write nothing.
func (d *YAMLDir[T]) WriteLocked(v T) error {
	if d.dir == "" {
		return nil
	}
	b, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	path := d.spec.PathOf(d.dir, v)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return config.AtomicWrite(path, b)
}

// Remove takes the lock. also runs under it, after the file is gone. The bool is false when there
// was no such record.
func (d *YAMLDir[T]) Remove(id string, also func(T)) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	v, ok := d.by[id]
	if !ok {
		return false, nil
	}
	if d.dir != "" {
		if err := os.Remove(d.spec.PathOf(d.dir, v)); err != nil && !os.IsNotExist(err) {
			return true, err
		}
	}
	if also != nil {
		also(v)
	}
	d.DeleteLocked(id)
	return true, nil
}

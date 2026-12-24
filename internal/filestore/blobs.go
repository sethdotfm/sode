package filestore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/sethdotfm/sode/internal/config"
)

// BlobDir holds named bytes as files under dir, or in memory when dir is "". Names use "/" and can nest. Ids,
// indexes, caps and lifetimes are each store's own; this is only the bytes. Its zero value is memory only.
type BlobDir struct {
	dir string
	mu  sync.Mutex // guards mem only: the inbox writes art outside its store lock
	mem map[string][]byte
}

// ErrBlobName is the error for a name that is not local to the folder.
var ErrBlobName = errors.New("blob name leaves its folder")

// SetDir is for loading only, before the store is shared.
func (b *BlobDir) SetDir(dir string) { b.dir = dir }

// Callers check their ids already; this keeps a missed check from reaching a file outside dir.
func (b *BlobDir) path(name string) (string, bool) {
	name = filepath.FromSlash(name)
	if !filepath.IsLocal(name) {
		return "", false
	}
	return filepath.Join(b.dir, name), true
}

func (b *BlobDir) Put(name string, data []byte) error {
	if b.dir == "" {
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.mem == nil {
			b.mem = map[string][]byte{}
		}
		b.mem[name] = data
		return nil
	}
	p, ok := b.path(name)
	if !ok {
		return ErrBlobName
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	return config.AtomicWrite(p, data)
}

func (b *BlobDir) Get(name string) ([]byte, bool) {
	if b.dir == "" {
		b.mu.Lock()
		defer b.mu.Unlock()
		d, ok := b.mem[name]
		return d, ok
	}
	p, ok := b.path(name)
	if !ok {
		return nil, false
	}
	d, err := os.ReadFile(p)
	return d, err == nil
}

// Size opens the file, so ok says that Get can read it.
func (b *BlobDir) Size(name string) (n int64, ok bool) {
	if b.dir == "" {
		d, ok := b.Get(name)
		return int64(len(d)), ok
	}
	p, ok := b.path(name)
	if !ok {
		return 0, false
	}
	f, err := os.Open(p)
	if err != nil {
		return 0, false
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || !fi.Mode().IsRegular() {
		return 0, false
	}
	return fi.Size(), true
}

// A name that is not there counts as deleted.
func (b *BlobDir) Del(name string) error {
	if b.dir == "" {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.mem, name)
		return nil
	}
	p, ok := b.path(name)
	if !ok {
		return ErrBlobName
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// DelPrefix removes the folder prefix and every name under it.
func (b *BlobDir) DelPrefix(prefix string) {
	if b.dir == "" {
		b.mu.Lock()
		defer b.mu.Unlock()
		for k := range b.mem {
			if strings.HasPrefix(k, prefix+"/") {
				delete(b.mem, k)
			}
		}
		return
	}
	if p, ok := b.path(prefix); ok {
		os.RemoveAll(p)
	}
}

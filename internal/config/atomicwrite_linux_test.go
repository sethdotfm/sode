package config

import (
	"bytes"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// A write that fails part way must leave the old file in place. A file size limit makes the write fail; Go ignores
// SIGXFSZ, so the write returns EFBIG. The limit applies to the whole process, so this test must not run in parallel.
func TestAtomicWriteKeepsOldFileWhenWriteFails(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var lim syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &lim); err != nil {
		t.Fatal(err)
	}
	small := lim
	small.Cur = 1024
	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &small); err != nil {
		t.Skipf("cannot set a file size limit: %v", err)
	}
	err := AtomicWrite(path, bytes.Repeat([]byte("x"), 4096))
	if rerr := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &lim); rerr != nil {
		t.Fatal(rerr)
	}
	if err == nil {
		t.Error("AtomicWrite past the file size limit gave no error")
	}
	if b, _ := os.ReadFile(path); string(b) != "old\n" {
		t.Errorf("a failed write replaced the file: %d bytes", len(b))
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".sode-*.tmp")); len(left) != 0 {
		t.Errorf("temp files left: %v", left)
	}
}

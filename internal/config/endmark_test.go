package config

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// twoSaves gives a path with a saved config.yaml and .prev, both with a user and the main page lock.
func twoSaves(t *testing.T) (path string, file []byte) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "config.yaml")
	c := Defaults()
	c.Users = []User{{Name: "Ana", Role: RoleAdministrator, PinNeeded: true}}
	c.Locks.Main = true
	c.Extra = map[string]any{"zFuture": 1}
	c.Normalize()
	for range 2 {
		if err := Save(path, c); err != nil {
			t.Fatal(err)
		}
	}
	return path, read(t, path)
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestCutConfigIsRefused(t *testing.T) {
	path, full := twoSaves(t)
	if !bytes.HasSuffix(full, []byte(endLine)) {
		t.Fatalf("the last line is %q", full[bytes.LastIndexByte(full[:len(full)-1], '\n')+1:])
	}
	if c, _, err := Load(path); err != nil || len(c.UnknownKeys()) != 1 || !c.Locks.Main {
		t.Fatalf("the whole file: unknown keys %v, %v", c.UnknownKeys(), err)
	}
	prev := read(t, path+".prev")
	lines := bytes.SplitAfter(full, []byte("\n"))
	for i := range len(lines) - 2 {
		part := bytes.Join(lines[:i], nil)
		os.WriteFile(path, part, 0o600)
		if _, _, err := Load(path); !errors.Is(err, ErrCut) {
			t.Fatalf("cut after line %d: %v", i, err)
		}
		if _, err := MakeAdministrator(path, "Bo", "1234"); !errors.Is(err, ErrCut) {
			t.Fatalf("make-administrator after line %d: %v", i, err)
		}
		if err := BackupOnce(path, "9"); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(read(t, path), part) || !bytes.Equal(read(t, path+".prev"), prev) {
			t.Fatalf("cut after line %d: a refused file changed a file", i)
		}
	}
	if _, err := os.Stat(path + ".before-9"); err == nil {
		t.Error("a cut file became the backup")
	}
}

// A file from an older release, or from a person, has no end mark.
func TestConfigWithNoEndMarkLoads(t *testing.T) {
	path, full := twoSaves(t)
	old := bytes.TrimSuffix(full, []byte(endLine))
	os.WriteFile(path, old, 0o600)
	os.WriteFile(path+".prev", old, 0o600)
	c, exists, err := Load(path)
	if err != nil || !exists || len(c.Users) != 1 {
		t.Fatalf("%v %v", exists, err)
	}
	os.Remove(path + ".prev")
	if _, _, err := Load(path); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, c); err != nil || !bytes.HasSuffix(read(t, path), []byte(endLine)) {
		t.Fatalf("the next save: %v", err)
	}
	// The way out that the error gives.
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(path, append(old, "end: true\n"...), 0o600)
	if c, _, err := Load(path); err != nil || len(c.UnknownKeys()) != 1 {
		t.Fatalf("with the line added: %v, unknown %v", err, c.UnknownKeys())
	}
}

// With no mark in either file, a file that lost its users loads, and Load can save it with new ids. The copy with the
// users stays.
func TestSaveKeepsThePrevThatHasUsers(t *testing.T) {
	path, full := twoSaves(t)
	old := bytes.TrimSuffix(full, []byte(endLine))
	os.WriteFile(path+".prev", old, 0o600)
	os.WriteFile(path, []byte("format: 2\n"), 0o600)
	c, _, err := Load(path)
	if err != nil || len(c.Users) != 0 {
		t.Fatalf("%d users, %v", len(c.Users), err)
	}
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(read(t, path+".prev"), old) || !PrevHasUsers(path) {
		t.Fatal("the copy with the users is gone")
	}
	if strings.Contains(string(read(t, path)), "\nusers:") {
		t.Fatal("the file has users")
	}
}

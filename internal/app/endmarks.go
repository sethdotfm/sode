package app

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

// endMarks keeps the end of a key, setup link or session when its store file cannot be written. The file has its full
// size from the first start, and a mark goes over old bytes in place. So a full disk has the room for it. Limits:
// docs/agents/users-locks.md, Ends on a full disk.
//
// Each slot is the hash (keyHash, tokenKey) of a secret that ended, or the lockMark of a session. An ended hash never
// becomes valid again, but a Lock ends. So saved takes the marks out of the file too. Guarded by the fileMu of its store.
type endMarks struct {
	path  string
	owed  []string // by slot: a mark that the store file still needs, or ""
	ready bool     // the file has its full size
}

const (
	endMarkMax = 2048
	endMarkLen = 64 // a sha256 in hex; a power of two, so no slot is in two disk blocks
)

var errNoMark = errors.New("no room for the mark of an end")

// loadEndMarks gives the hashes in the file. The store then calls keep with those that its file still has.
func loadEndMarks(path string, d *damagedFiles) (*endMarks, map[string]bool) {
	m, has := &endMarks{path: path, owed: make([]string, endMarkMax)}, map[string]bool{}
	d.need(path, func(b []byte) error {
		for i := 0; i < endMarkMax && (i+1)*endMarkLen <= len(b); i++ {
			// A slot that a power cut left half written is no hash of a record.
			if h := string(b[i*endMarkLen : (i+1)*endMarkLen]); isMark(h) {
				m.owed[i], has[h] = h, true
			}
		}
		m.ready = len(b) == endMarkMax*endMarkLen
		return nil
	})
	return m, has
}

func isMark(h string) bool {
	_, err := hex.DecodeString(h)
	return err == nil && strings.Trim(h, "0") != ""
}

// keep frees the slots whose hash the store file does not have.
func (m *endMarks) keep(stored map[string]bool) {
	for i, h := range m.owed {
		if !stored[h] {
			m.owed[i] = ""
		}
	}
}

// saved runs after the store file was written: it needs no mark now. If the file keeps the marks, the next save tries
// again.
func (m *endMarks) saved() {
	free := map[int]string{}
	for i, h := range m.owed {
		if h != "" {
			free[i] = strings.Repeat("0", endMarkLen)
		}
	}
	if len(free) > 0 && m.put(free) == nil {
		m.keep(nil)
	}
	m.make()
}

// put writes slots in place.
func (m *endMarks) put(slots map[int]string) (err error) {
	f, err := os.OpenFile(m.path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	for i, h := range slots {
		if _, err := f.WriteAt([]byte(h), int64(i*endMarkLen)); err != nil {
			return err
		}
	}
	return f.Sync()
}

// lockMark is the mark of the Lock on the session with the token key k.
func lockMark(k string) string {
	h := sha256.Sum256([]byte("lock " + k))
	return hex.EncodeToString(h[:])
}

// make gives the file its full size while there is room, with the marks that are still owed.
func (m *endMarks) make() {
	if m.ready {
		return
	}
	b := bytes.Repeat([]byte{'0'}, endMarkMax*endMarkLen)
	for i, h := range m.owed {
		copy(b[i*endMarkLen:], h)
	}
	m.ready = config.AtomicWrite(m.path, b) == nil
}

func (s *keyStore) makeMarks() {
	if s.path != "" {
		s.fileMu.Lock()
		s.marks.make()
		s.fileMu.Unlock()
	}
}

func (s *tokenStore) makeMarks() {
	if s.path != "" {
		s.fileMu.Lock()
		s.marks.make()
		s.fileMu.Unlock()
	}
}

// add writes the hashes that have no mark yet. With an error, one or more have none.
func (m *endMarks) add(hashes []string) error {
	var todo []string
	for _, h := range hashes {
		if !slices.Contains(m.owed, h) {
			todo = append(todo, h)
		}
	}
	if len(todo) == 0 {
		return nil
	}
	if !m.ready {
		return errNoMark
	}
	at := map[int]string{}
	for i, h := range m.owed {
		if h == "" && len(at) < len(todo) {
			at[i] = todo[len(at)]
		}
	}
	if err := m.put(at); err != nil {
		return err
	}
	for i, h := range at {
		m.owed[i] = h
	}
	if len(at) < len(todo) {
		return errNoMark
	}
	return nil
}

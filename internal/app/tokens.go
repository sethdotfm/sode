package app

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"path/filepath"
	"sync"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// tokenStore: persistent users' session tokens, in memory and in a file beside the config.
// A token is bound to user name and PIN hash, and lookups re-read the live user. So a PIN
// change, removal or unticking Persistent kills it whatever the file holds. Only sha256 of
// a token is stored.
type tokenStore struct {
	mu     sync.Mutex
	toks   map[string]tokenRec // sha256 of the token, hex
	path   string              // "" = memory only
	fileMu sync.Mutex          // held for a whole save, before mu
	failed time.Time           // when the last write failed; zero when the file is good
	// seen: last activity per token key for the idle sweep (idle.go). Memory only, so a
	// restart starts every clock over; a missing entry is stamped when first looked at.
	seen    map[string]time.Time
	damaged damagedFiles
	stored  map[string]bool // the tokens that the file has, true with the Lock on (under fileMu)
	marks   *endMarks       // nil = memory only
}

type tokenRec struct {
	User string    `json:"user"` // the id of the user it was issued to, so a rename keeps it
	Pin  string    `json:"pin"`  // that user's PIN hash then
	At   time.Time `json:"at"`
	Tab  bool      `json:"tab,omitempty"` // a sign-in with no page lock: for a user who is not persistent, kept by one browser tab
	// Locked: the session's Lock (ADR 0001); a reload with this token comes back locked.
	Locked bool `json:"locked,omitempty"`
}

// perUserTokens: one per browser; the oldest goes.
const perUserTokens = 8

// tokenMaxAge: unused tokens die so a forgotten browser is not signed in forever. Use is a
// hi or an open connection (touch). Rewritten only past tokenTouchAfter: about one write a
// day.
const (
	tokenMaxAge     = 90 * 24 * time.Hour
	tokenTouchAfter = 24 * time.Hour
	// Tab tokens live in sessionStorage, forgotten on close; an open tab renews it.
	tabTokenMaxAge = 48 * time.Hour
)

func tokenKey(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

// loadTokens: one time, from New (callers hold App.mu: no other file I/O). A damaged file is
// set aside (setAsideDamaged) and the store starts empty.
func loadTokens(cfgPath string) *tokenStore {
	s := &tokenStore{toks: map[string]tokenRec{}, seen: map[string]time.Time{}}
	if cfgPath == "" {
		return s
	}
	s.path = filepath.Join(filepath.Dir(cfgPath), "tokens.json")
	var marked map[string]bool
	s.marks, marked = loadEndMarks(filepath.Join(filepath.Dir(cfgPath), "tokens-ended.marks"), &s.damaged)
	if _, ok := s.damaged.read(s.path, "users", "tokens", func(b []byte) error { return json.Unmarshal(b, &s.toks) }); !ok || s.toks == nil {
		s.toks = map[string]tokenRec{}
	}
	s.stored = tokenKeys(s.toks)
	known := map[string]bool{}
	for k := range s.stored {
		known[k], known[lockMark(k)] = true, true
	}
	s.marks.keep(known)
	for k, r := range s.toks {
		if marked[lockMark(k)] {
			r.Locked = true
			s.toks[k] = r
			s.failed = time.Now().Add(-keyRetryEvery) // as for an end
		}
		if marked[k] {
			s.failed = time.Now().Add(-keyRetryEvery) // the file still has it, so the first tick writes
		}
		// Old admin tokens ({pin, at}, no user) are dropped.
		if r.User == "" || marked[k] {
			delete(s.toks, k)
		}
	}
	return s
}

func tokenKeys(toks map[string]tokenRec) map[string]bool {
	out := make(map[string]bool, len(toks))
	for k, r := range toks {
		out[k] = r.Locked
	}
	return out
}

var errSessionNotSaved = errors.New("the session does not work now, but Sode could not save the change. The session can work again after a restart. Sode tries to save again every 10 seconds. Check the disk of the server")

// Never with mu held: save locks mu for the snapshot and releases it before the write, so a slow disk does not block
// lookups. When the file cannot be written, each token that ended gets a mark, and so does each new Lock. The error is
// errSessionNotSaved, when an end has none.
func (s *tokenStore) save() error {
	if s.path == "" {
		return nil
	}
	s.fileMu.Lock()
	defer s.fileMu.Unlock()
	s.mu.Lock()
	b, _ := json.Marshal(s.toks)
	live := tokenKeys(s.toks)
	s.mu.Unlock()
	werr, failed := config.AtomicWrite(s.path, b), time.Time{}
	var err error
	if werr != nil {
		log.Printf("users: tokens not saved to %s: %v", s.path, werr)
		failed = time.Now()
		var gone, locks []string
		for k, was := range s.stored {
			if on, ok := live[k]; !ok {
				gone = append(gone, k)
			} else if on && !was {
				locks = append(locks, lockMark(k))
			}
		}
		if merr := s.marks.add(gone); merr != nil {
			log.Printf("users: ended sessions not marked in %s: %v", s.marks.path, merr)
			err = errSessionNotSaved
		}
		if merr := s.marks.add(locks); merr != nil {
			log.Printf("users: Locks not marked in %s: %v", s.marks.path, merr)
		}
	} else {
		s.stored = live
		s.marks.saved()
	}
	s.mu.Lock()
	s.failed = failed
	s.mu.Unlock()
	return err
}

// retry writes the file again after a failed write, so an ended session stays ended after a restart.
func (s *tokenStore) retry() {
	s.mu.Lock()
	due := !s.failed.IsZero() && time.Since(s.failed) >= keyRetryEvery
	s.mu.Unlock()
	if due {
		s.save()
	}
}

// valid: prune deletes invalid tokens so one cannot revive when the user is made persistent
// again, renamed back or given the old PIN. A tab token is valid only while its user is
// NOT persistent, and for tabTokenMaxAge. So ticking Never sign out cannot turn it into a
// persistent one that skips a lock.
func valid(r tokenRec, cfg config.Config) (config.User, bool) {
	u, ok := cfg.FindUserByID(r.User)
	if !ok || u.Pin != r.Pin {
		return u, false
	}
	max := tokenMaxAge
	if r.Tab {
		if u.Persistent {
			return u, false
		}
		max = tabTokenMaxAge
	} else if !u.Persistent {
		return u, false
	}
	return u, time.Since(r.At) < max
}

// prune: after every config change, at startup, before issuing. Never with mu held (writes
// the file).
func (s *tokenStore) prune(cfg config.Config) {
	s.dropWhere(func(r tokenRec) bool {
		_, ok := valid(r, cfg)
		return !ok
	})
}

// Never with mu held.
func (s *tokenStore) dropWhere(gone func(tokenRec) bool) error {
	s.mu.Lock()
	n := len(s.toks)
	for k, r := range s.toks {
		if gone(r) {
			delete(s.toks, k)
		}
	}
	write := len(s.toks) != n || !s.failed.IsZero() // as dropSaved
	s.mu.Unlock()
	if write {
		return s.save()
	}
	return nil
}

// heldOnly: under a PIN lock a non-persistent user's token only carries a held Lock, never
// a sign-in. Hi refuses it after the Lock has ended, issueToken gives none for a sign-in, a resume drops it.
// The page type is the browser's own word, so the lock that covers acts as the user counts too.
func heldOnly(u config.User, page string, locks config.Locks) bool {
	return !u.Persistent && (pageGates[page].on(locks) || actGateOf(page).on(locks))
}

func (s *tokenStore) dropUser(id string) error {
	return s.dropWhere(func(r tokenRec) bool { return r.User == id })
}

// Never with App.mu held (writes the file).
func (s *tokenStore) touch(cfg config.Config, tokens ...string) {
	s.mu.Lock()
	now, moved := time.Now(), false
	for _, t := range tokens {
		k := tokenKey(t)
		if r, ok := s.toks[k]; ok && time.Since(r.At) > tokenTouchAfter {
			if _, good := valid(r, cfg); good {
				r.At = now
				s.toks[k] = r
				moved = true
			}
		}
	}
	s.mu.Unlock()
	if moved {
		s.save()
	}
}

func (s *tokenStore) user(t string, cfg config.Config) (config.User, bool) {
	if t == "" {
		return config.User{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.toks[tokenKey(t)]
	if !ok {
		return config.User{}, false
	}
	return valid(r, cfg)
}

func (s *tokenStore) live(hash, owner string, cfg config.Config) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.toks[hash]
	if !ok || owner == "" || r.User != owner {
		return false
	}
	_, ok = valid(r, cfg)
	return ok
}

// issue: locked is the session's Lock now, so the one write carries it. Memory only: the caller holds App.mu, so
// cfg is the live config, and calls save after mu goes.
func (s *tokenStore) issue(u config.User, cfg config.Config, tab, locked bool) string {
	b := make([]byte, 32)
	rand.Read(b)
	t := base64.RawURLEncoding.EncodeToString(b)
	s.mu.Lock()
	for k, r := range s.toks {
		if _, ok := valid(r, cfg); !ok {
			delete(s.toks, k)
		}
	}
	for {
		n, oldest := 0, ""
		for k, r := range s.toks {
			if r.User != u.ID || r.Tab != tab {
				continue // the cap is per user and per kind
			}
			n++
			if oldest == "" || r.At.Before(s.toks[oldest].At) {
				oldest = k
			}
		}
		if n < perUserTokens {
			break
		}
		delete(s.toks, oldest)
	}
	s.toks[tokenKey(t)] = tokenRec{User: u.ID, Pin: u.Pin, At: time.Now(), Tab: tab, Locked: locked}
	s.mu.Unlock()
	return t
}

func (s *tokenStore) locked(t string) bool {
	if t == "" {
		return false
	}
	return s.lockedHash(tokenKey(t))
}

func (s *tokenStore) lockedHash(hash string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.toks[hash].Locked
}

// setLocked changes the flag in memory only, cheap enough under App.mu; save writes it. A token the store does not
// know is ignored.
func (s *tokenStore) setLocked(t string, on bool) {
	if t == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := tokenKey(t)
	if r, ok := s.toks[k]; ok {
		r.Locked = on
		s.toks[k] = r
	}
}

// Safe under App.mu.
func (s *tokenStore) seenAt(t string, at time.Time) {
	if t == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if k := tokenKey(t); s.toks[k].User != "" {
		s.seen[k] = at
	}
}

// lastSeen: t's last activity, zero when unknown.
func (s *tokenStore) lastSeen(t string) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seen[tokenKey(t)]
}

// lockIdle raises the Lock on every token no open connection holds (open: token keys)
// whose user's idle limit has passed. Memory only; true when the caller must save. Safe
// under App.mu, which the caller holds so a racing Hi sees the flag.
func (s *tokenStore) lockIdle(cfg config.Config, now time.Time, open map[string]bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := false
	for k := range s.seen {
		if _, ok := s.toks[k]; !ok {
			delete(s.seen, k)
		}
	}
	for k, r := range s.toks {
		if r.Locked || open[k] {
			continue
		}
		u, ok := valid(r, cfg)
		lim := idleLimit(cfg, u)
		if !ok || lim == 0 {
			continue
		}
		at, ok := s.seen[k]
		if !ok {
			s.seen[k] = now
			continue
		}
		if now.Sub(at) >= lim {
			r.Locked = true
			s.toks[k] = r
			changed = true
		}
	}
	return changed
}

func (s *tokenStore) forget(t string) error {
	if t == "" {
		return nil
	}
	s.mu.Lock()
	_, ok := s.toks[tokenKey(t)]
	delete(s.toks, tokenKey(t))
	s.mu.Unlock()
	if ok {
		return s.save()
	}
	return nil
}

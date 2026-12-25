package config

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"testing" // on purpose: testing.Testing() keeps UseTestCosts out of production
)

var pinIter = 600_000

// A stored hash sets the work of each check, so an imported or edited one stays in these bounds. Every Sode
// version wrote 600,000 rounds and 32 bytes.
const (
	pinRoundsMin  = 100_000
	pinRoundsMax  = 5_000_000
	pinTestRounds = 1000 // UseTestCosts
	pinKeyLen     = 32
)

func pinRoundsOK(iter int, test bool) bool {
	return iter >= pinRoundsMin && iter <= pinRoundsMax || test && iter == pinTestRounds
}

// UseTestCosts cuts PBKDF2 to 1000 rounds and skips fsync for tests that hash PINs and save files
// in bulk. F_FULLFSYNC on macOS costs tens of ms a write. A stored hash keeps its own round count. Callers of a
// WriteQueue wait longer for the disk (diskWaitTest).
func UseTestCosts() {
	if !testing.Testing() {
		panic("config.UseTestCosts outside a test")
	}
	pinIter, syncWrites, diskWait = pinTestRounds, false, diskWaitTest
}

// HashPin returns "pbkdf2-sha256$<iter>$<salt>$<hash>" (raw base64).
func HashPin(pin string) (string, error) {
	salt := make([]byte, 16)
	rand.Read(salt)
	key, err := pbkdf2.Key(sha256.New, pin, salt, pinIter, pinKeyLen)
	if err != nil {
		return "", err
	}
	enc := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", pinIter, enc(salt), enc(key)), nil
}

func parsePinHash(hash string) (iter int, salt, want []byte, ok bool) {
	parts := strings.Split(hash, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2-sha256" {
		return 0, nil, nil, false
	}
	iter, err := strconv.Atoi(parts[1])
	if err != nil || !pinRoundsOK(iter, testing.Testing()) {
		return 0, nil, nil, false
	}
	dec := base64.RawStdEncoding.DecodeString
	salt, err1 := dec(parts[2])
	want, err2 := dec(parts[3])
	if err1 != nil || err2 != nil || len(want) != pinKeyLen {
		return 0, nil, nil, false
	}
	return iter, salt, want, true
}

// ValidPinHash tells a stored hash from a PIN typed into the config file by hand.
func ValidPinHash(hash string) bool {
	_, _, _, ok := parsePinHash(hash)
	return ok
}

func CheckPin(hash, pin string) bool {
	iter, salt, want, ok := parsePinHash(hash)
	if !ok {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, pin, salt, iter, len(want))
	return err == nil && subtle.ConstantTimeCompare(got, want) == 1
}

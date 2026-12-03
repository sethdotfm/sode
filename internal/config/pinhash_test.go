package config

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"
)

func pinHashWith(rounds, keyLen int) string {
	enc := base64.RawStdEncoding.EncodeToString
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", rounds, enc(make([]byte, 16)), enc(make([]byte, keyLen)))
}

// A hash from an imported or edited file sets the work of every check of that PIN, so its cost and shape are bounded.
func TestPinHashBoundsRoundsAndLength(t *testing.T) {
	for _, c := range []struct {
		rounds, keyLen int
		ok             bool
	}{
		{600_000, 32, true},
		{100_000, 32, true},
		{5_000_000, 32, true},
		{99_999, 32, false},
		{5_000_001, 32, false},
		{2_000_000_000, 32, false},
		{1, 32, false},
		{600_000, 16, false},
		{600_000, 1 << 16, false},
	} {
		if got := ValidPinHash(pinHashWith(c.rounds, c.keyLen)); got != c.ok {
			t.Errorf("%d rounds, %d bytes: valid %v, want %v", c.rounds, c.keyLen, got, c.ok)
		}
	}
	if !pinRoundsOK(pinTestRounds, true) || pinRoundsOK(pinTestRounds, false) {
		t.Error("the test cost must pass only under a test")
	}
	if h, _ := HashPin("1234"); !strings.HasPrefix(h, "pbkdf2-sha256$600000$") || !ValidPinHash(h) {
		t.Errorf("HashPin gave %q", h)
	}
}

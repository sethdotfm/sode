package app

import (
	"strings"
	"testing"
)

// Each kind of key stays out of the log rows.
func TestRedactKeysKnowsEachShape(t *testing.T) {
	for _, k := range []string{newKeySecret(), newShortSecret(), newSessionSecret(), newPublicSecret()} {
		got := redactKeys("sent " + k + " here")
		if strings.Contains(got, strings.TrimPrefix(k, keyPrefix)) || !strings.HasPrefix(got, "sent ") || !strings.HasSuffix(got, " here") {
			t.Errorf("the row keeps the key: %q", got)
		}
	}
}

package logstore

import (
	"os"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

func TestMain(m *testing.M) {
	config.UseTestCosts()
	os.Exit(m.Run())
}

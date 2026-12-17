package config

import "testing"

// The number of each default Level color must read at 4.5:1 or more on it: web/test/levelpure.test.mjs checks that
// with the ink levels.js gives. This test only keeps the count that the hello and the Settings slots expect.
func TestDefaultLevelColorsCount(t *testing.T) {
	if len(DefaultLevelColors) != 17 {
		t.Errorf("%d default level colors, want 17", len(DefaultLevelColors))
	}
}

package config

import (
	"math"
	"strconv"
	"testing"
)

// A filled level pick or slot shows its number in black or white, whichever reads better on the color (levels.js
// inkFor). Each default Level color must give that number at least 4.5:1 (WCAG AA). A color is one for both themes,
// so the check holds in dark and light.
func TestDefaultLevelColorsGiveReadableNumbers(t *testing.T) {
	lin := func(s string) float64 {
		v, _ := strconv.ParseUint(s, 16, 8)
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	for i, hex := range DefaultLevelColors {
		y := 0.2126*lin(hex[1:3]) + 0.7152*lin(hex[3:5]) + 0.0722*lin(hex[5:7])
		best := math.Max((y+0.05)/0.05, 1.05/(y+0.05))
		if best < 4.5 {
			t.Errorf("level color %d %s: its number reads at %.2f:1, under 4.5:1", i+1, hex, best)
		}
	}
	if len(DefaultLevelColors) != 17 {
		t.Errorf("%d default level colors, want 17", len(DefaultLevelColors))
	}
}

package app

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/web"
)

// iconAccent is a copy of the kit's dark --bl-accent, since the icon is drawn in Go. It fails when the kit's value moves.
func TestIconAccentIsTheKitAccent(t *testing.T) {
	css, err := fs.ReadFile(web.FS, "vendor/belay-ui/css/bl.tokens.css")
	if err != nil {
		t.Fatal(err)
	}
	tokens := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s*(--bl-[a-z0-9-]+):\s*([^;]+);`).FindAllStringSubmatch(string(css), -1) {
		if _, ok := tokens[m[1]]; !ok {
			tokens[m[1]] = strings.TrimSpace(m[2])
		}
	}
	v := tokens["--bl-accent"]
	ref := regexp.MustCompile(`^var\((--bl-[a-z0-9-]+)\)$`)
	for i := 0; i < 8; i++ {
		m := ref.FindStringSubmatch(v)
		if m == nil {
			break
		}
		v = tokens[m[1]]
	}
	m := regexp.MustCompile(`^light-dark\(\s*#[0-9a-fA-F]{6}\s*,\s*(#[0-9a-fA-F]{6})\s*\)$`).FindStringSubmatch(v)
	if m == nil {
		t.Fatalf("--bl-accent resolves to %q, want light-dark(#light, #dark)", v)
	}
	want := strings.ToLower(m[1])
	got := fmt.Sprintf("#%02x%02x%02x", iconAccent.R, iconAccent.G, iconAccent.B)
	if got != want || iconAccent.A != 0xff {
		t.Errorf("iconAccent is %s (alpha %d), the kit's dark --bl-accent is %s: update icon.go", got, iconAccent.A, want)
	}
}

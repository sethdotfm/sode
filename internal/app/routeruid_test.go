package app

import (
	"errors"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// routerUIDOf: a known UID gives itself. Blank gives the one router only when Sode has one router. With two or more
// routers, blank is refused, also after a reorder.
func TestRouterUIDOf(t *testing.T) {
	one := config.Config{Routers: []config.Router{{UID: "a"}}}
	three := config.Config{Routers: []config.Router{{UID: "a"}, {UID: "b"}, {UID: "c"}}}
	reordered := config.Config{Routers: []config.Router{{UID: "b"}, {UID: "a"}, {UID: "c"}}}
	for _, tc := range []struct {
		name string
		cfg  config.Config
		uid  string
		want string
		err  error
	}{
		{"blank with one router", one, "", "a", nil},
		{"the one router", one, "a", "a", nil},
		{"unknown with one router", one, "gone", "", errNoSuchRouter},
		{"blank with three routers", three, "", "", errRouterNeeded},
		{"the default UID", three, "a", "a", nil},
		{"another UID", three, "b", "b", nil},
		{"unknown with three routers", three, "gone", "", errNoSuchRouter},
		{"blank after a reorder", reordered, "", "", errRouterNeeded},
		{"the old default after a reorder", reordered, "a", "a", nil},
	} {
		got, err := routerUIDOf(tc.cfg, tc.uid)
		if got != tc.want || !errors.Is(err, tc.err) {
			t.Errorf("%s: routerUIDOf(%q) = %q, %v; want %q, %v", tc.name, tc.uid, got, err, tc.want, tc.err)
		}
	}
}

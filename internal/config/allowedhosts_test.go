package config

import (
	"slices"
	"testing"
)

func TestAllowedHostsAreBareHostNames(t *testing.T) {
	for _, v := range []string{"http://sode.example", "sode.example:8080", "sode.example/panels", "two words"} {
		if _, err := ParseAllowedHosts(v); err == nil {
			t.Errorf("%q: no error", v)
		}
	}
	got, err := ParseAllowedHosts(" Sode.example , 10.0.0.5,::1 ")
	if err != nil || !slices.Equal(got, []string{"sode.example", "10.0.0.5", "::1"}) {
		t.Errorf("good hosts: %v, %v", got, err)
	}
	if got, err := ParseAllowedHosts(""); err != nil || got != nil {
		t.Errorf("empty: %v, %v", got, err)
	}
}

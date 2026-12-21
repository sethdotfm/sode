package config

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The Role colors: one Sode-wide hex color each for Source, Destination, Preset and Take. Blank keeps the kit's look.
func TestRoleColorsNormalize(t *testing.T) {
	c := Defaults()
	c.SourceColor, c.DestinationColor, c.PresetColor, c.TakeColor = " #ABC", "3A7BD5", "", "#ffcc00"
	c.Normalize()
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	got := []string{c.SourceColor, c.DestinationColor, c.PresetColor, c.TakeColor}
	want := []string{"#aabbcc", "#3a7bd5", "", "#ffcc00"}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("normalized %q, want %q", got, want)
			break
		}
	}
}

func TestRoleColorsRefuseBadValues(t *testing.T) {
	for name, mut := range map[string]func(*Config){
		"source":      func(c *Config) { c.SourceColor = "#12345g" },
		"destination": func(c *Config) { c.DestinationColor = "red" },
		"preset":      func(c *Config) { c.PresetColor = "#1234" },
		"take":        func(c *Config) { c.TakeColor = "url(x)" },
	} {
		c := Defaults()
		mut(&c)
		c.Normalize()
		err := c.Validate()
		if err == nil || !strings.Contains(err.Error(), name+" color") {
			t.Errorf("%s: err %v, want a %s color error", name, err, name)
		}
	}
}

// A config with none of the fields writes none of them, so an old file loads and saves unchanged.
func TestRoleColorsBlankStayOutOfTheFile(t *testing.T) {
	b, err := yaml.Marshal(Defaults())
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"sourceColor", "destinationColor", "presetColor", "takeColor"} {
		if strings.Contains(string(b), k) {
			t.Errorf("default config.yaml has %s", k)
		}
	}
}

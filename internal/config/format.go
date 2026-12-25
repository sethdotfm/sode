package config

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"gopkg.in/yaml.v3"
)

// Format is config.yaml's top-level `format` key. Raise it only when an older loader would
// misread the file. A file without the key is from v1 only when it has a key of v1Keys and none of v2Keys
// (docs/agents/server.md, config load).
const Format = 2

var ErrV1 = errors.New("the file is from Sode v1, and Sode v2 does not read v1 files")

// ErrNoFormat: a v2 file that lost its format line, or a file that a person wrote without it. Nothing moves it to v1/.
var ErrNoFormat = errors.New("the file has no format key, and Sode did not change it. Add the line `format: 2` at the top")

// v1Keys: the top-level keys that only v1 has. Each file that v1 wrote has `router`. It is v1's list, not this build's:
// never rename or drop an entry.
var v1Keys = []string{
	"router", "routerName", "routerShow", "matrix", "levels", "levelWireOffset", "defaultLevels", "nameLength",
	"nameRequests", "numberOffset", "nameRefreshSeconds", "tallyResyncSeconds", "fireMode", "salvoGroup",
	"levelNumbering", "levelTypedBase", "settingsPin", "pinMaxTries", "signInMode", "deviceDefaults",
	"brandText", "brandBorder", "salvos", "grids", "gridConfirm", "hideDsts",
}

// v2Keys: v1 never wrote these, and each file that v2 writes has them.
var v2Keys = []string{"routers", "installUid"}

// fromV1 is for a file with no format key.
func fromV1(b []byte) bool {
	var m map[string]any
	if yaml.Unmarshal(b, &m) != nil {
		return false
	}
	has := func(k string) bool { _, ok := m[k]; return ok }
	return slices.ContainsFunc(v1Keys, has) && !slices.ContainsFunc(v2Keys, has)
}

// formatOf reads only the marker, so Defaults cannot fill it in. 0 means no key.
func formatOf(b []byte) (int, error) {
	var head struct {
		Format *int `yaml:"format"`
	}
	if err := yaml.Unmarshal(b, &head); err != nil {
		return 0, err
	}
	if head.Format == nil {
		return 0, nil
	}
	return *head.Format, nil
}

// noKeys: empty, comments only, null or {}.
func noKeys(b []byte) bool {
	var m map[string]any
	return yaml.Unmarshal(b, &m) == nil && len(m) == 0
}

func checkFormat(b []byte) error {
	f, err := formatOf(b)
	if err != nil {
		return err
	}
	switch {
	case f == 0 && noKeys(b):
		return errors.New("the file has no settings")
	case f == 0 && fromV1(b):
		return ErrV1
	case f == 0:
		return ErrNoFormat
	case f > Format:
		return fmt.Errorf("made by a newer Sode (format %d; this release reads format %d)", f, Format)
	case f != Format:
		return fmt.Errorf("unknown format %d", f)
	}
	return nil
}

// A missing or unparsable file is not v1. Nor is another file with no format key, which Load refuses (ErrNoFormat).
func IsV1(path string) (bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	f, err := formatOf(b)
	return err == nil && f == 0 && fromV1(b), nil
}

package config

import (
	"errors"
	"fmt"
	"os"
	"slices"

	"gopkg.in/yaml.v3"
)

// Format is config.yaml's top-level `format` key. Raise it only when an older loader would
// misread the file. A file with settings but without the key is from v1, unless it has a key of v2Keys
// (docs/agents/server.md, config load).
const Format = 2

var ErrV1 = errors.New("the file is from Sode v1, and Sode v2 does not read v1 files")

// ErrNoFormat: a v2 file that lost its format line, as in a hand edit. Nothing moves it to v1/.
var ErrNoFormat = errors.New("the file is from Sode v2, but it has no format key. Add the line `format: 2` at the top")

// v2Keys: v1 never wrote these, and each file that v2 writes has them.
var v2Keys = []string{"routers", "installUid"}

func hasV2Key(b []byte) bool {
	var m map[string]any
	if yaml.Unmarshal(b, &m) != nil {
		return false
	}
	return slices.ContainsFunc(v2Keys, func(k string) bool { _, ok := m[k]; return ok })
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

// noKeys: empty, comments only, null or {}. v1 always wrote its settings, so such a file is not v1.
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
	case f == 0 && hasV2Key(b):
		return ErrNoFormat
	case f == 0:
		return ErrV1
	case f > Format:
		return fmt.Errorf("made by a newer Sode (format %d; this release reads format %d)", f, Format)
	case f != Format:
		return fmt.Errorf("unknown format %d", f)
	}
	return nil
}

// A missing or unparsable file is not v1. Nor is a v2 file with no format key, which Load refuses (ErrNoFormat).
func IsV1(path string) (bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	f, err := formatOf(b)
	return err == nil && f == 0 && !noKeys(b) && !hasV2Key(b), nil
}

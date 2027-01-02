package config

import (
	"errors"
	"os"
	"regexp"
)

// YAML that is cut at the end of a line still loads, with defaults for what is gone. With no users, that opens the setup
// wizard to anybody. So Save ends each file with endLine. A file from an older release or from a person has no such line,
// and it loads as long as config.yaml.prev has none either.

const (
	endKey  = "end"
	endLine = endKey + ": true # Keep this as the last line. Sode uses it to see that the file is whole.\n"
)

var (
	endAt = regexp.MustCompile(`(?m)^` + endKey + `:[ \t]*true\b`)
	// usersAt: Save leaves the key out when there are no users.
	usersAt = regexp.MustCompile(`(?m)^users:[ \t]*(#.*)?\r?$`)
)

// ErrCut: the end of config.yaml is gone.
var ErrCut = errors.New("the file is not whole: its last line, `end: true`, is gone, and config.yaml.prev has it. Sode did not change the file. " +
	"Put config.yaml.prev or another good copy in its place. If the file is whole, add the line `end: true` at its end")

// cutOff: b, the file at path, has no end mark, and the copy from before the last save has one.
func cutOff(path string, b []byte) bool {
	if endAt.Match(b) {
		return false
	}
	prev, err := os.ReadFile(prevPath(path))
	return err == nil && endAt.Match(prev)
}

func prevPath(path string) string { return path + ".prev" }

// PrevHasUsers: config.yaml.prev is from a Sode that was set up.
func PrevHasUsers(path string) bool {
	prev, err := os.ReadFile(prevPath(path))
	return err == nil && usersAt.Match(prev)
}

// keepPrev copies the file at path to .prev before a save. A file that lost its end or its users does not go over a copy
// that has them. That copy can be the only good one.
func keepPrev(path string) error {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if cutOff(path, b) || (!usersAt.Match(b) && PrevHasUsers(path)) {
		return nil
	}
	return AtomicWrite(prevPath(path), b)
}

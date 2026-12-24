package app

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/sethdotfm/sode/internal/config"
)

// A store writes its file whole from memory, so what the load does not take in would go with the next write. Each load
// thus keeps the file: a damaged one is set aside, and one with a skipped record is copied (docs/agents/server.md).

// damagedFiles is what one store's load kept. New puts probs in the start row.
type damagedFiles struct {
	probs []string
	stop  error // a file that could not be read, which stops the start
}

// read gives the file at path to parse. false: there is no file, or it is damaged and set aside. The store then starts
// empty. A file that cannot be read can be whole, as with wrong permissions or a disk fault. So it stays in its place,
// and stop says why. what names the records.
func (d *damagedFiles) read(path, prefix, what string, parse func([]byte) error) ([]byte, bool) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil, false
	}
	if err != nil {
		d.cannotRead(err)
		return nil, false
	}
	if err := parse(b); err != nil {
		d.note(prefix, setAsideDamaged(path, what, b, err))
		return nil, false
	}
	return b, true
}

// cannotRead keeps the first cause. err names the file.
func (d *damagedFiles) cannotRead(err error) {
	if d.stop == nil {
		d.stop = fmt.Errorf("Sode cannot read a data file, and it did not change the file: %w. Correct the cause, then start Sode again", err)
	}
}

// need is read for a file that the store cannot do without: a damaged one stops the start too, and stays in its place.
func (d *damagedFiles) need(path string, parse func([]byte) error) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return
	}
	if err != nil {
		d.cannotRead(err)
	} else if err := parse(b); err != nil && d.stop == nil {
		d.stop = fmt.Errorf("the data file %s is damaged, and Sode did not change it: %w. Repair it, or put a good copy in its place, then start Sode again", path, err)
	}
}

// keep copies a file from which the load skipped n records. A start with the same file makes no second copy.
func (d *damagedFiles) keep(path, prefix, what string, b []byte, n int) {
	if n == 0 {
		return
	}
	older, _ := filepath.Glob(filepath.Join(globQuote(filepath.Dir(path)), globQuote(filepath.Base(path))+".damaged-*"))
	for _, p := range older {
		if was, err := os.ReadFile(p); err == nil && bytes.Equal(was, b) {
			d.note(prefix, fmt.Sprintf("%s: %d %s skipped; the whole file is kept as %s", path, n, what, p))
			return
		}
	}
	aside := damagedName(path)
	if err := config.AtomicWrite(aside, b); err != nil {
		d.note(prefix, fmt.Sprintf("%s: %d %s skipped, and keeping a copy failed: %v", path, n, what, err))
		return
	}
	d.note(prefix, fmt.Sprintf("%s: %d %s skipped; the whole file is kept as %s", path, n, what, aside))
}

func (d *damagedFiles) note(prefix, msg string) {
	log.Printf("%s: %s", prefix, msg)
	d.probs = append(d.probs, msg)
}

// damagedName is a free name beside path. The time has no colons: some filesystems refuse them.
func damagedName(path string) string {
	base := path + ".damaged-" + time.Now().UTC().Format("20060102T150405Z")
	name := base
	for i := 2; ; i++ {
		if _, err := os.Lstat(name); os.IsNotExist(err) || i > 1000 {
			return name
		}
		name = fmt.Sprintf("%s-%d", base, i)
	}
}

// setAsideDamaged renames the file, so the next write cannot replace it and an administrator can repair it. It gives
// the text for the log. b is what is in the file.
func setAsideDamaged(path, what string, b []byte, perr error) string {
	aside := damagedName(path)
	err := os.Rename(path, aside)
	if err != nil {
		err = config.AtomicWrite(aside, b)
	}
	if err != nil {
		return fmt.Sprintf("%s is damaged, %s forgotten, and setting it aside failed: %v (%v)", path, what, err, perr)
	}
	return fmt.Sprintf("%s is damaged, %s forgotten; the file is kept as %s: %v", path, what, aside, perr)
}

// globQuote makes a path literal for filepath.Glob.
func globQuote(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if slices.Contains([]rune(`*?[\`), r) {
			out = append(out, '\\')
		}
		out = append(out, r)
	}
	return string(out)
}

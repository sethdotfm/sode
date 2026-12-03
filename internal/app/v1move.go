package app

import (
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/sethdotfm/sode/internal/config"
)

// v1Names: what v1.8 wrote beside the config, with the image's log files. It is v1's list, not
// this build's: never rename or drop an entry when a v2 store or env name changes.
var v1Names = []string{
	"tokens.json", "keys.json", "keys-ended.json",
	"panels", "panelsets", "templates", "panelwatch.yaml",
	"icons.yaml", "icons", "artdefaults.yaml", "artdefaults.art",
	"history.jsonl", "sent.jsonl", "uptime.jsonl",
}

// Only names Sode writes move: the config's directory can hold other files when SODE_CONFIG is not /data/config.yaml.
func MoveV1Files(cfgPath string, logs ...string) (string, error) {
	if cfgPath == "" {
		return "", nil
	}
	cfgPath = filepath.Clean(cfgPath)
	v1, err := config.IsV1(cfgPath)
	if err != nil || !v1 {
		return "", err
	}
	dir := filepath.Dir(cfgPath)
	dst := filepath.Join(dir, "v1")
	for n := 2; ; n++ {
		if _, err := os.Lstat(dst); os.IsNotExist(err) {
			break
		}
		if _, err := os.Lstat(filepath.Join(dst, v1Moving)); err == nil {
			break
		}
		dst = filepath.Join(dir, fmt.Sprintf("v1-%d", n))
	}
	byDir := map[string][]string{dir: append(slices.Clone(v1Names), filepath.Base(cfgPath))}
	for _, p := range logs {
		if p != "" {
			byDir[filepath.Dir(p)] = append(byDir[filepath.Dir(p)], filepath.Base(p))
		}
	}
	var moves []string
	for d, names := range byDir {
		ents, err := os.ReadDir(d)
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		for _, e := range ents {
			if p := filepath.Join(d, e.Name()); p != cfgPath && sodeFile(e.Name(), names) {
				moves = append(moves, p)
			}
		}
	}
	// The config goes last: a move cut short runs again on the next start.
	moves = append(moves, cfgPath)
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return "", err
	}
	mark := filepath.Join(dst, v1Moving)
	if err := os.WriteFile(mark, nil, 0o600); err != nil {
		return "", err
	}
	for _, p := range moves {
		if err := moveAcross(p, filepath.Join(dst, filepath.Base(p))); err != nil {
			return "", fmt.Errorf("moving the v1 files to %s: %w", dst, err)
		}
	}
	if err := os.Remove(mark); err != nil {
		return "", err
	}
	log.Printf("config: %s is a Sode v1 configuration; moved %d v1 files to %s, so Sode starts as a fresh install", cfgPath, len(moves), dst)
	return dst, nil
}

// v1Moving marks a v1 directory whose move is not done, so the next start goes on into it.
const v1Moving = ".moving"

// renameFile is a seam: tests cannot put a log on another volume.
var renameFile = os.Rename

// moveAcross copies and removes when from is on another volume (EXDEV), as a log path can be.
func moveAcross(from, to string) error {
	err := renameFile(from, to)
	if !errors.Is(err, syscall.EXDEV) {
		return err
	}
	if err := copyTree(from, to); err != nil {
		return err
	}
	return os.RemoveAll(from)
}

func copyTree(from, to string) error {
	fi, err := os.Lstat(from)
	if err != nil {
		return err
	}
	if fi.IsDir() {
		if err := os.MkdirAll(to, fi.Mode().Perm()); err != nil {
			return err
		}
		ents, err := os.ReadDir(from)
		if err != nil {
			return err
		}
		for _, e := range ents {
			if err := copyTree(filepath.Join(from, e.Name()), filepath.Join(to, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%s is not a file or directory", from)
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fi.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func sodeFile(entry string, names []string) bool {
	for _, n := range names {
		stem := strings.TrimSuffix(n, filepath.Ext(n))
		if entry == n || strings.HasPrefix(entry, n+".") || strings.HasPrefix(entry, stem+".") {
			return true
		}
	}
	return false
}

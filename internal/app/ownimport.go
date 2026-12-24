package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"gopkg.in/yaml.v3"
)

// Limits of an own import (docs/agents/profiles.md). Every signed-in user has it, so its limits are far below the
// Administrator's. Vars so tests can make them small.
var (
	// ownMaxUpload: an own export with the full names of three 65,536 by 65,536 routers is about 2 MiB.
	ownMaxUpload int64 = 8 << 20
	// ownMaxUnpacked counts the files of ownReads together. The largest profile is about 50 KiB of YAML, so a backup
	// with twenty full profiles fits.
	ownMaxUnpacked int64 = 1 << 20
	// ownMaxMarks is for one file (yamlMarks). The profile with the most values has about 25,000, a usual full one 7,000.
	ownMaxMarks   = 60_000
	ownImportTime = 2 * time.Minute // for the whole upload
	ownImportWait = 5 * time.Second // the page checks again on each router change, so a second import waits a little
)

// ownReads is all that planOwn uses. The names, panels and images of a backup stay packed.
var ownReads = []string{"manifest.yaml", "routers.yaml", "users.yaml"}

const (
	ownMaxRouters = 64   // far more than any Sode has
	ownMaxKeys    = 1000 // of one mapping; the largest in an export has far fewer
)

// ownErrMax cuts the YAML faults of a file, which can be one for each of its values.
const ownErrMax = 500

func ownTooLarge(format string, args ...any) error {
	return &exportErr{http.StatusRequestEntityTooLarge, "too_large", fmt.Sprintf(format, args...) + " An Administrator can import it in Settings > Server."}
}

// ownImportSlots gives each user one own import at a time.
type ownImportSlots struct {
	mu    sync.Mutex
	users map[string]chan struct{} // by user id; closed when that import ends
	read  sync.Mutex               // one file unpacked and parsed at a time, for all users
}

// take waits up to ownImportWait for the user's slot. free gives it back.
func (s *ownImportSlots) take(ctx context.Context, id string) (free func(), ok bool) {
	ctx, cancel := context.WithTimeout(ctx, ownImportWait)
	defer cancel()
	for {
		s.mu.Lock()
		busy := s.users[id]
		if busy == nil {
			mine := make(chan struct{})
			if s.users == nil {
				s.users = map[string]chan struct{}{}
			}
			s.users[id] = mine
			s.mu.Unlock()
			return func() {
				s.mu.Lock()
				delete(s.users, id)
				s.mu.Unlock()
				close(mine)
			}, true
		}
		s.mu.Unlock()
		select {
		case <-busy:
		case <-ctx.Done():
			return nil, false
		}
	}
}

// stageOwn reads the file of an own import. Its staging directory is gone when it returns, and the bundle holds the
// profile of the one file user that the import reads.
func (a *App) stageOwn(body io.Reader, me config.User) (*exportBundle, error) {
	dir, done, err := a.stageDir()
	defer done()
	if err != nil {
		return nil, err
	}
	var tooBig *http.MaxBytesError
	switch err := saveUpload(dir, http.MaxBytesReader(nil, io.NopCloser(body), ownMaxUpload)); {
	case errors.Is(err, os.ErrDeadlineExceeded):
		return nil, &exportErr{http.StatusRequestTimeout, "timeout", "The upload took too long. Try again."}
	case errors.As(err, &tooBig):
		return nil, ownTooLarge("The file is over %d MiB.", ownMaxUpload>>20)
	case err != nil:
		return nil, err
	}
	a.ownImports.read.Lock()
	defer a.ownImports.read.Unlock()
	files, err := unpackUpload(dir, stageLimits{entry: ownMaxUnpacked, total: ownMaxUnpacked, entries: ownMaxEntries,
		reads: func(name string) bool { return slices.Contains(ownReads, name) },
		over:  ownTooLarge("The users and routers in the file are over %d MiB.", ownMaxUnpacked>>20)})
	if err != nil {
		return nil, err
	}
	if err := checkOwnYAML(files); err != nil {
		return nil, err
	}
	b, err := loadExport(files)
	if err != nil {
		var ee *exportErr
		if errors.As(err, &ee) {
			ee.msg = cut(ee.msg, ownErrMax)
		}
		return nil, err
	}
	same := b.Manifest.Install != "" && b.Manifest.Install == a.r().cfg.InstallUID
	from, found := ownFrom(b, me, same)
	if found {
		if p, err := json.Marshal(from.Profile); err != nil || len(p) > config.MaxProfileBytes {
			return nil, ownTooLarge("The profile in the file is over %d KiB.", config.MaxProfileBytes>>10)
		}
	}
	for i, u := range b.Users {
		if u.ID != from.ID || u.Name != from.Name {
			b.Users[i].Profile = config.Profile{}
		}
	}
	return b, nil
}

// checkOwnYAML refuses a file with more values than an export of a user has, before loadExport reads it. The marks
// come first, since a count of them needs no parse.
func checkOwnYAML(dir string) error {
	for _, name := range ownReads {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		many := ownTooLarge("%s in the file has too many values.", name)
		if yamlMarks(b) > ownMaxMarks {
			return many
		}
		var n yaml.Node
		if yaml.Unmarshal(b, &n) != nil {
			continue // loadExport names the fault
		}
		if hasAlias(&n) { // no export of Sode has one
			return badExport("%s has a YAML alias, so it is not a Sode export", name)
		}
		if hasBigMapping(&n) {
			return many
		}
		if listOver(&n, "users", config.MaxUsers) || listOver(&n, "routers", ownMaxRouters) {
			return ownTooLarge("%s in the file has too many users or routers.", name)
		}
	}
	return nil
}

// yamlMarks counts the characters that can start or part values. A mark in a name or a comment counts too.
func yamlMarks(b []byte) (n int) {
	for _, c := range b {
		switch c {
		case '\n', ',', ':', '-', '?', '[', '{':
			n++
		}
	}
	return n
}

func hasBigMapping(n *yaml.Node) bool {
	return n.Kind == yaml.MappingNode && len(n.Content) > 2*ownMaxKeys || slices.ContainsFunc(n.Content, hasBigMapping)
}

func hasAlias(n *yaml.Node) bool {
	return n.Kind == yaml.AliasNode || slices.ContainsFunc(n.Content, hasAlias)
}

// listOver says whether the list under key at the top of doc has more than max entries.
func listOver(doc *yaml.Node, key string, max int) bool {
	for _, m := range doc.Content {
		for i := 0; m.Kind == yaml.MappingNode && i+1 < len(m.Content); i += 2 {
			if m.Content[i].Value == key && len(m.Content[i+1].Content) > max {
				return true
			}
		}
	}
	return false
}

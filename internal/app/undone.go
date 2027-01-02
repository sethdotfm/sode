package app

import (
	"slices"

	"github.com/sethdotfm/sode/internal/logstore"
)

// undoneIndex says which takes a later undo put back. It is the rule of the page (web/undone.js and goneOf in
// web/stepback.js). web/test/undone_cases.json holds the two in step. Give it the entries newest first: an undo that a
// later undo put back does not count.
type undoneIndex struct {
	get  func(id int) (logstore.Entry, bool) // one History entry, for the chain of a Retry
	back map[int]map[int]bool                // take → its levels that went back
}

// undoChainMax guards a loop: a chain of Retries this long is not real.
const undoChainMax = 50

// see notes what e put back. It answers true when e is an undo or a Retry of a failed one, which is never a take to
// undo. A second call for one entry changes nothing.
func (x *undoneIndex) see(e logstore.Entry) bool {
	root, ok := x.root(e)
	if !ok {
		return false
	}
	if x.whole(root) {
		return true // its take is on the router again
	}
	by := x.back[*root.Undo]
	if by == nil {
		by = map[int]bool{}
		x.back[*root.Undo] = by
	}
	for _, l := range confirmedLevels(e) {
		by[l] = true
	}
	return true
}

// root is the undo that e belongs to: e, or the undo that e repeats.
func (x *undoneIndex) root(e logstore.Entry) (logstore.Entry, bool) {
	for range undoChainMax {
		if e.Undo != nil {
			return e, true
		}
		if e.Retry == nil {
			break
		}
		var ok bool
		if e, ok = x.get(*e.Retry); !ok {
			break
		}
	}
	return logstore.Entry{}, false
}

// whole: every level that e changed went back (the Undone mark).
func (x *undoneIndex) whole(e logstore.Entry) bool { return x.all(e, takeLevels(e)) }

// gone: nothing of e is left to undo. A level with no source before never goes back, so it does not keep e.
func (x *undoneIndex) gone(e logstore.Entry) bool {
	can := slices.DeleteFunc(takeLevels(e), func(l int) bool {
		return !slices.ContainsFunc(e.Prev, func(p [2]int) bool { return p[0] == l && p[1] >= 0 })
	})
	return x.whole(e) || x.all(e, can)
}

func (x *undoneIndex) all(e logstore.Entry, levels []int) bool {
	return len(levels) > 0 && !slices.ContainsFunc(levels, func(l int) bool { return !x.back[e.ID][l] })
}

// confirmedLevels are the levels of e that the router confirmed. A failed entry with no list confirmed none.
func confirmedLevels(e logstore.Entry) []int {
	if e.OK {
		return e.Levels
	}
	if len(e.Failed) == 0 {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(e.Levels), func(l int) bool { return slices.Contains(e.Failed, l) })
}

// takeLevels are the levels that an undo of e has to put back: the confirmed ones, or all when there is none. The
// answer is a copy.
func takeLevels(e logstore.Entry) []int {
	if got := confirmedLevels(e); len(got) > 0 {
		return slices.Clone(got)
	}
	return slices.Clone(e.Levels)
}

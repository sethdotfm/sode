package logstore

import (
	"encoding/json"
	"slices"

	"github.com/sethdotfm/sode/internal/tieplan"
)

// The tie records of an Entry. internal/app plans and sends tie takes (tietake.go there); History keeps what they did.

// TieEnd is a router reference with the name that Sode had for it.
type TieEnd struct {
	Router string `json:"router"`
	N      int    `json:"n"`
	Name   string `json:"name,omitempty"`
}

// TieHop is a hop before the last, as the entry of the destination asked for keeps it. Entry is the hop's own
// entry; there is none when the tie line already carried the source. Result is connected, already or failed. Prev is
// the Prev of the hop's entry: what the tie line carried before. Late: the router confirmed a level of the hop after
// the take gave up (LateFrom). The hops after it were not sent.
type TieHop struct {
	Router  string   `json:"router"`
	Src     int      `json:"src"`
	Dst     int      `json:"dst"`
	Levels  []int    `json:"levels"`
	Tie     string   `json:"tie"`
	TieName string   `json:"tieName"`
	Entry   *int     `json:"entry,omitempty"`
	Result  string   `json:"result"`
	Prev    [][2]int `json:"prev"`
	Late    bool     `json:"late,omitempty"`
	// OneOff: the tie line is an Other route. It keeps the two stated ends and who stated them.
	OneOff *TieOneOff `json:"oneOff,omitempty"`
	// hide: what a caller with hidden visibility cannot see (Hide). Set only on a copy for that caller.
	hide *hopHide
}

// ViaLevel is the Via chain of one typed level of the destination asked for.
type ViaLevel struct {
	Level int `json:"level"`
	tieplan.Chain
}

// TieAlso is a destination that an External on the upstream end of a tie line also changes. Name is its name at that
// time. Via is the tie lines on the way, upstream first.
type TieAlso struct {
	Router string   `json:"router"`
	N      int      `json:"n"`
	Name   string   `json:"name,omitempty"`
	Via    []TieRef `json:"via"`
}

// TieOneOff is the Other route of a hop, as History keeps it. It has the two stated ends, with the names that
// Sode had for them, and who stated them.
type TieOneOff struct {
	From TieEnd `json:"from"`
	To   TieEnd `json:"to"`
	By   string `json:"by"`
}

// TieRef names a tie line. The API sends the same form.
type TieRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// OneOff: an Other route, which Sode keeps only while it is in use.
	OneOff bool `json:"oneOff,omitempty"`
}

// LateFrom marks h with the late answer of its hop entry e. The Result follows the amended entry.
func (h *TieHop) LateFrom(e Entry) {
	h.Late = true
	h.Result = "failed"
	if e.OK {
		h.Result = "connected"
		if len(e.Already) >= len(distinct(e.Levels)) {
			h.Result = "already"
		}
	}
}

func distinct(ls []int) []int {
	s := slices.Clone(ls)
	slices.Sort(s)
	return slices.Compact(s)
}

// A caller with hidden visibility gets null for a hop end that it cannot see, as in GET /tielines and the 409 bodies.
// The hop keeps its tie line id and name. Hide marks what to leave out, and only MarshalJSON reads the mark, so
// Retry and Redo still read the whole hop.
type hopHide struct {
	src, dst, from, to bool
	// prev: the levels of Prev whose source the caller cannot see.
	prev []int
}

// Hide gives a copy of h whose JSON has null for each end that the caller cannot see. The ends are src and dst of the
// hop, and from and to of its Other route. prev is the levels of Prev whose source the caller cannot see; the JSON
// leaves them out. The fields of the copy stay whole.
func (h TieHop) Hide(src, dst, from, to bool, prev []int) TieHop {
	h.hide = &hopHide{src: src, dst: dst, from: from, to: to, prev: prev}
	return h
}

func (h TieHop) MarshalJSON() ([]byte, error) {
	type plain TieHop
	if h.hide == nil {
		return json.Marshal(plain(h))
	}
	type oneOffOut struct {
		From *TieEnd `json:"from"`
		To   *TieEnd `json:"to"`
		By   string  `json:"by"`
	}
	// These fields are less deep than the ones of plain, so they take their place.
	out := struct {
		plain
		Src    *int       `json:"src"`
		Dst    *int       `json:"dst"`
		Prev   [][2]int   `json:"prev"`
		OneOff *oneOffOut `json:"oneOff,omitempty"`
	}{plain: plain(h), Prev: [][2]int{}}
	if !h.hide.src {
		out.Src = &h.Src
	}
	if !h.hide.dst {
		out.Dst = &h.Dst
	}
	for _, p := range h.Prev {
		if !slices.Contains(h.hide.prev, p[0]) {
			out.Prev = append(out.Prev, p)
		}
	}
	if o := h.OneOff; o != nil {
		out.OneOff = &oneOffOut{By: o.By}
		if !h.hide.from {
			out.OneOff.From = &o.From
		}
		if !h.hide.to {
			out.OneOff.To = &o.To
		}
	}
	return json.Marshal(out)
}

package app

import "github.com/sethdotfm/sode/internal/logstore"

// hop gives h as the caller sees it (logstore.TieHop.Hide). A source below zero is nothing routed, which is always visible.
func (v apiView) hop(h logstore.TieHop) logstore.TieHop {
	if !v.Hidden() {
		return h
	}
	rv := v.on(h.Router)
	var prev []int
	for _, p := range h.Prev {
		if p[1] >= 0 && !rv.Source(p[1]) {
			prev = append(prev, p[0])
		}
	}
	var from, to bool
	if o := h.OneOff; o != nil {
		from = !v.on(o.From.Router).Destination(o.From.N)
		to = !v.on(o.To.Router).Source(o.To.N)
	}
	return h.Hide(h.Src >= 0 && !rv.Source(h.Src), !rv.Destination(h.Dst), from, to, prev)
}

// hops gives each hop of hs as the caller sees it, in a new slice.
func (v apiView) hops(hs []logstore.TieHop) []logstore.TieHop {
	if hs == nil || !v.Hidden() {
		return hs
	}
	out := make([]logstore.TieHop, len(hs))
	for i, h := range hs {
		out[i] = v.hop(h)
	}
	return out
}

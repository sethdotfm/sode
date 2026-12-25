package app

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log"
	"slices"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// The rule of browseraddr.go for History (docs/agents/history.md, Addresses). The file keeps each address, and Sode
// takes it out of the copy that it sends.

// hideEntryAddrs gives e with no address of a browser, and says if it took one out. e shares no changed part with the
// result. The Err is about the router, so it stays.
func hideEntryAddrs(e logstore.Entry) (logstore.Entry, bool) {
	had := false
	whole := func(s string) string {
		if !isAddr(s) {
			return s
		}
		had = true
		return aBrowser
	}
	if e.Actor == nil { // else Client is the label of an API client
		e.Client = whole(e.Client)
	}
	e.BrowserOf = whole(e.BrowserOf)
	// The page of a Public panel has its address as the instance name (panelHeaders).
	if s := hideAddrs(e.Instance); s != e.Instance {
		e.Instance, had = s, true
	}
	cloned := false
	for i, h := range e.Hops {
		if h.OneOff == nil || !isAddr(h.OneOff.By) {
			continue
		}
		if !cloned {
			e.Hops, cloned = slices.Clone(e.Hops), true
		}
		o := *h.OneOff
		o.By, had = aBrowser, true
		e.Hops[i].OneOff = &o
	}
	return e, had
}

// whoKey is new at each start, so nobody can work out an address from a Who.
var whoKey = func() []byte { b := make([]byte, 32); rand.Read(b); return b }()

// pageEntry is e for a page that is not an Administrator's.
func pageEntry(e logstore.Entry) (logstore.Entry, bool) {
	out, had := hideEntryAddrs(e)
	if had && (out.Client != e.Client || out.BrowserOf != e.BrowserOf) {
		m := hmac.New(sha256.New, whoKey)
		m.Write([]byte(e.Client + "\n" + e.BrowserOf))
		out.Who = hex.EncodeToString(m.Sum(nil)[:8])
	}
	return out, had
}

// pageEntries is es for a page that is not an Administrator's, and says if it differs from es.
func pageEntries(es []logstore.Entry) ([]logstore.Entry, bool) {
	out, had := make([]logstore.Entry, len(es)), false
	for i, e := range es {
		var h bool
		out[i], h = pageEntry(e)
		had = had || h
	}
	return out, had
}

// sendForms sends full to each Administrator's page and narrow to the others. narrow nil: the two are the same. Each
// form becomes JSON one time at most, and only for a page that gets it. Caller holds mu.
func (a *App) sendForms(full, narrow any) {
	var forms [2][]byte
	for c := range a.clients {
		i, v := 0, full
		if narrow != nil && a.roleMu(c) != config.RoleAdministrator {
			i, v = 1, narrow
		}
		if forms[i] == nil {
			b, err := json.Marshal(v)
			if err != nil {
				log.Printf("marshal: %v", err)
				return
			}
			forms[i] = b
		}
		a.deliver(c, forms[i])
	}
}

// syncAddrsMu sends the newest page of History and the Protects again when c became an Administrator's page, or stopped to be one.
// The page then has nothing in the other form. Caller holds mu.
func (a *App) syncAddrsMu(c *client) {
	admin := a.roleMu(c) == config.RoleAdministrator
	if admin == c.histFull {
		return
	}
	c.histFull = admin
	p := a.readHello()
	if !admin {
		p.recent, _ = pageEntries(p.recent)
	}
	b, _ := json.Marshal(historyMsg{T: "history", Before: -1, Entries: p.recent, More: p.more})
	a.deliver(c, b)
	for _, u := range a.unitsInOrder(a.r()) {
		m := a.protectMsgOf(u, []protChange{})
		by, had := pageProtects(m.By)
		if !had {
			continue
		}
		if !admin {
			m.By = by
		}
		b, _ := json.Marshal(m)
		a.deliver(c, b)
	}
}

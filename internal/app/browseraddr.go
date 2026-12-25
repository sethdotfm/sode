package app

import (
	"net/netip"
	"regexp"
	"strings"

	"github.com/sethdotfm/sode/internal/logstore"
)

// Only an Administrator sees the address of a browser in a Communication Log row (docs/agents/comm-log.md). The address
// is in By, or in the text of Note and Err, in rows of each release. So the text is searched when a reader gets it, and
// a new row needs no case here.

// aBrowser is in the place of an address.
const aBrowser = "a browser"

// addrShape finds what can be an address, with or without a port. netip decides.
var addrShape = regexp.MustCompile(`\[?[0-9A-Fa-f.:]*[.:][0-9A-Fa-f.:]+(?:%[0-9A-Za-z_.-]+)?\]?(?::[0-9]+)?`)

// quad is an IPv4 address with other marks in front, as in "face:10.0.0.5".
var quad = regexp.MustCompile(`[0-9]{1,3}(?:\.[0-9]{1,3}){3}`)

func hideAddrs(s string) string {
	if !strings.ContainsAny(s, ".:") {
		return s
	}
	return addrShape.ReplaceAllStringFunc(s, func(m string) string {
		// The marks of the sentence can touch the address: "from 10.0.0.5: gone". They go one at a time, since an address
		// can end with "::".
		for end := len(m); end > 0; end-- {
			if isAddr(m[:end]) {
				return aBrowser + m[end:]
			}
			if c := m[end-1]; c != '.' && c != ':' {
				break
			}
		}
		if core := strings.Trim(m, ".:"); isAddr(core) {
			i := strings.Index(m, core)
			return m[:i] + aBrowser + m[i+len(core):]
		}
		return quad.ReplaceAllString(m, aBrowser)
	})
}

func isAddr(s string) bool {
	if _, err := netip.ParseAddrPort(s); err == nil {
		return true
	}
	_, err := netip.ParseAddr(strings.Trim(s, "[]"))
	return err == nil
}

// hideBrowsers is e for a reader who is not an Administrator. The rows of the Router link and of the server name
// routers and no browser. The Err of a router message is about the router too.
func hideBrowsers(e logstore.Sent) logstore.Sent {
	e.Addr, e.AddrProxy = "", false
	if e.Kind == kindLink || e.Kind == kindServer || e.ClientAddr {
		return e
	}
	e.By, e.Note = hideAddrs(e.By), hideAddrs(e.Note)
	if e.Cmd < 0 {
		e.Err = hideAddrs(e.Err)
	}
	return e
}

// adminOnly: the row has something that forReader takes out.
func adminOnly(e logstore.Sent) bool {
	if e.Save != nil || e.Addr != "" {
		return true
	}
	h := hideBrowsers(e)
	return h.By != e.By || h.Note != e.Note || h.Err != e.Err
}

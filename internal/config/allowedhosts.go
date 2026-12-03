package config

import (
	"fmt"
	"net/netip"
	"strings"
)

// ParseAllowedHosts reads SODE_ALLOWED_HOSTS: host names or IP addresses, comma-separated, as the Host header gives
// them less the port. They are lower case after this. Empty gives nil: any host.
func ParseAllowedHosts(v string) ([]string, error) {
	var out []string
	for _, h := range strings.Split(v, ",") {
		if h = strings.ToLower(strings.TrimSpace(h)); h == "" {
			continue
		}
		if !bareHost(h) {
			return nil, fmt.Errorf("allowed host %q must be a host name or IP address, with no scheme, port or path", h)
		}
		out = append(out, h)
	}
	return out, nil
}

func bareHost(h string) bool {
	if _, err := netip.ParseAddr(h); err == nil {
		return true
	}
	if len(h) > 253 {
		return false
	}
	for _, r := range h {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '-') {
			return false
		}
	}
	return true
}

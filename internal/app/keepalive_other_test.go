//go:build !linux

package app

import (
	"syscall"
	"testing"
)

// tcpKeepAlive skips: the socket option names for the keepalive values are different on each OS, and CI runs Linux.
func tcpKeepAlive(t *testing.T, _ syscall.RawConn) (idle, intvl, cnt int) {
	t.Helper()
	t.Skip("reads the keepalive values only on Linux")
	return 0, 0, 0
}

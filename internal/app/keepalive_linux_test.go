package app

import (
	"syscall"
	"testing"
)

// tcpKeepAlive reads the keepalive idle and interval (seconds) and probe count of a socket.
func tcpKeepAlive(t *testing.T, raw syscall.RawConn) (idle, intvl, cnt int) {
	t.Helper()
	var errs [3]error
	if err := raw.Control(func(fd uintptr) {
		idle, errs[0] = syscall.GetsockoptInt(int(fd), syscall.IPPROTO_TCP, syscall.TCP_KEEPIDLE)
		intvl, errs[1] = syscall.GetsockoptInt(int(fd), syscall.IPPROTO_TCP, syscall.TCP_KEEPINTVL)
		cnt, errs[2] = syscall.GetsockoptInt(int(fd), syscall.IPPROTO_TCP, syscall.TCP_KEEPCNT)
	}); err != nil {
		t.Fatal(err)
	}
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	return idle, intvl, cnt
}

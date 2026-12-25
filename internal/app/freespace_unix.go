//go:build linux || darwin || freebsd

package app

import "syscall"

// freeSpace is the room that Sode can write on the volume of dir. false: not known.
func freeSpace(dir string) (int64, bool) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, false
	}
	return int64(st.Bavail) * int64(st.Bsize), true
}

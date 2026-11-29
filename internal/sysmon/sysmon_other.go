//go:build !linux && !windows

package sysmon

import "syscall"

func cpuTimes() (idle, all uint64, ok bool) { return 0, 0, false }

// fillPlatform: di sistem lain (mis. macOS) hanya disk yang diukur.
func fillPlatform(s *Snapshot, path string) {
	var st syscall.Statfs_t
	if syscall.Statfs(path, &st) == nil {
		s.DiskTotal = uint64(st.Blocks) * uint64(st.Bsize)
		s.DiskFree = uint64(st.Bavail) * uint64(st.Bsize)
	}
}

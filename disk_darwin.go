package main

import "golang.org/x/sys/unix"

func isFAT32(dir string) bool {
	var s unix.Statfs_t
	return unix.Statfs(dir, &s) == nil && unix.ByteSliceToString(s.Fstypename[:]) == "msdos"
}

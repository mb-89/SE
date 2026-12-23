//go:build unix

package programs

import (
	"io/fs"
	"syscall"
)

// inode gives the number of the file: a new file at a path has another one, while a program that runs keeps its own. So two
// builds of one size and one time are two.
func inode(fi fs.FileInfo) uint64 {
	if s, ok := fi.Sys().(*syscall.Stat_t); ok {
		return uint64(s.Ino)
	}
	return 0
}

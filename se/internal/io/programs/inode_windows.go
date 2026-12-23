package programs

import (
	"io/fs"
	"syscall"
)

// inode gives the time at which the file was made: Windows has the number of a file only for one that is open.
func inode(fi fs.FileInfo) uint64 {
	if s, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		return uint64(s.CreationTime.Nanoseconds())
	}
	return 0
}

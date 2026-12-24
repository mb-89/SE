package ondisk

import (
	"io/fs"
	"syscall"
)

// changed gives the time of the last change of the file, which no program can set, and its number on the disk.
func changed(fi fs.FileInfo) (int64, uint64) {
	if st, ok := fi.Sys().(*syscall.Stat_t); ok {
		return syscall.TimespecToNsec(st.Ctim), st.Ino
	}
	return 0, 0
}

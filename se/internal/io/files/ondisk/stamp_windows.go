package ondisk

import (
	"io/fs"
	"syscall"
)

// changed gives the time at which the file was made: another file in its place has another one.
func changed(fi fs.FileInfo) (int64, uint64) {
	if st, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		return st.CreationTime.Nanoseconds(), 0
	}
	return 0, 0
}

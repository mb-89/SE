//go:build !linux && !windows

package ondisk

import "io/fs"

// changed gives nothing: SE does not know more of a file on this system than its size and its time.
func changed(fs.FileInfo) (int64, uint64) { return 0, 0 }

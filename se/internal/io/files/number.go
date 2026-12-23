package files

import "io/fs"

// Number gives a number that tells the folder or file fi from another one that comes to its path later, also for another
// program: its number on the disk, or on Windows the time at which it was made. 0: this system tells none.
func Number(fi fs.FileInfo) uint64 {
	made, node := changed(fi)
	if node == 0 {
		return uint64(made)
	}
	return node
}

// File gives the bytes of the file at the absolute path full: from the memory while the stamp of the file is the same.
func (m *Memory) File(full string) ([]byte, error) { return m.read(full, false) }

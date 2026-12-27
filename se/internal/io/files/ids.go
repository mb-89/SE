package files

import (
	"os"
	"path/filepath"
	"slices"
	"sync"
)

// IDs gives a function that numbers folders: the same number for the same folder, also after it went to another path, and
// a new one for another folder that stands at an old path. -1 is a path with none.
func IDs() func(dir string) int {
	var mu sync.Mutex
	var seen []os.FileInfo
	return func(dir string) int {
		mu.Lock()
		defer mu.Unlock()
		fi, err := os.Stat(filepath.FromSlash(dir))
		if err != nil {
			return -1
		}
		if i := slices.IndexFunc(seen, func(o os.FileInfo) bool { return os.SameFile(o, fi) }); i >= 0 {
			return i
		}
		seen = append(seen, fi)
		return len(seen) - 1
	}
}

package wholefile

import (
	"os"
	"path/filepath"
	"syscall"
)

// long gives the path p with its short 8.3 names (RUNNER~1) turned into long ones, as far as p exists: Windows
// gives the same folder under both names, and the rules compare paths as text (CI1.5). The rest is added as it is.
func long(p string) string {
	dir, rest := p, ""
	for {
		if _, err := os.Lstat(dir); err == nil {
			if l, ok := longName(dir); ok {
				return filepath.Join(l, rest)
			}
			return p
		}
		up := filepath.Dir(dir)
		if up == dir {
			return p
		}
		dir, rest = up, filepath.Join(filepath.Base(dir), rest)
	}
}

// longName asks Windows for the long name of the existing path p.
func longName(p string) (string, bool) {
	in, err := syscall.UTF16PtrFromString(p)
	if err != nil {
		return "", false
	}
	buf := make([]uint16, 260)
	for {
		n, err := syscall.GetLongPathName(in, &buf[0], uint32(len(buf)))
		if err != nil || n == 0 {
			return "", false
		}
		if int(n) <= len(buf) {
			return syscall.UTF16ToString(buf[:n]), true
		}
		buf = make([]uint16, n)
	}
}

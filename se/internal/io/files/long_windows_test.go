package files

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// shortName asks Windows for the short 8.3 name of the existing path p.
func shortName(t *testing.T, p string) string {
	in, err := syscall.UTF16PtrFromString(p)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]uint16, 260)
	n, err := syscall.GetShortPathName(in, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 || int(n) > len(buf) {
		t.Fatalf("GetShortPathName %s: %v", p, err)
	}
	return syscall.UTF16ToString(buf[:n])
}

// CI1.5 T1 (Windows): a short 8.3 path (C:\Users\RUNNER~1) and its long name give the same answer: the same real
// path, and a file under the short name is in the folder of the long name.
func TestShortNamesAreLong(t *testing.T) {
	home := os.Getenv("USERPROFILE")
	short := shortName(t, home)
	if short == home {
		t.Skipf("the volume of %s keeps no 8.3 names; the windows-install job's runner does (RUNNER~1)", home)
	}
	if a, b := realPath(short), realPath(home); a != b {
		t.Errorf("real path of %s: %s; of %s: %s; want the same", short, a, home, b)
	}
	f := Real{Root: t.TempDir(), Rules: Rules{Temp: filepath.ToSlash(home)}}
	if !f.Within(filepath.Join(short, "not-written-yet.txt"), nil) {
		t.Errorf("%s is not within %s; want the short name in the long folder", short, home)
	}
}

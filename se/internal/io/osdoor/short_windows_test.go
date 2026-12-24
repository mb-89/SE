package osdoor_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"se/internal/io/files"
	"se/internal/io/files/filerules"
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

// CI1.5 T1 (Windows, behind the OS door: C44 use 9): the files door gives a short 8.3 path (C:\Users\RUNNER~1) the
// answer of its long name: a file under the short name is in the folder of the long name, and the other way round.
func TestFilesDoorReadsShortNamesAsLong(t *testing.T) {
	home := os.Getenv("USERPROFILE")
	short := shortName(t, home)
	if short == home {
		t.Skipf("the volume of %s keeps no 8.3 names; the Windows runner of GitHub does (RUNNER~1)", home)
	}
	for _, c := range []struct{ root, p string }{{home, short}, {short, home}} {
		f := files.Real{Root: t.TempDir(), Rules: filerules.Rules{Temp: filepath.ToSlash(c.root)}}
		if !f.Within(filepath.Join(c.p, "not-written-yet.txt"), nil) {
			t.Errorf("a file under %s is not within %s; want the same folder", c.p, c.root)
		}
	}
}

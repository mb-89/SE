package wholefile

import (
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/files/filerules"
)

// CI1.5 T2 (every system): long, before the links are resolved, keeps a path that has no short name, and the part
// that does not exist yet is added as it is. The 8.3 case itself is tested behind the OS door (C44 use 9).
func TestLongKeepsTheRest(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "not", "written", "yet.txt")
	if got := filepath.ToSlash(RealPath(p)); !strings.HasSuffix(got, "/not/written/yet.txt") {
		t.Errorf("RealPath(%s) = %s; want the rest kept", p, got)
	}
	if a, b := RealPath(long(dir)), RealPath(dir); a != b {
		t.Errorf("long changed the real path of %s: %s, want %s", dir, a, b)
	}
	f := filerules.Rules{Temp: filepath.ToSlash(dir), Links: RealPath}
	if !f.Within(p, nil) {
		t.Errorf("%s is not within %s", p, dir)
	}
}

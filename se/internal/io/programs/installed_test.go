package programs

import (
	"os"
	"path/filepath"
	"testing"
)

// Installed resolves the links of this program's path (TL1.1 L3): a link to the copy gives the copy's file.
func TestRealInstalledResolvesLinks(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	got, err := Process{}.Installed()
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(got) {
		t.Fatalf("%q is not an absolute path", got)
	}
	if real, err := filepath.EvalSymlinks(got); err != nil || real != got {
		t.Fatalf("%q still holds a link (%q, %v)", got, real, err)
	}
}

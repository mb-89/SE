package learn

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"se/internal/io/files"
)

// LN1.5 (SE_REAL=1): a junction needs no right on Windows, so a person or a tool can put one into the scratch folder, or make
// the folder itself one. SE names it, and gives no file that lies behind it: se push removes what this list gives.
//
// serves: F57
func TestRealAJunctionIsNotFollowed(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	for _, c := range []struct {
		what, at     string // the junction, from the top of the project
		names, links []string
	}{
		{"in the scratch folder", ".se/scratch/out", []string{"a.py"}, []string{"out"}},
		{"the scratch folder itself", ".se/scratch", nil, []string{""}},
		{"the folder above it", ".se", nil, []string{""}},
	} {
		t.Run(c.what, func(t *testing.T) {
			top, other := t.TempDir(), t.TempDir()
			own := filepath.Join(other, "own.py")
			at := filepath.Join(top, filepath.FromSlash(c.at))
			if err := os.MkdirAll(filepath.Dir(at), 0o700); err != nil {
				t.Fatal(err)
			}
			write := func(p string) {
				if err := os.WriteFile(p, []byte("print(1)\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			write(own)
			if len(c.names) > 0 {
				write(filepath.Join(top, ".se", "scratch", "a.py"))
			}
			if b, err := exec.Command("cmd", "/c", "mklink", "/J", at, other).CombinedOutput(); err != nil {
				t.Fatalf("mklink: %v: %s", err, b)
			}
			f := files.Real{Root: top, Rules: files.Rules{Owners: files.Owners{files.Root: owner}, Repo: filepath.ToSlash(top)}}
			names, links := scratchFiles(f, scratchDir)
			if !slices.Equal(names, c.names) || !slices.Equal(links, c.links) {
				t.Errorf("the files %q and the links %q; want %q and %q", names, links, c.names, c.links)
			}
			if _, err := os.Stat(own); err != nil {
				t.Errorf("the file of the person is gone: %v", err)
			}
		})
	}
}

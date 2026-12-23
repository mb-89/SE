package osdoor_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"se/internal/io/files"
)

// LN1.5 (Windows; SE_REAL=1): a junction needs no right on Windows, so a person or a tool can put one into the scratch folder,
// or make the folder itself one. The files door calls it a link, as each symbolic link, so se push takes nothing that lies
// behind it (learn: scratchFiles, whose tests hold the rest in memory).
//
// serves: F57
func TestRealAJunctionIsALink(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	for _, at := range []string{".se/scratch/out", ".se/scratch", ".se"} {
		t.Run(at, func(t *testing.T) {
			top, other := t.TempDir(), t.TempDir()
			link := filepath.Join(top, filepath.FromSlash(at))
			if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
				t.Fatal(err)
			}
			own := filepath.Join(other, "own.py")
			if err := os.WriteFile(own, []byte("print(1)\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if b, err := exec.Command("cmd", "/c", "mklink", "/J", link, other).CombinedOutput(); err != nil {
				t.Fatalf("mklink: %v: %s", err, b)
			}
			f := files.Real{Root: top, Rules: files.Rules{Owners: files.Owners{files.Root: "learn"}, Repo: filepath.ToSlash(top)}}
			if !f.Linked(at) {
				t.Errorf("%s is a junction, and SE takes it for a folder of the project", at)
			}
			if up := filepath.ToSlash(filepath.Dir(at)); up != "." && f.Linked(up) {
				t.Errorf("%s is a folder, and SE takes it for a link", up)
			}
			if f.Linked(at + "/own.py") {
				t.Errorf("the file behind the junction is a file, and SE takes it for a link")
			}
		})
	}
}

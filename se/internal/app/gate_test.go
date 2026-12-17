package app

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"se/internal/io/git"
)

// R-1 (VC2.3 G7): se checkpoint is gone; it answers as any name SE does not know.
func TestCheckpointCommandIsGone(t *testing.T) {
	x, _ := world(t, true)
	if err := x.Git.(*git.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(x, "", "checkpoint", "--step", "kickoff"); code != 2 ||
		!strings.HasPrefix(errs, "se: refused: unknown command checkpoint") {
		t.Fatalf("se checkpoint: %d %q", code, errs)
	}
}

// R-2 (VC2.3 G8): the step usage and the step target's run answer name the step target, not se checkpoint.
func TestStepTextsNameTheStep(t *testing.T) {
	x, _ := world(t, true)
	if err := x.Git.(*git.Fake).CheckoutNew("work"); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := run(x, "", "6.1", "--help"); code != 0 || !strings.HasSuffix(out, ", then se 6.1\n") {
		t.Fatalf("se 6.1 --help: %d %q", code, out)
	}
	if code, out, _ := run(x, "", "kickoff"); code != 0 || !strings.HasSuffix(out, ", then se kickoff\n") {
		t.Fatalf("se kickoff: %d %q", code, out)
	}
}

var named = regexp.MustCompile(`(^|[^a-z_])se checkpoint`)

// R-3 (VC2.3 G7): no shipped text names se checkpoint: the agent file, the check manifests, the answers of the code.
func TestNoTextNamesCheckpoint(t *testing.T) {
	root := ".."
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasSuffix(p, "_test.go") {
			return err
		}
		switch filepath.Ext(p) {
		case ".go", ".md", ".yaml", ".toml":
		default:
			return nil
		}
		if strings.HasSuffix(p, filepath.Join("registry", "old-tools.yaml")) {
			return nil // the record of what became of each old tool: "checkpoint, dropped"
		}
		b, err := os.ReadFile(p)
		if err == nil && named.Match(b) {
			t.Errorf("%s names se checkpoint", p)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

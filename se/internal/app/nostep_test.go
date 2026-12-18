package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// T4 (PS1.5, card): the command line holds no step code: no file of the package names steps/resolved or vc/read,
// and writeSteps is gone. The daemon's parts write and answer them.
func TestAppHasNoStepCode(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range []string{`"steps/resolved"`, `"vc/read"`, "writeSteps"} {
			if strings.Contains(string(b), w) {
				t.Errorf("%s names %s", f, w)
			}
		}
	}
}

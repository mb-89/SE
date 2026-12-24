package itemkit

import (
	"os"
	"path/filepath"
	"testing"
)

// The rules between the facets hold in each requirement of SE itself.
//
// serves: F44.d
func TestTheFacetsOfSEsRequirements(t *testing.T) {
	files, _ := filepath.Glob("../../../../requirements/*.md")
	if len(files) == 0 {
		t.Fatal("no file in requirements/")
	}
	for _, p := range files {
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range facetFindings(Parse(filepath.Base(p), b)) {
			t.Errorf("%s: %s", filepath.Base(p), f.Cause)
		}
	}
}

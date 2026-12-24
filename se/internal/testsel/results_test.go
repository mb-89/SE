package testsel

import (
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/resolve"
)

// Finding 19 of the wave 1 review (C41): a newer major of a results file is refused, an older one is read.
func TestResultsFormat(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed(resultsDir+"a1.json", []byte(`{"format": "results/2", "passed": 3}`))
	if _, err := ResultsFor(tree, "a1"); err == nil || !strings.HasSuffix(err.Error(), "results/2 is newer than this SE reads; run RUNME --upgrade") {
		t.Fatalf("newer: %v", err)
	}
	_ = tree.Seed(resultsDir+"a1.json", []byte(`{"format": "results/0", "passed": 3}`))
	if r, err := ResultsFor(tree, "a1"); err != nil || r.Passed != 3 {
		t.Fatalf("older: %+v %v", r, err)
	}
}

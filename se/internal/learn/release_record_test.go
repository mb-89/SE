package learn

import (
	"slices"
	"testing"

	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/resolve"
)

// T7 (ST1.5, DEC-U57): the retro reads the missed tests of a release record in YAML, .se/releases/<version>.yaml.
func TestRetroReadsYAMLReleaseRecord(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed(".se/releases/0.1.0.yaml", []byte("format: release/1\nversion: 0.1.0\nmissed:\n  - calc.TestEndToEnd\n"))
	got := missed(doorset.IO{Files: tree})
	if !slices.Equal(got, []string{"calc.TestEndToEnd (release 0.1.0)"}) {
		t.Fatalf("missed: %q", got)
	}
}

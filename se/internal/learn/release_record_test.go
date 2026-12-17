package learn

import (
	"slices"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/resolve"
)

// T7 (ST1.5, DEC-U57): the retro reads the missed tests of a release record in YAML, .se/releases/<version>.yaml.
func TestRetroReadsYAMLReleaseRecord(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	_ = tree.Seed(".se/releases/0.1.0.yaml", []byte("format: release/1\nversion: 0.1.0\nmissed:\n  - calc.TestEndToEnd\n"))
	got := missed(sio.IO{Files: tree})
	if !slices.Equal(got, []string{"missed by the impact check: calc.TestEndToEnd (release 0.1.0)"}) {
		t.Fatalf("missed: %q", got)
	}
}

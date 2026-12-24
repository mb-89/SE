package testsel

import (
	"strings"
	"testing"

	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// T5 (ST1.9 D5): the hash of an I/O module's last real pass is in .se/io-suites.yaml; another hash is stale, the
// same is not, a file that does not read is an error.
func TestIOStaleYAML(t *testing.T) {
	if ioSuitesPath != ".se/io-suites.yaml" {
		t.Fatalf("path %s", ioSuitesPath)
	}
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	g := vcs.NewFake(tree)
	g.Init("main")
	_ = tree.Seed("gitio/g.go", []byte("package gitio\n"))
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := doorset.IO{Files: tree, VCS: g}
	h, _ := moduleHash(x, "gitio")
	for text, stale := range map[string]bool{
		"format: io-suites/1\nsuite:\n  gitio:\n    hash: " + h + "\n":                                                        false,
		"format: io-suites/1\nsuite:\n  gitio:\n    hash: 0000000000000000000000000000000000000000000000000000000000000000\n": true,
		"format: io-suites/1\nsuite: [\n": false,
	} {
		_ = tree.Seed(ioSuitesPath, []byte(text))
		got, err := IOStale(x, "gitio", "gitio")
		if got != stale || (err != nil) != strings.HasSuffix(text, "[\n") {
			t.Errorf("%q: stale %v, %v; want %v", text, got, err, stale)
		}
	}
}

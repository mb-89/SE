package msg_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/programs"
	"se/internal/msg"
)

// T2 of MOD1.4 (was K-6): the catalog SE is built with holds no example, error case or story list of a name.
func TestCatalogHoldsNoExample(t *testing.T) {
	for _, f := range []string{"examples:", "errors:", "commands:", "actions:"} {
		for i, l := range strings.Split(msg.ContractsCUE, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), f) && !strings.Contains(l, "?:") {
				t.Errorf("contracts.cue:%d: %s; want it in the examples.cue of the name's module", i+1, strings.TrimSpace(l))
			}
		}
	}
}

// K-5 (SE_REAL=1: it runs the cue program): `cue exp gengotypes` on the copy gives the committed Go types, byte for
// byte. It runs in a temporary folder, so the tree is not touched.
func TestGeneratedTypesAreCurrent(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("runs the cue program: set SE_REAL=1")
	}
	// a copy of the contracts with SE's module files, so that `go tool cue` finds the cue SE pins
	dir := t.TempDir()
	for name, from := range map[string]string{"contracts.cue": "contracts.cue", "cue.mod/module.cue": "../../cue.mod/module.cue",
		"go.mod": "../../go.mod", "go.sum": "../../go.sum"} {
		b, err := os.ReadFile(from)
		if err != nil {
			t.Fatal(err)
		}
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	res, err := programs.Real{Dir: dir}.Run("go", []string{"tool", "cue", "exp", "gengotypes", "."}, "")
	if err != nil || res.Exit != 0 {
		t.Fatalf("cue exp gengotypes: %+v %v", res, err)
	}
	gen, _ := filepath.Glob(filepath.Join(dir, "cue_types*_gen.go"))
	if len(gen) != 1 {
		t.Fatalf("cue exp gengotypes wrote %v", gen)
	}
	got, _ := os.ReadFile(gen[0])
	want, _ := os.ReadFile("cue_types_gen.go")
	if string(got) != string(want) {
		t.Error("se/internal/msg/cue_types_gen.go is not what contracts.cue gives: run go generate ./internal/msg in se/")
	}
}

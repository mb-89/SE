package msg_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/cmd/cue/cmd"

	"se/internal/msg"
	"se/internal/msg/contract"
)

// T2 of MOD1.4 (was K-6): no contract that SE is built with holds an example, error case or story list of a name.
func TestCatalogHoldsNoExample(t *testing.T) {
	for _, c := range append(contract.Own(), contract.File{Name: msg.Contracts, Src: msg.ContractsCUE}) {
		for i, l := range strings.Split(c.Src, "\n") {
			for _, f := range []string{"examples:", "errors:", "commands:", "actions:"} {
				if strings.HasPrefix(strings.TrimSpace(l), f) && !strings.Contains(l, "?:") {
					t.Errorf("%s:%d: %s; want it in the examples.cue of the name's module", c.Name, i+1, strings.TrimSpace(l))
				}
			}
		}
	}
}

// genTypes runs `cue exp gengotypes` in this process, on the CUE package of the working folder, and gives the Go
// types. It writes only to a temporary folder, so the tree is not touched.
func genTypes(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "cue_types_gen.go")
	c, err := cmd.New([]string{"exp", "gengotypes", "-o", out, "."})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Run(t.Context()); err != nil {
		t.Fatalf("cue exp gengotypes: %v", err)
	}
	return text(t, out)
}

// text gives the file at p with LF line ends: a checkout may have CRLF, the generator writes LF.
func text(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(b), "\r", "")
}

// K-5: the generator, run in the test process on this folder, gives the committed Go types, byte for byte (MSG1.11).
func TestGeneratedTypesAreCurrent(t *testing.T) {
	if genTypes(t) != text(t, "cue_types_gen.go") {
		t.Error("se/internal/msg/cue_types_gen.go is not what contracts.cue gives: run go generate ./internal/msg in se/")
	}
}

// MSG1.11: the test above can fail. In a copy of the CUE files with one more field in #Stamp, the generator gives
// other Go types, which hold the field.
func TestGeneratedTypesSeeANewField(t *testing.T) {
	committed, dir := text(t, "cue_types_gen.go"), t.TempDir()
	for name, from := range map[string]string{"contracts.cue": "contracts.cue", "examples.cue": "examples.cue",
		"cue.mod/module.cue": "../../cue.mod/module.cue"} {
		src := text(t, from)
		if name == "contracts.cue" {
			src = strings.Replace(src, "#Stamp: {", "#Stamp: {planted: string, ", 1)
		}
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	got := genTypes(t)
	if got == committed {
		t.Error("a new field in contracts.cue gives the same Go types")
	}
	if !strings.Contains(got, "`json:\"planted\"`") {
		t.Error("the Go types do not hold the new field")
	}
}

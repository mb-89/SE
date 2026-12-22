package errid

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

var update = flag.Bool("update", false, "write the generated constants")

const generated = "ids_gen.go"

// registered is an error as a manifest registers it, with the manifest.
type registered struct {
	ID          string
	Description string
	in          string
}

// register reads the errors of each module.yaml below dir. It reads the files themselves: the packages that load a manifest
// use the constants, and do not compile until those are there.
func register(t *testing.T, dir string) []registered {
	t.Helper()
	var out []registered
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if d != nil && d.IsDir() && d.Name() == "testdata" {
			return fs.SkipDir
		}
		if err != nil || d.Name() != "module.yaml" {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		var m struct{ Errors []registered }
		if err := yaml.Unmarshal(b, &m); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		for _, e := range m.Errors {
			e.in = p
			out = append(out, e)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// source gives the Go file with a constant for each error, sorted by name. Two errors with one name are an error.
func source(es []registered) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// Code generated from the errors: lists of the module manifests by se test --update se/internal/errid. DO NOT EDIT.\n\n" +
		"package errid\n\nvar (\n")
	slices.SortFunc(es, func(a, b registered) int { return strings.Compare(Name(a.ID), Name(b.ID)) })
	for i, e := range es {
		if i > 0 && Name(es[i-1].ID) == Name(e.ID) {
			return nil, fmt.Errorf("%s and %s register %s: an ID names one error", es[i-1].in, e.in, e.ID)
		}
		fmt.Fprintf(&b, "\t// %s: %s\n\t%[1]s = ID{%[3]q}\n", Name(e.ID), strings.Join(strings.Fields(e.Description), " "), e.ID)
	}
	b.WriteString(")\n")
	return format.Source(b.Bytes())
}

// ER1.6: the constants are what the manifests register.
func TestTheConstantsAreCurrent(t *testing.T) {
	want, err := source(register(t, filepath.Join("..", "..")))
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		if err := os.WriteFile(generated, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := os.ReadFile(generated)
	if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r"), nil), want) {
		t.Errorf("se/internal/errid/%s is not what the errors: of the manifests give: run se test --update se/internal/errid", generated)
	}
}

// The test above can fail: a new entry changes the file, and an entry that two modules register is refused.
func TestTheRegister(t *testing.T) {
	es := []registered{{ID: "land.nothing", Description: "Nothing\n is new.", in: "a"}, {ID: "hub.key-gone", Description: "No key.", in: "b"}}
	b, err := source(es)
	if err != nil || !strings.Contains(string(b), "// LandNothing: Nothing is new.\n\tLandNothing = ID{\"land.nothing\"}") || !strings.Contains(string(b), "HubKeyGone") {
		t.Errorf("%v\n%s", err, b)
	}
	if _, err := source(append(es, registered{ID: "land.nothing", in: "c"})); err == nil || !strings.Contains(err.Error(), "a and c register land.nothing") {
		t.Errorf("twice: %v", err)
	}
}

// An ID goes through a message as its text, and none is left out.
func TestAnIDInAMessage(t *testing.T) {
	type m struct {
		ID ID `json:"id,omitzero"`
	}
	for want, id := range map[string]ID{`{"id":"land.nothing"}`: {"land.nothing"}, `{}`: {}} {
		b, err := json.Marshal(m{id})
		var back m
		if err != nil || string(b) != want || json.Unmarshal(b, &back) != nil || back.ID != id {
			t.Errorf("%s %v, back %v; want %s", b, err, back, want)
		}
	}
}

package errid

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

var update = flag.Bool("update", false, "write the generated constants")

const generated = "ids_gen.go"

// registered is an error as a manifest registers it, with the manifest.
type registered struct {
	ID, Name, Description, Level, Fixed, Expects, Was string

	in string
}

// se: reads ../*/module.yaml ../io/*/module.yaml ../../tools/*/module.yaml ids_gen.go

// manifest is what a module.yaml holds of the register.
type manifest struct {
	Short  string
	Errors []registered
	Gone   []int
	From   int
}

// manifests reads each module.yaml below dir, by its path. It reads the files themselves: the packages that load a manifest use
// the constants, and do not compile until those are there.
func manifests(t *testing.T, dir string) map[string]manifest {
	t.Helper()
	out := map[string]manifest{}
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
		var m manifest
		if err := yaml.Unmarshal(b, &m); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
		out[p] = m
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// register gives the entries of all manifests.
func register(t *testing.T) []registered {
	var out []registered
	for p, m := range manifests(t, filepath.Join("..", "..")) {
		for _, e := range m.Errors {
			e.in = p
			out = append(out, e)
		}
	}
	return out
}

// source gives the Go file with a constant for each entry, sorted by name, and the lists of them by ID. Two entries with one
// name or one ID are an error.
func source(es []registered) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// Code generated from the errors: lists of the module manifests by se test --update se/internal/errid. DO NOT EDIT.\n\n" +
		"package errid\n\nconst (\n")
	slices.SortFunc(es, func(a, b registered) int { return strings.Compare(Name(a.Name), Name(b.Name)) })
	ids := map[string]registered{}
	for i, e := range es {
		if first, ok := ids[e.ID]; ok {
			return nil, fmt.Errorf("%s and %s register %s: an ID names one error", first.in, e.in, e.ID)
		}
		ids[e.ID] = e
		if i > 0 && Name(es[i-1].Name) == Name(e.Name) {
			return nil, fmt.Errorf("%s and %s name an error %s: a name is that of one constant", es[i-1].in, e.in, e.Name)
		}
		fmt.Fprintf(&b, "\t// %s: %s\n\t%[1]s known = %[3]q\n", Name(e.Name), strings.Join(strings.Fields(e.Description), " "), e.ID)
	}
	b.WriteString(")\n")
	slices.SortFunc(es, func(a, b registered) int { return strings.Compare(a.ID, b.ID) })
	for _, part := range []struct {
		name, says string
		in         func(e registered) bool
	}{{"Rules", "gives each entry of the register whose level the person sets, by ID.", func(e registered) bool { return e.Fixed == "" }},
		{"Errors", "gives each entry of the register that is fixed: an error that stops what was asked.", func(e registered) bool { return e.Fixed != "" }}} {
		fmt.Fprintf(&b, "\n// %s %s\nfunc %[1]s() []Entry {\n\treturn []Entry{\n", part.name, part.says)
		for _, e := range es {
			if !part.in(e) {
				continue
			}
			fmt.Fprintf(&b, "\t\t{ID: %s, Name: %q, Level: %q", Name(e.Name), e.Name, e.Level)
			for _, f := range [][2]string{{"Fixed", e.Fixed}, {"Expects", e.Expects}, {"Was", e.Was}} {
				if f[1] != "" {
					fmt.Fprintf(&b, ", %s: %q", f[0], f[1])
				}
			}
			b.WriteString("},\n")
		}
		b.WriteString("\t}\n}\n")
	}
	return format.Source(b.Bytes())
}

// ER1.6: the constants are what the manifests register.
func TestTheConstantsAreCurrent(t *testing.T) {
	want, err := source(register(t))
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

// The test above can fail: a new entry changes the file, and one ID or one name for two entries is refused.
func TestTheRegister(t *testing.T) {
	es := []registered{{ID: "chk-002", Name: "land.nothing", Description: "Nothing\n is new.", Level: "error", Fixed: "no", in: "a"},
		{ID: "hub-001", Name: "hub.key-gone", Description: "No key.", Level: "warning", in: "b"}}
	b, err := source(es)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"// LandNothing: Nothing is new.\n\tLandNothing known = \"chk-002\"", "HubKeyGone",
		`{ID: LandNothing, Name: "land.nothing", Level: "error", Fixed: "no"},`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("no %q in\n%s", want, b)
		}
	}
	for _, twice := range []registered{{ID: "chk-002", Name: "land.other", in: "c"}, {ID: "chk-003", Name: "land.nothing", in: "c"}} {
		if _, err := source(append(slices.Clone(es), twice)); err == nil || !strings.Contains(err.Error(), "a and c") {
			t.Errorf("%s %s: %v", twice.ID, twice.Name, err)
		}
	}
}

// ER1.7: a number that was used is never given again, so each number below the highest is one of an entry or stands in gone.
func TestNoNumberIsGivenTwice(t *testing.T) {
	for p, m := range manifests(t, filepath.Join("..", "..")) {
		used := map[int]bool{}
		for _, n := range m.Gone {
			used[n] = true
		}
		top := 0
		for _, e := range m.Errors {
			short, digits, _ := strings.Cut(e.ID, "-")
			n, _ := strconv.Atoi(digits)
			if used[n] || short != m.Short || n < m.From {
				t.Errorf("%s: %s has a number that is gone or used, or the prefix of another module", p, e.ID)
			}
			used[n], top = true, max(top, n)
		}
		for n := max(m.From, 1); n < top; n++ {
			if !used[n] {
				t.Errorf("%s: no entry has the number %d; name it in gone:", p, n)
			}
		}
	}
}

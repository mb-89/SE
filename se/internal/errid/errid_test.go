package errid_test

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/errid/register"
)

var update = flag.Bool("update", false, "write the generated constants")

// The two generated files: the constants, and what the register says of each.
const (
	constants = "ids_gen.go"
	entries   = "register/entries_gen.go"
)

// registered is an error as a manifest registers it, with the manifest.
type registered struct {
	ID, Name, Description, Level, Fixed, Expects string
	Doors                                        []string

	in string
}

// manifest is what a module.yaml holds of the register.
type manifest struct {
	Short  string
	Rules  []registered
	Errors []registered // the list of an older SE: that of main, until it has this one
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

// registry gives the entries of all manifests.
func registry(t *testing.T) []registered {
	var out []registered
	for p, m := range manifests(t, filepath.Join("..", "..")) {
		for _, e := range m.Rules {
			e.in = p
			out = append(out, e)
		}
	}
	return out
}

// source gives the two Go files by their paths: a constant for each entry, sorted by name, and the lists of the entries by ID. Two
// entries with one name or one ID are an error.
func source(es []registered) (map[string][]byte, error) {
	const head = "// Code generated from the errors: lists of the module manifests by se test --update se/internal/errid. DO NOT EDIT.\n\n"
	var b, list bytes.Buffer
	b.WriteString(head + "package errid\n\n// Each constant is the ID of an entry. What it means stands beside this ID in the module.yaml that registers it; se help <ID> shows it.\n\n")
	slices.SortFunc(es, func(a, b registered) int { return strings.Compare(register.Name(a.Name), register.Name(b.Name)) })
	ids := map[string]registered{}
	for i, e := range es {
		if first, ok := ids[e.ID]; ok {
			return nil, fmt.Errorf("%s and %s register %s: an ID names one error", first.in, e.in, e.ID)
		}
		ids[e.ID] = e
		if i > 0 && register.Name(es[i-1].Name) == register.Name(e.Name) {
			return nil, fmt.Errorf("%s and %s name an error %s: a name is that of one constant", es[i-1].in, e.in, e.Name)
		}
		fmt.Fprintf(&b, "const %s known = %q\n", register.Name(e.Name), e.ID)
	}
	list.WriteString(head + "package register\n\nimport \"se/internal/errid\"\n")
	slices.SortFunc(es, func(a, b registered) int { return strings.Compare(a.ID, b.ID) })
	for _, part := range []struct {
		name, says string
		in         func(e registered) bool
	}{{"Rules", "gives each entry of the register whose level the person sets, by ID.", func(e registered) bool { return e.Fixed == "" }},
		{"Errors", "gives each entry of the register that is fixed: an error that stops what was asked.", func(e registered) bool { return e.Fixed != "" }}} {
		fmt.Fprintf(&list, "\n// %s %s\nfunc %[1]s() []Entry {\n\treturn []Entry{\n", part.name, part.says)
		for _, e := range es {
			if !part.in(e) {
				continue
			}
			fmt.Fprintf(&list, "\t\t{ID: errid.%s, Name: %q, Level: %q", register.Name(e.Name), e.Name, e.Level)
			if len(e.Doors) > 0 {
				fmt.Fprintf(&list, ", Doors: %#v", e.Doors)
			}
			for _, f := range [][2]string{{"Fixed", e.Fixed}, {"Expects", e.Expects}} {
				if f[1] != "" {
					fmt.Fprintf(&list, ", %s: %q", f[0], f[1])
				}
			}
			list.WriteString("},\n")
		}
		list.WriteString("\t}\n}\n")
	}
	out := map[string][]byte{}
	for p, text := range map[string][]byte{constants: b.Bytes(), entries: list.Bytes()} {
		nice, err := format.Source(text)
		if err != nil {
			return nil, err
		}
		out[p] = nice
	}
	return out, nil
}

// ER1.6: the constants are what the manifests register.
func TestTheConstantsAreCurrent(t *testing.T) {
	if *update {
		renumber(t)
	}
	want, err := source(registry(t))
	if err != nil {
		t.Fatal(err)
	}
	for p, text := range want {
		if *update {
			if err := os.WriteFile(p, text, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		got, _ := os.ReadFile(p)
		if !bytes.Equal(bytes.ReplaceAll(got, []byte("\r"), nil), text) {
			t.Errorf("se/internal/errid/%s is not what the rules: of the manifests give: run se test --update se/internal/errid", p)
		}
	}
}

// renumber gives a free number to each entry whose number another entry of its manifest has too: two branches took the same one.
// The entry that origin/main has keeps its number, else the first in the file.
func renumber(t *testing.T) {
	top := filepath.Join("..", "..", "..")
	for p, m := range manifests(t, filepath.Join(top, "se")) {
		rel, err := filepath.Rel(top, p)
		if err != nil {
			t.Fatal(err)
		}
		var on manifest
		if b, err := exec.Command("git", "-C", top, "show", "origin/main:"+filepath.ToSlash(rel)).Output(); err == nil { // else no clone, or a new module
			_ = yaml.Unmarshal(b, &on)
		}
		old, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if text := renumbered(string(old), m, on); text != string(old) {
			t.Logf("%s: an entry got a new number, for two had the same one", rel)
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// renumbered gives the text of the manifest m with one entry per number; on is the manifest of main.
func renumbered(text string, m, on manifest) string {
	top := 0
	for _, n := range m.Gone {
		top = max(top, n)
	}
	keeps := map[string]string{} // a number, and the entry that keeps it
	for _, e := range slices.Concat(on.Rules, on.Errors, m.Rules) {
		n, _ := strconv.Atoi(e.ID[strings.LastIndex(e.ID, "-")+1:])
		top = max(top, n)
		if _, ok := keeps[e.ID]; !ok && slices.ContainsFunc(m.Rules, func(x registered) bool { return x.ID == e.ID && x.Name == e.Name }) {
			keeps[e.ID] = e.Name
		}
	}
	for _, e := range m.Rules {
		if keeps[e.ID] != e.Name {
			top++
			is := regexp.MustCompile(`(id: )` + regexp.QuoteMeta(e.ID) + `(,?\s+name: ` + regexp.QuoteMeta(e.Name) + `[\s,}])`)
			text = is.ReplaceAllString(text, fmt.Sprintf("${1}%s-%03d${2}", m.Short, top))
		}
	}
	return text
}

// Two branches took the number 2: the entry of main keeps it, and the other one gets the next free number.
func TestANumberThatTwoBranchesTook(t *testing.T) {
	read := func(text string) (m manifest) {
		if err := yaml.Unmarshal([]byte(text), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	const text = "short: hub\ngone: [4]\nrules:\n  - id: hub-001\n    name: hub.a\n  - id: hub-002\n    name: hub.b\n  - id: hub-002\n    name: hub.b-c\n  - {id: hub-003, name: hub.d}\n"
	for main, want := range map[string]string{
		"":                                       strings.Replace(text, "hub-002\n    name: hub.b-c", "hub-005\n    name: hub.b-c", 1),
		"errors: [{id: hub-002, name: hub.b-c}]": strings.Replace(text, "hub-002\n    name: hub.b\n", "hub-005\n    name: hub.b\n", 1),
	} {
		got := renumbered(text, read(text), read(main))
		if got != want {
			t.Errorf("with main %q\n%s\nwant\n%s", main, got, want)
		}
		if again := renumbered(got, read(got), read(main)); again != got {
			t.Errorf("it changes a manifest with no number twice:\n%s", again)
		}
	}
}

// TestTheConstantsAreCurrent can fail: a new entry changes the file, and one ID or one name for two entries is refused.
func TestTheRegister(t *testing.T) {
	es := []registered{{ID: "chk-002", Name: "land.nothing", Level: "error", Fixed: "no", in: "a"},
		{ID: "hub-001", Name: "hub.key-gone", Level: "warning", in: "b"}}
	b, err := source(es)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"const LandNothing known = \"chk-002\"\n", "HubKeyGone",
		`{ID: errid.LandNothing, Name: "land.nothing", Level: "error", Fixed: "no"},`} {
		if !strings.Contains(string(b[constants])+string(b[entries]), want) {
			t.Errorf("no %q in\n%s%s", want, b[constants], b[entries])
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
		for _, e := range m.Rules {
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

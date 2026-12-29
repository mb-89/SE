package errid

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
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

// register gives the entries of the manifests ms, and the IDs that are gone.
func register(ms map[string]manifest) (es []registered, gone []string) {
	for p, m := range ms {
		for _, e := range m.Errors {
			e.in = p
			es = append(es, e)
		}
		for _, n := range m.Gone {
			gone = append(gone, fmt.Sprintf("%s-%03d", m.Short, n))
		}
	}
	return es, gone
}

// source gives the Go file with a constant for each entry, sorted by name, and the lists of them by ID. Two entries with one
// name or one ID are an error. It names the IDs that are gone too, for the next one is checked against this file (twice).
func source(es []registered, gone ...string) ([]byte, error) {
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
	if len(gone) > 0 {
		b.WriteString("\n// No entry gets one of these IDs, for one had it before:\n")
		slices.Sort(gone)
		for _, id := range slices.Compact(gone) {
			fmt.Fprintf(&b, "// gone %s\n", id)
		}
	}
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

// next gives the generated file for the manifests ms. old is the file as it is: an ID in it that no entry has any more is gone,
// also when its module went and took its gone: along.
func next(old []byte, ms map[string]manifest) ([]byte, error) {
	es, gone := register(ms)
	for id := range given(old) {
		if !slices.ContainsFunc(es, func(e registered) bool { return e.ID == id }) {
			gone = append(gone, id)
		}
	}
	return source(es, gone...)
}

// ER1.6: the constants are what the manifests register.
func TestTheConstantsAreCurrent(t *testing.T) {
	ms := manifests(t, filepath.Join("..", ".."))
	got, _ := os.ReadFile(generated)
	want, err := next(got, ms)
	if err != nil {
		t.Fatal(err)
	}
	if *update {
		// The file as it is knows the numbers that were given. It is not written over while one of them is lost.
		if wrong := twice(got, ms); len(wrong) > 0 {
			t.Fatalf("se/internal/errid/%s stays as it is:\n%s", generated, strings.Join(wrong, "\n"))
		}
		if err := os.WriteFile(generated, want, 0o644); err != nil {
			t.Fatal(err)
		}
		got = want
	}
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

var (
	constant = regexp.MustCompile(`(?m)^\t// (\w+): (.*)\n\t\w+ +known += "([^"]+)"$`)
	goneID   = regexp.MustCompile(`(?m)^// gone (\S+)$`)
)

// given reads the IDs that were given out of the generated file: each with the entry that has it, or an empty one if it is gone.
func given(file []byte) map[string]registered {
	file = bytes.ReplaceAll(file, []byte("\r"), nil)
	out := map[string]registered{}
	for _, c := range constant.FindAllSubmatch(file, -1) {
		out[string(c[3])] = registered{ID: string(c[3]), Name: string(c[1]), Description: string(c[2])}
	}
	for _, g := range goneID.FindAllSubmatch(file, -1) {
		out[string(g[1])] = registered{}
	}
	return out
}

// twice gives what is wrong with the numbers of the manifests ms. old is the generated file as it was before: each ID in it is
// still that of the same entry, or its number stands in gone: of the module, or the module went. An entry is the same one while
// its name or its description stays. Below the highest number, a missing one is wrong also when old does not know it. A number
// below from: needs no gone:, for no entry can take it.
//
// old knows only what its branch knows. So after a merge in which both sides gave one number, ids_gen.go of main comes first, and
// the entry of the branch takes the next number. No test sees it when the entry of main moves instead.
func twice(old []byte, ms map[string]manifest) (wrong []string) {
	const unknown = ". If main never had it, take se/internal/errid/" + generated + " of main first"
	says := func(format string, a ...any) { wrong = append(wrong, fmt.Sprintf(format, a...)) }
	for p, m := range ms {
		used := map[int]bool{}
		for _, n := range m.Gone {
			used[n] = true
		}
		top := 0
		for _, e := range m.Errors {
			short, digits, _ := strings.Cut(e.ID, "-")
			n, _ := strconv.Atoi(digits)
			if used[n] || short != m.Short || n < m.From {
				says("%s: %s has a number that is gone or used, or the prefix of another module", p, e.ID)
			}
			used[n], top = true, max(top, n)
		}
		for n := max(m.From, 1); n < top; n++ {
			if !used[n] {
				says("%s: no entry has the number %d; name it in gone:", p, n)
			}
		}
	}
	es, ids := register(ms)
	now, from := map[string]registered{}, map[string]int{}
	for _, e := range es {
		now[e.ID] = e
	}
	for _, m := range ms {
		from[m.Short] = max(m.From, 1)
	}
	for id, was := range given(old) {
		short, digits, _ := strings.Cut(id, "-")
		n, _ := strconv.Atoi(digits)
		e, stays := now[id]
		switch {
		case !stays && from[short] > 0 && n >= from[short] && !slices.Contains(ids, id):
			says("%s had an entry and has none now: write %d in gone: of the module.yaml with short: %s%s", id, n, short, unknown)
		case stays && was.ID == "":
			says("%s: %s is gone, for an entry had it before: give this one the next number%s", e.in, id, unknown)
		case stays && Name(e.Name) != was.Name && strings.Join(strings.Fields(e.Description), " ") != was.Description:
			says("%s: %s was the ID of another entry, %s: give the new one the next number, and write %d in gone:. If it is the "+
				"same entry, change its name and its description one after the other, with se test --update se/internal/errid "+
				"after each%s", e.in, id, was.Name, n, unknown)
		}
	}
	slices.Sort(wrong)
	return wrong
}

// ER1.7: a number that was used is never given again.
func TestNoNumberIsGivenTwice(t *testing.T) {
	old, err := os.ReadFile(generated)
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range twice(old, manifests(t, filepath.Join("..", ".."))) {
		t.Error(w)
	}
}

// The test above can fail: whoever takes an error or a rule out names its number in gone, and no new one gets it.
func TestTheNumberOfARemovedErrorStaysTaken(t *testing.T) {
	const rule = "" // the text of fixed: a rule has none
	entry := func(id, name, fixed string) registered {
		return registered{ID: id, Name: name, Description: "Says " + name + ".", Level: "error", Fixed: fixed}
	}
	first, middle, last := entry("log-001", "log.first", "no"), entry("log-002", "log.middle", rule), entry("log-003", "log.last", "no")
	highestRule, only := entry("vc-001", "vc.rule", rule), entry("hub-001", "hub.only", "no")
	old, err := source([]registered{first, middle, last, highestRule, only})
	if err != nil {
		t.Fatal(err)
	}
	log := func(gone []int, es ...registered) manifest { return manifest{Short: "log", Errors: es, Gone: gone} }
	reworded, renamed := last, last
	reworded.Description, renamed.Name = "Says it better.", "log.final"
	for name, c := range map[string]struct {
		change map[string]manifest // what the manifests of the old register hold now; one with no short name is removed
		want   string              // "" is fine
	}{
		"nothing changed":                       {nil, ""},
		"the highest removed":                   {map[string]manifest{"log": log(nil, first, middle)}, "log-003"},
		"the highest removed, a new one on it":  {map[string]manifest{"log": log(nil, first, middle, entry("log-003", "log.new", "no"))}, "log-003"},
		"the highest removed, a rule on it":     {map[string]manifest{"log": log(nil, first, middle, entry("log-003", "log.new", rule))}, "log-003"},
		"the highest gone, a new one on it":     {map[string]manifest{"log": log([]int{3}, first, middle, entry("log-003", "log.new", "no"))}, "log-003"},
		"the highest gone, a new one after it":  {map[string]manifest{"log": log([]int{3}, first, middle, entry("log-004", "log.new", "no"))}, ""},
		"one in the middle removed":             {map[string]manifest{"log": log(nil, first, last)}, "2"},
		"one in the middle gone":                {map[string]manifest{"log": log([]int{2}, first, last)}, ""},
		"one in the middle, a new one on it":    {map[string]manifest{"log": log(nil, first, entry("log-002", "log.new", rule), last)}, "log-002"},
		"the highest rule removed":              {map[string]manifest{"vc": {Short: "vc"}}, "vc-001"},
		"the highest rule, an error on it":      {map[string]manifest{"vc": {Short: "vc", Errors: []registered{entry("vc-001", "vc.new", "no")}}}, "vc-001"},
		"the only one removed":                  {map[string]manifest{"hub": {Short: "hub"}}, "hub-001"},
		"the only one gone":                     {map[string]manifest{"hub": {Short: "hub", Gone: []int{1}}}, ""},
		"a module removed":                      {map[string]manifest{"hub": {}}, ""},
		"a module removed, a new one of its ID": {map[string]manifest{"hub": {}, "new": {Short: "hub", Errors: []registered{entry("hub-001", "new.one", "no")}}}, "hub-001"},
		"other words":                           {map[string]manifest{"log": log(nil, first, middle, reworded)}, ""},
		"another name":                          {map[string]manifest{"log": log(nil, first, middle, renamed)}, ""},
	} {
		ms := map[string]manifest{"log": log(nil, first, middle, last), "vc": {Short: "vc", Errors: []registered{highestRule}}, "hub": {Short: "hub", Errors: []registered{only}}}
		maps.Copy(ms, c.change)
		maps.DeleteFunc(ms, func(_ string, m manifest) bool { return m.Short == "" })
		got := strings.Join(twice(old, ms), "\n")
		if (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
	// The next file keeps each number, also when it does not stand in gone any more, or its module went.
	kept, err := next(old, map[string]manifest{"log": log([]int{3}, first, middle), "vc": {Short: "vc", Gone: []int{1}}})
	if err != nil {
		t.Fatal(err)
	}
	if kept, err = next(kept, map[string]manifest{"log": log([]int{3}, first, middle)}); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		m    manifest
		want string
	}{
		"in gone":                       {log([]int{3}, first, middle), ""},
		"not in gone any more":          {log(nil, first, middle), "log-003"},
		"one on a number that was gone": {log(nil, first, middle, last), "log-003"},
		"a module that comes back":      {manifest{Short: "hub", Errors: []registered{only}}, "hub-001"},
		"a rule of a removed module":    {manifest{Short: "vc", Errors: []registered{entry("vc-001", "vc.new", rule)}}, "vc-001"},
		"a module above the old ones":   {manifest{Short: "hub", From: 101, Errors: []registered{entry("hub-101", "hub.new", "no")}}, ""},
	} {
		if got := strings.Join(twice(kept, map[string]manifest{"m": c.m}), "\n"); (got == "") != (c.want == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

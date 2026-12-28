package processfiles_test

import (
	"io/fs"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/process"
	processfiles "se/process"
)

// chapters1to4 loads chapters/kickoff.cue and chapters/1-4/ only, so files of other chapters do not count.
func chapters1to4(t *testing.T) []process.Use { return loadChapters(t, "chapters/1-4/") }

// loadChapters loads chapters/kickoff.cue and the given folders of chapters/, so files of other chapters do not count.
func loadChapters(t *testing.T, dirs ...string) []process.Use {
	t.Helper()
	fsys := fstest.MapFS{}
	err := fs.WalkDir(processfiles.Chapters, "chapters", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || (p != "chapters/kickoff.cue" && !slices.ContainsFunc(dirs, func(d string) bool { return strings.HasPrefix(p, d) })) {
			return err
		}
		b, err := fs.ReadFile(processfiles.Chapters, p)
		fsys[p] = &fstest.MapFile{Data: b}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	m, fds := process.Load(fsys)
	if len(fds) != 0 {
		t.Fatalf("findings: %v", fds)
	}
	return m.Uses()
}

// fields gives a step model's rows by field name.
func fields(m *process.StepModel) map[string][]string {
	out := map[string][]string{"suppliers": m.Suppliers, "inputs": m.Inputs, "process": m.Process,
		"outputs": m.Outputs, "customers": m.Customers, "enablers": m.Enablers, "why": m.Why}
	if m.Skip != nil {
		out["skip"] = m.Skip
	}
	return out
}

// Every step of chapters 1 to 4 resolves, and no other.
func TestChapters1to4Resolve(t *testing.T) {
	var got []string
	for _, u := range chapters1to4(t) {
		got = append(got, u.ID+" "+u.Name)
		if want := strings.HasSuffix(u.ID, ".0"); (u.Model == nil) != want {
			t.Errorf("%s: a step model %v; every step but a kickoff has one", u.ID, u.Model != nil)
		}
	}
	slices.Sort(got)
	want := []string{"1.0 Kickoff", "1.1 Vision", "1.2 As-is", "1.3 Delta", "1.4 Prior art", "1.5 Value propositions", "1.6 Top risks",
		"1.7 Scope and non-goals", "1.8 PR-FAQ pressure test", "1.9 Pitch", "2.0 Kickoff", "2.1 User stories", "2.2 Context", "2.3 Use cases",
		"3.0 Kickoff", "3.1 Applicability matrix", "3.2 Functional requirements", "3.3 Quality requirements", "3.4 Assumptions into RAID",
		"4.0 Kickoff", "4.1 Function structure", "4.2 Decision criteria", "4.3 Option search", "4.4 Morphological box"}
	if !slices.Equal(got, want) {
		t.Errorf("the steps %q\nwant %q", got, want)
	}
}

// P-3 (F43): the kickoff is defined once and used per chapter with its own folder and tag.
func TestKickoffDefinedOnce(t *testing.T) {
	var hashes []string
	for _, u := range chapters1to4(t) {
		if u.Name != "Kickoff" {
			continue
		}
		n := strings.TrimSuffix(u.ID, ".0")
		if u.Step != "Kickoff" || !reflect.DeepEqual(u.Owns, []string{"ch" + n + "/kickoff/"}) ||
			!slices.Contains(u.Tags, "chapter-"+n) {
			t.Errorf("kickoff %s: step %q, owns %v, tags %v", u.ID, u.Step, u.Owns, u.Tags)
		}
		hashes = append(hashes, u.DefHash)
	}
	if len(hashes) != 4 || len(slices.Compact(slices.Clone(hashes))) != 1 {
		t.Fatalf("kickoff definition hashes = %v, want four equal", hashes)
	}
}

var supplierStep = regexp.MustCompile(`^(\d+\.\d+)[: ]`)

// P-4: each supplier of a step model that names a step is an input of the step.
func TestSuppliersAreInputs(t *testing.T) {
	n := 0
	for _, u := range chapters1to4(t) {
		if u.Model == nil {
			continue
		}
		for _, s := range u.Model.Suppliers {
			if m := supplierStep.FindStringSubmatch(s); m != nil {
				n++
				if !slices.Contains(u.Inputs, m[1]) {
					t.Errorf("%s: supplier %q is not an input %v", u.ID, s, u.Inputs)
				}
			}
		}
	}
	if n == 0 {
		t.Fatal("no supplier names a step")
	}
}

// P-5: no owned path of one use lies in another use's owned path, so a checkpoint knows its step.
func TestOwnsDisjoint(t *testing.T) {
	uses := chapters1to4(t)
	if len(uses) == 0 {
		t.Fatal("no uses")
	}
	for _, a := range uses {
		if len(a.Owns) == 0 {
			t.Errorf("%s owns nothing", a.ID)
		}
		for _, b := range uses {
			for _, pa := range a.Owns {
				for _, pb := range b.Owns {
					if a.ID != b.ID && strings.HasPrefix(pa, pb) {
						t.Errorf("%s owns %s, inside %s's %s", a.ID, pa, b.ID, pb)
					}
				}
			}
		}
	}
}

// named is a step that a line of a step model names, by its number and its name: "1.3 Delta: the distance".
var named = regexp.MustCompile(`^(?:Step )?(\d+\.\d+)(?: ([^:]+))?(?:$|: )`)

// Each step of chapters 1 to 3 says how it is done, as those of chapters 4 to 7 do; the kickoff has its goals alone. A step
// that a line names is there, under that name.
func TestChapters1to3SayHow(t *testing.T) {
	m, fds := process.Installed() // with what each output must hold
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	names := map[string]string{}
	for _, u := range m.Uses() {
		names[u.ID] = u.Name
	}
	seen := 0
	order := map[string]int{}
	for i, u := range m.Uses() {
		order[u.ID] = i
	}
	checked := 0
	for _, u := range m.Uses() {
		if u.ID[0] > '3' || u.Model == nil && (u.Kind == "gate" || strings.HasSuffix(u.ID, ".0") || slices.Contains(u.Tags, "gate-prep")) {
			continue
		}
		if u.Model == nil {
			t.Errorf("%s says nothing of how it is done", u.ID)
			continue
		}
		// the program refuses an output that lacks one of these, so the guidance names each
		outputs, skip := strings.Join(u.Model.Outputs, "\n"), false
		for _, h := range u.Holds {
			var want []string
			for _, x := range h.Sections {
				want = append(want, x.Name)
			}
			if h.Items != nil {
				want = append(want, h.Items.Prefix+"1")
				for _, x := range h.Items.Labels {
					want = append(want, x.Name)
				}
			}
			checked += len(want)
			for _, w := range want {
				if !strings.Contains(outputs, w) {
					t.Errorf("%s: its outputs do not name %q, which the program asks for", u.ID, w)
				}
			}
			skip = skip || len(h.Skip) > 0
		}
		if may := len(u.Model.Skip) > 0 && !nothingLeftOut.MatchString(u.Model.Skip[0]); skip != may {
			t.Errorf("%s: a line for a skip %v, and the program allows one %v", u.ID, may, skip)
		}
		for i, l := range slices.Concat(u.Model.Suppliers, u.Model.Customers) {
			at := named.FindStringSubmatch(l)
			if at == nil {
				continue
			}
			seen++
			if name, ok := names[at[1]]; !ok || at[2] != "" && at[2] != name {
				t.Errorf("%s names %q; step %s is %q", u.ID, l, at[1], name)
			}
			if supplier := i < len(u.Model.Suppliers); supplier != (order[at[1]] < order[u.ID]) {
				t.Errorf("%s: %q is on the wrong side: a supplier comes before the step, a customer after it", u.ID, l)
			}
		}
	}
	if checked < 32 {
		t.Errorf("only %d parts of the outputs were compared", checked)
	}
	if seen < 60 {
		t.Errorf("only %d lines name a step", seen)
	}
}

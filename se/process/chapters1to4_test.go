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
		if want := u.ID[0] == '4' && u.ID != "4.0"; (u.Model != nil) != want {
			t.Errorf("%s: a step model %v; every step of chapter 4 but its kickoff has one", u.ID, u.Model != nil)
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
			m := supplierStep.FindStringSubmatch(s)
			if s == "What exists today" { // 1.2 says how it is
				m = []string{"", "1.2"}
			}
			if m != nil {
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

// Nobody has decided how the steps of chapters 1 to 3 are done: each says so, and none has a way of its own.
func TestChapters1to3SayWhatIsOpen(t *testing.T) {
	m, fds := process.Installed() // with what each output must hold
	if len(fds) > 0 {
		t.Fatal(fds)
	}
	checked := 0
	for _, u := range m.Uses() {
		if u.ID[0] > '3' || u.Kind == "gate" || slices.Contains(u.Tags, "gate-prep") {
			continue
		}
		var open []string
		for _, h := range u.Holds {
			open = append(open, h.Open...)
		}
		checked++
		kickoff := strings.HasSuffix(u.ID, ".0") // it has its way
		if len(open) == 0 || u.Model != nil || slices.Contains(open, "how this step is done") == kickoff {
			t.Errorf("%s: open %q, a way %v", u.ID, open, u.Model != nil)
		}
	}
	if checked != 19 {
		t.Errorf("%d steps were checked", checked)
	}
}

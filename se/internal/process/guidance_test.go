package process

import (
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"se/internal/msg"
	"se/internal/testkit/cost"
	"se/internal/testkit/golden"
	processfiles "se/process"
)

// note gives the text of a note file.
func note(name, kind, tags, text string) string {
	return fmt.Sprintf("---\nname: %s\ndescription: The note %s.\nkind: %s\ntags: [%s]\n---\n\n%s\n", name, name, kind,
		tags, text)
}

// notes are the guidance notes of the test process (model_test.go): its uses carry the tags gate and review (the
// gates), design (the design review, derived from the gate) and kickoff.
func notes() map[string]string {
	return map[string]string{
		"guidance/all.md":               note("all", "rule", "", "Lead with the point."),
		"guidance/gate/checklist.md":    note("checklist", "rule", "review", "Check each open point."),
		"guidance/gate/reviewer.md":     note("reviewer", "skill", "", "Read only the exported chapter."),
		"guidance/design/depth.md":      note("depth", "skill", "gate", "Each design names its interfaces."),
		"guidance/kickoff/goals.md":     note("goals", "skill", "", "Write the goals first."),
		"guidance/kickoff/new-items.md": note("new-items", "tool", "", "se items new"),
	}
}

// guide gives the files of the guidance with extra files beside them; a "" value removes a file.
func guide(extra map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for p, s := range notes() {
		fsys[p] = &fstest.MapFile{Data: []byte(s)}
	}
	for p, s := range extra {
		if s == "" {
			delete(fsys, p)
			continue
		}
		fsys[p] = &fstest.MapFile{Data: []byte(s)}
	}
	return fsys
}

// resolveOK loads the test process, resolves it with the files and fails t on an error finding.
func resolveOK(t *testing.T, files fstest.MapFS) (*Resolution, []msg.Finding) {
	t.Helper()
	m, fs := Load(process(nil))
	if len(fs) > 0 {
		t.Fatalf("load: %+v", fs)
	}
	r, fs := Resolve(m, files)
	for _, f := range fs {
		if f.Severity == "error" {
			t.Fatalf("resolve: %+v", fs)
		}
	}
	return r, fs
}

// names gives the names of the notes of a use.
func names(t *testing.T, r *Resolution, id string) []string {
	t.Helper()
	u, ok := r.Use(id)
	if !ok {
		t.Fatalf("no use %s", id)
	}
	out := []string{}
	for _, n := range u.Notes {
		out = append(out, n.Name)
	}
	return out
}

// G-1: a session loads only its step's guidance (the card, F8.a): each use gets the notes its tags pick, no more.
func TestSessionLoadsOnlyItsStepsGuidance(t *testing.T) {
	r, _ := resolveOK(t, guide(nil))
	want := map[string][]string{
		"ch5/kickoff": {"all", "goals", "new-items"},
		"ch6/kickoff": {"all", "goals", "new-items"},
		"ch5/gate":    {"all", "reviewer", "checklist"},
		"ch6/gate":    {"all", "reviewer", "checklist", "depth"},
	}
	for id, w := range want {
		if got := names(t, r, id); !reflect.DeepEqual(got, w) {
			t.Errorf("%s: notes = %v, want %v", id, got, w)
		}
	}
	u, _ := r.Use("ch5/kickoff")
	if len(u.Notes) != 3 || u.Notes[1].Text != "Write the goals first.\n" || u.Notes[1].Path != "kickoff/goals.md" {
		t.Errorf("goals: %+v", u.Notes)
	}
}

// G-2: a note reaches a use that carries all of its tags, and no other.
func TestNoteNeedsAllItsTags(t *testing.T) {
	r, _ := resolveOK(t, guide(map[string]string{"guidance/gate/strict.md": note("strict", "rule", "design, strict", "x")}))
	for _, id := range []string{"ch5/gate", "ch6/gate"} {
		if slices.Contains(names(t, r, id), "strict") {
			t.Errorf("%s got strict, which needs the tag strict", id)
		}
	}
	if got := names(t, r, "ch5/gate"); slices.Contains(got, "depth") {
		t.Errorf("ch5/gate got depth, which needs the tag design: %v", got)
	}
}

// G-3: each folder below guidance/ is a tag of the note.
func TestFolderNamesAreTags(t *testing.T) {
	r, _ := resolveOK(t, guide(nil))
	u, _ := r.Use("ch6/gate")
	for _, n := range u.Notes {
		if n.Name == "depth" && !reflect.DeepEqual(n.Tags, []string{"design", "gate"}) {
			t.Errorf("depth tags = %v, want [design gate]", n.Tags)
		}
	}
	if got := names(t, r, "ch5/kickoff"); slices.Contains(got, "reviewer") {
		t.Errorf("ch5/kickoff got reviewer, which sits in gate/: %v", got)
	}
}

// G-4: a derived step gets its parent's notes and its own (DEC-6e).
func TestDerivedStepGetsParentsGuidance(t *testing.T) {
	r, _ := resolveOK(t, guide(nil))
	parent, child := names(t, r, "ch5/gate"), names(t, r, "ch6/gate")
	for _, n := range parent {
		if !slices.Contains(child, n) {
			t.Errorf("the design review lacks its parent's note %s: %v", n, child)
		}
	}
	if !slices.Contains(child, "depth") {
		t.Errorf("the design review lacks its own note depth: %v", child)
	}
}

// G-5: general before specific: fewer tags first, then by name.
func TestGeneralBeforeSpecific(t *testing.T) {
	r, _ := resolveOK(t, guide(map[string]string{"guidance/aaa.md": note("aaa", "rule", "gate, review", "x")}))
	got := names(t, r, "ch5/gate")
	want := []string{"all", "reviewer", "aaa", "checklist"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

// G-6: a changed note drifts from its pin on each use that got it, and on no other; a pin of a note no longer picked
// drifts too (DEC-6b).
func TestChangedNoteDrifts(t *testing.T) {
	r, _ := resolveOK(t, guide(nil))
	pins := string(r.Pins())
	if pins == "" {
		t.Fatal("no pins")
	}
	r, fs := resolveOK(t, guide(map[string]string{"pins.cue": pins}))
	if len(fs) != 0 {
		t.Fatalf("drift right after pinning: %+v", fs)
	}
	changed := guide(map[string]string{"pins.cue": pins,
		"guidance/kickoff/goals.md": note("goals", "skill", "", "Write the goals and the non-goals first."),
		"guidance/design/depth.md":  ""})
	r, fs = resolveOK(t, changed)
	drift := map[string][]string{}
	for _, u := range r.Uses() {
		if len(u.Drift) > 0 {
			drift[u.ID] = u.Drift
		}
	}
	want := map[string][]string{"ch5/kickoff": {"goals"}, "ch6/kickoff": {"goals"}, "ch6/gate": {"depth"}}
	if !reflect.DeepEqual(drift, want) {
		t.Errorf("drift = %v, want %v", drift, want)
	}
	if len(fs) != 3 {
		t.Fatalf("findings = %d, want 3: %+v", len(fs), fs)
	}
	for _, f := range fs {
		if f.Rule != "prc-005" || f.Severity != "warning" || f.Step == "" || f.Remedy == "" {
			t.Errorf("finding %+v", f)
		}
	}
}

// G-7: the installed guidance has no drift from se/process/pins.cue. After a change of a note, run
// this test with se test --update: the diff of pins.cue is what a reviewer reads.
func TestInstalledPins(t *testing.T) {
	r, fs := InstalledGuidance(Full)
	if golden.Renew() {
		if err := os.WriteFile("../../process/pins.cue", r.Pins(), 0o644); err != nil {
			t.Fatal(err)
		}
		r, fs = InstalledGuidance(Full)
	}
	if len(fs) != 0 {
		t.Fatalf("findings: %+v", fs)
	}
	if got := names(t, r, "6.3"); !reflect.DeepEqual(got, []string{"chk-029", "iface check", "iface list", "interfaces"}) {
		t.Errorf("6.3 = %v", got)
	}
	if b, _ := processfiles.Guidance.ReadFile("pins.cue"); string(b) != string(r.Pins()) {
		t.Errorf("pins.cue is not as Pins writes it; remedy: %s", golden.Remedy(t))
	}
}

// G-8: a note CUE refuses gives an error with its file: no name, an unknown kind, two notes of one name.
func TestBadNoteRefused(t *testing.T) {
	m, _ := Load(process(nil))
	for file, text := range map[string]string{
		"guidance/a.md": "---\ndescription: x\nkind: rule\n---\nx\n",
		"guidance/b.md": note("b", "advice", "", "x"),
		"guidance/c.md": note("goals", "rule", "", "x"),
		"guidance/d.md": "no front matter\n",
	} {
		_, fs := Resolve(m, guide(map[string]string{file: text}))
		found := false
		for _, f := range fs {
			if f.Severity == "error" && f.Rule == "prc-004" && strings.HasSuffix(file, f.Path) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no error finding with its file: %+v", file, fs)
		}
	}
}

// G-9: a note no use gets is a warning that names the note and its tags.
func TestOrphanNoteWarns(t *testing.T) {
	_, fs := resolveOK(t, guide(map[string]string{"guidance/release/notes.md": note("notes", "rule", "", "x")}))
	if len(fs) != 1 || fs[0].Severity != "warning" || fs[0].Rule != "prc-004" ||
		!strings.Contains(fs[0].Cause, "release") || fs[0].Path != "release/notes.md" {
		t.Fatalf("findings: %+v", fs)
	}
}

// G-10: resolving 200 uses with 100 notes stays under its budget, in instructions (DEC-U38).
func TestResolveCost(t *testing.T) {
	var b strings.Builder
	b.WriteString("package model\n\nuses: {\n")
	for i := range 200 {
		fmt.Fprintf(&b, "\t\"s%d\": #Step & {tags: {t%d: true, all: true}}\n", i, i%10)
	}
	b.WriteString("}\n")
	m, fs := Load(fstest.MapFS{"uses.cue": {Data: []byte(b.String())}})
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	files := fstest.MapFS{}
	for i := range 100 {
		files[fmt.Sprintf("guidance/t%d/n%d.md", i%10, i)] = &fstest.MapFile{Data: []byte(note(fmt.Sprintf("n%d", i),
			"rule", "", "text"))}
	}
	r, _ := Resolve(m, files)
	if n := len(names(t, r, "s3")); n != 10 {
		t.Errorf("s3 notes = %d, want 10", n)
	}
	cost.AtMost(t, "resolve 200 uses and 100 notes", 300*time.Millisecond, func() { Resolve(m, files) })
}

// The guidance that SE ships names no harness, so another one needs no change of it.
// serves: Q13
func TestGuidanceNamesNoHarness(t *testing.T) {
	harness := regexp.MustCompile(`(?i)\b(?:claude|copilot|codex|cursor|gemini|chatgpt)\b`)
	n := 0
	err := fs.WalkDir(processfiles.Guidance, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(processfiles.Guidance, p)
		n++
		if m := harness.Find(b); m != nil {
			t.Errorf("%s names %s", p, m)
		}
		return err
	})
	if err != nil || n == 0 {
		t.Fatalf("%d files: %v", n, err)
	}
	agents, err := os.ReadFile("../agent/guidance.cue")
	if m := harness.Find(agents); err != nil || m != nil {
		t.Errorf("the guidance of the agent names %s: %v", m, err)
	}
}

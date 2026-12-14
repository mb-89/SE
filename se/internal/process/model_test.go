package process

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"se/internal/testkit/cost"
)

// steps is a process written once: a gate, a kickoff, and a design review derived from the gate (SP2's probe).
const steps = `package model

#Gate: #StepDef & {
	#params: close({
		chapter:   string
		reviewers: int & >=1 | *1
		strict:    bool | *false
	})
	with: #params
	kind: "gate"
	tags: {gate: true, review: true}
	owns: ["\(with.chapter)/gate.md"]
	inputs: ["\(with.chapter)/summary"]
}

#Kickoff: #StepDef & {
	#params: close({chapter: string})
	with: #params
	tags: {kickoff: true}
	owns: ["\(with.chapter)/goals.md"]
}

#DesignReview: #Gate & {
	tags: {design: true}
}
`

const uses = `package model

uses: {
	"ch5/kickoff": #Kickoff & {with: chapter: "ch5"}
	"ch5/gate":    #Gate & {with: {chapter: "ch5", reviewers: 2}}
	"ch6/kickoff": #Kickoff & {with: chapter: "ch6"}
	"ch6/gate":    #DesignReview & {with: {chapter: "ch6", strict: true}}
}
`

// process gives the process files with extra files beside them.
func process(extra map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{"steps.cue": {Data: []byte(steps)}, "chapters/uses.cue": {Data: []byte(uses)}}
	for p, s := range extra {
		fsys[p] = &fstest.MapFile{Data: []byte(s)}
	}
	return fsys
}

// loadOK loads fsys and fails t on a finding.
func loadOK(t *testing.T, fsys fstest.MapFS) map[string]Use {
	t.Helper()
	m, fs := Load(fsys)
	if len(fs) > 0 {
		t.Fatalf("findings: %+v", fs)
	}
	out := map[string]Use{}
	for _, u := range m.Uses() {
		out[u.ID] = u
	}
	return out
}

// M-1: a step used twice with different parameters (the card).
func TestStepUsedTwiceWithDifferentParameters(t *testing.T) {
	u := loadOK(t, process(nil))
	if len(u) != 4 {
		t.Fatalf("uses = %d, want 4", len(u))
	}
	g5, g6 := u["ch5/gate"], u["ch6/gate"]
	if g5.Step != "Gate" || g6.Step != "DesignReview" || g5.Kind != "gate" || g6.Kind != "gate" {
		t.Errorf("steps = %q %q kinds %q %q", g5.Step, g6.Step, g5.Kind, g6.Kind)
	}
	if fmt.Sprint(g5.With) != "map[chapter:ch5 reviewers:2 strict:false]" ||
		fmt.Sprint(g6.With) != "map[chapter:ch6 reviewers:1 strict:true]" {
		t.Errorf("with = %v / %v", g5.With, g6.With)
	}
	if !slices.Equal(g5.Owns, []string{"ch5/gate.md"}) || !slices.Equal(g6.Owns, []string{"ch6/gate.md"}) {
		t.Errorf("owns = %v / %v", g5.Owns, g6.Owns)
	}
	if !slices.Equal(g5.Inputs, []string{"ch5/summary"}) || !slices.Equal(g6.Inputs, []string{"ch6/summary"}) {
		t.Errorf("inputs = %v / %v", g5.Inputs, g6.Inputs)
	}
	if g5.Pos.File != "chapters/uses.cue" || g5.Pos.Line != 5 {
		t.Errorf("pos = %+v, want chapters/uses.cue:5", g5.Pos)
	}
	ids := []string{}
	m, _ := Load(process(nil))
	for _, x := range m.Uses() {
		ids = append(ids, x.ID)
	}
	if !slices.Equal(ids, []string{"ch5/kickoff", "ch5/gate", "ch6/kickoff", "ch6/gate"}) {
		t.Errorf("order = %v, want the order of the file", ids)
	}
}

// M-2: an undeclared parameter is refused with the use's file and line (the card).
func TestUndeclaredParameterRefused(t *testing.T) {
	bad := "package model\n\nuses: \"ch7/gate\": #Gate & {with: {chapter: \"ch7\", reviewer: 2}}\n"
	m, fs := Load(process(map[string]string{"ch7/uses.cue": bad}))
	if len(fs) != 1 {
		t.Fatalf("findings = %d, want 1: %+v", len(fs), fs)
	}
	f := fs[0]
	if f.Rule != "process.param" || f.Severity != "error" || f.Path != "ch7/uses.cue" || f.Line != 3 {
		t.Errorf("finding = %+v", f)
	}
	if f.Cause != "ch7/gate sets reviewer, which Gate does not declare" {
		t.Errorf("cause = %q", f.Cause)
	}
	if f.Expectation != "a use sets only the parameters its step declares" {
		t.Errorf("expectation = %q", f.Expectation)
	}
	for _, p := range []string{"chapter", "reviewers", "strict"} {
		if !strings.Contains(f.Remedy, p) {
			t.Errorf("remedy %q does not name %s", f.Remedy, p)
		}
	}
	if len(m.Uses()) != 4 {
		t.Errorf("the good uses = %d, want 4", len(m.Uses()))
	}
}

// M-3: an unset parameter takes its default.
func TestDefaultApplies(t *testing.T) {
	g := loadOK(t, process(nil))["ch5/gate"]
	if g.With["strict"] != false {
		t.Errorf("strict = %v, want the default false", g.With["strict"])
	}
	if g := loadOK(t, process(nil))["ch6/gate"]; fmt.Sprint(g.With["reviewers"]) != "1" {
		t.Errorf("reviewers = %v, want the default 1", g.With["reviewers"])
	}
}

// M-4: a derived step has its parent's tags and its own.
func TestTagsAddUp(t *testing.T) {
	u := loadOK(t, process(nil))
	if got := u["ch6/gate"].Tags; !slices.Equal(got, []string{"design", "gate", "review"}) {
		t.Errorf("tags = %v", got)
	}
	if got := u["ch5/gate"].Tags; !slices.Equal(got, []string{"gate", "review"}) {
		t.Errorf("tags = %v", got)
	}
}

// M-5: a changed default changes DefHash of every use of the step and of a derived step; ResHash changes only where
// the value changed (F43).
func TestDefinitionChangeTouchesEveryUse(t *testing.T) {
	before := loadOK(t, process(nil))
	changed := strings.Replace(steps, "reviewers: int & >=1 | *1", "reviewers: int & >=1 | *2", 1)
	after := loadOK(t, process(map[string]string{"steps.cue": changed}))
	for id, want := range map[string][2]bool{ // {DefHash changed, ResHash changed}
		"ch5/gate":    {true, false}, // sets reviewers: 2 itself
		"ch6/gate":    {true, true},  // a derived step that takes the default
		"ch5/kickoff": {false, false},
		"ch6/kickoff": {false, false},
	} {
		b, a := before[id], after[id]
		if len(b.DefHash) != 12 || len(b.ResHash) != 12 {
			t.Fatalf("%s hashes %q %q, want 12 hex digits", id, b.DefHash, b.ResHash)
		}
		if got := [2]bool{b.DefHash != a.DefHash, b.ResHash != a.ResHash}; got != want {
			t.Errorf("%s changed (def, res) = %v, want %v", id, got, want)
		}
	}
}

// M-6: one finding per path: CUE's follow-up errors at the same path are dropped.
func TestOneFindingPerPath(t *testing.T) {
	bad := "package model\n\nuses: {\n\t\"ch7/gate\": #Gate & {with: {chapter: 7}}\n" +
		"\t\"ch8/gate\": #Gate & {with: {chapter: \"ch8\", reviewers: 0}}\n}\n"
	_, fs := Load(process(map[string]string{"late.cue": bad}))
	if len(fs) != 2 {
		t.Fatalf("findings = %d, want 2: %+v", len(fs), fs)
	}
	lines := []int{fs[0].Line, fs[1].Line}
	slices.Sort(lines)
	if !slices.Equal(lines, []int{4, 5}) || fs[0].Path != "late.cue" {
		t.Errorf("findings = %+v", fs)
	}
}

// M-7: the instruction count of a load of 200 steps (400 uses) stays under its budget (DEC-U38).
func TestLoadCost(t *testing.T) {
	fsys := generated(200)
	if u := loadOK(t, fsys); len(u) != 400 {
		t.Fatalf("uses = %d, want 400", len(u))
	}
	cost.AtMost(t, "load 200 steps", 300*time.Millisecond, func() {
		if _, fs := Load(fsys); len(fs) > 0 {
			panic(fs)
		}
	})
}

// generated gives n step definitions with two parameters, each used twice (the SP2 speed load).
func generated(n int) fstest.MapFS {
	var b strings.Builder
	b.WriteString("package model\n\n")
	for i := range n {
		fmt.Fprintf(&b, "#S%d: #StepDef & {\n\t#params: close({chapter: string, n: int | *%d})\n\twith: #params\n"+
			"\ttags: {s%d: true}\n\towns: [\"\\(with.chapter)/s%d.md\"]\n}\n", i, i, i, i)
		fmt.Fprintf(&b, "uses: \"a/%d\": #S%d & {with: chapter: \"a\"}\n", i, i)
		fmt.Fprintf(&b, "uses: \"b/%d\": #S%d & {with: {chapter: \"b\", n: 1}}\n", i, i)
	}
	return fstest.MapFS{"gen.cue": {Data: []byte(b.String())}}
}

// M-8: two loads of the same files, the second after a restart (a new cache), give equal uses and hashes; files
// of a second workspace give their own uses, not the cached ones (DEC-U46).
func TestSameUsesAfterRestart(t *testing.T) {
	c := NewCache(1)
	m1, _ := c.Load(process(nil))
	if cached, _ := c.Load(process(nil)); cached != m1 {
		t.Errorf("the same files loaded again, want the cached model")
	}
	m2, _ := NewCache(1).Load(process(nil)) // a restart: the cache is gone
	if m2 == m1 || !reflect.DeepEqual(m1.Uses(), m2.Uses()) {
		t.Errorf("uses differ after a restart")
	}
	other, _ := c.Load(generated(1))
	if ids := len(other.Uses()); ids != 2 || other.Uses()[0].ID != "a/0" {
		t.Errorf("second workspace gave %d uses: %+v", ids, other.Uses())
	}
	again, _ := c.Load(process(nil))
	if !reflect.DeepEqual(m1.Uses(), again.Uses()) {
		t.Errorf("the first workspace changed after the second loaded")
	}
}

// The installed process: the steps of the old model.toml, ported to CUE (DEC-U52).
func TestInstalledProcess(t *testing.T) {
	m, fs := Installed()
	if len(fs) > 0 {
		t.Fatalf("findings: %+v", fs)
	}
	ids := []string{}
	for _, u := range m.Uses() {
		ids = append(ids, u.ID)
	}
	if !slices.Equal(ids, []string{"kickoff", "6.1", "6.2", "6.3", "notes"}) {
		t.Errorf("installed uses = %v", ids)
	}
}

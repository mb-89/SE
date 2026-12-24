package process

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/msg"
	"se/internal/testkit/outputs"
	"se/internal/work/state"
	processfiles "se/process"
)

func usesOfSize(t *testing.T, size string) []Use {
	t.Helper()
	m, fs := Installed(size)
	if len(fs) > 0 {
		t.Fatalf("the %s process gives findings: %v", size, fs)
	}
	return m.Uses()
}

// Q11: the installed process is a model of its own. The one that Load gave stays as it is, also for another reader of it.
func TestTheStepsOfTheOtherSizeLeaveTheModelAsItIs(t *testing.T) {
	m, fs := Load(processfiles.Small)
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	was := m.Uses()
	got := knowsSteps(m, []string{"of-the-other"}).Uses()
	if !slices.Contains(got[0].RenamedFrom, "of-the-other") {
		t.Errorf("the first step does not take the other step: %v", got[0].RenamedFrom)
	}
	if now := m.Uses(); !reflect.DeepEqual(was, now) {
		t.Errorf("the model that was given changed: %v, was %v", now[0].RenamedFrom, was[0].RenamedFrom)
	}
}

// The small process keeps the chain with five steps; the full one ends each chapter with its preparation and gate.
func TestSizes(t *testing.T) {
	var ids []string
	for _, u := range usesOfSize(t, Small) {
		ids = append(ids, u.ID)
	}
	if want := []string{"need", "shape", "red", "build", "acceptance"}; !slices.Equal(ids, want) {
		t.Errorf("small: %v, want %v", ids, want)
	}
	ids = nil
	for _, u := range usesOfSize(t, Full) {
		ids = append(ids, u.ID)
	}
	for i := 1; i <= 7; i++ {
		gate := slices.Index(ids, "gate-"+string(rune('0'+i)))
		if gate < 1 || !strings.HasPrefix(ids[gate-1], string(rune('0'+i))+".") ||
			gate+1 < len(ids) && ids[gate+1] != string(rune('1'+i))+".0" {
			t.Errorf("gate-%d does not close its chapter: %v", i, ids)
		}
	}
}

func TestSizeOf(t *testing.T) {
	for text, want := range map[string]string{"": Small,
		"components: {se: {config: {process: {process.size: full}}}}\n":    Full,
		"components: {se: {config: {process: {process: {size: full}}}}}\n": Full,
		"components: {se: {config: {process: {process.size: small}}}}\n":   Small,
		"components: {se: {config: {process: {process.size: huge}}}}\n":    Small,
		// not in force (settings.key.moved): the settings say small, and so does the process
		"process:\n  size: full\n": Small, "components: {se: {config: {work: {process.size: full}}}}\n": Small} {
		f := fakefiles.NewFake(filerules.Rules{})
		_ = f.Seed("se.yaml", []byte(text))
		if got := SizeOf(f, nil); got != want {
			t.Errorf("%q: %s, want %s", text, got, want)
		}
	}
}

// A project that changes its size keeps its history: each size knows the steps of the other and of the old process.
func TestSizesKnowEachOther(t *testing.T) {
	for _, size := range []string{Small, Full} {
		other := Full
		if size == Full {
			other = Small
		}
		known := map[string]bool{}
		for _, u := range usesOfSize(t, size) {
			known[u.ID] = true
			for _, r := range u.RenamedFrom {
				known[r] = true
			}
		}
		for _, u := range usesOfSize(t, other) {
			if !known[u.ID] {
				t.Errorf("%s does not know %s of %s", size, u.ID, other)
			}
		}
	}
}

// write puts one text into each place that the holds of a step name.
func write(f *fakefiles.Fake, holds []msg.Hold, text func(h msg.Hold) string) {
	for _, h := range holds {
		p := h.In
		if strings.HasSuffix(p, "/") {
			p += "out.md"
		}
		_ = f.Seed(p, []byte(text(h)))
	}
}

// No step of either size is done with "{}", "x" or a filler, and each finding names the place and what is missing.
func TestNoStepPassesOnNothing(t *testing.T) {
	for _, size := range []string{Small, Full} {
		for _, u := range usesOfSize(t, size) {
			if len(u.Holds) == 0 {
				t.Errorf("%s %s names nothing that its output must hold", size, u.ID)
				continue
			}
			for _, h := range u.Holds {
				if !slices.ContainsFunc(u.Owns, func(o string) bool { return h.In == o }) {
					t.Errorf("%s: its output %s is none of its owned paths %v", u.ID, h.In, u.Owns)
				}
			}
			for _, junk := range []string{"", "{}", "x", "[]", "TODO", "# TODO\n\ntbd\n", "x x x x", "null", "...", "R1: x\nF1: x\nV1: x"} {
				f := fakefiles.NewFake(filerules.Rules{})
				write(f, u.Holds, func(msg.Hold) string { return junk })
				// the items that the output must name are there: only the output is empty
				missing, err := state.Missing(u.Holds, f)
				if err != nil {
					t.Fatal(err)
				}
				if len(missing) == 0 {
					t.Errorf("%s %s passes on %q", size, u.ID, junk)
				}
				for _, m := range missing {
					if !strings.Contains(m, "ch") && !strings.Contains(m, "docs/") && !strings.Contains(m, "src/") && !strings.Contains(m, "tests/") {
						t.Errorf("%s on %q: %q names no place", u.ID, junk, m)
					}
				}
			}
		}
	}
}

// Every step of both sizes can be done: an output that says what the step asks for has no finding.
func TestEveryStepCanBeDone(t *testing.T) {
	for _, size := range []string{Small, Full} {
		f := fakefiles.NewFake(filerules.Rules{})
		for _, u := range usesOfSize(t, size) {
			write(f, u.Holds, outputs.Text)
			missing, err := state.Missing(u.Holds, f)
			if err != nil {
				t.Fatal(err)
			}
			if len(missing) > 0 {
				t.Errorf("%s %s: %v", size, u.ID, missing)
			}
			want, command, _ := state.TestCommand(u.Holds, f)
			if want != "" && command != "make test" {
				t.Errorf("%s runs %q, want the command of its hold", u.ID, command)
			}
		}
	}
}

// F61.a and F61.c: the checks at load refuse a step that its gate preparation does not reach, a gate with another
// input, a gate that owns more than its report, and a step that reads the preparation.
// serves: F61.a, F61.c
func TestGateChecks(t *testing.T) {
	const defs = `package model
#Prep: #StepDef & {tags: {"gate-prep": true}}
uses: [string]: tags: "chapter-1": true
`
	for name, c := range map[string]struct{ uses, want string }{
		"good":             {`"1.1": #Step & {owns: ["ch1/a/"]}, "1.2": #Prep & {inputs: ["1.1"]}, g: #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/gate/"]}`, ""},
		"a step left out":  {`"1.1": #Step & {owns: ["ch1/a/"]}, "1.2": #Prep & {}, g: #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/gate/"]}`, "does not reach the gate preparation"},
		"no preparation":   {`g: #Step & {kind: "gate", owns: ["ch1/gate/"]}`, "no gate preparation"},
		"another input":    {`"1.1": #Step & {owns: ["ch1/a/"]}, "1.2": #Prep & {inputs: ["1.1"]}, g: #Step & {kind: "gate", inputs: ["1.1"], owns: ["ch1/gate/"]}`, "the one input"},
		"owns too much":    {`"1.2": #Prep & {}, g: #Step & {kind: "gate", inputs: ["1.2"], owns: ["ch1/"]}`, "owns only its report"},
		"reads the handed": {`"1.1": #Step & {inputs: ["1.2"], owns: ["ch1/a/"]}, "1.2": #Prep & {}`, "only the gate takes"},
	} {
		_, fs := Load(fstest.MapFS{"p.cue": {Data: []byte(defs + "uses: {" + c.uses + "}\n")}})
		var all string
		for _, f := range fs {
			all += f.Cause + " / " + f.Expectation + "\n"
		}
		if c.want == "" && all != "" || !strings.Contains(all, c.want) {
			t.Errorf("%s: findings %q, want %q", name, all, c.want)
		}
	}
}

// F61.b: the reviewer's brief holds the chapter and the method, and nothing else.
// serves: F61.b
func TestBriefHoldsOnlyTheChapter(t *testing.T) {
	r, fs := InstalledGuidance(Full)
	if len(fs) > 0 {
		t.Fatalf("findings: %v", fs)
	}
	for _, gate := range []string{"gate-1", "gate-4", "gate-7"} {
		b, err := BriefOf(r, gate)
		if err != nil {
			t.Fatal(err)
		}
		chapter := "ch" + strings.TrimPrefix(gate, "gate-") + "/"
		if b.Report != chapter+"gate/" || len(b.Paths) < 4 || slices.Contains(b.Paths, b.Report) {
			t.Errorf("%s: %+v", gate, b)
		}
		for _, p := range b.Paths {
			if !strings.HasPrefix(p, chapter) && !(gate == "gate-7" && !strings.HasPrefix(p, "ch")) {
				t.Errorf("%s: the brief leaks %s", gate, p)
			}
		}
		if len(b.Method) != 8 || !strings.HasPrefix(b.Method[0].Name, "round 1") || !strings.HasPrefix(b.Method[7].Name, "round 8") {
			t.Errorf("%s: the method is %d notes, want the eight rounds in order", gate, len(b.Method))
		}
	}
	if _, err := BriefOf(r, "1.1"); err == nil {
		t.Error("a step gets a brief")
	}
}

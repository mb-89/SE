package process

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/pages/frame"
	"se/internal/testkit/hubkit"
	"se/internal/testkit/real"
	kit "se/tests/pages"
)

func step(id, name string, inputs ...string) *msg.Step {
	return &msg.Step{Type: "step", V: 1, ID: id, Kind: "step", Name: name, Inputs: inputs, Owns: []string{"docs/" + id + ".md"},
		Guidance: []string{}, Tools: []string{}, Parameters: map[string]any{}, Templates: map[string]string{}}
}

func gate(id, name string, chapter int, inputs ...string) *msg.Step {
	g := step(id, name, inputs...)
	g.Kind, g.State, g.Parameters = "gate", "not ready", map[string]any{"chapter": chapter}
	return g
}

// process is two chapters, each with a gate, and a step of no chapter.
func process() []msg.Message {
	return []msg.Message{step("1.1", "Vision"), step("1.2", "Pitch", "1.1"), gate("gate-1", "Gate 1", 1, "1.1", "1.2"),
		step("2.1", "User stories", "gate-1"), step("2.2", "Use cases", "2.1"), gate("gate-2", "Gate 2", 2, "2.1", "2.2"),
		step("notes", "Notes")}
}

func states(values map[string]any) *msg.State {
	for _, k := range []string{"Q", "N", "S", "I", "W", "E", "C"} {
		values[k] = "?"
	}
	return &msg.State{Type: "state", V: 1, Kind: "status", Values: values}
}

// shows gives the page of the process with the values of work/state; nil: nobody wrote it.
func shows(t *testing.T, values map[string]any) (Model, frame.Page) {
	t.Helper()
	h := hubkit.New(t, "pages")
	h.GivenMessages(stepsName, process()...)
	if values != nil {
		h.GivenMessages(stateName, states(values))
	}
	m, err := Read(h.Port())
	if err != nil {
		t.Fatal(err)
	}
	return m, Content(m)
}

// late is a project where the user stories changed after their checkpoint.
func late() map[string]any {
	return map[string]any{"step": "2.1", "out_of_date": []any{"2.1"},
		"steps": map[string]any{"1.1": "green", "1.2": "green", "gate-1": "green", "2.1": "out of date", "2.2": "unknown", "gate-2": "unknown", "notes": "green"},
		"gates": map[string]any{"gate-1": "passed", "gate-2": "not ready"}}
}

// row gives the row of the page in the note slug that starts with name.
func row(t *testing.T, p frame.Page, slug, name string) string {
	t.Helper()
	for _, v := range p.Views {
		for _, l := range strings.Split(v.Body, "\n") {
			if v.Slug == slug && strings.HasPrefix(l, "| "+name) {
				return l
			}
		}
	}
	t.Errorf("the note %s has no row %s", slug, name)
	return ""
}

// F7.b: a changed step is out of date, the step that reads from it is unknown and names it, and the rest is green. Two reads
// give the same page.
func TestStatesOnThePage(t *testing.T) {
	_, p := shows(t, late())
	for _, want := range []string{"| 1.1 Vision | 🟢 green |", "| Gate 1 | 🟢 passed |"} {
		if !strings.Contains(p.Views[1].Body, want+"\n") {
			t.Errorf("chapter 1 lacks %q:\n%s", want, p.Views[1].Body)
		}
	}
	two := "| Step | State |\n|---|---|\n| **2.1 User stories** | 🟠 out of date |\n| 2.2 Use cases | ⚪ unknown, waits for 2.1 |\n" +
		"| Gate 2 | ⚪ not ready, waits for 2.1 and 1 more |\n"
	if p.Views[2].Body != two {
		t.Errorf("chapter 2:\n%s\nwant:\n%s", p.Views[2].Body, two)
	}
	first := "1 out of date · 1 unknown\n\n## Chapter 2\n\n" + two + "\n## Chapters\n\n| Chapter | Done |\n|---|:-:|\n" +
		"| [[chapter-1\\|Chapter 1]] | 3/3 |\n| [[chapter-2\\|Chapter 2]] | 0/3 |\n| [[other-steps\\|Other steps]] | 1/1 |\n"
	if p.Views[0].Body != first {
		t.Errorf("the first note:\n%s\nwant:\n%s", p.Views[0].Body, first)
	}
	if _, again := shows(t, late()); !reflect.DeepEqual(again, p) {
		t.Error("two reads give two pages")
	}
}

// F37.b: a step names the change requests that enter there, and no other step does.
func TestTheChangeRequestsOfAStepAreOnThePage(t *testing.T) {
	steps := process()
	steps[3].(*msg.Step).Changes = []string{"CR-4", "CR-11"}
	h := hubkit.New(t, "pages")
	h.GivenMessages(stepsName, steps...)
	h.GivenMessages(stateName, states(late()))
	m, err := Read(h.Port())
	if err != nil {
		t.Fatal(err)
	}
	p := Content(m)
	if got, want := row(t, p, "chapter-2", "**2.1"), "| **2.1 User stories** | 🟠 out of date, changed by CR-4, CR-11 |"; got != want {
		t.Errorf("%s\nwant\n%s", got, want)
	}
	if got := row(t, p, "chapter-2", "2.2"); strings.Contains(got, "changed by") {
		t.Errorf("the step after it: %s", got)
	}
}

// A step whose state nobody gave shows "?", never green.
func TestUnknownIsNeverGreen(t *testing.T) {
	_, p := shows(t, nil)
	if got := p.Views[1].Body + p.Views[2].Body; strings.Contains(got, "🟢") || strings.Count(got, "⚪ ? |") != 6 {
		t.Errorf("no state is known:\n%s", got)
	}
	v := late()
	delete(v["steps"].(map[string]any), "1.1")
	if _, p := shows(t, v); row(t, p, "chapter-1", "1.1") != "| 1.1 Vision | ⚪ ? |" {
		t.Errorf("1.1 has no state: %s", row(t, p, "chapter-1", "1.1"))
	}
}

// The title is the one thing that matters now.
func TestTitleNamesTheOneThing(t *testing.T) {
	with := func(change func(steps, gates map[string]any, v map[string]any)) map[string]any {
		v := late()
		change(v["steps"].(map[string]any), v["gates"].(map[string]any), v)
		return v
	}
	all := func(steps, gates, _ map[string]any) {
		for k := range steps {
			steps[k] = "green"
		}
		gates["gate-2"] = "passed"
	}
	for want, v := range map[string]map[string]any{
		"SE does not know the step states yet": nil,
		"SE keeps no step states in tool":      {"foreign": "tool"},
		"Next: 2.1 User stories":               late(),
		"Every step is green":                  with(all),
		"The issues lead this project":         with(func(_, _, v map[string]any) { v["flow"] = true }),
		"Gate 2 waits for your bless":          with(func(s, g, _ map[string]any) { s["2.1"], s["2.2"], g["gate-2"] = "green", "green", "open" }),
	} {
		if _, p := shows(t, v); p.Title != want {
			t.Errorf("the title is %q; want %q", p.Title, want)
		}
	}
	if _, p := shows(t, map[string]any{"foreign": "tool"}); len(p.Views) != 1 || p.Views[0].Body != "" {
		t.Error("a project that is not SE's shows steps")
	}
}

// The page only shows. An open gate names where the person blesses it, and nothing else does.
func TestThePageOnlyShows(t *testing.T) {
	for _, state := range []string{"not ready", "open", "passed"} {
		for _, flow := range []bool{false, true} {
			v := late()
			v["gates"].(map[string]any)["gate-2"] = state
			if flow {
				v["flow"] = true
			}
			_, p := shows(t, v)
			got := p.Views[0].Body
			if cockpit, line := strings.Contains(got, "[the cockpit]("), strings.Contains(got, "`se gate-2`"); cockpit != (state == "open" && flow) || line != (state == "open" && !flow) {
				t.Errorf("a gate that is %s, flow %v:\n%s", state, flow, got)
			}
		}
	}
}

// F7.b: obs-html makes one file of the page, which passes the page test kit at the width of a phone and of a desktop.
func TestProcessPageKit(t *testing.T) {
	style := real.Obs(t)
	_, p := shows(t, late())
	dir := t.TempDir()
	f := frame.Frame{Programs: func(env []string) frame.Runner { return programs.Real{Env: append(os.Environ(), env...)} },
		Files: files.Real{Rules: files.Rules{Temp: os.TempDir()}}, Clock: clock.NewFake(time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)), Style: style, Temp: dir}
	out := filepath.Join(dir, "process.html")
	if err := f.Build(p, out); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	r := kit.Kit{Programs: programs.Real{}}.Check(out, b, func(string) (bool, string) { return true, "" }, nil)
	for _, x := range r.Findings {
		// These two are obs-html's own: the small breadcrumb beside its tabs, and a long row, which opens with a tap.
		if crumb := x.Where == "a" && strings.HasPrefix(x.Msg, `"`+p.Title+`" is `); !crumb && x.Where != "div.pipe-table-box" {
			t.Error(x)
		}
	}
}

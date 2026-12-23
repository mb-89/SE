package process

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/pages/sheet"
	"se/internal/testkit/fakehub"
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
func shows(t *testing.T, values map[string]any) (Model, sheet.Page) {
	t.Helper()
	h := fakehub.New(t, "pages")
	h.GivenMessages(stepsName, process()...)
	h.GivenMessages(gatesName, gate("gate-1", "", 1), gate("gate-2", "", 2)) // as it is while nobody writes it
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

func shown(p sheet.Page) map[string]sheet.Row {
	out := map[string]sheet.Row{}
	for _, c := range p.Parts {
		for _, r := range c.Rows {
			out[strings.TrimPrefix(r.Slug, "step-")] = r
		}
	}
	return out
}

// F7.b: a changed step is out of date, the step that reads from it is unknown and names it, and the rest is green. Two reads
// give the same page.
func TestStatesOnThePage(t *testing.T) {
	_, p := shows(t, late())
	rows := shown(p)
	for id, want := range map[string]string{"1.1": "green", "1.2": "green", "gate-1": "passed", "2.1": "out of date", "2.2": "unknown", "gate-2": "not ready", "notes": "green"} {
		if rows[id].State != want {
			t.Errorf("%s is %q; want %q", id, rows[id].State, want)
		}
	}
	if !strings.Contains(rows["2.2"].Body, `Waits for</span> <a href="#step-2.1">2.1</a></p>`) || rows["2.1"].Mark != "in work" || rows["2.1"].Name != "2.1 User stories" ||
		rows["2.2"].Text != "waits for 2.1" || rows["gate-2"].Name != "Gate 2" || rows["gate-2"].Text != "waits for 2.1 and 1 more" {
		t.Errorf("2.2: %q, 2.1: %+v", rows["2.2"].Body, rows["2.1"])
	}
	if strings.Join(p.Under, ", ") != "1 out of date, 1 unknown" {
		t.Errorf("under the title: %q", p.Under)
	}
	var parts []string
	for _, c := range p.Parts {
		fold := " folded"
		if c.Open {
			fold = " open"
		}
		parts = append(parts, c.Title+" "+c.Count+fold)
	}
	if got := strings.Join(parts, "; "); got != "Chapter 1 3/3 folded; Chapter 2 0/3 open; Other steps 1/1 folded" {
		t.Errorf("the chapters: %s", got)
	}
	if _, again := shows(t, late()); string(again.HTML()) != string(p.HTML()) {
		t.Error("two reads give two pages")
	}
}

// A step whose state nobody gave shows "?", never green.
func TestUnknownIsNeverGreen(t *testing.T) {
	_, p := shows(t, nil)
	for id, r := range shown(p) {
		if want := map[bool]string{true: "not ready", false: "?"}[strings.HasPrefix(id, "gate")]; r.State != want {
			t.Errorf("no state is known, and %s is %q", id, r.State)
		}
	}
	v := late()
	delete(v["steps"].(map[string]any), "1.1")
	if _, p := shows(t, v); shown(p)["1.1"].State != "?" {
		t.Errorf("1.1 has no state, and shows %q", shown(p)["1.1"].State)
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
		"Gate 2 failed":                        with(func(s, g, _ map[string]any) { s["2.1"], s["2.2"], g["gate-2"] = "green", "green", "failed" }),
	} {
		if _, p := shows(t, v); p.Title != want {
			t.Errorf("the title is %q; want %q", p.Title, want)
		}
	}
	if _, p := shows(t, map[string]any{"foreign": "tool"}); len(p.Parts) != 0 {
		t.Error("a project that is not SE's shows steps")
	}
}

// The page only shows: nothing on it acts. An open gate names where the person blesses it.
func TestThePageOnlyShows(t *testing.T) {
	for _, state := range []string{"not ready", "open", "passed", "failed"} {
		for _, flow := range []bool{false, true} {
			v := late()
			v["gates"].(map[string]any)["gate-2"] = state
			if flow {
				v["flow"] = true
			}
			_, p := shows(t, v)
			got := string(p.HTML())
			for _, acts := range []string{"data-se-action", "<button", "<form", "<input"} {
				if strings.Contains(got, acts) {
					t.Errorf("a gate that is %s: the page has %s", state, acts)
				}
			}
			body := shown(p)["gate-2"].Body
			if cockpit, line := strings.Contains(body, "the cockpit</a>"), strings.Contains(body, "<code>se gate-2</code>"); cockpit != (state == "open" && flow) || line != (state == "open" && !flow) {
				t.Errorf("a gate that is %s, flow %v: %q", state, flow, body)
			}
		}
	}
}

// What only the report of a gate says comes from steps/gates: its open points and its fixes.
func TestPointsAndFixesOfAGate(t *testing.T) {
	h := fakehub.New(t, "pages")
	h.GivenMessages(stepsName, process()...)
	v := late()
	v["gates"].(map[string]any)["gate-2"] = "open"
	h.GivenMessages(stateName, states(v))
	one, two := gate("gate-1", "", 1), gate("gate-2", "", 2)
	n := 3
	one.State, one.Fixes, two.State, two.OpenPoints = "passed", []string{"name <the> buyer"}, "open", &n
	h.GivenMessages(gatesName, one, two)
	m, err := Read(h.Port())
	if err != nil {
		t.Fatal(err)
	}
	rows := shown(Content(m))
	if !strings.Contains(rows["gate-1"].Body, "name &lt;the&gt; buyer") || !strings.Contains(rows["gate-2"].Body, "Open points</span> 3<") {
		t.Errorf("gate-1: %q, gate-2: %q", rows["gate-1"].Body, rows["gate-2"].Body)
	}
}

// F7.b: the page passes the page test kit at the width of a phone and of a desktop, light and dark.
func TestProcessPageKit(t *testing.T) {
	free := func(string) (bool, string) { return true, "" }
	_, p := shows(t, late())
	b := p.HTML()
	for _, f := range kit.Static(b, free) {
		t.Error(f)
	}
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	b = []byte(strings.ReplaceAll(string(b), "<details ", "<details open "))
	file := filepath.Join(t.TempDir(), "process.html")
	if err := os.WriteFile(file, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if r := (kit.Kit{Programs: programs.Real{}}).Check(file, b, free, nil); len(r.Findings) > 0 || r.Stage != 2 {
		t.Error(r)
	}
}

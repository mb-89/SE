package app

import (
	"encoding/json"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/state"
	"se/internal/testkit/outputs"
	"se/std"

	sio "se/internal/io"
)

// formed is a project of the full process whose hub has the documents' part. ask sends it a request.
func formed(t *testing.T) (x sio.IO, seed func(p, text string), ask func(name string, args map[string]any) error) {
	t.Helper()
	x, tree := worldWith(t, true, false)
	tree.Rules.Owners = sedoc.Owners(tree.Rules.Owners)
	x.Programs = programs.NewFake()
	seed = func(p, text string) {
		t.Helper()
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	seed("se.yaml", "project: {}\ncomponents: {se: {config: {process: {process.size: full}}}}\n")
	docs := &sedoc.Service{Files: tree, Clock: x.Clock, Std: std.FS}
	p, err := busOf(t, x).Port(sedoc.ModuleName)
	if err != nil {
		t.Fatal(err)
	}
	stop, err := docs.Serve(p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	if _, err := x.VCS.Commit("full", nil, []string{"se.yaml"}); err != nil {
		t.Fatal(err)
	}
	return x, seed, func(name string, args map[string]any) error {
		r := &msg.Request{Kind: name, Actor: "agent", Args: args}
		if name == sedoc.PatchName {
			_, err := docs.Patch(r)
			return err
		}
		_, err := docs.Create(r)
		return err
	}
}

// plain writes the output of the step by hand, as before the forms, and ends the step.
func plain(t *testing.T, x sio.IO, seed func(p, text string), s state.Step) {
	t.Helper()
	exit := 0
	for _, h := range s.Holds {
		p := h.In
		if strings.HasSuffix(p, "/") {
			p += "out.md"
		}
		seed(p, outputs.Text(h)+"\nIt rests on V2, V3, S2 and UC2 of the examples too.\n")
		if h.Tests == "fail" {
			exit = 1
		}
	}
	x.Programs.(*programs.Fake).Teach("sh -c make test", sio.Result{Exit: exit, Stdout: "Ran 2 tests"})
	if code, out, errs := run(x, "", s.ID); code != 0 || !strings.Contains(out, "committed") {
		t.Fatalf("se %s: %d %q %q", s.ID, code, out, errs)
	}
}

// example gives the valid example of the template name.
func example(t *testing.T, name string) map[string]any {
	t.Helper()
	b, err := fs.ReadFile(std.FS, name+"/examples/valid/bike-light.json")
	var v map[string]any
	if err == nil {
		err = json.Unmarshal(b, &v)
	}
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// F8.f, F61.i: each step that has a form makes its file from it and says what it asks. Its end names the
// questions with no answer, and closes the form when all are there. The other steps go on with files of any form.
func TestTheStepsUseTheirForms(t *testing.T) {
	x, seed, ask := formed(t)
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	used := 0
	for i, s := range model {
		if s.Form == "" {
			plain(t, x, seed, s)
			continue
		}
		used++
		code, out, errs := run(x, "", s.ID)
		_, rest, _ := strings.Cut(out, "made ")
		file, _, ok := strings.Cut(rest, " from the form "+s.Form)
		if code != 0 || !ok || !strings.HasPrefix(file, s.Holds[0].In) || !strings.Contains(out, "\n  title (") {
			t.Fatalf("se %s: %d %q %q", s.ID, code, out, errs)
		}
		if len(s.Holds[0].Names) > 0 && !strings.Contains(out, "the name of each ") {
			t.Errorf("se %s does not say what its output must name: %q", s.ID, out)
		}
		if _, head, _ := strings.Cut(out, "\n"); strings.Contains(head, "a heading ") && len(s.Holds) == 1 {
			t.Errorf("se %s asks for a heading, and its file is a form: %q", s.ID, out)
		}
		if code, _, errs := run(x, "", s.ID); code != 2 || !strings.Contains(errs, " is missing (allowed: ") {
			t.Fatalf("se %s with an empty form: %d %q", s.ID, code, errs)
		}
		var ops []map[string]any
		for k, v := range example(t, s.Form) {
			ops = append(ops, map[string]any{"op": "add", "path": "/" + k, "value": v})
		}
		if err := ask(sedoc.PatchName, map[string]any{"path": file, "patch": ops}); err != nil {
			t.Fatal(err)
		}
		if from := map[string]string{"2.1": "V3", "2.3": "S2"}[s.ID]; from != "" { // one file for each: the first names not all
			if code, _, errs := run(x, "", s.ID); code != 2 || !strings.Contains(errs, "does not name "+from) {
				t.Errorf("se %s with one of two: %d %q", s.ID, code, errs)
			}
			second := example(t, s.Form)
			second["id"], second["from"] = s.Holds[0].Items.Prefix+"2", []any{from}
			if err := ask(sedoc.CreateName, map[string]any{"template": "se-std/" + s.Form, "path": s.Holds[0].In + "second.md", "instance": second}); err != nil {
				t.Fatal(err)
			}
		}
		for _, h := range s.Holds[1:] {
			seed(h.In+"out.md", outputs.Text(h))
			x.Programs.(*programs.Fake).Teach("sh -c make test", sio.Result{Exit: 1, Stdout: "Ran 2 tests"})
		}
		if code, out, errs := run(x, "", s.ID); code != 0 || !strings.Contains(out, "committed") {
			t.Fatalf("se %s with a full form: %d %q %q", s.ID, code, out, errs)
		} else if n := model[i+1]; n.Form != "" && !strings.Contains(out, "se "+n.ID+" makes its file from the form "+n.Form) {
			t.Errorf("se %s does not say that %s has a form: %q", s.ID, n.ID, out)
		}
		if b, err := x.Files.Read(file); err != nil || !strings.Contains(string(b), "\n  state: complete\n") {
			t.Errorf("%s stays a draft: %v\n%s", file, err, b)
		}
	}
	if used != formed123 {
		t.Errorf("%d steps used a form", used)
	}
	if code, out, _ := run(x, "", "state"); code != 0 || !strings.Contains(out, "the work is done") {
		t.Errorf("at the end: %d %q", code, out)
	}
}

// formed123 is how many steps of chapters 1 to 3 have a form.
const formed123 = 13

// before does the steps before the step id by hand.
func before(t *testing.T, x sio.IO, seed func(p, text string), id string) {
	t.Helper()
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range model {
		if s.ID == id {
			return
		}
		plain(t, x, seed, s)
	}
}

// F8.f: a project whose files came before the forms goes on with them: its steps stay green, a step whose output changed ends
// with it as before, and SE makes no second file.
func TestAFileFromBeforeTheFormsStays(t *testing.T) {
	x, seed, _ := formed(t)
	before(t, x, seed, "2.1")
	if got := green(t, x); !slices.Contains(got, "1.0") || !slices.Contains(got, "2.0") {
		t.Fatalf("green: %v", got)
	}
	model, _ := state.Model(x.Files, x.VCS)
	seed("ch1/kickoff/out.md", outputs.Text(model[0].Holds[0])+"\nOne word more.\n")
	if code, out, errs := run(x, "", "1.0"); code != 0 || !strings.Contains(out, "committed") {
		t.Fatalf("se 1.0: %d %q %q", code, out, errs)
	}
	if names, err := x.Files.List("ch1/kickoff"); err != nil || len(names) != 1 {
		t.Errorf("the folder of 1.0 has %v, %v", names, err)
	}
}

// With no documents' part the step asks for a file as before, and says why. A form of another step does not stand for its own.
func TestAStepWithNoForm(t *testing.T) {
	x, _, ask := formed(t)
	if err := ask(sedoc.CreateName, map[string]any{"template": "pugh", "path": "ch1/kickoff/a.md", "instance": map[string]any{"title": "Old"}}); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := run(x, "", "1.0"); code == 0 && strings.Contains(out, "committed") {
		t.Errorf("se 1.0 ends with a matrix: %q", out)
	}
	for _, p := range []string{"ch1/kickoff/a.md", sedoc.HistoryPath("ch1/kickoff/a.md")} {
		if err := x.Files.Remove(p, sedoc.Owner); err != nil {
			t.Fatal(err)
		}
	}
	x.Hub = nil
	if code, out, errs := run(x, "", "1.0"); code != 0 || !strings.Contains(out, `a heading "Goals"`) || !strings.Contains(errs, "cannot make the file") {
		t.Errorf("se 1.0 with no documents' part: %d %q %q", code, out, errs)
	}
}

package app

import (
	"encoding/json"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/io/programs"
	"se/internal/msg"
	"se/internal/sedoc"
	docpart "se/internal/sedoc/part"
	"se/internal/state"
	"se/internal/testkit/outputs"
	"se/std"

	sio "se/internal/io"
)

// formed is a project of the full process whose hub has the documents' part. ask sends it a request.
func formed(t *testing.T) (x sio.IO, seed func(p, text string), ask func(name string, args map[string]any) error) {
	t.Helper()
	x, tree := worldWith(t, true, false)
	tree.Rules.Owners = docpart.Owners(tree.Rules.Owners)
	x.Programs = programs.NewFake()
	localNotes(t, x, nil)
	seed = func(p, text string) {
		t.Helper()
		if err := tree.Seed(p, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	seed("se.yaml", "project: {}\ncomponents: {se: {config: {process: {process.size: full}}}}\n")
	docs := &docpart.Service{Service: sedoc.Service{Files: tree, Std: std.FS}, Clock: x.Clock}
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
		seed(p, outputs.Text(h)+"\nThe modules of the example are E2, E3 and E4 too.\n")
		if h.Tests == "fail" {
			exit = 1
		}
	}
	x.Programs.(*programs.Fake).Teach("sh -c make test", sio.Result{Exit: exit, Stdout: "Ran 2 tests"})
	if s.Chapter < 5 && !s.Gate { // no form there: the commit alone is enough, and quicker than the command
		if a := state.CommitStep(x, s.ID, state.Ending{Own: true}); a.Kind != cli.Done {
			t.Fatalf("the step %s: %+v", s.ID, a)
		}
		return
	}
	if code, out, errs := run(x, "", s.ID); code != 0 || !strings.Contains(out, "committed") {
		t.Fatalf("se %s: %d %q %q", s.ID, code, out, errs)
	}
}

// before ends by hand the steps that the step to reads, directly or through other steps, but for those in not.
func before(t *testing.T, x sio.IO, seed func(p, text string), to string, not ...string) {
	t.Helper()
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	needs := map[string]bool{to: true}
	for _, s := range slices.Backward(model) {
		for _, in := range s.Inputs {
			needs[in] = needs[in] || needs[s.ID] && !s.Gate
		}
	}
	for _, s := range model {
		if needs[s.ID] && s.ID != to && !s.Gate && !slices.Contains(not, s.ID) {
			plain(t, x, seed, s)
		}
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

// F8.f, F61.i: each step of chapters 5 to 7 that has a form makes its file from it and says what it asks. Its end names the
// questions with no answer, and closes the form when all are there. The other steps go on with files of any form.
func TestChapters5To7UseTheirForms(t *testing.T) {
	x, seed, ask := formed(t)
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	used := 0
	for i, s := range model {
		if s.Form == "" {
			plain(t, x, seed, s)
			if s.Gate {
				blesses(t, x, s.ID)
			}
			continue
		}
		used++
		if s.Chapter < 5 {
			t.Errorf("%s of chapter %d has the form %s; the owner is at each step there", s.ID, s.Chapter, s.Form)
		}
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
	if used == 0 {
		t.Error("no step used a form")
	}
	if code, out, _ := run(x, "", "state"); code != 0 || !strings.Contains(out, "the work is done") {
		t.Errorf("at the end: %d %q", code, out)
	}
}

// stepOf gives the step id of the process of x.
func stepOf(t *testing.T, x sio.IO, id string) state.Step {
	t.Helper()
	model, err := state.Model(x.Files, x.VCS)
	i := slices.IndexFunc(model, func(s state.Step) bool { return s.ID == id })
	if err != nil || i < 0 {
		t.Fatalf("no step %s, %v", id, err)
	}
	return model[i]
}

// F8.f: a project whose files came before the forms goes on with them. A step whose output changed ends with it as before,
// with an old draft of a matrix beside the text too, and SE makes no second file and changes none.
func TestAFileFromBeforeTheFormsStays(t *testing.T) {
	x, seed, ask := formed(t)
	before(t, x, seed, "5.1")
	const draft = "ch5/pugh-matrix/old.md"
	if err := ask(sedoc.CreateName, map[string]any{"template": "pugh", "path": draft, "instance": map[string]any{"title": "Old"}}); err != nil {
		t.Fatal(err)
	}
	was, _ := x.Files.Read(draft)
	seed("ch5/pugh-matrix/out.md", outputs.Text(stepOf(t, x, "5.1").Holds[0])+"\nOne word more.\n")
	seed("ch4/morphological-box/out.md", outputs.Text(stepOf(t, x, "4.4").Holds[0])+"\nOne word more.\n")
	for _, id := range []string{"4.4", "5.1"} {
		if code, out, errs := run(x, "", id); code != 0 || !strings.Contains(out, "committed") {
			t.Fatalf("se %s: %d %q %q", id, code, out, errs)
		}
	}
	if now, _ := x.Files.Read(draft); string(now) != string(was) {
		t.Errorf("the old draft changed:\n%s", now)
	}
	seed("ch4/morphological-box/out.md", outputs.Text(stepOf(t, x, "4.4").Holds[0])+"\nTwo words more.\n")
	run(x, "", "4.4")
	if code, out, errs := run(x, "", "5.1"); code != 0 || !strings.Contains(out, "write ch5/pugh-matrix/") || strings.Contains(out, "from the form") {
		t.Errorf("se 5.1 with a file from before the forms: %d %q %q", code, out, errs)
	}
}

// A step that may be left out says how, and a line "Skipped: ..." ends it with no form. A form of another step does not
// stand for its own. With no documents' part the step asks for a file as before.
func TestAFormMayBeLeftOut(t *testing.T) {
	x, seed, ask := formed(t)
	before(t, x, seed, "5.3", "5.2")
	_, out, _ := run(x, "", "5.2")
	for _, w := range []string{"made ch5/spikes/sp1.md ", "se doc create se-std/form/spike ch5/spikes/sp2.md", `write "Skipped: <why>" in ch5/spikes/skipped.md`,
		"; fill it from what the project says, and ask the person only what that does not answer, then se 5.2", `se note "form form/spike: <what it lacks>"`} {
		if !strings.Contains(out, w) {
			t.Errorf("se 5.2 does not say %q: %q", w, out)
		}
	}
	for _, p := range []string{"ch5/spikes/sp1.md", sedoc.HistoryPath("ch5/spikes/sp1.md")} {
		if err := x.Files.Remove(p, docpart.Owner); err != nil {
			t.Fatal(err)
		}
	}
	seed("ch5/spikes/skipped.md", "Skipped: no candidate that can win is in doubt.\n")
	if code, out, errs := run(x, "", "5.2"); code != 0 || !strings.Contains(out, "committed") {
		t.Fatalf("se 5.2, left out: %d %q %q", code, out, errs)
	}
	if err := ask(sedoc.CreateName, map[string]any{"template": "se-std/form/scope", "path": "ch5/synergies/scope.md", "instance": map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := run(x, "", "5.3"); code != 2 || !strings.Contains(errs, "the step takes se-std/form/combinations") {
		t.Errorf("se 5.3 with a form of step 1.7: %d %q", code, errs)
	}
	for _, p := range []string{"ch5/synergies/scope.md", sedoc.HistoryPath("ch5/synergies/scope.md")} {
		_ = x.Files.Remove(p, docpart.Owner)
	}
	x.Hub = nil
	if code, out, errs := run(x, "", "5.3"); code != 0 || !strings.Contains(out, `a heading "Combinations"`) || !strings.Contains(errs, "cannot make the file") {
		t.Errorf("se 5.3 with no documents' part: %d %q %q", code, out, errs)
	}
}

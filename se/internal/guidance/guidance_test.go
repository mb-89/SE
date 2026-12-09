package guidance

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
)

// seProject is an SE project in memory, with the files seeded.
func seProject(t *testing.T, seed map[string]string) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Default()})
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	for p, s := range seed {
		_ = tree.Seed(p, []byte(s))
	}
	return sio.IO{Files: tree}, tree
}

// C08: ids count up from the highest; the same words again (case, blanks, stop) are kept once; other keys stay.
func TestCorrect(t *testing.T) {
	x, tree := seProject(t, map[string]string{correctionsPath: "format = \"corrections/1\"\n\n[[correction]]\n" +
		"id = \"c-011\"\nwords = \"Use tabs\"\ncheck = \"fmt-001\"\non = true\n"})
	if a := Correct(x, []string{"Never", "commit generated files"}); a.Result != "kept as c-012; proposed check: none (derive one from the words)" {
		t.Fatalf("%+v", a)
	}
	if a := Correct(x, []string{"never commit  generated FILES."}); a.Result != "c-012 already kept; it has no check yet" {
		t.Fatalf("%+v", a)
	}
	if a := Correct(x, []string{"use tabs"}); a.Result != "c-011 already kept; its check is fmt-001" {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read(correctionsPath)
	if !strings.Contains(string(b), "on = true\n\n[[correction]]\nid = \"c-012\"\nwords = \"Never commit generated files\"\n") {
		t.Fatalf("%s", b)
	}
}

// C41: a newer major of the corrections file is refused; so is a file with no format line (finding 11 of the wave 3
// review: the file is the cause, not SE).
func TestCorrectFormats(t *testing.T) {
	x, _ := seProject(t, map[string]string{correctionsPath: "format = \"corrections/2\"\n"})
	if a := Correct(x, []string{"x"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "corrections/2 is newer") {
		t.Fatalf("%+v", a)
	}
	x, _ = seProject(t, map[string]string{correctionsPath: "[[correction]]\nid = \"c-001\"\n"})
	if a := Correct(x, []string{"x"}); a.Kind != cli.Refusal {
		t.Fatalf("%+v", a)
	}
}

// C14, C25 error 1: the SE line is added to the house rules there after the person confirms, and only once.
func TestHouseRules(t *testing.T) {
	x, tree := seProject(t, map[string]string{agentsPath: "# Rules\n\n- Tabs."})
	var out strings.Builder
	if a := HouseRules(x, cli.Term{In: strings.NewReader("\n"), Out: &out}); a.Kind != cli.Refusal {
		t.Fatalf("%+v", a)
	}
	if a := HouseRules(x, cli.Term{In: strings.NewReader("Yes\n"), Out: &out}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read(agentsPath)
	if string(b) != "# Rules\n\n- Tabs.\n\n- "+seLine+".\n" {
		t.Fatalf("%q", b)
	}
	if a := HouseRules(x, cli.Term{Out: &out}); a.Result != agentsPath+" holds the SE line; nothing to change" {
		t.Fatalf("%+v", a)
	}
}

// C15 with a project model: a step with no guidance has empty lists; an unknown step names the closest steps.
func TestStepContext(t *testing.T) {
	x, _ := seProject(t, map[string]string{"process/model.toml": "format = \"process/1\"\n[[step]]\nid = \"6.1\"\n" +
		"[[step]]\nid = \"7.1\"\n[[step]]\nid = \"7.2\"\n"})
	c, err := StepContext(x, "7.1")
	if err != nil || len(c.Skills)+len(c.Rules)+len(c.Tools) != 0 || c.Skills == nil || c.Template != "" {
		t.Fatalf("%+v %v", c, err)
	}
	if _, err := StepContext(x, "7.9"); err == nil || err.Error() != "no step 7.9 in the process model; steps: 7.1, 7.2" {
		t.Fatalf("%v", err)
	}
}

// Finding 11 of the wave 3 review (C43 use 2): a corrections file SE cannot read is a refusal, not SE's failure.
func TestCorrectUnreadableIsRefusal(t *testing.T) {
	for _, text := range []string{"[[correction]]\nid = \"c-001\"\n", "format = \"corrections/1\"\n[[correction]]\nid = c-001\n"} {
		x, tree := seProject(t, map[string]string{correctionsPath: text})
		if a := Correct(x, []string{"x"}); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, correctionsPath) {
			t.Errorf("%q: %+v", text, a)
		}
		if b, _ := tree.Read(correctionsPath); string(b) != text {
			t.Errorf("changed: %s", b)
		}
	}
}

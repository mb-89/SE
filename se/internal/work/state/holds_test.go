package state

import (
	"errors"
	"path"
	sio "se/internal/io"
	"se/internal/io/files/fakefiles"
	"strings"
	"testing"

	"se/internal/io/files/filerules"
	"se/internal/msg"
)

// The test command is read as people write it: bare, in marks, with a remark after it, in a list, or in a block below.
func TestCommandAsPeopleWriteIt(t *testing.T) {
	const want = "python3 -m unittest discover -s tests -v"
	holds := []msg.Hold{{In: "tests/", Tests: "fail", Command: "shape.md"}}
	for _, line := range []string{
		"Test command: " + want,
		"Test command: `" + want + "`",
		"Test command: `" + want + "` (run from the top folder)",
		"- **Test command:** `" + want + "`.",
		"**Test command**: `" + want + "`",
		"Test command:\n\n```sh\n" + want + "\n```",
		"Test command:\n\n    " + want,
		"## Test command: `" + want + "`",
	} {
		f := fakefiles.NewFake(filerules.Rules{})
		_ = f.Seed("shape.md", []byte("# Shape\n\n"+line+"\n\nMore words.\n"))
		if _, got, err := TestCommand(holds, f); err != nil || got != want {
			t.Errorf("%q: %q %v", line, got, err)
		}
	}
}

// Items are read in the forms that people and agents use, and each form is checked for its labels.
func TestItemsInTheirForms(t *testing.T) {
	h := []msg.Hold{{In: "need.md", Items: &msg.HoldItems{Prefix: "R", Says: "one thing",
		Labels: []msg.Named{{Name: "Check", Says: "what you see"}}}}}
	for name, c := range map[string]struct{ text, want string }{
		"a list":            {"- R1: It finds equal photos. Check: run it on two copies.", ""},
		"bold":              {"- **R1:** It finds equal photos. **Check:** run it on two copies.", ""},
		"a heading":         {"### R1 It finds equal photos\n\nCheck: run it on two copies.", ""},
		"lines below":       {"- R1: It finds equal photos.\n  - Check: run it on two copies.\n", ""},
		"another language":  {"- R1: Es findet gleiche Fotos. Check: zwei Kopien anlegen und starten.", ""},
		"no blanks":         {"- R1: 同じ写真を見つける。 Check: 写真を二枚置いて実行する。", ""},
		"no check":          {"- R1: It finds equal photos.", `R1 of need.md has no "Check: ..."`},
		"an empty check":    {"- R1: It finds equal photos. Check: x", `"Check:" says too little`},
		"the second fails":  {"- R1: It finds equal photos. Check: run it on two copies.\n- R2: It is quick.", "R2 of need.md"},
		"nothing but check": {"- R1: Check: run it on two copies.", "R1 of need.md says nothing"},
		"a short check":     {"- R1: It finds equal photos. Check: run it", "\"Check:\" says too little"},
		"no item":           {"It finds equal photos and says so.", "has no item"},
	} {
		f := fakefiles.NewFake(filerules.Rules{})
		_ = f.Seed("need.md", []byte(c.text))
		got, err := Missing(h, f)
		all := strings.Join(got, "\n")
		if err != nil || c.want == "" && all != "" || !strings.Contains(all, c.want) {
			t.Errorf("%s: %q, want %q (%v)", name, all, c.want, err)
		}
	}
}

// F61.i: a complete form stands for the headings and items of its step, and not for what the step must name. A draft holds the
// step up. Neither the history of a form nor a document of another kind says anything for it.
func TestAFormStandsForItsStep(t *testing.T) {
	h := []msg.Hold{{In: "ch5/a/", Sections: []msg.Named{{Name: "Walk", Says: "each quality"}}, Names: []msg.HoldRef{{Prefix: "F", From: "ch3/"}}}}
	doc := func(template, state, says string) string {
		return "---\nse:\n  template: " + template + "@1.0.0\n  id: a\n  state: " + state + "\n---\n\n```se:x\ntitle: A\nrows:\n  - what: " + says + "\n```\n"
	}
	for name, c := range map[string]struct{ file, text, want string }{
		"complete":            {"a.md", doc("se-std/form/walk", "complete", "F1 gives light"), ""},
		"names nothing":       {"a.md", doc("se-std/form/walk", "complete", "it gives light"), "does not name F1"},
		"a draft":             {"a.md", doc("se-std/form/walk", "draft", "F1 gives light"), "ch5/a/a.md is a draft"},
		"another document":    {"a.md", doc("acme/risk", "complete", "F1 gives light"), `no heading "Walk"`},
		"a history":           {"a" + HistorySuffix, "F1 gives light in the night\n## Walk\nF1 gives light", "says nothing"},
		"a text":              {"a.md", "## Walk\n\nF1 gives light in the night.\n", ""},
		"a text with no walk": {"a.md", "F1 gives light in the night.\n", `no heading "Walk"`},
	} {
		f := fakefiles.NewFake(filerules.Rules{})
		_ = f.Seed("ch3/f.md", []byte("- F1: Give light.\n"))
		_ = f.Seed("ch5/a/"+c.file, []byte(c.text))
		got, err := Missing(h, f)
		if all := strings.Join(got, "\n"); err != nil || (all == "") != (c.want == "") || !strings.Contains(all, c.want) {
			t.Errorf("%s: %q, want %q (%v)", name, all, c.want, err)
		}
	}
}

// An id counts in prose and in the names of tests, and R1 is not R10.
func TestNamesAnItem(t *testing.T) {
	for text, want := range map[string]bool{"serves R1.": true, "(R1, R2)": true, "def test_r1_finds():": true,
		"func TestR1Finds(": true, "R01": true, "R10": false, "PR1": false, "var1": false, "R 1": false} {
		if names(text, "R1") != want {
			t.Errorf("%q: %v, want %v", text, !want, want)
		}
	}
}

// A short label takes an id, a name or a number: "From: UC1", "Weight: 5". It takes no filler.
func TestShortLabels(t *testing.T) {
	h := []msg.Hold{{In: "f.md", Items: &msg.HoldItems{Prefix: "F", Says: "one thing",
		Labels: []msg.Named{{Name: "From", Says: "the use case", Short: true}}}}}
	for value, good := range map[string]bool{"UC1": true, "UC1, V1.": true, "Git": true, "5": true, "x": false, "{}": false,
		"": false, "TODO": false, "-": false} {
		f := fakefiles.NewFake(filerules.Rules{})
		_ = f.Seed("f.md", []byte("- F1: It adds up. From: "+value+"\n"))
		if got, _ := Missing(h, f); (len(got) == 0) != good {
			t.Errorf("From: %q gives %v, want good %v", value, got, good)
		}
	}
}

// The Work queue gives each gate its state (PS5.1): not ready while its preparation is not green, then open, then
// passed once its report has the verdict.
func TestGateStates(t *testing.T) {
	steps := []Step{{ID: "1.9"}, {ID: "gate-1", Gate: true, Inputs: []string{"1.9"}}}
	for want, of := range map[string]map[string]string{
		GateNotReady: {"1.9": OutOfDate, "gate-1": OutOfDate},
		GateOpen:     {"1.9": Green, "gate-1": OutOfDate},
		GatePassed:   {"1.9": Green, "gate-1": Green},
	} {
		if got := (States{Of: of}).Gates(steps); len(got) != 1 || got["gate-1"] != want {
			t.Errorf("%v gives %v, want %s", of, got, want)
		}
	}
}

// shut is a files port on which the folder docs is there and does not read.
type shut struct{ sio.Files }

func (s shut) List(p string) ([]string, error) {
	if path.Base(p) == "docs" {
		return nil, errors.New("no permission")
	}
	return s.Files.List(p)
}

// A folder that does not read is no folder without a text: the test command of a step would count as not needed yet.
func TestAFolderThatDoesNotReadHasNoText(t *testing.T) {
	f := fakefiles.NewFake(filerules.Rules{})
	_ = f.Seed("docs/a.md", []byte("words\n"))
	if text, err := Text(shut{f}, "docs"); err == nil {
		t.Errorf("%q and no error", text)
	}
}

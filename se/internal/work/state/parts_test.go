package state

import (
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
)

// serves: F61.i
// A rule can let a part of an output go: the part says it, in the words of the rule and with why it holds here, and the rest is still asked for.
func TestARuleLetsAPartGo(t *testing.T) {
	hold := []msg.Hold{{In: "ch4/morphological-box/", Sections: []msg.Named{{Name: "The box", Says: "rows, options, fixed blocks"}, {Name: "Candidates", Says: "each a line"}},
		SkipPart: []msg.HoldPart{{Part: "the box", Rule: "only one row has more than one option"}}}}
	const rest = "\n\n## Candidates\n\nThe switch, with each fixed block.\n"
	for name, c := range map[string]struct{ box, says string }{
		"by the rule":     {"Skipped: only one row has more than one option. Here: the light has two lamps to choose from.", ""},
		"in other words":  {"Skipped: we need no box, for the case is clear.", `with no rule of the process that lets it go`},
		"without why":     {"Skipped: only one row has more than one option.", `or without why the rule holds here`},
		"no skip at all":  {"The lamp has two options, and the case is a fixed block.", ""},
		"the rest is out": {"Skipped: only one row has more than one option. Here: the light has two lamps to choose from.", `no heading "Candidates"`},
	} {
		f, tail := files.NewFake(files.Rules{}), rest
		if name == "the rest is out" {
			tail = ""
		}
		_ = f.Seed("ch4/morphological-box/b.md", []byte("## The box\n\n"+c.box+tail))
		got, err := Missing(hold, f)
		if all := strings.Join(got, "; "); err != nil || c.says == "" && all != "" || !strings.Contains(all, c.says) {
			t.Errorf("%s: %q, %v; want %q", name, all, err, c.says)
		}
	}
	if got := Asks(hold[0]); !strings.Contains(got, `the box can go with a line "Skipped: only one row has more than one option. Here: ..."`) {
		t.Errorf("SE does not name the rule: %s", got)
	}
}

// serves: F61.i
// The headings that go with a part are not asked for when the rule lets it go. Without the rule each is asked for, and the rest always is.
func TestHeadingsGoWithTheirPart(t *testing.T) {
	hold := []msg.Hold{{In: "b/", Sections: []msg.Named{{Name: "The box", Says: "rows"}, {Name: "Excluded pairs", Says: "each pair"}, {Name: "New assumptions", Says: "each one", None: true}}, Lines: []msg.Named{{Name: "Changed", Says: "it", None: true}},
		SkipPart: []msg.HoldPart{{Part: "the box", Sections: []string{"The box", "Excluded pairs"}, Rule: "No box when only one row has more than one option."}}}}
	for text, want := range map[string]string{
		"Skipped: No box when only one row has more than one option. Here: there is one cluster.\n\n## New assumptions\n\nThere is none.\n\nChanged: none\n": "",
		"Skipped: No box when only one row has more than one option. Here: there is one cluster.\n\nChanged: none\n":                                         `b/ has no heading "New assumptions"`,
		"Changed: none\n\n## New assumptions\n\nNone.\n": `b/ has no heading "The box": rows; b/ has no heading "Excluded pairs"`,
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("b/b.md", []byte(text))
		got, err := Missing(hold, f)
		if all := strings.Join(got, "; "); err != nil || want == "" && all != "" || !strings.HasPrefix(all, want) {
			t.Errorf("%q: %q, %v; want %q", text, all, err, want)
		}
	}
}

// serves: F61.i
// A short true sentence may stand below two headings. A block that is copied below a second one says nothing there.
func TestTheSameBelowTwoHeadings(t *testing.T) {
	hold := []msg.Hold{{In: "e/", Sections: []msg.Named{{Name: "Interfaces", Says: "each pair"}, {Name: "Groupings", Says: "each one"}}}}
	for body, want := range map[string]string{
		"None, there is one element.": "",
		"The light has two lamps and one switch, and each of them hangs on the same wire that comes from the door of the house.": `says the same below "Groupings" as below "Interfaces"`,
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("e/e.md", []byte("## Interfaces\n\n"+body+"\n\n## Groupings\n\n"+body+"\n"))
		got, err := Missing(hold, f)
		if all := strings.Join(got, "; "); err != nil || want == "" && all != "" || !strings.Contains(all, want) {
			t.Errorf("%q: %q, %v; want %q", body, all, err, want)
		}
	}
}

// A requirement reaches the structure through its functions, or through a design rule. SE refuses a line that ties it straight to an element.
func TestNoPathJumpsToAnElement(t *testing.T) {
	hold := []msg.Hold{{In: "ch5/fit/", Names: []msg.HoldRef{{Prefix: "F", From: "ch3/f/"}, {Prefix: "Q", From: "ch3/q/"}, {Prefix: "E", From: "ch5/e/"}},
		Through: &msg.HoldThrough{Section: "The trace", By: []msg.HoldRef{{Prefix: "FN", From: "ch4/fs/"}, {Prefix: "DR", From: "ch4/fs/"}}, Not: msg.HoldRef{Prefix: "E", From: "ch5/e/"}}}}
	if got, want := Asks(hold[0]), "SE refuses a line that goes straight to E<number> of ch5/e/, but where ch4/fs/ has no FN<number>: there the line names the E<number>"; !strings.Contains(got, want) {
		t.Errorf("%q lacks %q", got, want)
	}
	for name, c := range map[string]struct{ trace, functions, says string }{
		"through functions and rules": {"- F1: FN2\n- F2, Q1: DR1\nE1 carries FN2.", "- FN2: counts photos\n- DR1: all through the hub\n", ""},
		"a function and its element":  {"| F1 | FN2 | E1 |\n| F2 | FN2 | E1 |\n| Q1 | DR1 | |", "- FN2: counts photos\n- DR1: all through the hub\n", ""},
		"straight to the element":     {"- F1: FN2\n- F2: E1\n- Q1: FN2", "- FN2: counts photos\n", "a direct link from F2 to an element of ch5/e/: no path jumps to an element"},
		"reached by nothing":          {"- F1: FN2\n- F2: FN2\nQ1 is hard.\nE1 carries FN2.", "- FN2: counts photos\n", `reaches nothing from Q1 below "The trace"`},
		"a function that is nowhere":  {"- F1: FN2\n- F2: FN9\n- Q1: FN2, E1", "- FN2: counts photos\n", "reaches nothing from F2"},
		"no functions, by the rule":   {"F1, F2 and Q1 are rows of the box; E1.", "Skipped: most functions only restate one requirement.\n", ""},
		"no functions, but one rule":  {"- F1, F2: E1\n- Q1: DR1", "Skipped: most functions only restate one requirement.\n\n- DR1: all through the hub\n", ""},
	} {
		f := files.NewFake(files.Rules{})
		for p, text := range map[string]string{"ch3/f/f.md": "- F1: It counts photos.\n- F2: It opens the exit.\n", "ch3/q/q.md": "- Q1: It starts fast.\n", "ch5/e/e.md": "- E1: the counter\n",
			"ch4/fs/s.md": c.functions, "ch5/fit/t.md": "## The trace\n\n" + c.trace + "\n"} {
			_ = f.Seed(p, []byte(text))
		}
		got, err := Missing(hold, f)
		if all := strings.Join(got, "; "); err != nil || c.says == "" && all != "" || !strings.Contains(all, c.says) {
			t.Errorf("%s: %q, %v; want %q", name, all, err, c.says)
		}
	}
}

package state

import (
	"strings"
	"testing"

	"se/internal/io/files"
	"se/internal/msg"
)

// serves: F61.i
// Where the process wants somebody with a fresh context, the writer says yes or no on a line of its own. A no keeps the step open and says what to do.
// SE reads that line alone, and no other sentence: an honest text about the writer or about nobody stays as it is.
func TestSomebodyWithAFreshContextDidIt(t *testing.T) {
	hold := []msg.Hold{{In: "w/", Sections: []msg.Named{{Name: "Walked by", Says: "who walked the scenarios", None: true, Fresh: "the outputs of 3.3 and 5.5"}, {Name: "Rest", Says: "the rest"}}}}
	const what, start = "w/ does not say who did \"Walked by\" with a fresh context", "start a subagent with only this: the outputs of 3.3 and 5.5"
	for text, want := range map[string][]string{
		"A subagent walked all six.\nFresh context: yes, it got the requirements and the elements.":               nil,
		"Nobody but the writer knew the box, so a subagent walked it.\n- **Fresh context:** Yes, with two files.": nil,
		"The writer of this page built nothing of it.\nFresh context: yes, the outputs of 3.3 and 5.5.":           nil,
		"None.": nil,
		"The writer of this page.\nFresh context: no, there was none.": {"\"Walked by\" of w/ was done with no fresh context", start},
		"Nobody walked it.\nFresh context: none":                       {"\"Walked by\" of w/ was done with no fresh context", start},
		"A subagent walked all six.":                                   {what, start, "or the word none alone", "Fresh context: yes, <what it got>"},
		"A subagent walked all six.\nFresh context: yes":               {what, "<what it got>"},
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("w/w.md", []byte("## Walked by\n\n"+text+"\n\n## Rest\n\nThe rest is all right.\n"))
		got, err := Missing(hold, f)
		all := strings.Join(got, "; ")
		if err != nil || (want == nil) != (all == "") {
			t.Errorf("%q: %q, %v; want %q", text, all, err, want)
		}
		for _, w := range want {
			if !strings.Contains(all, w) {
				t.Errorf("%q: %q lacks %q", text, all, w)
			}
		}
	}
	if got := Asks(hold[0]); !strings.Contains(got, `with a line "Fresh context: yes, <what it got>": a subagent did it, that got only the outputs of 3.3 and 5.5`) {
		t.Errorf("SE does not say that somebody fresh has to do it: %s", got)
	}
}

// serves: F61.i
// Below a heading that several options must fill, none is an answer only while the project has one of them. SE counts them in the project's files.
func TestNoneWhereSeveralThingsAre(t *testing.T) {
	hold := []msg.Hold{{In: "m/", Sections: []msg.Named{{Name: "Losing options", Says: "each with its reason", None: true, NoneIf: &msg.HoldRef{Prefix: "O", From: "s/"}}}}}
	for options, want := range map[string]string{
		"- O1: a lamp\n":               "",
		"No option yet.\n":             "",
		"- O1: a lamp\n- O2: a bell\n": `m/ says none below "Losing options", and s/ has O1, O2: each with its reason`,
	} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("s/s.md", []byte(options))
		_ = f.Seed("m/m.md", []byte("## Losing options\n\nNone.\n"))
		if got, err := Missing(hold, f); err != nil || strings.Join(got, "; ") != want {
			t.Errorf("%q: %q, %v; want %q", options, got, err, want)
		}
		_ = f.Seed("m/m.md", []byte("## Losing options\n\nThe bell loses, as it wakes the house.\n"))
		if got, err := Missing(hold, f); err != nil || len(got) > 0 {
			t.Errorf("%q with an answer: %q, %v", options, got, err)
		}
	}
}

// serves: F61.i
// A flow has a name and a type, so one word says too little; two short ones are enough, and an ID is one of them.
func TestTwoThingsInOneField(t *testing.T) {
	hold := []msg.Hold{{In: "f/", Items: &msg.HoldItems{Prefix: "FN", Says: "each function", Labels: []msg.Named{{Name: "In", Says: "the flow and its type", Two: true}}}}}
	for in, ok := range map[string]bool{"request (text)": true, "L1, text": true, "text": false, "L1": false, "": false} {
		f := files.NewFake(files.Rules{})
		_ = f.Seed("f/f.md", []byte("- FN1: it reads the request of the cook. In: "+in+"\n"))
		if got, err := Missing(hold, f); err != nil || (len(got) == 0) != ok {
			t.Errorf("In: %q: %q, %v; want it taken: %v", in, got, err, ok)
		}
	}
}

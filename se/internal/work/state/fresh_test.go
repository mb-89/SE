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

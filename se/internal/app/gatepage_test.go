package app

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/process"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/golden"
	wstate "se/internal/work/state"
)

// gateIssue is the text of the issue of a gate, whole: with fixes, a finding, two open points and a backlog.
const gateIssue = "testdata/gate-issue.md"

// serves: F61.d, F53.d
// The person reads this text on a phone, so it stands here as they get it.
func TestTheTextOfAGate(t *testing.T) {
	x, write := gates(t, nil, true)
	list := `sections: [{name: "Verify", says: "one line with its verdict for each of these: (each risk is in the register (RAID)); (the light has a unit); (every step has its outputs)"}], verdict: true`
	write(fivesteps.Path, strings.Replace(twoGates, "verdict: true", list, 1)) // the form of the list in se/process/gates/gates.cue
	write("docs/f12.md", "---\nid: F12\ntitle: Cold start\nstate: backlogged\nreason: no customer asks\n---\nIt starts below zero.\n")
	if _, err := x.VCS.Commit("items", nil, []string{"docs/f12.md"}); err != nil {
		t.Fatal(err)
	}
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "the chapter is handed over")
	ends(t, x, "", "5.2", "committed")
	const fix = "Fix: name the unit of the light"
	report := "The review by kim.lee@corp.org.\n\nIn short: a light at the door that a person sees at dusk (F1, F2.a), as `ch5/a/a.md` says.\n\n## Verify\n\n- each risk is in the register (RAID): yes, two risks\n- The light has a unit: no, it says 5\n\n## Rating\n\n- The light is late at dusk, impact L, difficulty L: say so in the text.\n\n" +
		review("passed with fixes", "The colour of the case", "backlog", "Who pays the licence of the map?", "chapter 6")
	write("ch5/gate/r.md", report+fix+"\n")
	ends(t, x, "", "gate-5", "committed")
	write("ch5/a/a.md", "the text of the chapter, with the unit")
	ends(t, x, "", "5.1", "committed")
	write("ch5/gate-prep/p.md", "The chapter is handed over with the unit.\n\n## Passes when\n\n- Each risk is in the register (RAID): [the register](../a/a.md)\n- the light has a unit, see a.md\n")
	if _, _, errs := run(x, "", "5.2"); !strings.Contains(errs, `ch5/gate-prep/ does not show 1 of the 3 lines of "Passes when": every step has its outputs; remedy: answer each in the section "Passes when"`) {
		t.Errorf("a line that the preparation leaves out: %q", errs)
	}
	write("ch5/gate/r.md", report+fix+". Done: a.md:1\n")
	if _, _, errs := run(x, "", "gate-5"); !strings.Contains(errs, `ch5/gate/ gives no verdict on 1 of the 3 lines of "Passes when": every step has its outputs`) {
		t.Errorf("a line that the review leaves out: %q", errs)
	}
	ends(t, x, "", "gate-5", "ready for the person, as an issue")
	got, err := x.Files.Read(issuePath("gate-5"))
	if err != nil {
		t.Fatal(err)
	}
	if golden.Renew() {
		if err := os.WriteFile(gateIssue, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if want, err := os.ReadFile(gateIssue); err != nil || !bytes.Equal(got, want) {
		t.Errorf("%v; the text is not %s; remedy: %s\n%s", err, gateIssue, golden.Remedy(t), got)
	}
	if bytes.Contains(got, []byte("corp.org")) {
		t.Error("the text holds a mail address")
	}
	short, _, _ := strings.Cut(string(got), "\n\nOutcome:")
	_, short, _ = strings.Cut(short, "## Result\n\n")
	if n := len(strings.Fields(short)); n > 120 || codeForm.MatchString(short) || strings.Contains(short, "/") {
		t.Errorf("the short text has %d words, at most 120, and no path: %s", n, short)
	}
}

// serves: F61.d
// The person reads a sentence of an agent without the IDs and paths that stand beside it, and each number in its right form.
func TestTheWordsForThePerson(t *testing.T) {
	for in, want := range map[string]string{
		"The light is late (F4, ch5/a/a.md:3) at dusk":       "The light is late at dusk",
		"see `ch1/vision/vision.md:12` and ch1/need/":        "see vision and need",
		"the [register](../a/a.md) has two risks (one high)": "the register has two risks (one high)",
		"gate-5 OP1: who pays":                               "who pays",
		"yes and/or no, by https://a.org/b.html":             "yes and/or no, by https://a.org/b.html",
		"Python 3.11 and 2.5 mm":                             "Python 3.11 and 2.5 mm",
	} {
		if got := forPerson(in); got != want {
			t.Errorf("%q gives %q, want %q", in, got, want)
		}
	}
	fixes := func(fs ...string) string { return fixesSay(wstate.Said{Fixes: fs}) }
	for got, want := range map[string]string{
		fixes("a. Done: x", "b. Done: y"):             "asked for 2 fixes. All are done, says the author.",
		fixes("a. Not done: no time"):                 "asked for 1 fix. It is not done: no time.",
		fixes("a. Not done: no time", "b", "Done: c"): "asked for 3 fixes. One of them is not done: no time.",
	} {
		if !strings.HasSuffix(got, want) {
			t.Errorf("%q, want %q", got, want)
		}
	}
}

// serves: F61.d
// The flow tool of this repository takes that text, with no warning for the person.
func TestTheFlowToolTakesTheIssueOfAGate(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real node: set SE_REAL=1")
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed; remedy: install Node.js 22")
	}
	text, err := filepath.Abs(gateIssue)
	if err != nil {
		t.Fatal(err)
	}
	c := exec.Command(node, filepath.FromSlash(".flow/flow.html"), "check", text, "--state", "wait-output")
	c.Dir = filepath.FromSlash("../../..")
	if out, err := c.CombinedOutput(); err != nil || bytes.Contains(out, []byte("warning")) {
		t.Errorf("%v\n%s", err, out)
	}
}

// serves: F61.b
// The answers of the list stand by their words, else by their place; an item with no answer says so.
func TestTheListOfAGateFindsItsAnswers(t *testing.T) {
	list := passList([]msg.Hold{{In: "ch5/gate/", Sections: []msg.Named{{Name: "Verify", Says: "one line with its verdict for each of these: (one); (two (tool)); (three; with more)"}}}})
	if !slices.Equal(list, []string{"one", "two (tool)", "three; with more"}) {
		t.Fatalf("the list: %q", list)
	}
	for name, c := range map[string]struct{ lines, want []string }{
		"by their words": {[]string{"Three; with  more: yes", "(one): no, it is two", "a line beside them"}, []string{"no, it is two", "", "yes"}},
		"by their place": {[]string{"yes", "no", "yes, in a.md"}, []string{"yes", "no", "yes, in a.md"}},
		"too few":        {[]string{"yes", "no"}, []string{"", "", ""}},
		"own sentences":  {[]string{"OP1 of the last review: closed", "The first holds: yes", "The third: NO"}, []string{"", "", ""}},
		"no bracket":     {[]string{"one: yes", "**Two**: no", "3. `three`; with more: yes"}, []string{"yes", "no", "yes"}},
		"below the item": {[]string{"one", "yes, in a.md", "two (tool)", "no", "three; with more"}, []string{"yes, in a.md", "no", ""}},
		"said before":    {[]string{"OP1 said that one is true in part", "two (tool): yes", "one: no"}, []string{"no", "yes", ""}},
		"names":          {[]string{"**one**: yes, in `run_all_tests.sh` and [it](../my_risk_list.md)", "_two_: no"}, []string{"yes, in run_all_tests.sh and [it](../my_risk_list.md)", "no", ""}},
		"a table":        {[]string{"1, one, yes", "2, two (tool), no", "3, three; with more, yes"}, []string{"yes", "no", "yes"}},
	} {
		if got := answersTo(list, c.lines); !slices.Equal(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
	if l := passList([]msg.Hold{{Sections: []msg.Named{{Name: "Verify", Says: "one line per item of the Passes-when list, with its verdict"}}}}); l != nil {
		t.Errorf("a process with no list: %q", l)
	}
}

// serves: F61.b
// The installed process writes its lists in the form that passList reads.
func TestTheInstalledListsAreRead(t *testing.T) {
	m, fs := process.Installed(process.Full)
	if len(fs) > 0 {
		t.Fatal(fs)
	}
	for _, u := range m.Uses() {
		for _, h := range u.Holds {
			for _, s := range h.Sections {
				if s.Name == verifyPart && strings.Contains(s.Says, "each of these") && len(passList(u.Holds)) < 3 {
					t.Errorf("%s: %q gives the list %q", u.ID, s.Says, passList(u.Holds))
				}
			}
		}
	}
}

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
	"se/internal/state"
	"se/internal/testkit/fivesteps"
	"se/internal/testkit/golden"
	wstate "se/internal/work/state"
)

// se: reads ../../../.flow/flow.html

// gateIssue is the text of the issue of a gate, whole: with a listed fix, a finding, two open points and a backlog.
const gateIssue = "testdata/gate-issue.md"

// serves: F61.d
// Where a package is in the backlog, chapter 7 can end with tests left out. SE cannot tell whether the command that ran is an honest one, so the
// person reads which one it was and what it left out. With nothing left out they read nothing of it.
func TestTheGateSaysWhichTestsWereLeftOut(t *testing.T) {
	x, _, write, _, _ := installed(t)
	model, err := state.Model(x.Files, x.VCS)
	if err != nil {
		t.Fatal(err)
	}
	gate := model[slices.IndexFunc(model, func(s state.Step) bool { return s.ID == "gate-7" })]
	for _, s := range state.ChapterSteps(model, gate) {
		if s.Chapter != 7 {
			t.Errorf("%s counts as a step of chapter 7, for its preparation reads it", s.ID)
		}
	}
	write("ch6/work-packages/W1.md", "## Does\n\nIt reads.\n")
	write("ch6/work-packages/W2.md", "## Does\n\nIt prints.\n")
	write("ch6/package-verification/p.md", "Test command: `make all`\n")
	write("ch7/gate-prep/p.md", "Test command: `make few`\nLeft out: tests/print_test.py of W2\n")
	write("ch7/gate/r.md", review())
	says := func(plan string) string {
		t.Helper()
		write("ch6/work-plan/p.md", plan)
		p, err := pageOf(x, gate)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Join(p.changes, "\n")
	}
	if got := says("## Backlog\n\nnone\n"); strings.Contains(got, "make") {
		t.Errorf("nothing left out: %s", got)
	}
	if got := says("## Backlog\n\nW2: next year\n"); !strings.Contains(got, "Not all tests of the plan ran. The command was `make few`, and it left out: tests/print_test.py of W2.") {
		t.Errorf("one left out: %s", got)
	}
	if got := says("## Backlog\n\nW1: next year\nW2: next year\n"); !strings.Contains(got, "No test of the plan ran, for every package is in the backlog.") {
		t.Errorf("all in the backlog: %s", got)
	}
}

// serves: F61.d, F53.d
// The person reads this text on a phone, so it stands here as they get it.
func TestTheTextOfAGate(t *testing.T) {
	x, write := gates(t, nil, true)
	list := `sections: [{name: "Verify: built it right", says: "one line with its verdict for each of these: (each risk is in the register (RAID)); (the light has a unit); (every step has its outputs)"}], verdict: true`
	write(fivesteps.Path, strings.Replace(twoGates, "verdict: true", list, 1)) // the form of the list in se/process/gates/gates.cue
	write("docs/f12.md", "---\nid: F12\ntitle: Cold start\nstate: backlogged\nreason: no customer asks\n---\nIt starts below zero.\n")
	if _, err := x.VCS.Commit("items", nil, []string{"docs/f12.md"}); err != nil {
		t.Fatal(err)
	}
	write("ch5/a/a.md", "the text of the chapter")
	ends(t, x, "", "5.1", "committed")
	const prep = "The chapter is handed over.\n\n## Passes when\n\n- Each risk is in the register (RAID): [the register](a.md)\n- the light has a unit, see a.md\n"
	write("ch5/gate-prep/p.md", prep)
	refuses(t, x, "", "5.2", `ch5/gate-prep/ does not show 1 of the 3 lines of "Passes when": every step has its outputs; remedy: answer each in the section "Passes when"`)
	write("ch5/gate-prep/p.md", prep+"- every step has its outputs: ch5/a/\n")
	ends(t, x, "", "5.2", "committed")
	report := "The review by kim.lee@corp.org.\n\nIn short: a light at the door that a person sees at dusk (F1, F2.a), as `ch5/a/a.md` says.\n\n## Verify: built it right\n\n- each risk is in the register (RAID): yes, two risks\n- The light has a unit: no, it says 5\n\n## Rate every finding\n\n- The light is late at dusk, impact L, difficulty L: say so in the text.\n\n" +
		fixing("name the unit of the light, ch5/a/a.md", "The colour of the case", "backlog", "Who pays the licence of the map?", "chapter 6")
	write("ch5/gate/r.md", report)
	refuses(t, x, "", "gate-5", `ch5/gate/ gives no verdict on 1 of the 3 lines of "Passes when": every step has its outputs`)
	write("ch5/gate/r.md", strings.Replace(report, "\n\n## Rate every finding", "\n- every step has its outputs: yes\n\n## Rate every finding", 1))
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
	if !strings.HasPrefix(short, "**Not met.** The chapter has to show this, and got no clear yes from the reviewers:\n\n- The light has a unit: no, it says 5.\n\n**What it is.**") {
		t.Errorf("what is not met does not come first: %s", short)
	}
	if n := len(strings.Fields(short)); n > 180 || codeForm.MatchString(short) || strings.Contains(short, "/") {
		t.Errorf("the short text has %d words, at most 180 with the backlog, and no path: %s", n, short)
	}
}

// serves: F61.d
// Only a clear yes of the reviewer is met; each other word on an item goes to the person.
func TestWhatIsNotMet(t *testing.T) {
	for verdict, met := range map[string]bool{"yes": true, "Yes, two risks": true, "met, see 1.5": true, "passed": true, "no": false, "No, only the agent has written it": false, "not met": false,
		"partly": false, "yes, but one is open": false, "yes, except V2": false, "n/a": false, "open": false, "two of three": false, "": false} {
		if (passItem{verdict: verdict}).met() != met {
			t.Errorf("%q is met %v", verdict, !met)
		}
	}
}

// serves: F61.d
// The person reads a sentence of an agent without the IDs and paths that stand beside it, and each number in its right form.
func TestTheWordsForThePerson(t *testing.T) {
	for in, want := range map[string]string{
		"The light is late (F4, ch5/a/a.md:3) at dusk":       "The light is late at dusk",
		"see `ch1/vision/vision.md:12` and ch1/need/":        "see vision.md in vision and need",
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
		fixes():                         "list nothing to repair.",
		fixes("name it (ch5/a/a.md:3)"): "list one fix: name it.",
		fixes("name it", "end it"):      "list 2 fixes, such as: name it.",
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
	list := passList([]msg.Hold{{In: "ch5/gate/", Sections: []msg.Named{{Name: "Verify: built it right", Says: "one line with its verdict for each of these: (one); (two (tool)); (three; with more)"}}}})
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
	if l := passList([]msg.Hold{{Sections: []msg.Named{{Name: "Verify: built it right", Says: "one line per item of the Passes-when list, with its verdict"}}}}); l != nil {
		t.Errorf("a process with no list: %q", l)
	}
}

// serves: F61.b
// The installed process writes its lists in the form that passList reads.
func TestTheInstalledListsAreRead(t *testing.T) {
	m, fs := process.Installed()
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

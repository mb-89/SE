package voice

import (
	"slices"
	"strings"
	"testing"

	"se/internal/msg"
	"se/internal/testkit/hubkit"
)

// long is a sentence of 27 words.
const long = "The worker reads each file of the project from the top to the bottom and then it writes one line for each of them into the big log."

// rulesOf gives the rule of each finding.
func rulesOf(fs []msg.Finding) string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Rule)
	}
	return strings.Join(out, " ")
}

// serves: F32.h
func TestAMessageMeetsTheProseRules(t *testing.T) {
	for _, c := range []struct{ name, text, want string }{
		{"a short message", "The page loads in one second now. Two files changed.", ""},
		{"a long sentence", long, "chk-009"},
		{"no limit on the words of a message", strings.Repeat("The page loads now. ", 400), ""},
		{"a word of the list", "The page utilizes a cache.", "chk-011"},
		{"two rules", long + " It utilizes a cache.", "chk-009 chk-011"},
		{"a number that says nothing", "Next is #12.", "chk-022"},
		{"an ID that says nothing", "Done: F32.d.", "chk-022"},
		{"a decision that says nothing", "- DEC-U22", "chk-022"},
		{"a rule that says nothing", "It breaks chk-009.", "chk-022"},
		{"a sentence that sends the person away", "The cache is off, for the reasons see #12.", "chk-021"},
		{"a number with its meaning", "Issue #12, the slow start page, is next.", ""},
		{"a number whose meaning stands above it", "- #41: the search is slow today\n\nI propose #41.", ""},
		{"a number with its meaning after it", "It comes from #19, the slow search.", ""},
		{"a name that looks like an ID", "It uses sha-256.", ""},
		{"a link", "The change: [#12](https://github.com/o/r/pull/12)", ""},
		{"an address", "Open https://github.com/o/r/issues/12.", ""},
		{"a block of code", "It prints:\n\n```\n" + long + " utilize #12\n```", ""},
		{"code in a sentence", "Call `utilize(" + long + ")` once.", ""},
		{"a table", "| Issue | State |\n|---|---|\n| #12 | " + long + " |", ""},
		{"a quote", "> " + long, ""},
		{"quoted words", "The page says \"" + long + " We utilize it.\"", ""},
		{"a command", "$ se cfg set rule.chk-009.level off --why utilize", ""},
		{"a path", "The log is in /tmp/a/b/c/d/e/f/g/h/i/j/k/l/m/n/o/p/q/r/s/t/u/v/w/x/y/z/utilized.txt now.", ""},
		{"lines with no full stop", "Start page: one second\nSearch page: two seconds\nList of the users: three seconds\nList of the orders: four seconds\nReport of the month: five seconds\nSettings: one second", ""},
		{"nothing", "", ""},
	} {
		if got := rulesOf(Check(c.text, nil)); got != c.want {
			t.Errorf("%s: %q; want %q", c.name, got, c.want)
		}
	}
	if got := rulesOf(Check("#12 is merged. F32.d is next.", []string{"#12"})); got != "chk-022" {
		t.Errorf("a number that the person used: %q; want only the other one", got)
	}
}

// A finding names the sentence, so that the agent knows which one it is.
// serves: F32.h
func TestAFindingNamesItsSentence(t *testing.T) {
	fs := Check("All is well.\n\nIt ran. "+long, nil)
	if len(fs) != 1 || !strings.Contains(fs[0].Cause, `"The worker reads each file of the project ..."`) {
		t.Errorf("%+v; want the first words of the long sentence", fs)
	}
}

// The module answers at the level in force: the default, that of the project, and that of the chat before it.
// serves: F32.h
func TestTheLevelInForceCounts(t *testing.T) {
	at := func(level, session string) *msg.Settings {
		s := &msg.Settings{Type: "settings", V: 1, Key: "rule.chk-011.level", Value: level, Source: "project", By: "person"}
		if session != "" {
			s.Source, s.Session = "session", session
		}
		return s
	}
	for _, c := range []struct {
		name string
		set  []msg.Message
		want string
	}{
		{"the default", []msg.Message{at("warning", "")}, "warning"},
		{"error", []msg.Message{at("error", "")}, "error"},
		{"off", []msg.Message{at("off", "")}, ""},
		{"block", []msg.Message{at("block", "")}, "critical"},
		{"the chat before the project", []msg.Message{at("off", ""), at("info", "s-41")}, "info"},
		{"another chat", []msg.Message{at("warning", ""), at("error", "s-42")}, "warning"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := hubkit.New(t, ModuleName)
			h.GivenMessages(SettingsName, c.set...)
			stop, err := Serve(h.Port())
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			ms, err := h.Ask(Name, &msg.Request{Kind: Name, Args: map[string]any{"text": "It utilizes a cache."}, Actor: "agent", Session: "s-41"})
			var got []string
			for _, m := range ms {
				got = append(got, m.(*msg.Finding).Severity)
			}
			if err != nil || strings.Join(got, " ") != c.want {
				t.Errorf("%v, %v; want %q", got, err, c.want)
			}
		})
	}
}

// The examples of the contract, and what the person named.
// serves: F32.h
func TestTheAnswerToTheExamples(t *testing.T) {
	h := hubkit.New(t, ModuleName)
	stop, err := Serve(h.Port())
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	for _, c := range []struct {
		args map[string]any
		want []string
	}{
		{map[string]any{"text": "The page utilizes a cache."}, []string{"chk-011"}},
		{map[string]any{"text": "The page has a cache now.", "known": []any{"#12"}}, nil},
		{map[string]any{"text": "#12 is next.", "known": []any{"#12"}}, nil},
		{map[string]any{"text": "#13 is next.", "known": []any{"#12"}}, []string{"chk-022"}},
	} {
		ms, err := h.Ask(Name, &msg.Request{Kind: Name, Args: c.args, Actor: "agent", Session: "s-41"})
		var got []string
		for _, m := range ms {
			got = append(got, m.(*msg.Finding).Rule)
		}
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("%v: %v, %v; want %v", c.args, got, err, c.want)
		}
	}
}

// serves: F32.i
func TestAClaimIsDoneGreenOrLive(t *testing.T) {
	for _, c := range []struct {
		text  string
		claim bool
	}{
		{"Done.", true}, {"All done!", true}, {"**Done:** the page has a list.", true}, {"- [x] it is done", true}, {"It's live now.", true},
		{"The page is live.", true}, {"All tests are green.", true}, {"All 12 tests pass.", true}, {"Parser: done", true},
		{"All tests pass, and the linter has no finding.", true}, {"Everything is done, and it took no change of the page.", true},
		{"Done. Not checked: the page on a phone.", false}, {"Done, but I haven't tested it.", false}, {"Done, and untested.", false},
		{"I did not run the tests. The page is live.", false}, {"Is it done?", false}, {"It is not done.", false}, {"Nothing is done.", false},
		{"When it is done, I report.", false}, {"All tests pass once the fix is in.", false}, {"The tests were green.", false},
		{"The page is a live page.", false}, {"These are live data.", false}, {"The lamp is green.", false}, {"What is done stands below.", false},
		{"The README says that the page is live.", false}, {"The call `is done` ends it.", false}, {"> The page is live.", false},
		{"The page has a list now.", false}, {"You are done when the list is empty.", false}, {"The tests live in tests/.", false},
	} {
		if got := len(Unchecked(c.text)) > 0; got != c.claim {
			t.Errorf("%q: a claim %v; want %v", c.text, got, c.claim)
		}
	}
}

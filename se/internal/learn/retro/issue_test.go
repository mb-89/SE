package retro

import (
	"strings"
	"testing"
	"time"
)

// serves: F22.e
// The issue has a row for each open decision, with what was found and the ways, and without what was measured: an issue can
// be public.
func TestRowsAskThePerson(t *testing.T) {
	ds := three()
	rows := Rows(3, ds)
	for _, want := range []string{"| OP1 | Steps that repeat |", "| OP2 | Slow checks |", ds[0].Ref(3), "B: check at night", "(recommended)", "| decision |"} {
		if !strings.Contains(rows, want) {
			t.Errorf("no %q in\n%s", want, rows)
		}
	}
	if strings.Contains(rows, "5 times") || strings.Contains(rows, "Anything else") || strings.Count(rows, "\n") != 4 {
		t.Errorf("the rows:\n%s", rows)
	}
	answer(t, ds, "decision-01", Answer{Act: Bless})
	if strings.Contains(Rows(3, ds), "OP1") {
		t.Error("a decided one is asked again")
	}
}

// serves: F22.e
// A key of the cockpit and a comment in plain words are answers. The newest one counts. A decision whose text changed, or that
// the issue does not ask, has none.
func TestAnswersComeFromTheIssue(t *testing.T) {
	ds := three()
	body := Rows(3, ds)
	key := func(json, text string) string { return "<!-- se:answer " + json + " -->\n" + text }
	at := func(n int) time.Time { return time.Date(2026, 12, 23, n, 0, 0, 0, time.UTC) }
	for name, c := range map[string]struct {
		said []string
		want string
	}{
		"a bless of all":      {[]string{key(`{"act":"bless"}`, "**Blessed** (design input)")}, "decision-01 bless ; decision-02 bless "},
		"a note picks":        {[]string{key(`{"act":"bless","lines":{"OP2":"bless"},"notes":{"OP2":"B, at night is enough"}}`, "**Blessed**\n\n- OP2: Blessed. B, at night is enough")}, "decision-01 bless ; decision-02 pick B, at night is enough"},
		"a note on a bless":   {[]string{key(`{"act":"bless","notes":{"OP1":"with a short name"}}`, "**Blessed**")}, "decision-01 bless with a short name; decision-02 bless "},
		"one sent back":       {[]string{key(`{"act":"send-back","lines":{"OP1":"bless","OP2":"send-back"},"notes":{"OP2":"why at all?"}}`, "**Sent back** (design)\n\n- OP1: Blessed\n- OP2: Sent back. why at all?")}, "decision-01 bless ; decision-02 ask why at all?"},
		"sent back alone":     {[]string{key(`{"act":"send-back","lines":{"OP1":"bless","OP2":"send-back"}}`, "**Sent back** (design)")}, "decision-01 bless ; decision-02 ask sent back without words"},
		"a no":                {[]string{key(`{"act":"send-back","lines":{"OP1":"send-back"},"notes":{"OP1":"no, too much work"}}`, "**Sent back**")}, "decision-01 decline no, too much work"},
		"plain words":         {[]string{"1: yes, with a short name\nOP2 B\nThe report is long."}, "decision-01 bless yes, with a short name; decision-02 pick B; anything-else  The report is long."},
		"the newest counts":   {[]string{"1 no", "1 yes"}, "decision-01 bless yes"},
		"words with a key":    {[]string{key(`{"act":"send-back","lines":{}}`, "**Sent back** (design)\n\nsee chat")}, "anything-else  see chat"},
		"yes alone":           {[]string{"yes"}, "decision-01 bless yes; decision-02 bless yes"},
		"yes to all":          {[]string{"Yes to all."}, "decision-01 bless Yes to all.; decision-02 bless Yes to all."},
		"no to all":           {[]string{"no to all of them"}, "decision-01 decline no to all of them; decision-02 decline no to all of them"},
		"all but one":         {[]string{"2 - no, too slow\nyes to the rest"}, "decision-01 bless yes to the rest; decision-02 decline no, too slow"},
		"all after one":       {[]string{"1 no, too much", "yes to all"}, "decision-01 decline no, too much; decision-02 bless yes to all"},
		"a dash":              {[]string{"- 1 - yes\n* 2 \u2013 B"}, "decision-01 bless yes; decision-02 pick B"},
		"yes in a sentence":   {[]string{"Yes to all of this, but not now."}, "anything-else  Yes to all of this, but not now."},
		"a number of nothing": {[]string{"7 yes"}, "anything-else  7 yes"},
		"nothing":             {nil, ""},
	} {
		var said []Said
		for i, s := range c.said {
			said = append(said, Said{URL: "https://github.com/acme/app/issues/41#issuecomment-1", Body: s, At: at(i)})
		}
		var got []string
		for _, r := range Answers(3, ds, body, said) {
			got = append(got, r.ID+" "+r.Act+" "+r.Text)
			if r.Source == "" || r.At.IsZero() || r.Version == "" {
				t.Errorf("%s: %+v has no source", name, r)
			}
		}
		if s := strings.Join(got, "; "); s != c.want {
			t.Errorf("%s:\n got  %q\n want %q", name, s, c.want)
		}
	}
	if got := Answers(3, ds, "an issue of something else", []Said{{Body: "1 yes"}}); len(got) != 0 {
		t.Errorf("an issue that asks nothing: %+v", got)
	}
	ds[0].Says = "Something else."
	if got := Answers(3, ds, body, []Said{{Body: "1 yes"}}); len(got) != 0 {
		t.Errorf("an older text: %+v", got)
	}
}

// F54, LN1.2: a note is private: what the agent gets names the open notes by number, and none of their words.
//
// serves: F54.d
func TestTheAgentGetsNoTextOfANote(t *testing.T) {
	got := NoteQuestions([]Noted{{ID: "n-1", Text: "the first secret"}, {ID: "n-2", Text: "x", Became: "done"}, {ID: "n-3", Text: "the third secret"}})
	if strings.Contains(got, "secret") || !strings.Contains(got, "note 1 (n-1), note 3 (n-3)") || NoteQuestions(nil) != "" {
		t.Errorf("%q", got)
	}
}

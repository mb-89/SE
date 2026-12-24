// serves: F60

package control

import (
	"encoding/json"
	"errors"
	"flag"
	"os"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write the golden file")

// T10 (F60.f): a transcript, as a dictation app writes it, gives each open item its passages and a draft of the answer. It
// names the item that nobody spoke of, and keeps the small talk apart. The transcript is made for this test: it has a byte
// order mark, German words, an ID that is spoken by its letters, and a long part with no full stop.
func TestRecordedTranscriptGivesDrafts(t *testing.T) {
	var out strings.Builder
	silent, err := Run([]string{"testdata/items.json", "testdata/call.txt"}, nil, &out)
	if err != nil || !silent {
		t.Fatalf("silent %v, %v", silent, err)
	}
	const golden = "testdata/call.golden.json"
	if *update {
		if err := os.WriteFile(golden, []byte(out.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil || out.String() != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Errorf("the mapping is\n%s\nwant %s (%v)", out.String(), golden, err)
	}
	var m Mapping
	if err := json.Unmarshal([]byte(out.String()), &m); err != nil {
		t.Fatal(err)
	}
	drafts := map[string]string{}
	for _, s := range m.Items {
		drafts[s.ID] = s.Draft
	}
	if drafts["RC1"] != "We keep it." || !strings.HasPrefix(drafts["RC3"], "moves to the top") || !strings.HasPrefix(drafts["RC2"], "Zehn Minuten") || !slices.Equal(m.Silent, []string{"OP7"}) || len(m.Unmapped) != 2 {
		t.Errorf("drafts %q, silent %q, unmapped %+v", drafts, m.Silent, m.Unmapped)
	}
}

// Story 15: the agent reads the text while the call goes on. After each line that the dictation app wrote, each passage has its item, and
// a later line changes none of them. An item that nobody spoke of yet is named.
func TestTheTextAsItComes(t *testing.T) {
	items := []Item{{"RC1", "Why a queue between the hub and the log?"}, {"RC2", "The sign-in ends after ten minutes."}, {"RC3", "The export page has no button."}}
	about := func(text string) (out []string) {
		m := Map(items, text)
		for _, s := range m.Items {
			for _, p := range s.Passages {
				out = append(out, s.ID+" "+p.Text)
			}
		}
		return append(out, "nobody: "+strings.Join(m.Silent, " "))
	}
	text := ""
	for _, step := range []struct {
		line string
		want []string
	}{
		{"Hello, can you hear me?", []string{"nobody: RC1 RC2 RC3"}},
		{"About comment one. We keep it.", []string{"RC1 About comment one.", "RC1 We keep it.", "nobody: RC2 RC3"}},
		{"The sign-in lasts an hour, not ten minutes.", []string{"RC1 About comment one.", "RC1 We keep it.", "RC2 The sign-in lasts an hour, not ten minutes.", "nobody: RC3"}},
		{"RC 3: the button goes to the top.", []string{"RC1 About comment one.", "RC1 We keep it.", "RC2 The sign-in lasts an hour, not ten minutes.", "RC3 RC 3: the button goes to the top.", "nobody: "}},
	} {
		text += step.line + "\n"
		if got := about(text); !slices.Equal(got, step.want) {
			t.Errorf("after %q: %q; want %q", step.line, got, step.want)
		}
	}
}

// T11: where a transcript is cut.
func TestSplitPassages(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("word ", 60))
	for text, want := range map[string][]string{
		"One. Two? Three!":        {"One.", "Two?", "Three!"},
		"one\r\ntwo\n\n three":    {"one", "two", "three"},
		"\ufeffVersion 1.2 is it": {"Version 1.2 is it"},
		"":                        nil,
		long:                      {strings.TrimSpace(strings.Repeat("word ", 40)), strings.TrimSpace(strings.Repeat("word ", 20))},
	} {
		if got := split(text); !slices.Equal(got, want) {
			t.Errorf("%q: %q; want %q", text, got, want)
		}
	}
}

// T12: how an item is named in a talk.
func TestNamedItem(t *testing.T) {
	items := []Item{{"RC1", "a"}, {"RC2", "b"}, {"RC3", "c"}, {"4", "d"}}
	for text, want := range map[string]int{"comment two": 1, "Kommentar zwei": 1, "point 2 is": 1, "RC 3": 2, "so rc3, then": 2, "R C 1": 0, "Punkt vier": 3,
		"a commentary two": -1, "2 points": -1, "comment nine": -1, "RC 31": -1, "we have 4 of them": -1, "": -1} {
		if got := namedItem(items, text); got != want {
			t.Errorf("%q: %d; want %d", text, got, want)
		}
	}
}

// A passage goes to the item with the most words of its own, and stays with the one of now when two have as many.
func TestTheWordsOfAnItem(t *testing.T) {
	items := []Item{{"A", "the blue button on the page"}, {"B", "the blue button in the menu"}}
	m := Map(items, "The menu has a blue button. The blue button stays.")
	if len(m.Items) != 1 || m.Items[0].ID != "B" || len(m.Items[0].Passages) != 2 || m.Items[0].Passages[1].Why != byWords {
		t.Errorf("%+v", m)
	}
	if m := Map(items, "The blue button on the page stays. Good. Done?"); m.Items[0].Draft != "The blue button on the page stays." {
		t.Errorf("the draft: %+v", m)
	}
	if m := Map(items, "one button"); len(m.Unmapped) != 1 || len(m.Silent) != 2 {
		t.Errorf("one word is too few: %+v", m)
	}
}

// T13: what cannot be read is one fault with an ID and a remedy.
func TestMapErrors(t *testing.T) {
	file := func(text string) string {
		p := t.TempDir() + "/items.json"
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	good := file(`[{"id":"a","text":"b"}]`)
	for _, c := range []struct {
		args []string
		want string
	}{
		{nil, errUsage}, {[]string{"-", "-"}, errUsage}, {[]string{"nowhere.json", "-"}, errUnreadable}, {[]string{good, "nowhere.txt"}, errUnreadable},
		{[]string{file("{}"), "-"}, errItems}, {[]string{file(`[{"text":"b"}]`), "-"}, errItems}, {[]string{file("[]"), "-"}, errNone},
	} {
		var out strings.Builder
		_, err := Run(c.args, strings.NewReader("said"), &out)
		var f Fault
		if !errors.As(err, &f) || f.ID != c.want || f.What == "" || f.Remedy == "" || out.Len() != 0 {
			t.Errorf("%q: %+v, %q; want %s", c.args, err, out.String(), c.want)
		}
	}
	if silent, err := Run([]string{good, "-"}, strings.NewReader("About item one: yes."), &strings.Builder{}); silent || err != nil {
		t.Errorf("the transcript from the input: %v %v", silent, err)
	}
}

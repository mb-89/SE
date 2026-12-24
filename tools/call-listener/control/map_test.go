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
		if got, _ := namedItem(items, text); got != want {
			t.Errorf("%q: %d; want %d", text, got, want)
		}
	}
}

// After a word such as "comment" the ID of an item comes before a place in the list, also an ID that is a number alone or one
// letter. A number of three digits or more is an ID also without such a word. "At this point one" names nothing.
func TestAnIDComesBeforeAPlace(t *testing.T) {
	list := func(ids ...string) (out []Item) {
		for _, id := range ids {
			out = append(out, Item{id, "a"})
		}
		return out
	}
	for _, c := range []struct {
		items []Item
		said  string
		want  int
	}{
		{list("3", "1"), "Comment 1.", 1}, {list("3", "1"), "Comment three, please.", 0}, {list("3", "1"), "Comment 2 stays.", -1},
		{list("2626", "2627"), "Now 2627.", 1}, {list("2626", "2627"), "Issue 2626 stays.", 0}, {list("2626", "2627"), "Comment 2627.", 1},
		{list("#2626", "mb-89/SE#2627"), "Look at #2626.", 0}, {list("7", "12"), "Issue 12 stays.", 1}, {list("7", "12"), "Issue 1 is another one.", -1}, {list("7", "12"), "We have 12 of them.", -1},
		{list("B", "A"), "Comment A stays.", 1}, {list("B", "A"), "It is a day.", -1},
		{list("RC1", "RC12"), "R C 12 stays.", 1}, {list("RC1", "RC2"), "At this point one could also ask Bob.", -1}, {list("RC1", "RC2"), "Point one stays.", 0},
	} {
		if got, _ := namedItem(c.items, c.said); got != c.want {
			t.Errorf("%q: %d; want %d", c.said, got, c.want)
		}
	}
	m := Map(list("3", "1"), "Comment 1. Anna takes that from now on. Comment 3. Make it blue please.")
	if len(m.Items) != 2 || m.Items[0].Draft != "Make it blue please." || m.Items[1].Draft != "Anna takes that from now on." || len(m.Silent) != 0 {
		t.Errorf("%+v", m)
	}
}

// "This" and such words switch off the word "point" alone: "that comment two" names the second item.
func TestThatCommentTwo(t *testing.T) {
	items := []Item{{"RC1", "a"}, {"RC2", "b"}}
	for text, want := range map[string]int{"I think that comment two can go.": 1, "Ich finde bei diesem Kommentar zwei gut.": 1, "This item 2 stays.": 1, "Some comment one.": 0,
		"At that point two of us left.": -1, "An diesem Punkt zwei Fragen.": -1} {
		if got, _ := namedItem(items, text); got != want {
			t.Errorf("%q: %d; want %d", text, got, want)
		}
	}
	m := Map(items, "RC1 stays. I think that comment two can go. Anna does it.")
	if len(m.Items) != 2 || len(m.Items[1].Passages) != 2 || m.Items[1].Draft != "Anna does it." {
		t.Errorf("%+v", m)
	}
}

// A number inside a larger one is no ID, nothing joins across a comma, and a list whose IDs are all numbers has no places.
func TestWhatIsNoName(t *testing.T) {
	list := func(ids ...string) (out []Item) {
		for _, id := range ids {
			out = append(out, Item{id, "a"})
		}
		return out
	}
	for _, c := range []struct {
		items []Item
		said  string
		want  int
	}{
		{list("500", "501"), "That costs 1.500 euros.", -1}, {list("500", "501"), "That costs 1,500 or 500,000 euros.", -1}, {list("500", "501"), "Das kostet 1 500 Euro, nicht 500 000.", -1},
		{list("500", "501"), "Now 500, please.", 0}, {list("500", "501"), "Look at 500 501.", 1}, {list("500", "501"), "It is 500.", 0}, {list("RC1", "500"), "RC 1 500 stays.", 1},
		{list("RC12", "RC1"), "RC 1, 2 people agree.", 1}, {list("RC12", "RC1"), "RC 1 2 stays.", 0}, {list("RC1", "RC2"), "No comment, two of us left.", -1},
		{list("1", "2", "5"), "Comment 3 is closed already.", -1}, {list("1", "2", "5"), "Comment five stays.", 2}, {list("#1", "#2", "#5"), "Point three stays.", -1}, {list("1", "2", "OP5"), "Comment 3 stays.", 2},
		{list("RC1", "RC2"), "Comment 1.2 stays.", -1}, {list("RC1", "RC2"), "RC1.2 stays.", 0},
	} {
		if got, _ := namedItem(c.items, c.said); got != c.want {
			t.Errorf("%q: %d; want %d", c.said, got, c.want)
		}
	}
}

// A passage that names two items goes to the last one, and says which others it names: the agent can then look at them.
func TestThePassageGoesToTheItemNamedLast(t *testing.T) {
	items := []Item{{"RC1", "a"}, {"RC2", "b"}, {"RC3", "c"}}
	m := Map(items, "RC1 stays blue. That was RC1, now RC2. Anna takes that from now on.")
	if len(m.Items) != 2 || m.Items[0].Draft != "RC1 stays blue." || m.Items[1].ID != "RC2" || m.Items[1].Draft != "Anna takes that from now on." {
		t.Fatalf("%+v", m)
	}
	if p := m.Items[1].Passages[0]; p.Why != named || !slices.Equal(p.Also, []string{"RC1"}) || len(m.Items[0].Passages[0].Also) != 0 {
		t.Errorf("%+v", m.Items)
	}
	if p := Map(items, "Not RC3, not comment one, RC3 no, RC2.").Items[0].Passages[0]; !slices.Equal(p.Also, []string{"RC3", "RC1"}) {
		t.Errorf("the others, each once: %+v", p)
	}
	var out strings.Builder
	if _, err := Run([]string{"testdata/items.json", "-"}, strings.NewReader("That was RC1, now RC2."), &out); err != nil || !strings.Contains(strings.Join(strings.Fields(out.String()), ""), `"why":"named","also":["RC1"]`) {
		t.Errorf("the answer does not say so: %v\n%s", err, out.String())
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

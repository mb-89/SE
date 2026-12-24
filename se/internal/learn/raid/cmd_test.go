package raid

import (
	"errors"
	"strings"
	"testing"

	"se/internal/cli"
	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/testkit/wild"
)

// pass is a gate that allows each entry; the real one is that of the checks (checks.RaidGate).
func pass(string, string) (string, string) { return "", "" }

// C09: an entry is a file of its own with the next number of its type, open, with who said it, and the register reads it back.
func TestRaidAdd(t *testing.T) {
	x, tree := world()
	for _, c := range []struct {
		args []string
		p    string
		want string
	}{
		{[]string{"add", "risk", "The pump: \"late\"", "--p", "3", "--i=5", "--tripwire", "no mail  by # May"}, "raid/R1.md",
			"---\nid: R1\ntemplate: se-std/item/raid\ntype: risk\nprobability: 3\nimpact: 5\nstate: open\nfrom: person\ntripwire: 'no mail by # May'\n---\n\nThe pump: \"late\"\n"},
		{[]string{"add", "risk", "two", "words", "--p", "1", "--i", "1", "--source", "Story 2", "--fallback", "wait", "--check", "test -f x"}, "raid/R2.md",
			"---\nid: R2\ntemplate: se-std/item/raid\ntype: risk\nprobability: 1\nimpact: 1\nstate: open\nfrom: Story 2\nfallback: wait\ncheck: test -f x\n---\n\ntwo words\n"},
		{[]string{"add", "dependency", "A mill"}, "raid/DEP1.md", "---\nid: DEP1\ntemplate: se-std/item/raid\ntype: dependency\nstate: open\nfrom: person\n---\n\nA mill\n"},
	} {
		if a := Raid(x, c.args, "", pass); a.Kind != cli.Done || !strings.HasSuffix(a.Result, " added: "+c.p) {
			t.Fatalf("%q: %+v", c.args, a)
		}
		if b, _ := tree.Read(c.p); string(b) != c.want {
			t.Errorf("%s:\n%s\nwant\n%s", c.p, b, c.want)
		}
	}
	_ = tree.Seed("raid/R46.md", []byte("---\ntype: risk\nprobability: 1\nimpact: 1\n---\n\nold\n"))
	_ = tree.Seed("raid/README.md", []byte("# Risks\n"))
	if a := Raid(x, []string{"add", "risk", "next", "--p", "1", "--i", "1"}, "", pass); a.Result != "R47 added: raid/R47.md" {
		t.Errorf("%+v", a)
	}
	if high, err := HighRisks(tree); err != nil || len(high) != 1 || high[0] != "R1 The pump: \"late\" (P3 I5; tripwire: no mail by # May)" {
		t.Errorf("the high risks: %q %v", high, err)
	}
}

// The source of an entry is the chat that wrote it, else the person.
func TestRaidSource(t *testing.T) {
	for want, env := range map[string]map[string]string{"chat s-1": {"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "s-1"},
		"person": {"TERM": "xterm"}} {
		x, tree := world()
		x.Env = env
		if a := Raid(x, []string{"add", "issue", "y"}, "", pass); a.Kind != cli.Done {
			t.Fatalf("%+v", a)
		}
		if b, _ := tree.Read("raid/I1.md"); !strings.Contains(string(b), "\nfrom: "+want+"\n") {
			t.Errorf("%v: the source is not %s:\n%s", env, want, b)
		}
	}
}

// Words that name no entry are refused, and nothing is written.
func TestRaidRefusals(t *testing.T) {
	x, tree := world()
	no := func(string, string) (string, string) { return "the entry has no tripwire", "write it" }
	for _, c := range []struct {
		args    []string
		foreign string
		gate    Gate
		id      errid.ID
		cause   string
	}{
		{nil, "", pass, errid.CliUsage, "add and close"},
		{[]string{"list"}, "", pass, errid.CliUsage, "add and close"},
		{[]string{"add"}, "", pass, errid.LearnRaidEntry, "needs a type"},
		{[]string{"add", "rsk", "x"}, "", pass, errid.LearnRaidEntry, "rsk"},
		{[]string{"add", "issue"}, "", pass, errid.LearnRaidEntry, "no text"},
		{[]string{"add", "issue", "x", "--p"}, "", pass, errid.LearnRaidEntry, "--p needs a value"},
		{[]string{"add", "issue", "x", "--owner", "me"}, "", pass, errid.LearnRaidEntry, "unknown option --owner"},
		{[]string{"add", "risk", "x"}, "", no, errid.LearnRaidEntry, "no tripwire"},
		{[]string{"add", "issue", "x"}, "se new here", pass, errid.StateForeign, "foreign"},
		{[]string{"close", "I1"}, "", pass, errid.CliUsage, "a reason"},
		{[]string{"close", "I1", "--reason", " "}, "", pass, errid.CliUsage, "a reason"},
		{[]string{"close", "I1", "--reason", "over"}, "", pass, errid.LearnRaidUnknown, "no entry I1"},
	} {
		if a := Raid(x, c.args, c.foreign, c.gate); a.Kind != cli.Refusal || a.Note.ID != c.id || !strings.Contains(a.Note.Cause, c.cause) || a.Note.Remedy == "" {
			t.Errorf("%q: %+v; want %s with %q", c.args, a, c.id, c.cause)
		}
	}
	if names, _ := tree.List("raid"); len(names) != 0 {
		t.Errorf("there is %q", names)
	}
}

// C09 error 2: a closed entry keeps its text and says why it is closed. It is no high risk any more, and it closes once.
func TestRaidClose(t *testing.T) {
	x, tree := world()
	const old = "---\n# mine\ntype: risk\nprobability: 2\nimpact: 5   # bad\nstate: open\ntripwire: x\n---\n\nThe pump\n\n## More\n\n```\nstate: open\n```\n"
	_ = tree.Seed("raid/R3.md", []byte(old))
	if a := Raid(x, []string{"close", "R3", "--reason", "it's  in: done"}, "", pass); a.Result != "R3 closed" {
		t.Fatalf("%+v", a)
	}
	b, _ := tree.Read("raid/R3.md")
	if want := strings.Replace(old, "state: open", "state: 'closed: it''s in: done'", 1); string(b) != want {
		t.Errorf("%s\nwant\n%s", b, want)
	}
	if high, err := HighRisks(tree); err != nil || len(high) != 0 {
		t.Errorf("the high risks: %q %v", high, err)
	}
	if a := Raid(x, []string{"close", "R3", "--reason", "again"}, "", pass); a.Kind != cli.Refusal || a.Note.ID != errid.LearnRaidClosed {
		t.Errorf("%+v", a)
	}
	if a := Raid(x, []string{"close", "R4", "--reason", "x"}, "", pass); a.Kind != cli.Refusal || a.Note.ID != errid.LearnRaidUnknown || !strings.Contains(a.Note.Remedy, "R3") {
		t.Errorf("%+v", a)
	}
	_ = tree.Seed("raid/R5.md", []byte("no front matter\n"))
	if a := Raid(x, []string{"close", "R3", "--reason", "x"}, "", pass); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "raid/R5.md") {
		t.Errorf("a register that does not read: %+v", a)
	}
}

// late are files in which another session takes the number raid/I1.md just before the first write.
type late struct {
	sio.Files
	seed func()
}

func (l *late) Update(p, by string, change func([]byte) ([]byte, error)) error {
	if l.seed != nil {
		l.seed()
		l.seed = nil
	}
	return l.Files.Update(p, by, change)
}

// Two sessions that add at the same moment get two numbers, and no entry is lost.
func TestTwoSessionsAddAnEntry(t *testing.T) {
	x, tree := world()
	x.Files = &late{tree, func() { _ = tree.Seed("raid/I1.md", []byte("---\ntype: issue\n---\n\ntheirs\n")) }}
	if a := Raid(x, []string{"add", "issue", "mine"}, "", pass); a.Result != "I2 added: raid/I2.md" {
		t.Errorf("%+v", a)
	}
	one, _ := tree.Read("raid/I1.md")
	two, _ := tree.Read("raid/I2.md")
	if !strings.Contains(string(one), "theirs") || !strings.Contains(string(two), "mine") {
		t.Errorf("%s\n%s", one, two)
	}
}

// Any words of a person are an entry that reads back as it was said, and any front matter keeps what it says when the entry closes.
func TestAnyEntryKeepsItsText(t *testing.T) {
	m := wild.New(7)
	for i := range 800 {
		x, tree := world()
		m.Begin()
		said := strings.Join(strings.Fields(m.Markdown()), " ")
		if said == "" || strings.HasPrefix(said, "-") {
			continue
		}
		if a := Raid(x, []string{"add", "issue", said, "--source", said, "--check", "true"}, "", pass); a.Kind != cli.Done {
			t.Fatalf("text %d: %+v\n%s", i, a, said)
		}
		es, err := load(tree)
		if err != nil || len(es) != 1 || es[0].Text != said || es[0].Closed || es[0].Check != "true" {
			t.Fatalf("text %d: %q is read as %+v, %v", i, said, es, err)
		}
		m.Begin()
		text := m.Form("---\ntype: issue\n" + m.YAML() + "state: open\n" + m.YAML() + "---\n" + m.Markdown())
		_ = tree.Seed("raid/I1.md", []byte(text))
		if a := Raid(x, []string{"close", "I1", "--reason", said}, "", pass); a.Kind != cli.Done {
			if b, _ := tree.Read("raid/I1.md"); string(b) != text || a.Note.Remedy == "" {
				t.Fatalf("text %d: %+v\n%s", i, a, text)
			}
			continue
		}
		b, _ := tree.Read("raid/I1.md")
		if es, err := load(tree); err != nil || !es[0].Closed || es[0].State != "closed: "+said {
			t.Fatalf("text %d\n%s\nis read as %+v, %v", i, b, es, err)
		}
		if l, lost := wild.Lost(m.Said, string(b)); lost || wild.Mixed(string(b)) {
			t.Fatalf("text %d\n%s\nbecomes\n%s\nwithout %q", i, text, b, l)
		}
	}
}

// A register that does not answer is told, and no entry gets a number that another one may have.
func TestRaidWithNoAnswer(t *testing.T) {
	x, tree := world()
	broken := errors.New("the disk does not answer")
	x.Files = noList{tree, broken}
	if a := Raid(x, []string{"add", "issue", "mine"}, "", pass); a.Kind != cli.Critical || !strings.Contains(a.Note.Cause, broken.Error()) {
		t.Errorf("%+v", a)
	}
}

type noList struct {
	sio.Files
	err error
}

func (n noList) List(string) ([]string, error) { return nil, n.err }

// The words stay as they were typed, and with the table of an older SE no number is given: the table can have it.
func TestRaidAddKeepsTheWordsAndTheNumbers(t *testing.T) {
	x, tree := world()
	if a := Raid(x, []string{"add", "issue", "The pump  leaks:\n\n- at the top\n- below\n"}, "", pass); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if b, _ := tree.Read("raid/I1.md"); !strings.HasSuffix(string(b), "---\n\nThe pump  leaks:\n\n- at the top\n- below\n") {
		t.Errorf("%s", b)
	}
	_ = tree.Seed(table, []byte("---\n"+tableFormat+"\n---\n| R1 | old |\n"))
	if a := Raid(x, []string{"add", "risk", "new", "--p", "1", "--i", "1"}, "", pass); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, table) || !strings.Contains(a.Note.Remedy, "se raid add again") {
		t.Errorf("%+v", a)
	}
	if _, err := tree.Read("raid/R1.md"); err == nil {
		t.Error("the number of the table is given twice")
	}
}

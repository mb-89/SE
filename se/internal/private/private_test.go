package private

import (
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"se/internal/hub/fakehub"
	"se/internal/msg"
)

// The private data of these tests is made up: no real person, employer, machine or address.
const seededList = `# made-up private terms of the tests
Jane Roe
Kestrel Rotor Works
krw-lab-\d+
jroe@kestrel-rotor\.test
`

// seeded are the made-up private values the tests plant; none may be left after the check.
func seeded() []string {
	return []string{"Jane Roe", "Kestrel Rotor Works", "KRW-LAB-07", "jroe@kestrel-rotor.test",
		"jane.roe@mailbox.test", `C:\Users\jroe`, "/home/jroe"}
}

func seededListT(t *testing.T) *List {
	t.Helper()
	l, err := ParseList(seededList)
	if err != nil {
		t.Fatalf("ParseList: %v", err)
	}
	return l
}

// leftover names the seeded values still in text.
func leftover(text string) []string {
	var out []string
	for _, s := range seeded() {
		if strings.Contains(strings.ToLower(text), strings.ToLower(s)) {
			out = append(out, s)
		}
	}
	return out
}

// T1 (card): a seeded private item is removed from a field report, an issue text and a commit message.
func TestSeededItemIsRemoved(t *testing.T) {
	l := seededListT(t)
	texts := map[string]string{
		KindFieldReport: "# Field report WP-12\n\nJane Roe ran the rig on KRW-LAB-07 at Kestrel Rotor Works.\n" +
			"The log is in C:\\Users\\jroe\\rig\\log.txt; ask jroe@kestrel-rotor.test.\n",
		KindIssue: "The build fails on krw-lab-07: /home/jroe/se/go.mod is missing. Reported by jane.roe@mailbox.test.",
		KindCommit: "Fix the rig start for Kestrel Rotor Works\n\nJane Roe saw it.\n\n" +
			"Co-Authored-By: Claude <noreply@anthropic.com>\n",
	}
	for kind, text := range texts {
		out, hits, err := l.Check(kind, text)
		if err != nil {
			t.Errorf("%s: %v", kind, err)
			continue
		}
		if left := leftover(out); len(left) > 0 {
			t.Errorf("%s: %v left in %q", kind, left, out)
		}
		if len(hits) == 0 || !strings.Contains(out, "<") {
			t.Errorf("%s: no hit or no <label> in %q", kind, out)
		}
	}
	out, _, _ := l.Check(KindCommit, texts[KindCommit])
	if !strings.Contains(out, "noreply@anthropic.com") {
		t.Errorf("the service address of the attribution line is gone: %q", out)
	}
}

// T2 (card): a raw note is refused; nothing of it comes back.
func TestRawNoteIsRefused(t *testing.T) {
	out, hits, err := seededListT(t).Check(KindNote, "Jane Roe says the rig at Kestrel Rotor Works is slow")
	var r *msg.Refusal
	if !errors.As(err, &r) || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		t.Fatalf("Check of a note: %v; want a Q5 refusal", err)
	}
	if out != "" || hits != nil {
		t.Errorf("a refused note gives text %q and hits %v", out, hits)
	}
	if len(leftover(r.Cause+r.Expectation+r.Remedy)) > 0 {
		t.Errorf("the refusal holds the note: %+v", r)
	}
}

// T3: the public patterns hold with no private list.
func TestPublicPatterns(t *testing.T) {
	for text, label := range map[string]string{
		`see C:\Users\jroe\x.txt`:              "user-profile-path",
		"see c:/users/jroe/x.txt":              "user-profile-path",
		"see /home/jroe/x and /Users/jroe/y":   "user-profile-path",
		"mail jane.roe@mailbox.test today":     "email-address",
		"clone from rotor.ghe.com/team/rig":    "enterprise-github-host",
		`open \\krwlab07\share\x`:              "unc-machine-name",
		"push to https://code.rotor.ghe.com/x": "enterprise-github-host",
	} {
		out, hits, err := Public().Check(KindIssue, text)
		if err != nil || len(hits) == 0 || hits[0].Label != label || !strings.Contains(out, "<"+label+">") {
			t.Errorf("%q: %q %+v %v; want label %s", text, out, hits, err, label)
		}
	}
}

// T4: generic names, placeholders and service addresses stay.
func TestGenericNamesStay(t *testing.T) {
	for _, text := range []string{
		"cd /home/user/SE", `C:\Users\Public\x`, `C:\Users\<name>\x`, "/home/$USER/x", "<name>@example.com",
		"a@example.org", "noreply@anthropic.com", "noreply@github.com", "git@github.com:mb-89/SE.git",
		"12345+someone@users.noreply.github.com", `\\localhost\c$`, "plain text",
		"see https://example.org/home/jroe/page",
	} {
		out, hits, err := Public().Check(KindIssue, text)
		if err != nil || len(hits) != 0 || out != text {
			t.Errorf("%q: %q %+v %v; want it unchanged", text, out, hits, err)
		}
	}
}

// T5: hits and refusals hold no matched text.
func TestHitsHoldNoText(t *testing.T) {
	l := seededListT(t)
	_, hits, _ := l.Check(KindIssue, "line one\nJane Roe at KRW-LAB-07")
	if len(hits) != 2 {
		t.Fatalf("hits: %+v; want 2", hits)
	}
	if hits[0].Line != 2 || hits[0].Column != 1 || hits[0].Label != LabelPrivate {
		t.Errorf("the first hit: %+v; want line 2, column 1, %s", hits[0], LabelPrivate)
	}
	b, _ := json.Marshal(hits)
	if len(leftover(string(b))) > 0 {
		t.Errorf("the hits hold the text: %s", b)
	}
}

// T6: the form of the private list.
func TestListForm(t *testing.T) {
	l, err := ParseList("# comment\n\n  \noff:email-address  # the team's addresses are public\nKestrel\n")
	if err != nil {
		t.Fatalf("ParseList: %v", err)
	}
	out, _, _ := l.Check(KindIssue, "mail jane.roe@mailbox.test at kestrel")
	if !strings.Contains(out, "jane.roe@mailbox.test") || strings.Contains(strings.ToLower(out), "kestrel") {
		t.Errorf("off and a term: %q", out)
	}
	_, err = ParseList("Jane\n(unclosed\n")
	var r *msg.Refusal
	if !errors.As(err, &r) || !strings.Contains(r.Cause, "line 2") {
		t.Errorf("a bad regex: %v; want a refusal naming line 2", err)
	}
	if _, err := ParseList("off:no-such-label\n"); err == nil {
		t.Error("off of an unknown label is taken")
	}
}

// T7: an unknown kind is refused.
func TestUnknownKind(t *testing.T) {
	var r *msg.Refusal
	if _, _, err := Public().Check("chat", "x"); !errors.As(err, &r) {
		t.Errorf("Check of kind chat: %v; want a refusal", err)
	}
}

// The list loads from the path of the setting; a missing file gives the public list alone.
func TestLoad(t *testing.T) {
	read := func(p string) ([]byte, error) {
		if p == "/h/jdoe/.se/private.local" {
			return []byte(seededList), nil
		}
		return nil, fs.ErrNotExist
	}
	l, err := Load(Config{List: DefaultList}, "/h/jdoe", read)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if out, _, _ := l.Check(KindIssue, "Jane Roe"); out != "<"+LabelPrivate+">" {
		t.Errorf("the loaded list: %q", out)
	}
	l, err = Load(Config{List: "/elsewhere"}, "/h/jdoe", read)
	if err != nil || l.Terms() != 0 {
		t.Errorf("a missing list: %v, %d terms; want the public list alone", err, l.Terms())
	}
}

// T8: Put sends the field report with the seeded values removed from body and fields.
func TestDoorPutScrubs(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "items/put", Reply: fieldReportReply()})
	d := Door{Port: h.Port(), List: seededListT(t), Actor: "worker", Session: "w-12"}
	_, err := d.Put("docs/findings/field-report-WP-12.md", "finding",
		map[string]any{"package": "WP-12", "by": "Jane Roe", "where": []any{"KRW-LAB-07"}},
		"Jane Roe ran it at Kestrel Rotor Works")
	if err != nil {
		t.Fatalf("Put: %v", err)
	}
	made := h.Made()
	if len(made) != 1 {
		t.Fatalf("calls: %+v", made)
	}
	if left := leftover(string(made[0].Ask)); len(left) > 0 {
		t.Errorf("the ask sent %v: %s", left, made[0].Ask)
	}
	h.Done()
}

// T9: Put refuses a raw note and sends nothing.
func TestDoorPutRefusesANote(t *testing.T) {
	h := fakehub.New(t, instance)
	d := Door{Port: h.Port(), List: seededListT(t), Actor: "agent", Session: "s-41"}
	_, err := d.Put("docs/findings/n-1.md", "note", map[string]any{}, "Jane Roe said so")
	var r *msg.Refusal
	if !errors.As(err, &r) {
		t.Errorf("Put of a note: %v; want a refusal", err)
	}
	if len(h.Made()) != 0 {
		t.Errorf("a note was sent: %+v", h.Made())
	}
	h.Done()
}

// T10: Run sends the ask unchanged and removes a profile path from the output.
func TestDoorRunScrubsTheOutput(t *testing.T) {
	h := fakehub.New(t, instance)
	h.Script(fakehub.Call{Name: "programs/run", Ask: json.RawMessage(`{"args": {"program": "vale", "args": ["docs/plan.md"]}}`),
		Reply: json.RawMessage(`{"answer": {"type": "answer", "v": 1, "text": "/home/jroe/p/docs/plan.md:3:1 warning", "needs_person": false, "lines": ["C:\\Users\\jroe\\p"]}}`)})
	d := Door{Port: h.Port(), List: seededListT(t), Actor: "agent", Session: "s-41"}
	a, err := d.Run("vale", []string{"docs/plan.md"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if left := leftover(a.Text + strings.Join(a.Lines, "\n")); len(left) > 0 {
		t.Errorf("the answer keeps %v: %+v", left, a)
	}
	h.Done()
}

// fieldReportReply is the answer of example "a field report without an issue".
func fieldReportReply() json.RawMessage {
	return json.RawMessage(`{"answer": {"type": "item", "v": 1, "path": "docs/findings/field-report-WP-12.md",
		"template": "finding/1", "hash": "a1", "fields": {"package": "WP-12"}, "body": "the rig needs a second sensor"}}`)
}

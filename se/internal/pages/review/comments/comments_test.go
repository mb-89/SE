package comments

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sio "se/internal/io"
)

// fixture reads one of PG3.1's fixtures: obs's returned form, one author each.
func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

type set struct {
	Version   int               `json:"version"`
	Principal string            `json:"principal,omitempty"`
	Files     []string          `json:"files"`
	Names     []string          `json:"names,omitempty"`
	Comments  []json.RawMessage `json:"comments"`
	Decisions []json.RawMessage `json:"decisions"`
	States    []json.RawMessage `json:"states,omitempty"`
}

func decode(t *testing.T, b []byte) set {
	t.Helper()
	var s set
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func encode(t *testing.T, s set) []byte {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// island joins the fixtures into one island under the reader's name, as obs-html saves it.
func island(t *testing.T, reader string, names ...string) []byte {
	t.Helper()
	out := set{Version: 1, Files: []string{}, Names: []string{reader}, Comments: []json.RawMessage{}, Decisions: []json.RawMessage{}}
	for _, n := range names {
		s := decode(t, fixture(t, n))
		out.Comments = append(out.Comments, s.Comments...)
		out.Decisions = append(out.Decisions, s.Decisions...)
		out.States = append(out.States, s.States...)
	}
	return encode(t, out)
}

// escape writes JSON as obs-html's escapeJson does inside the island.
func escape(b []byte) string {
	return strings.NewReplacer("&", `&`, "<", `<`, ">", `>`).Replace(string(b))
}

// page is a small saved copy with the island text and a script whose code holds the island's tag.
func page(islandText string) []byte {
	return []byte(`<!doctype html><html><head><meta name="se-snapshot" content="page=queue"></head><body>
<script>const tag = '<script id="obs-comments" type="application/json" data-comment-island>';</script>
<p>Queue</p>
<script id="obs-comments" type="application/json" data-comment-island="">` + islandText + `</script>
</body></html>`)
}

func refused(t *testing.T, what string, err error, want ...string) {
	t.Helper()
	var r *sio.Refused
	if !errors.As(err, &r) {
		t.Errorf("%s: %v; want a refusal", what, err)
		return
	}
	for _, w := range append([]string{"expected", "remedy:"}, want...) {
		if !strings.Contains(r.Msg, w) {
			t.Errorf("%s: the refusal %q lacks %q", what, r.Msg, w)
		}
	}
}

// C-2: PG3.1's fixtures pass as Returned, as Overlay with their principal, and joined as an Island.
func TestFormsAcceptObsFixtures(t *testing.T) {
	for name, principal := range map[string]string{"ana-all.json": "ana-lima", "ana-one.json": "ana-lima", "ben-one.json": "ben-okafor"} {
		b := fixture(t, name)
		if err := chk(t).Check(FormReturned, b); err != nil {
			t.Errorf("%s as Returned: %v", name, err)
		}
		s := decode(t, b)
		s.Principal, s.Files = principal, nil
		o, _ := json.Marshal(struct {
			Version   int               `json:"version"`
			Principal string            `json:"principal"`
			Names     []string          `json:"names"`
			Comments  []json.RawMessage `json:"comments"`
			Decisions []json.RawMessage `json:"decisions"`
			States    []json.RawMessage `json:"states,omitempty"`
		}{1, s.Principal, s.Names, s.Comments, s.Decisions, s.States})
		if err := chk(t).Check(FormOverlay, o); err != nil {
			t.Errorf("%s as Overlay: %v", name, err)
		}
	}
	if err := chk(t).Check(FormIsland, island(t, "Ben Okafor", "ana-all.json", "ben-one.json")); err != nil {
		t.Errorf("the joined island: %v", err)
	}
}

// C-3: a set that obs or SE's rules refuse is refused, with what failed, the expectation and the remedy.
func TestBadSetsRefused(t *testing.T) {
	one := string(fixture(t, "ana-one.json"))
	all := string(fixture(t, "ana-all.json"))
	for name, c := range map[string]struct {
		form  Form
		model string
		want  string
	}{
		"no JSON":                     {FormReturned, "not json", "the comments are not JSON; expected"},
		"wrong version":               {FormReturned, strings.Replace(one, `"version": 1`, `"version": 2`, 1), "version"},
		"no names":                    {FormReturned, strings.Replace(one, `"names": ["Ana Lima"],`, ``, 1), "names"},
		"author not in names":         {FormReturned, strings.Replace(one, `"author": "Ana Lima"`, `"author": "Ben Okafor"`, 1), "comments[0] is by an author not in names"},
		"reviewer not in names":       {FormReturned, strings.Replace(all, `"reviewer": "Ana Lima"`, `"reviewer": "Ben Okafor"`, 1), "decisions[0] is by an author not in names"},
		"state's author not in names": {FormReturned, strings.Replace(all, `"id": "s-ana-1", "author": "Ana Lima"`, `"id": "s-ana-1", "author": "Ben Okafor"`, 1), "states[0] is by an author not in names"},
		"unknown field":               {FormReturned, strings.Replace(one, `"state": "open"`, `"state": "open", "colour": "red"`, 1), "comments[0].colour: field not allowed; expected"},
		"bad state":                   {FormReturned, strings.Replace(one, `"state": "open"`, `"state": "done"`, 1), "comments[0].state: has a value that obs does not allow; expected one reader's comments in obs's returned form"},
		"bad time":                    {FormReturned, strings.Replace(one, `2026-12-14T09:00:00Z`, `yesterday`, 1), "created"},
		"reply with target":           {FormReturned, strings.Replace(all, `"inReplyTo": "c-ana-2"`, `"inReplyTo": "c-ana-2", "target": {"chapter": "queue"}`, 1), "comments[2]: does not have obs's shape: "},
		"reply to no comment":         {FormReturned, strings.Replace(all, `"inReplyTo": "c-ana-2"`, `"inReplyTo": "c-none"`, 1), "the reply c-ana-3 answers no comment of the set"},
		"state of no comment":         {FormReturned, strings.Replace(all, `"target": "c-ana-1"`, `"target": "c-none"`, 1), "the state s-ana-1 names no comment of the set"},
		"id twice":                    {FormReturned, strings.Replace(all, `"id": "c-ana-2"`, `"id": "c-ana-1"`, 1), "the id c-ana-1 is used twice"},
		"second decision": {FormReturned, strings.Replace(all, `"state": "accepted"}`,
			`"state": "accepted"}, {"id": "d-ana-2", "reviewer": "Ana Lima", "created": "2026-12-14T09:07:00Z", "target": {"quote": "paged", "chapter": "pg3-1"}, "state": "rejected"}`, 1),
			"Ana Lima decides one target twice"},
		"island not v1": {FormIsland, strings.Replace(one, `"version": 1`, `"version": 3`, 1), "expected obs-html's comment island"},
	} {
		refused(t, name, chk(t).Check(c.form, []byte(c.model)), c.want)
	}
}

// C-4: a loop of replies is refused; a chain of three that reaches a root passes.
func TestReplyLoopRefused(t *testing.T) {
	all := string(fixture(t, "ana-all.json"))
	chain := strings.Replace(all, `"decisions": [`, `"decisions": [`, 1)
	chain = strings.Replace(chain, `"inReplyTo": "c-ana-2"},`, `"inReplyTo": "c-ana-2"},
  {"id": "c-ana-6", "author": "Ana Lima", "created": "2026-12-14T09:07:00Z", "state": "open",
   "body": {"mediaType": "text/plain", "text": "Third."}, "inReplyTo": "c-ana-3"},`, 1)
	if err := chk(t).Check(FormReturned, []byte(chain)); err != nil {
		t.Errorf("a chain of three: %v", err)
	}
	loop := strings.Replace(chain, `"text": "Is this **really** open?"},
   "target": {"chapter": "pg3-1"}}`, `"text": "Is this **really** open?"},
   "inReplyTo": "c-ana-6"}`, 1)
	if loop == chain {
		t.Fatal("the loop was not made")
	}
	refused(t, "a loop", chk(t).Check(FormReturned, []byte(loop)), "reaches no root")
}

// CheckSets: the sets of several authors together; an id in two sets, or a reply across sets to no comment.
func TestCheckSetsAcrossAuthors(t *testing.T) {
	ana, ben := fixture(t, "ana-all.json"), fixture(t, "ben-one.json")
	if err := chk(t).CheckSets([][]byte{ana, ben}); err != nil {
		t.Errorf("two authors: %v", err)
	}
	steal := []byte(strings.ReplaceAll(string(ben), "c-ben-1", "c-ana-1"))
	refused(t, "an id in two sets", chk(t).CheckSets([][]byte{ana, steal}), "the id c-ana-1 is used twice")
	reply := []byte(strings.Replace(string(ben), `"target": {"chapter": "queue"}`, `"inReplyTo": "c-ana-1"`, 1))
	if err := chk(t).CheckSets([][]byte{ana, reply}); err != nil {
		t.Errorf("a reply to another author's comment: %v", err)
	}
	refused(t, "a reply to no comment", chk(t).CheckSets([][]byte{reply}), "answers no comment")
	state := []byte(strings.Replace(string(ana), `"target": "c-ana-1"`, `"target": "c-none"`, 1))
	refused(t, "a state of no comment", chk(t).CheckSets([][]byte{ben, state}), "the state s-ana-1 names no comment")
}

// C-5: a saved page gives its island's comments, with author, text and target.
func TestReadSavedCopy(t *testing.T) {
	is, err := chk(t).Read(page(escape(island(t, "Ben Okafor", "ana-all.json", "ben-one.json"))))
	if err != nil {
		t.Fatal(err)
	}
	if len(is.Comments) != 6 || len(is.Decisions) != 1 || len(is.States) != 1 || strings.Join(is.Names, ",") != "Ben Okafor" {
		t.Fatalf("read %d comments, %d decisions, %d states, names %q; want 6, 1, 1, Ben Okafor",
			len(is.Comments), len(is.Decisions), len(is.States), is.Names)
	}
	c := is.Comments[0]
	if c.ID != "c-ana-1" || c.Author != "Ana Lima" || c.Text != "The Bless button does nothing." ||
		c.MediaType != "text/plain" || c.State != "open" || string(c.Target) != `{"chapter":"queue","quote":"Bless"}` {
		t.Errorf("the first comment is %+v", c)
	}
	if r := is.Comments[2]; r.InReplyTo != "c-ana-2" || r.Target != nil {
		t.Errorf("the reply is %+v", r)
	}
}

// C-6: no island, two islands, or a bad island is refused; the island's tag inside a script's code is not taken.
func TestReadNeedsOneIsland(t *testing.T) {
	good := escape(island(t, "Ana Lima", "ana-one.json"))
	if _, err := chk(t).Read(page(good)); err != nil {
		t.Errorf("one island and its tag in code: %v", err)
	}
	refused(t, "no island", errOf(chk(t).Read([]byte("<html><body><p>x</p></body></html>"))), "0 comment islands")
	two := strings.Replace(string(page(good)), "</body>", `<script id="obs-comments" type="application/json" data-comment-island>`+good+`</script></body>`, 1)
	refused(t, "two islands", errOf(chk(t).Read([]byte(two))), "2 comment islands")
	bad := strings.Replace(good, `"state":"open"`, `"state":"done"`, 1)
	refused(t, "a bad island", errOf(chk(t).Read(page(bad))), "state")
}

// chk builds a checker, as a caller does with New.
func chk(t *testing.T) *Checker {
	t.Helper()
	c, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func errOf(_ Island, err error) error { return err }

// C-7: a comment "</script> stays text", escaped as obs-html writes it, reads back unchanged.
func TestEscapedTextReadsBack(t *testing.T) {
	s := decode(t, fixture(t, "ana-one.json"))
	text := `</script> stays text & <b>so</b> does this`
	s.Comments[0] = json.RawMessage(strings.Replace(string(s.Comments[0]), "The Bless button does nothing.", strings.NewReplacer(`"`, `\"`).Replace(text), 1))
	is, err := chk(t).Read(page(escape(encode(t, s))))
	if err != nil {
		t.Fatal(err)
	}
	if got := is.Comments[0].Text; got != text {
		t.Errorf("the text reads back as %q; want %q", got, text)
	}
}

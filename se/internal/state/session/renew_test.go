package session

import (
	"bytes"
	"errors"
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/cli"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/sedoc"
	docpart "se/internal/sedoc/part"
	"se/std"
)

// docs is a hub on which only the documents' part answers; err is what it answers in its place.
type docs struct {
	sio.Hub
	sio.HubPort
	s   *docpart.Service
	err error
}

func (d *docs) Port(string) (sio.HubPort, error) { return d, nil }

func (d *docs) Call(name string, ask msg.Message) ([]msg.Message, error) {
	if d.err != nil || name != sedoc.MoveName {
		return nil, errors.Join(d.err, errors.New("no answer to "+name))
	}
	a, err := d.s.Move(ask.(*msg.Request))
	return []msg.Message{a}, err
}

// next is a version of the template pugh that SE does not have yet.
const next = "99.0.0"

var pughVersion = regexp.MustCompile(`version: "([0-9.]+)"`)

// pughNow gives the version of the template pugh that SE has.
func pughNow(t *testing.T) string {
	t.Helper()
	b, err := fs.ReadFile(std.FS, "pugh/content.cue")
	if err != nil {
		t.Fatal(err)
	}
	return string(pughVersion.FindSubmatch(b)[1])
}

// pughs is se-std with the version of the template pugh, whose weight of a criterion has the form weight.
func pughs(t *testing.T, version, weight string) fs.FS {
	t.Helper()
	out := fstest.MapFS{}
	if err := fs.WalkDir(std.FS, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, err := fs.ReadFile(std.FS, p)
			out[p] = &fstest.MapFile{Data: b}
			return err
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	c := out["pugh/content.cue"]
	c.Data = bytes.Replace(pughVersion.ReplaceAll(c.Data, []byte(`version: "`+version+`"`)), []byte("weight!: int & >=1 & <=5"), []byte(weight), 1)
	return out
}

const (
	doc  = "docs/transport.md"
	wide = "weight!: int & >=1 & <=9"
	more = "weight!: int & >=1 & <=5\n\t\tsource!: string"
	word = `weight!: "low" | "high"`
)

// older is a project of SE 7.1.0 with a document, a setting at its old place, and a section of another tool. SE here has the
// template pugh of the version next, whose weight has the form.
func older(t *testing.T, weight string) (sio.IO, *files.Fake, *docs) {
	t.Helper()
	x, tree, g := project(t, "work")
	tree.Rules.Owners = docpart.Owners(tree.Rules.Owners)
	was := &docpart.Service{Service: sedoc.Service{Files: tree, Std: std.FS}, Clock: x.Clock}
	b, err := fs.ReadFile(std.FS, "pugh/examples/valid/transport.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := was.Create(&msg.Request{Kind: sedoc.CreateName, Actor: "agent", Args: map[string]any{"template": "pugh", "path": doc, "state": "complete", "instance": string(b)}}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("se.yaml", []byte("project:\n    name: demo # ours\n    se: 7.1.0 # by hand\n\n# quiet, please\ntests.quiet: 9\nrunme:\n    need:   git   go\n"))
	_ = tree.Seed("README.md", []byte("# Demo\n"))
	if _, err := g.CommitAll("all", false); err != nil {
		t.Fatal(err)
	}
	h := &docs{s: &docpart.Service{Service: sedoc.Service{Files: tree, Std: pughs(t, next, weight)}, Clock: x.Clock}}
	x.Hub, x.Dir, x.Programs = h, "/w/demo", programs.NewFake()
	return x, tree, h
}

// person is the terminal of a person, who is asked nothing here.
func person() cli.Term { return cli.Term{In: strings.NewReader(""), Out: &bytes.Buffer{}} }

func textOf(t *testing.T, tree *files.Fake, p string) string {
	t.Helper()
	b, err := tree.Read(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func sameFiles(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for p := range a {
		if !bytes.Equal(a[p], b[p]) {
			return false
		}
	}
	return true
}

// F4.d: a new project names the SE that made it, also in a repository that becomes one.
func TestANewProjectNamesItsSE(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: Owner, "se.yaml": "settings", ".gitignore": Owner}})
	x := sio.IO{Files: tree, VCS: vcs.NewFake(tree), Env: map[string]string{}}
	if a := New(x, cli.Term{}, false, []string{"p"}); a.Kind != cli.Done {
		t.Fatalf("%+v", a)
	}
	if got := textOf(t, tree, "se.yaml"); got != "project:\n  name: p\n  se: "+releases.This()+"\n" || On(x) != releases.This() || Behind(x) != "" {
		t.Errorf("se.yaml %q", got)
	}
}

// Q6: one question for all that changes. No, or no person to ask, leaves every byte. Yes brings the document and the setting to
// this SE; the lines and the comments of the rest of se.yaml stay.
func TestUpToDateAsksOnce(t *testing.T) {
	x, tree, _ := older(t, wide)
	before := tree.Snapshot()
	var out bytes.Buffer
	a := New(x, cli.Term{In: strings.NewReader("n\n"), Out: &out}, false, nil)
	for _, want := range []string{doc + ": se-std/pugh@" + pughNow(t) + " is se-std/pugh@" + next + " now\n", "tests.quiet is components.se.config.sentinel: tests.quiet now, with the value 9\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the question lacks %q: %q", want, out.String())
		}
	}
	if a.Kind != cli.Done || strings.Count(out.String(), "[y/N]") != 1 || !sameFiles(before, tree.Snapshot()) {
		t.Errorf("a no: %+v, %q", a, out.String())
	}
	a = New(x, cli.Term{Out: &out}, false, nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, doc+": ") || strings.Contains(a.Result, "tests.quiet") || !strings.HasSuffix(a.Result, "run se new --yes after they agreed") || !sameFiles(before, tree.Snapshot()) {
		t.Errorf("in a session: %+v", a)
	}
	a = New(x, cli.Term{In: strings.NewReader("y\n"), Out: &out}, false, nil)
	if a.Kind != cli.Done || len(a.Warnings) > 0 || !strings.Contains(a.Result, "wrote ") || !strings.Contains(a.Result, "the project is on SE "+releases.This()+" now; it was on 7.1.0") {
		t.Errorf("a yes: %+v", a)
	}
	yaml := textOf(t, tree, "se.yaml")
	for _, want := range []string{"name: demo # ours", "se: " + releases.This() + " # by hand", "# quiet, please", "tests.quiet: 9", "need:   git   go"} {
		if !strings.Contains(yaml, want) {
			t.Errorf("se.yaml lacks %q:\n%s", want, yaml)
		}
	}
	if !strings.Contains(textOf(t, tree, doc), "pugh@"+next) || !strings.Contains(textOf(t, tree, sedoc.HistoryPath(doc)), "pugh@"+pughNow(t)) || Behind(x) != "" {
		t.Errorf("the document:\n%s", textOf(t, tree, doc))
	}
	for _, p := range []string{"se.yaml", doc, sedoc.HistoryPath(doc)} {
		if !strings.Contains(strings.SplitN(a.Result, "\n", 2)[0], p) {
			t.Errorf("the answer does not name %s to commit: %s", p, a.Result)
		}
	}
	if a = New(x, cli.Term{}, false, nil); a.Result != "SE project: nothing is missing" {
		t.Errorf("the second time: %+v", a)
	}
}

// F64.a: an agent brings the documents after the yes that it was given, and no setting: only the person renews them. The project stays on
// its version until then. A terminal that a session gave the call is none of the person.
func TestAnAgentRenewsNoSetting(t *testing.T) {
	session := map[string]string{"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "c1"}
	for what, c := range map[string]struct {
		env  map[string]string
		term cli.Term
	}{"no terminal": {nil, cli.Term{}}, "a terminal of a session": {session, cli.Term{In: strings.NewReader("y\n"), Out: &bytes.Buffer{}}}} {
		x, tree, _ := older(t, wide)
		if c.env != nil {
			x.Env = c.env
		}
		a := New(x, c.term, true, nil)
		if a.Kind != cli.Done || !strings.Contains(textOf(t, tree, doc), "pugh@"+next) || On(x) != "7.1.0" || !strings.Contains(textOf(t, tree, "se.yaml"), "\ntests.quiet: 9\n") {
			t.Errorf("%s: %+v, on %s\n%s", what, a, On(x), textOf(t, tree, "se.yaml"))
		}
		if len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "tests.quiet is components.se.config.sentinel") || !strings.Contains(a.Warnings[0].Remedy, "/se:cfg renew") {
			t.Errorf("%s: %+v", what, a.Warnings)
		}
	}
}

// Q6: a project of a newer SE is not taken back: nothing in its documents and its settings changes, and the answer names the upgrade.
func TestAProjectOfANewerSEStays(t *testing.T) {
	x, tree, _ := older(t, wide)
	_ = tree.Seed("se.yaml", []byte(strings.Replace(textOf(t, tree, "se.yaml"), "7.1.0", "99.0.1", 1)))
	_ = New(x, cli.Term{}, false, nil) // .gitignore
	before := tree.Snapshot()
	a := New(x, cli.Term{In: strings.NewReader("y\n"), Out: &bytes.Buffer{}}, true, nil)
	if a.Kind != cli.Done || !sameFiles(before, tree.Snapshot()) || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "this project is on SE 99.0.1") || a.Warnings[0].Remedy != "RUNME setup upgrade" {
		t.Errorf("%+v", a)
	}
}

// F4.d: with no document and no setting to change there is no question, and only the line of the version changes.
func TestNoChangeNoQuestion(t *testing.T) {
	for was, want := range map[string]string{
		"project:\n  name: demo\n\n# theirs\nrunme:\n    need:   git   go\n":         "project:\n  se: " + releases.This() + "\n  name: demo\n\n# theirs\nrunme:\n    need:   git   go\n",
		"runme:\n  se: x\nproject: # us\r\n  name: demo\r\n  se: \"7.0.1\" # hm\r\n": "runme:\n  se: x\nproject: # us\r\n  name: demo\r\n  se: " + releases.This() + " # hm\r\n",
		"project: {}\n":           "project:\n  se: " + releases.This() + "\n",
		"project: {name: demo}\n": "project: {name: demo, se: " + releases.This() + "}\n",
		"project:\n":              "project:\n  se: " + releases.This() + "\n",
	} {
		x, tree, _ := project(t, "work")
		x.Dir = "/w/demo"
		_ = New(x, cli.Term{}, false, nil) // .gitignore
		_ = tree.Seed("se.yaml", []byte(was))
		var out bytes.Buffer
		a := New(x, cli.Term{In: strings.NewReader(""), Out: &out}, false, nil)
		if a.Kind != cli.Done || out.Len() > 0 || !strings.HasPrefix(a.Result, "SE project: wrote se.yaml; commit it") {
			t.Errorf("%q: %+v %q", was, a, out.String())
		}
		if got := textOf(t, tree, "se.yaml"); got != want && On(x) != releases.This() || strings.Contains(was, "runme") && got != want {
			t.Errorf("%q becomes %q; want %q", was, got, want)
		}
	}
}

// Q6: a question that nobody answered makes a draft, and the answer names it. An answer that is not allowed any more leaves the
// document, and the project stays on its version, so the next session tells it again.
func TestADocumentThatDoesNotFit(t *testing.T) {
	x, tree, _ := older(t, more)
	a := New(x, person(), true, nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, "it becomes a draft, for criteria.0.source is missing") || On(x) != releases.This() || !strings.Contains(textOf(t, tree, doc), "state: draft") {
		t.Errorf("a new question: %+v", a)
	}
	x, tree, _ = older(t, word)
	was := textOf(t, tree, doc)
	a = New(x, person(), true, nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, "it stays as it is, for criteria.0.weight is ") || len(a.Warnings) != 1 || On(x) != "7.1.0" || textOf(t, tree, doc) != was {
		t.Errorf("an answer that does not fit: %+v, on %s", a, On(x))
	}
}

// Q6: a document that is not written leaves the version of before, and so does a part that does not answer.
func TestAnErrorLeavesTheVersion(t *testing.T) {
	x, tree, h := older(t, wide)
	delete(tree.Rules.Owners, files.Root) // the part may write no document
	if a := New(x, person(), true, nil); a.Kind != cli.Critical || On(x) != "7.1.0" || !strings.HasPrefix(a.Note.Remedy, "se new again") {
		t.Errorf("a write that fails: %+v, on %s", a, On(x))
	}
	x, _, h = older(t, wide)
	h.err = errors.New("the hub is down")
	if a := New(x, person(), true, nil); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "the hub is down") || On(x) != "7.1.0" {
		t.Errorf("no answer: %+v, on %s", a, On(x))
	}
}

// F4.d, Q6: the first session after another SE says so and names the way; a session on the same SE says nothing.
func TestASessionSaysThatTheProjectIsBehind(t *testing.T) {
	x, tree, _ := project(t, "work")
	for on, want := range map[string][]string{
		releases.This(): nil,
		"":              {"names no version of SE yet; SE here is " + releases.This(), "run se new"},
		"7.1.0":         {"this project is on SE 7.1.0, SE here is " + releases.This(), "run se new"},
		"99.0.1":        {"this project is on SE 99.0.1, SE here is " + releases.This(), "RUNME setup upgrade"},
	} {
		line := ""
		if on != "" {
			line = "  se: " + on + "\n"
		}
		_ = tree.Seed("se.yaml", []byte("project:\n  name: demo\n"+line))
		a := Start(x, schema, startEvent("startup"), install.Verify, install.TestedOn())
		if a.Kind != cli.Done || want == nil && a.Result != "" {
			t.Errorf("on %q: %+v", on, a)
		}
		for _, w := range want {
			if !strings.Contains(a.Result, w) {
				t.Errorf("on %q: %q lacks %q", on, a.Result, w)
			}
		}
	}
}

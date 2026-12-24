package state

import (
	"bytes"
	"errors"
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/sedoc"
	"se/internal/settings"
	"se/internal/testkit/hubkit"
	"se/std"
)

// docs is a hub on which only the documents' part answers; err is what it answers in its place.
type docs struct {
	sio.Hub
	sio.HubPort
	s   *sedoc.Service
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

// older is a project of SE 7.1.0 with a document, a setting, and a section of another tool. SE here has the
// template pugh of the version next, whose weight has the form.
func older(t *testing.T, weight string) (sio.IO, *files.Fake, *docs) {
	t.Helper()
	x, tree, g := project(t, "work")
	tree.Rules.Owners = sedoc.Owners(tree.Rules.Owners)
	was := &sedoc.Service{Files: tree, Clock: x.Clock, Std: std.FS}
	b, err := fs.ReadFile(std.FS, "pugh/examples/valid/transport.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := was.Create(&msg.Request{Kind: sedoc.CreateName, Actor: "agent", Args: map[string]any{"template": "pugh", "path": doc, "state": "complete", "instance": string(b)}}); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("se.yaml", []byte("project:\n    name: demo # ours\n    se: 7.1.0 # by hand\n\n# quiet, please\ncomponents: {se: {config: {checks: {tests.quiet: 9}}}}\nrunme:\n    need:   git   go\n"))
	_ = tree.Seed("README.md", []byte("# Demo\n"))
	if _, err := g.CommitAll("all", false); err != nil {
		t.Fatal(err)
	}
	h := &docs{s: &sedoc.Service{Files: tree, Clock: x.Clock, Std: pughs(t, next, weight)}}
	x.Hub, x.Dir = h, "/w/demo"
	return x, tree, h
}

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
	tree := files.NewFake(files.Rules{Owners: files.Owners{files.Root: owner, "se.yaml": "settings", ".gitignore": owner}})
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
	for _, want := range []string{doc + ": se-std/pugh@" + pughNow(t) + " is se-std/pugh@" + next + " now\n"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("the question lacks %q: %q", want, out.String())
		}
	}
	if a.Kind != cli.Done || strings.Count(out.String(), "[y/N]") != 1 || !sameFiles(before, tree.Snapshot()) {
		t.Errorf("a no: %+v, %q", a, out.String())
	}
	a = New(x, cli.Term{Out: &out}, false, nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, doc+": ") || !strings.HasSuffix(a.Result, "run se new --yes after they agreed") || !sameFiles(before, tree.Snapshot()) {
		t.Errorf("in a session: %+v", a)
	}
	a = New(x, cli.Term{Out: &out}, true, nil)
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

// F4.d: the update leaves a setting of an older SE as the person wrote it, and a warning names each key that no longer counts. So a
// rule that the project made stricter does not fall back in silence.
func TestTheUpdateNamesAKeyThatNoLongerCounts(t *testing.T) {
	x, tree, _ := older(t, wide)
	const old = "project:\n    name: demo\n    se: 7.1.0\nguard.git.dev-branch: block\nrule.chk-009.level: block\n"
	_ = tree.Seed("se.yaml", []byte(old))
	if a := New(x, cli.Term{}, true, nil); a.Kind != cli.Done || On(x) != releases.This() || !strings.Contains(textOf(t, tree, "se.yaml"), "guard.git.dev-branch: block") {
		t.Fatalf("%+v\n%s", a, textOf(t, tree, "se.yaml"))
	}
	h := hubkit.New(t, settings.ModuleName)
	if err := (&settings.Service{Port: h.Port(), Files: tree}).Follow(); err != nil {
		t.Fatal(err)
	}
	fs := h.Read(settings.FindingsName).Messages
	if len(fs) != 1 {
		t.Fatalf("%d findings; want one, on the old key", len(fs))
	}
	if f := fs[0].(*msg.Finding); f.Severity != "warning" || !strings.Contains(f.Cause, "se.yaml sets guard.git.dev-branch, which no element registers") {
		t.Errorf("%+v; want a warning that names the old key", f)
	}
}

// F4.d: with no document and no setting to change there is no question, and only the line of the version changes.
func TestNoChangeNoQuestion(t *testing.T) {
	for was, want := range map[string]string{
		"project:\n  name: demo\n\n# theirs\nrunme:\n    need:   git   go\n":         "project:\n  se: " + releases.This() + "\n  name: demo\n\n# theirs\nrunme:\n    need:   git   go\n",
		"runme:\n  se: x\nproject: # us\r\n  name: demo\r\n  se: \"7.9.1\" # hm\r\n": "runme:\n  se: x\nproject: # us\r\n  name: demo\r\n  se: " + releases.This() + " # hm\r\n",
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
	a := New(x, cli.Term{}, true, nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, "it becomes a draft, for criteria.0.source is missing") || On(x) != releases.This() || !strings.Contains(textOf(t, tree, doc), "state: draft") {
		t.Errorf("a new question: %+v", a)
	}
	x, tree, _ = older(t, word)
	was := textOf(t, tree, doc)
	a = New(x, cli.Term{}, true, nil)
	if a.Kind != cli.Done || !strings.Contains(a.Result, "it stays as it is, for criteria.0.weight is ") || len(a.Warnings) != 1 || On(x) != "7.1.0" || textOf(t, tree, doc) != was {
		t.Errorf("an answer that does not fit: %+v, on %s", a, On(x))
	}
}

// Q6: a document that is not written leaves the version of before, and so does a part that does not answer.
func TestAnErrorLeavesTheVersion(t *testing.T) {
	x, tree, h := older(t, wide)
	delete(tree.Rules.Owners, files.Root) // the part may write no document
	if a := New(x, cli.Term{}, true, nil); a.Kind != cli.Critical || On(x) != "7.1.0" || !strings.HasPrefix(a.Note.Remedy, "se new again") {
		t.Errorf("a write that fails: %+v, on %s", a, On(x))
	}
	x, _, h = older(t, wide)
	h.err = errors.New("the hub is down")
	if a := New(x, cli.Term{}, true, nil); a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "the hub is down") || On(x) != "7.1.0" {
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
		"99.0.1":        {"this project is on SE 99.0.1, SE here is " + releases.This(), "RUNME.cmd setup upgrade", "on purpose, run se new"},
	} {
		line := ""
		if on != "" {
			line = "  se: " + on + "\n"
		}
		_ = tree.Seed("se.yaml", []byte("project:\n  name: demo\n"+line))
		a := Start(x, schema, startEvent("startup"))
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

package sandbox

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"strings"
	"testing"

	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/testkit/hubkit"
)

const (
	sandboxURL = "https://github.com/acme/se-sandbox"
	realURL    = "https://github.com/acme/real-project"
)

// world is a clone of the sandbox in memory, with a second remote "real" that is a real project.
type world struct {
	t        *testing.T
	git      *vcs.Fake
	tree     *fakefiles.Fake
	sb, real *vcs.Bare
}

func newWorld(t *testing.T, origin string) *world {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{})
	g := vcs.NewFake(tree)
	g.Init("main")
	w := &world{t: t, git: g, tree: tree, sb: g.InitBare(sandboxURL), real: g.InitBare(realURL)}
	w.real.Refs["main"] = "1111111111111111111111111111111111111111" // the real project's work
	if err := g.AddRemote("origin", origin); err != nil {
		t.Fatal(err)
	}
	if err := g.AddRemote("real", realURL); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w *world) options() Options {
	return Options{URL: sandboxURL, VCS: w.git, Tree: w.tree}
}

func (w *world) reset() Result {
	w.t.Helper()
	r, err := Reset(w.options())
	if err != nil {
		w.t.Fatalf("Reset: %v", err)
	}
	return r
}

// remoteTree gives the files of the sandbox's main as the remote holds them.
func (w *world) remoteTree() map[string][]byte {
	w.t.Helper()
	if err := w.git.Fetch("origin", "main"); err != nil {
		w.t.Fatalf("fetch: %v", err)
	}
	paths, err := w.git.Files("origin/main")
	if err != nil {
		w.t.Fatalf("the sandbox has no main: %v", err)
	}
	out := map[string][]byte{}
	for _, p := range paths {
		b, err := w.git.Show("origin/main", p)
		if err != nil {
			w.t.Fatalf("show %s: %v", p, err)
		}
		out[p] = b
	}
	return out
}

func (w *world) wantSeed() {
	w.t.Helper()
	got, want := w.remoteTree(), Seed()
	if len(want) == 0 {
		w.t.Fatal("the seed is empty")
	}
	if !maps.EqualFunc(got, want, bytes.Equal) {
		w.t.Errorf("the sandbox's main holds %v; want the seed %v", keys(got), keys(want))
	}
}

func keys(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// B2: an empty sandbox gets the seed.
func TestResetSeedsAnEmptySandbox(t *testing.T) {
	w := newWorld(t, sandboxURL)
	r := w.reset()
	if !r.Changed || r.ID == "" || w.sb.Refs["main"] != r.ID {
		t.Errorf("Reset gave %+v; the sandbox's main is %q; want a new seed commit on main", r, w.sb.Refs["main"])
	}
	w.wantSeed()
}

// B1 (the card): a reset after a planted change gives the seed.
func TestResetAfterAPlantedChange(t *testing.T) {
	w := newWorld(t, sandboxURL)
	w.reset()
	if err := w.git.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	for p, b := range map[string]string{"README.md": "planted\n", "src/extra.go": "package extra\n"} {
		if err := w.tree.Write(p, []byte(b), ""); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.tree.Remove("docs/F1.md", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := w.git.CommitAll("a planted change", false); err != nil {
		t.Fatal(err)
	}
	if err := w.git.Push("origin", "main"); err != nil {
		t.Fatal(err)
	}
	planted := w.sb.Refs["main"]
	if err := w.tree.Write("scratch.txt", []byte("not committed\n"), ""); err != nil {
		t.Fatal(err)
	}
	r := w.reset()
	if !r.Changed || w.sb.Refs["main"] == planted {
		t.Errorf("Reset gave %+v; want a new commit on the sandbox's main", r)
	}
	w.wantSeed()
	if b, err := w.git.Branch(); err != nil || b != "main" {
		t.Errorf("the clone is on %q (%v); want main", b, err)
	}
}

// B3: a reset at the seed commits and pushes nothing.
func TestResetAtTheSeedChangesNothing(t *testing.T) {
	w := newWorld(t, sandboxURL)
	first := w.reset()
	second := w.reset()
	if second.Changed || second.ID != first.ID || w.sb.Refs["main"] != first.ID {
		t.Errorf("the second reset gave %+v after %+v; want no change", second, first)
	}
	if !strings.Contains(second.Line, "is at the seed") {
		t.Errorf("the line %q; want it to say the sandbox is at the seed", second.Line)
	}
}

func refusal(t *testing.T, what string, err error) {
	t.Helper()
	var r *msg.Refusal
	if !errors.As(err, &r) || r.Cause == "" || r.Expectation == "" || r.Remedy == "" {
		t.Errorf("%s: %v; want a refusal with cause, expectation and remedy (Q5)", what, err)
	}
}

// B4 (the card): no call reaches another repository.
func TestNoCallReachesAnotherRepository(t *testing.T) {
	w := newWorld(t, sandboxURL)
	before := maps.Clone(w.real.Refs)
	w.reset()
	if err := w.git.Checkout("main"); err != nil {
		t.Fatal(err)
	}
	g := NewGuard(w.git, sandboxURL)
	refusal(t, "push to the remote real", g.Push("real", "main"))
	refusal(t, "push to the real project's URL", g.Push(realURL, "main"))
	refusal(t, "push to the real project's SSH URL", g.Push("git@github.com:acme/real-project.git", "main"))
	refusal(t, "fetch of the remote real", g.Fetch("real", "main"))
	refusal(t, "lease push to the remote real", g.PushWithLease("real", "main", ""))
	refusal(t, "push to a remote that does not exist", g.Push("nowhere", "main"))
	if !maps.Equal(w.real.Refs, before) {
		t.Errorf("the real project's refs are %v; want them unchanged %v", w.real.Refs, before)
	}
	if err := g.Fetch("origin", "main"); err != nil {
		t.Errorf("fetch of the sandbox: %v; want it allowed", err)
	}
	if err := g.Push(sandboxURL, "main"); err != nil {
		t.Errorf("push to the sandbox by URL: %v; want it allowed", err)
	}
	n, err := g.New("sub")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, ok := n.(*Guard); !ok {
		t.Errorf("New gives a %T; want a guarded port", n)
	}
}

// B5: a clone whose origin is another repository is refused, and nothing changes.
func TestResetRefusesAWrongOrigin(t *testing.T) {
	w := newWorld(t, realURL)
	before, tree := maps.Clone(w.real.Refs), w.tree.Snapshot()
	_, err := Reset(w.options())
	refusal(t, "Reset with origin on the real project", err)
	if !maps.Equal(w.real.Refs, before) || !maps.EqualFunc(w.tree.Snapshot(), tree, bytes.Equal) {
		t.Errorf("the real project or the clone changed; want both unchanged")
	}
	if _, err := Reset(Options{VCS: w.git, Tree: w.tree}); err == nil {
		t.Errorf("Reset with no URL: no error; want a refusal")
	}
}

// B6: the forms of one repository's URL.
func TestSameRepository(t *testing.T) {
	same := [][2]string{
		{"https://github.com/acme/se-sandbox", "git@github.com:acme/se-sandbox.git"},
		{"https://github.com/acme/se-sandbox.git", "https://GitHub.com/acme/se-sandbox/"},
		{"ssh://git@github.com/acme/se-sandbox.git", "https://github.com/acme/se-sandbox"},
		{"/tmp/x/sandbox.git", "/tmp/x/sandbox.git/"},
	}
	for _, c := range same {
		if !Same(c[0], c[1]) {
			t.Errorf("Same(%q, %q) is false; want true", c[0], c[1])
		}
	}
	other := [][2]string{
		{"https://github.com/acme/se-sandbox", "https://github.com/acme/real-project"},
		{"https://github.com/acme/se-sandbox", "https://github.com/other/se-sandbox"},
		{"https://github.com/acme/se-sandbox", ""},
		{"/tmp/x/sandbox.git", "/tmp/y/sandbox.git"},
	}
	for _, c := range other {
		if Same(c[0], c[1]) {
			t.Errorf("Same(%q, %q) is true; want false", c[0], c[1])
		}
	}
}

// B7 and B8: the reset sends one log/append within assume and takes the answer of example "an operation".
func TestContractLogAppend(t *testing.T) {
	h := hubkit.New(t, "vc")
	appended, _ := json.Marshal(map[string]any{"answer": kit.Load(t, "answer/a-log-line-appended.yaml")[0]})
	h.Script(hubkit.Call{Name: "log/append", Ask: json.RawMessage(`{"session": "s-41", "kind": "operation"}`), Reply: appended})
	w := newWorld(t, sandboxURL)
	o := w.options()
	o.Port, o.Session = h.Port(), "s-41"
	r, err := Reset(o)
	if err != nil || r.Warning != "" {
		t.Fatalf("Reset: %v, %+v; want no error and no warning", err, r)
	}
	h.Done()
	var logs []*msg.Log
	for _, c := range h.Made() {
		if c.Name != "log/append" {
			continue
		}
		m, err := msg.Decode(c.Ask)
		if err != nil {
			t.Fatalf("the log/append ask does not decode: %v", err)
		}
		// The fixture log/an-operation.yaml carries step and tokens, which the contract example and a reset
		// lack; so the ask is checked against assume (#Log) here, as IT1.1 does.
		l, ok := m.(*msg.Log)
		if !ok || l.Session == "" || l.Text == "" || l.Kind != "operation" {
			t.Fatalf("the log/append ask %+v is outside assume", m)
		}
		logs = append(logs, l)
	}
	if len(logs) != 1 || logs[0].Kind != "operation" || logs[0].Session != "s-41" ||
		!strings.Contains(logs[0].Text, "reset "+sandboxURL) || logs[0].Text != r.Line {
		t.Errorf("log/append asks %+v; want one operation that names the reset of the sandbox", logs)
	}

	t.Run("a refused log/append gives a warning", func(t *testing.T) {
		h := hubkit.New(t, "vc")
		h.Script(hubkit.Call{Name: "log/append", Reply: json.RawMessage(
			`{"refused": {"cause": "the disk is full", "expectation": "the log takes the line", "remedy": "free space"}}`)})
		w := newWorld(t, sandboxURL)
		o := w.options()
		o.Port = h.Port()
		r, err := Reset(o)
		if err != nil || !strings.Contains(r.Warning, "the disk is full") {
			t.Errorf("Reset: %v, %+v; want no error and a warning that names the cause", err, r)
		}
		h.Done()
		w.wantSeed()
	})
}

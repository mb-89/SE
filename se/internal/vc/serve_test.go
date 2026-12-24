package vc

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
	"se/internal/vc/trail"
)

// world is the fake git of a contract example (its `outside: vcs`): a repository on main with one commit.
func world(t *testing.T) (*vcs.Fake, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	f := vcs.NewFake(tree)
	f.Init("main")
	if err := tree.Seed("README.md", []byte("rig\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := f.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	return f, tree
}

// ask is the ask of a contract example as the hub hands it: the JSON bytes of a request.
func ask(t *testing.T, kind string, args map[string]any, actor, session string) []byte {
	t.Helper()
	b, err := msg.Encode(&msg.Request{Kind: kind, Args: args, Actor: actor, Session: session})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// V1: vc/read, example "the remotes" (outside: vcs: remotes: origin: https://example.org/rig.git).
func TestReadTheRemotes(t *testing.T) {
	f, _ := world(t)
	f.InitBare("https://example.org/rig.git")
	if err := f.AddRemote("origin", "https://example.org/rig.git"); err != nil {
		t.Fatal(err)
	}
	got, err := Serve(f, ask(t, "vc/read", map[string]any{"op": "remotes"}, "agent", "s-41"))
	if err != nil {
		t.Fatal(err)
	}
	item, ok := got.(*msg.Item)
	if !ok {
		t.Fatalf("vc/read answers an item (guarantee #Item), got %T", got)
	}
	if err := kit.Check(t, item); err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(item.Fields)
	if string(b) != `{"remotes":{"origin":"https://example.org/rig.git"}}` {
		t.Fatalf("fields %s", b)
	}
	kit.Sends(t, item, "item/the-remotes.yaml")
}

// V2 and V5: each name refuses a newer major version (MSG1 G2), with Q5.
func TestNewerIsRefused(t *testing.T) {
	f, _ := world(t)
	for _, a := range [][]byte{
		ask(t, "vc/read", map[string]any{"op": "remotes"}, "agent", "s-41"),
		ask(t, "vc/write", map[string]any{"op": "merge", "branch": "wp-12", "into": "main"}, "agent", "w-12"),
	} {
		var m map[string]any
		_ = json.Unmarshal(a, &m)
		m["v"] = float64(msg.Version("request") + 1)
		newer, _ := json.Marshal(m)
		before := f.Refs()
		_, err := Serve(f, newer)
		kit.Refused(t, err)
		if after := f.Refs(); len(after) != len(before) || after["refs/heads/main"] != before["refs/heads/main"] {
			t.Fatalf("a refused ask wrote: %v -> %v", before, after)
		}
	}
}

// V3: vc/write, example "merge WP-12 onto main" (outside: vcs: branches: main, wp-12).
func TestWriteMergeWP12OntoMain(t *testing.T) {
	f, tree := world(t)
	if err := f.CheckoutNew("wp-12"); err != nil {
		t.Fatal(err)
	}
	_ = tree.Seed("wp12.md", []byte("work\n"))
	wp, err := f.Commit("WP-12", nil, []string{"wp12.md"})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Serve(f, ask(t, "vc/write", map[string]any{"op": "merge", "branch": "wp-12", "into": "main"}, "agent", "w-12"))
	if err != nil {
		t.Fatal(err)
	}
	a, ok := got.(*msg.Answer)
	if !ok {
		t.Fatalf("vc/write answers an answer (guarantee #Answer), got %T", got)
	}
	kit.Sends(t, a, "answer/merge-wp-12-onto-main.yaml")
	if b, _ := f.Branch(); b != "main" {
		t.Fatalf("on %q after the merge, want main", b)
	}
	l, _ := f.Log("main")
	if len(l) == 0 || l[0].ID != a.Text {
		t.Fatalf("the answer %q is not main's head %+v", a.Text, l)
	}
	if !holds(l, wp) {
		t.Fatalf("main does not hold wp-12 (%s): %+v", wp, l)
	}
}

func holds(l []sio.Commit, id string) bool {
	for _, c := range l {
		if c.ID == id {
			return true
		}
	}
	return false
}

// V4: vc/write, error case "the remote moved" (outside: vcs: remote_main is another commit than expect).
func TestWriteRefusesTheRemoteMoved(t *testing.T) {
	f, tree := world(t)
	bare := f.InitBare("/remotes/origin.git")
	if err := f.AddRemote("origin", "/remotes/origin.git"); err != nil {
		t.Fatal(err)
	}
	seen, _ := f.Log("main")
	expect := seen[0].ID
	_ = tree.Seed("other.md", []byte("another worker\n"))
	now, err := f.CommitAll("another worker's push", false)
	if err != nil {
		t.Fatal(err)
	}
	bare.Refs["main"] = now // another worker pushed first
	_ = tree.Seed("mine.md", []byte("mine\n"))
	if _, err := f.CommitAll("mine", false); err != nil {
		t.Fatal(err)
	}
	_, err = Serve(f, ask(t, "vc/write", map[string]any{"op": "push", "branch": "main", "expect": expect}, "agent", "w-12"))
	r := kit.Refused(t, err)
	if r == nil {
		return
	}
	want := *msg.Refuse(errid.VcMoved, "the remote moved", "main is at "+expect+" on origin", "fetch, merge, retest").With(map[string]any{"remote": "origin", "branch": "main", "now": now})
	gb, _ := json.Marshal(r)
	wb, _ := json.Marshal(want)
	if string(gb) != string(wb) {
		t.Fatalf("refusal\n got %s\nwant %s", gb, wb)
	}
	if bare.Refs["main"] != now {
		t.Fatalf("the remote changed: %s, want %s", bare.Refs["main"], now)
	}
	var moved *sio.Moved
	if !errors.As(f.PushWithLease("origin", "main", expect), &moved) || moved.Now != now {
		t.Fatalf("the port gives no Moved: %+v", moved)
	}
}

// V6: an ask outside assume is refused with Q5, and nothing is written.
func TestOutsideAssumeIsRefused(t *testing.T) {
	f, _ := world(t)
	for _, c := range []struct {
		kind string
		args map[string]any
	}{
		{"vc/read", map[string]any{"op": "blame"}},
		{"vc/read", map[string]any{"op": "log", "depth": 3}},
		{"vc/write", map[string]any{"op": "push", "branch": "main"}},
		{"vc/write", map[string]any{"op": "rebase"}},
		{"vc/other", map[string]any{"op": "log"}},
	} {
		before := f.Refs()
		_, err := Serve(f, ask(t, c.kind, c.args, "agent", "s-41"))
		if r := kit.Refused(t, err); r == nil {
			t.Errorf("%s %v passed", c.kind, c.args)
		}
		if after := f.Refs(); after["refs/heads/main"] != before["refs/heads/main"] {
			t.Errorf("%s %v wrote", c.kind, c.args)
		}
	}
}

// The other read ops answer items with the port's answers.
func TestReadOps(t *testing.T) {
	f, _ := world(t)
	for op, key := range map[string]string{"log": "log", "files": "files", "changed": "changed", "unmerged": "unmerged"} {
		got, err := Serve(f, ask(t, "vc/read", map[string]any{"op": op, "ref": "HEAD"}, "agent", "s-41"))
		if err != nil {
			t.Fatalf("%s: %v", op, err)
		}
		item := got.(*msg.Item)
		if _, ok := item.Fields[key]; !ok || kit.Check(t, item) != nil {
			t.Fatalf("%s: %+v", op, item)
		}
	}
	got, err := Serve(f, ask(t, "vc/read", map[string]any{"op": "show", "ref": "HEAD", "path": "README.md"}, "agent", "s-41"))
	if err != nil || got.(*msg.Item).Body != "rig\n" {
		t.Fatalf("show: %+v %v", got, err)
	}
	for _, args := range []map[string]any{{"op": "show", "ref": "HEAD", "path": "nope.md"}, {"op": "files", "ref": "HEAD:nope.md"}} {
		_, err = Serve(f, ask(t, "vc/read", args, "agent", "s-41"))
		if r := kit.Refused(t, err); r == nil || r.ID != errid.VcPathUnknown {
			t.Fatalf("%v of a missing file: %v; want the refusal vc.path.unknown", args["op"], err)
		}
	}
}

// unsure is a Git that cannot say what changed.
type unsure struct{ *vcs.Fake }

func (unsure) Changed(string) ([]string, error) { return nil, errors.New("git status: signal: killed") }

// Where Git cannot say what changed since a commit, the new files alone are no answer: the read and the take of an ID are refused. With no
// commit yet they are the answer.
func TestChangedIsNotGuessed(t *testing.T) {
	f, tree := world(t)
	if err := tree.Seed("new.md", []byte("n\n")); err != nil {
		t.Fatal(err)
	}
	read := func(g Git) (msg.Message, error) {
		return Serve(g, ask(t, "vc/read", map[string]any{"op": "changed", "ref": "HEAD"}, "agent", "s-41"))
	}
	if got, err := read(unsure{f}); err == nil {
		t.Errorf("vc/read changed gives %+v; want the refusal", got)
	}
	if ids, err := Take(Workspace{Files: tree, VCS: unsure{f}, By: "work", IDs: NewIDs(), Branches: NewBranchIDs(), Rand: rand.Reader,
		Used: func(string, []string) ([]string, int, error) { return nil, 0, nil }}, "REQ", 1, ""); err == nil {
		t.Errorf("the take gives %v; want the refusal", ids)
	}
	bare := vcs.NewFake(tree)
	bare.Init("main")
	if got, err := read(unsure{bare}); err != nil {
		t.Errorf("with no commit: %+v %v; want the new files", got, err)
	}
}

// git refuses a repository of another user and names the way in: the remedy gives it, whole.
func TestAnotherUsersRepository(t *testing.T) {
	r := failed("head", errors.New("fatal: detected dubious ownership in repository at '/a b'\n"+
		"To add an exception for this directory, call:\n\n\tgit config --global --add safe.directory '/a b'"))
	if r.Cause != "head failed: fatal: detected dubious ownership in repository at '/a b'" ||
		r.Remedy != "if you trust its owner: git config --global --add safe.directory '/a b', then ask again" {
		t.Errorf("the refusal: %+v", r)
	}
}

// The op trailed gives the checkpoints only, each with its date and no message and no file, and where the ref begins.
func TestReadCheckpoints(t *testing.T) {
	f, _ := world(t)
	first, _ := f.Head("HEAD")
	id, err := f.CommitEmpty("step 1", sio.Trailers{{Key: trail.TrailerStep, Value: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Serve(f, ask(t, "vc/read", map[string]any{"op": "trailed", "ref": first.ID + "..HEAD"}, "agent", "s-41"))
	if err != nil || kit.Check(t, got) != nil {
		t.Fatalf("trailed: %+v %v", got, err)
	}
	want := map[string]any{"from": []string{first.ID},
		"trailed": []any{map[string]any{"id": id, "date": dateField(first.Date), "trailers": []any{map[string]any{"key": trail.TrailerStep, "value": "1"}}}}}
	if fs := got.(*msg.Item).Fields; !reflect.DeepEqual(fs, want) {
		t.Errorf("trailed gives %v; want %v", fs, want)
	}
}

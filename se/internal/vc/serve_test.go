package vc

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/msg/kit"
	"se/internal/resolve"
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
	for _, a := range [][]byte{ask(t, "vc/read", map[string]any{"op": "remotes"}, "agent", "s-41")} {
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

// V6: an ask outside assume is refused with Q5, and nothing is written.
func TestOutsideAssumeIsRefused(t *testing.T) {
	f, _ := world(t)
	for _, c := range []struct {
		kind string
		args map[string]any
	}{
		{"vc/read", map[string]any{"op": "blame"}},
		{"vc/read", map[string]any{"op": "log", "depth": 3}},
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
	for op, key := range map[string]string{"log": "log", "files": "files", "changed": "changed"} {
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
		if r := kit.Refused(t, err); r == nil || r.ID != "vc.path.unknown" {
			t.Fatalf("%v of a missing file: %v; want the refusal vc.path.unknown", args["op"], err)
		}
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
	id, err := f.CommitEmpty("step 1", sio.Trailers{{Key: TrailerStep, Value: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	got, err := Serve(f, ask(t, "vc/read", map[string]any{"op": "trailed", "ref": first.ID + "..HEAD"}, "agent", "s-41"))
	if err != nil || kit.Check(t, got) != nil {
		t.Fatalf("trailed: %+v %v", got, err)
	}
	want := map[string]any{"from": []string{first.ID},
		"trailed": []any{map[string]any{"id": id, "date": dateField(first.Date), "trailers": []any{map[string]any{"key": TrailerStep, "value": "1"}}}}}
	if fs := got.(*msg.Item).Fields; !reflect.DeepEqual(fs, want) {
		t.Errorf("trailed gives %v; want %v", fs, want)
	}
}

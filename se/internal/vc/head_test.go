package vc

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"testing"

	"se/internal/errid"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/vcport"
	"se/internal/io/vcs"
	"se/internal/msg"
)

func headAsk(t *testing.T, ref string) []byte {
	t.Helper()
	b, err := msg.Encode(&msg.Request{Type: "request", V: msg.Version("request"), Kind: "vc/read",
		Args: map[string]any{"op": "head", "ref": ref}, Actor: "agent"})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// T1 (VC1.5, card): head of a branch gives its newest commit's ID, date, author and message, and no files; on the
// fake, and on a real repository with SE_REAL=1.
func TestHeadNewestCommit(t *testing.T) {
	check := func(t *testing.T, v vcport.VersionControl, want string) {
		m, err := Serve(v, headAsk(t, "main"))
		if err != nil {
			t.Fatal(err)
		}
		h, _ := m.(*msg.Item).Fields["head"].(map[string]any)
		if h["id"] != want || h["date"] == "" || h["author"] == "" || h["message"] != "second" {
			t.Errorf("head %v; want the commit %s, second", h, want)
		}
		if _, ok := h["files"]; ok {
			b, _ := json.Marshal(h)
			t.Errorf("head has files: %s", b)
		}
	}
	t.Run("fake", func(t *testing.T) {
		tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})
		g := vcs.NewFake(tree)
		g.Init("main")
		_ = tree.Seed("a.md", []byte("a\n"))
		if _, err := g.CommitAll("first", false); err != nil {
			t.Fatal(err)
		}
		_ = tree.Seed("a.md", []byte("b\n"))
		id, err := g.CommitAll("second", false)
		if err != nil {
			t.Fatal(err)
		}
		check(t, g, id)
	})
	t.Run("real", func(t *testing.T) {
		if os.Getenv("SE_REAL") != "1" {
			t.Skip("real git: SE_REAL=1")
		}
		dir := t.TempDir()
		for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@example.com"},
			{"config", "user.name", "t"}, {"commit", "-q", "--allow-empty", "-m", "first"},
			{"commit", "-q", "--allow-empty", "-m", "second"}} {
			c := exec.Command("git", args...)
			c.Dir = dir
			if out, err := c.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v %s", args, err, out)
			}
		}
		r := &vcs.Real{Dir: dir}
		c, err := r.Head("main")
		if err != nil {
			t.Fatal(err)
		}
		check(t, r, c.ID)
	})
}

// T2 (VC1.5): a ref with no commit gives vc.ref.unknown with its remedy.
func TestHeadUnknownRef(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners{filerules.Root: "test"}})
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	_, err := Serve(g, headAsk(t, "nowhere"))
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.VcRefUnknown || r.Remedy == "" {
		t.Errorf("head of nowhere: %v; want vc.ref.unknown with a remedy", err)
	}
}

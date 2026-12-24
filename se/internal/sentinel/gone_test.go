package sentinel

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/msg"

	sio "se/internal/io"
	"se/internal/testkit/hubkit"
)

// far is a clone in memory with branches on its remote: main; old and copy, which hold the same two commits; own, which has one commit
// that no other branch has.
type far struct {
	t   *testing.T
	h   *hubkit.Hub
	e   *Element
	at  Place
	ids map[string]string
}

func newFar(t *testing.T, flow bool) far {
	t.Helper()
	tree := files.NewFake(files.Rules{Repo: "/w/proj"})
	g := vcs.NewFake(tree)
	c := clock.NewFake(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	g.Clock = c
	g.Init("main")
	commit := func(text string) {
		_ = tree.Seed("a.txt", []byte(text+"\n"))
		if _, err := g.CommitAll(text, true); err != nil {
			t.Fatal(err)
		}
	}
	commit("first")
	g.InitBare("/r/origin.git")
	err := g.AddRemote("origin", "/r/origin.git")
	f := far{t: t, h: hubkit.New(t, ModuleName), ids: map[string]string{}}
	push := func(b string) {
		tip, no := g.Tip("HEAD")
		f.ids[b] = tip
		err = errors.Join(err, no, g.Push("origin", b), g.Fetch("origin", b))
	}
	push("main")
	err = errors.Join(err, g.CheckoutNew("old"))
	commit("one")
	c.Advance(10 * 24 * time.Hour)
	commit("two")
	push("old")
	for _, b := range []string{"copy", "work/7", "release"} {
		err = errors.Join(err, g.CheckoutNew(b))
		push(b)
	}
	err = errors.Join(err, g.CheckoutNew("own"))
	commit("three")
	push("own")
	c.Advance(30*24*time.Hour + time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	f.e, err = New(f.h.Port(), session)
	if err != nil {
		t.Fatal(err)
	}
	f.at = Place{IO: sio.IO{Files: tree, VCS: g, Clock: c, Dir: "/w/proj"}, Release: func() string { return "release" }, Flow: func() bool { return flow }}
	return f
}

// push gives the verdict on a push that deletes the branches.
func (f far) push(why string, branches ...string) *msg.Verdict {
	f.t.Helper()
	args := []string{"delete", "origin", why}
	for _, b := range branches {
		id := f.ids[b]
		if id == "" {
			id = strings.Repeat("a", 40)
		}
		args = append(args, "refs/heads/"+b, id)
	}
	a := &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: sio.GitHook, Args: args, Paths: []string{}, Session: "s-1"}
	out, err := f.e.In(func(*msg.Action) (Place, func()) { return f.at, func() {} }).Check(a)
	if err != nil || len(out) != 1 {
		f.t.Fatalf("%v: %v, %v", args, out, err)
	}
	return out[0].(*msg.Verdict)
}

// notes makes notes/add give the replies, and gives the texts that it got.
func (f far) notes(replies ...string) func() []string {
	for _, r := range replies {
		f.h.Script(hubkit.Call{Name: "notes/add", Ask: json.RawMessage(`{"kind":"notes/add"}`), Reply: json.RawMessage(r)})
	}
	return func() (out []string) {
		for _, c := range f.h.Made() {
			if c.Name != "notes/add" {
				continue
			}
			m, err := msg.Decode(c.Ask)
			if err != nil {
				f.t.Fatal(err)
			}
			text, _ := m.(*msg.Request).Args["text"].(string)
			out = append(out, text)
		}
		return out
	}
}

// A deletion passes when each commit is on another branch of the remote which this push leaves. Else it stops once, for all its branches
// together, and says what would be lost.
func TestADeletionStopsForWorkThatIsNowhereElse(t *testing.T) {
	f := newFar(t, false)
	noted := f.notes()
	if v := f.push("", "old"); !v.Allow || !strings.Contains(v.Reason, "on another branch") || !strings.Contains(v.Reason, "pull request") {
		t.Errorf("the work is on copy too: %+v; want it to pass, with the word that nobody looked for a pull request", v)
	}
	v := f.push("", "own")
	if v.Allow || v.Rule != "git.delete-branch" || !strings.Contains(v.Cause, "own has 1 commit by SE Fake, 30 days old") ||
		!strings.Contains(v.Remedy, `git -c se.why="<why>" push origin --delete own`) || !strings.Contains(v.Remedy, "pull request") {
		t.Errorf("work that is nowhere else: %+v", v)
	}
	f.at.Release = func() string { return "" }
	v = f.push("", "old", "copy", "work/7", "release", "own") // each branch that has the two commits goes in the same push
	if v.Allow || !strings.Contains(v.Cause, "old has 2 commits by SE Fake, the oldest 40 days old and the newest 30 days;") ||
		!strings.Contains(v.Cause, "own has 3 commits") || !strings.Contains(v.Remedy, "push origin --delete old copy work/7 release own") {
		t.Errorf("five branches: %+v; want one stop for all, with what goes with each", v)
	}
	if n := noted(); len(n) > 0 {
		t.Errorf("a stop, or a deletion that loses nothing, was noted: %q", n)
	}
	if v := f.push("  ", "own"); v.Allow {
		t.Error("an empty reason is a reason")
	}
}

// With a reason the deletion passes, and the person gets a note with the branch, the commit, the reason and the way back.
func TestADeletionWithAReasonIsNoted(t *testing.T) {
	f := newFar(t, false)
	noted := f.notes(`{"answer":{"type":"answer","v":1,"text":"noted n-1","needs_person":false}}`)
	v := f.push("the idea was dropped", "own", "old")
	if !v.Allow || !strings.Contains(v.Reason, "noted") {
		t.Fatalf("with a reason: %+v", v)
	}
	n := noted()
	if len(n) != 1 {
		t.Fatalf("the notes %q; want one for the push", n)
	}
	for _, want := range []string{"own", f.ids["own"], "the idea was dropped", "git push origin " + f.ids["own"] + ":refs/heads/own"} {
		if !strings.Contains(n[0], want) {
			t.Errorf("the note %q lacks %q", n[0], want)
		}
	}
	if strings.Contains(n[0], ":refs/heads/old") {
		t.Errorf("the note names a branch that loses nothing: %q", n[0])
	}
}

// Nobody deletes work without a trace: where SE cannot write the note, a reason does not help.
func TestADeletionThatNobodyNotesStops(t *testing.T) {
	f := newFar(t, false)
	f.notes(`{"refused":{"cause":"no part takes notes","expectation":"a note","remedy":"later"}}`)
	if v := f.push("the idea was dropped", "own"); v.Allow || !strings.Contains(v.Cause, "note") || !strings.Contains(v.Remedy, "se status") {
		t.Errorf("no part takes notes: %+v; want it refused", v)
	}
}

// No reason deletes the default branch, the release branch, or the branch of an issue that is under way.
func TestNoReasonDeletesTheseBranches(t *testing.T) {
	f := newFar(t, true)
	for _, b := range []string{"main", "release", "work/7"} {
		if v := f.push("a reason", b); v.Allow || v.Rule != "git.delete-branch" || !strings.Contains(v.Cause, b) || strings.Contains(v.Remedy, "se.why") {
			t.Errorf("%s: %+v; want it refused, whatever the reason", b, v)
		}
	}
	if v := f.push("", "own"); v.Allow || !strings.Contains(v.Remedy, "se.why") {
		t.Errorf("in a project of the flow the stop tells no way: %+v", v)
	}
	if v := newFar(t, false).push("", "work/7"); !v.Allow {
		t.Errorf("work/7 where no flow gives the name a meaning: %+v; its work is on old", v)
	}
	if v := f.push("a reason", "strange"); v.Allow || !strings.Contains(v.Remedy, "git fetch origin strange") {
		t.Errorf("a branch whose commit is not in this clone: %+v; want the way to see what it has", v)
	}
}

// The levels of the project hold here too, and one for the older name, git.force-push, holds for the deletion.
func TestTheLevelOfADeletion(t *testing.T) {
	for _, key := range []string{"rule.prc-039.level", "rule.prc-016.level"} {
		f := newFar(t, false)
		f.h.GivenMessages(SettingsName, &msg.Settings{Key: key, Value: "warning", Source: "project", By: "person", Why: "a test"})
		if v := f.push("", "own"); !v.Allow || !strings.Contains(v.Reason, "own has 1 commit") {
			t.Errorf("%s at warning: %+v; want it to pass and to say what goes", key, v)
		}
	}
	if l := newFar(t, false).e.rules["git.delete-branch"].Level; l != "block" {
		t.Errorf("the default is %s; want block", l)
	}
}

// A push that gives a deleted branch another history is a forced push in two steps.
func TestADeletedBranchComesBackOnlyWithItsHistory(t *testing.T) {
	x := newTable(t, "work")
	v := x.verdict(t, &msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: sio.GitHook, Args: []string{"force", "refs/heads/a/b", "0123456789abcdef"}, Paths: []string{}})
	if v.Allow || v.Rule != "git.force-push" || !strings.Contains(v.Cause, "a/b") || !strings.Contains(v.Cause, "0123456789abcdef") {
		t.Errorf("%+v; want it refused, with the branch and the commit that it had", v)
	}
}

// The branches of this machine are the agent's own: Git keeps the commits (git reflog), and nothing on the remote goes.
func TestALocalBranchGoesFreely(t *testing.T) {
	x := newTable(t, "work")
	for _, l := range []string{"git branch -D old", "git branch -d old", "git -c se.why='not needed; an old try' push origin --delete old", `git -c se.why="not needed" push origin :old`} {
		if got := x.rules("Bash", l); got != "" {
			t.Errorf("%s: refused by %s before Git runs", l, got)
		}
	}
}

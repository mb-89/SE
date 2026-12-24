package app

import (
	"strings"
	"testing"

	"se/internal/guard"
	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
)

// Where SE's hooks do not stand, or where Claude Code marks no agent for them, the words of a line are judged: an agent pushes no
// tag by hand. With the hooks in place they judge the push where it happens, and the line passes.
func TestWithoutTheHooksTheWordsAreJudged(t *testing.T) {
	entry := func(v string) []string { return []string{`{"type":"user","version":"` + v + `"}`} }
	for name, c := range map[string]struct {
		own, version string
		allow        bool
	}{"the hooks stand": {"", "2.1.358", true}, "a folder of hooks": {".husky", "2.1.358", false}, "an old Claude Code": {"", "2.1.100", false}} {
		x, _ := world(t, true)
		x.Install = "/home/p/.se"
		x.Harness.(*harness.Fake).Chats = map[string][]string{"s": entry(c.version)}
		g := x.VCS.(*vcs.Fake)
		g.SetConfig("core.hooksPath", c.own)
		if err := g.Tag("v1", "HEAD", "v1"); err != nil {
			t.Fatal(err)
		}
		p, err := x.Hub.Port(guard.Instance)
		if err != nil {
			t.Fatal(err)
		}
		e, err := Sentinel(p, nil, func(string) (sio.IO, func()) { return x, func() {} })
		if err != nil {
			t.Fatal(err)
		}
		out, err := e.Check(&msg.Action{Type: "action", V: 1, Actor: "agent", Via: "hook", Tool: "bash", Args: []string{"git push origin v1"}, Paths: []string{}, Session: "s"})
		if err != nil {
			t.Fatal(err)
		}
		if v := out[0].(*msg.Verdict); v.Allow != c.allow || !v.Allow && v.Guard != "git.push-release" {
			t.Errorf("%s: %+v", name, v)
		}
		a := answer(x, sio.Event{Kind: "session-start", Name: "startup", Chat: "s"}, nil)
		if says := len(a.Warnings) > 0 && strings.Contains(a.Warnings[0].Cause, "does not mark"); says != (c.version == "2.1.100") {
			t.Errorf("%s: the start says %+v", name, a.Warnings)
		}
	}
}

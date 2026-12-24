package main

import (
	"strings"
	"testing"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sentinel"
	"se/internal/settings"
	"se/internal/testkit/hubkit"
)

// The sentinel of the program has each of its questions: one that gives nothing is a rule that judges nothing, without a word. The hooks
// of SE are missing in this project, so the sentinel looks at the files of a commit itself.
func TestTheSentinelHasEachQuestion(t *testing.T) {
	aTest := map[string]string{"a/a_test.go": "package a\n\nfunc TestA(t *testing.T) {}\n"}
	commit := []string{"git add -A && git commit -m x"}
	for name, c := range map[string]struct {
		files   map[string]string
		act     msg.Action
		refused bool
		rule    string // "": no rule speaks
		says    string
	}{
		"takes: a commit adds a handover": {files: map[string]string{"handover.md": "# H\n"}, act: msg.Action{Tool: "Bash", Args: commit}, refused: true, rule: "git.handover", says: "handover.md"},
		"takes: a usual commit":           {files: map[string]string{"a.md": "text\n"}, act: msg.Action{Tool: "Bash", Args: commit}},
		"breaks: an edit mixes line ends": {act: msg.Action{Tool: "Write", Args: []string{}, Paths: []string{"/r/a.txt"}, Text: "a\r\nb\n"}, refused: true, rule: "file.form", says: "mixes two kinds of line ends"},
		"by hand: no test for se test":    {act: msg.Action{Tool: "Bash", Args: []string{"go test ./a"}}},
		"instead: the line of se test":    {files: aTest, act: msg.Action{Tool: "Bash", Args: []string{"go test -run TestA ./a"}}, rule: "tests.direct", says: "se test a TestA"},
	} {
		t.Run(name, func(t *testing.T) {
			tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/r", Temp: "/tmp/se", Home: "/home/p"})
			seed := func(p, text string) {
				if err := tree.Seed(p, []byte(text)); err != nil {
					t.Fatal(err)
				}
			}
			seed("se.yaml", "project:\n  name: proj\ncomponents:\n  se:\n    config:\n      sentinel:\n        rule.chk-108.level: {value: block, why: a test}\n")
			g := vcs.NewFake(tree)
			if err := g.Init("main"); err != nil {
				t.Fatal(err)
			}
			if _, err := g.CommitAll("first", true); err != nil {
				t.Fatal(err)
			}
			if err := g.CheckoutNew("work"); err != nil {
				t.Fatal(err)
			}
			for p, text := range c.files {
				seed(p, text)
			}
			if len(c.files) > 0 && c.act.Args[0] != commit[0] {
				seed("se/internal/sentinel/module.yaml", "") // SE's own repository: se test runs its tests, and no tool is asked
			}
			clk := clock.NewFake(time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC))
			b, err := hub.OpenStatic(hub.NewStatic(clk), clk, "proj-0000abcd", hubkit.Contracts(t), hub.Options{Wait: time.Second})
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			port := func(name string) sio.HubPort {
				p, err := b.Port(name)
				if err != nil {
					t.Fatal(err)
				}
				return p
			}
			owner := &settings.Service{Port: port(settings.ModuleName), Files: tree}
			stopOwner, err := owner.Serve(clk)
			if err != nil {
				t.Fatal(err)
			}
			defer stopOwner()
			x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clk, Env: map[string]string{}, Dir: "/r"}
			stop, err := theSentinel().On(port(sentinel.ModuleName), nil, owner.Follow, x, func(string) (sio.IO, func()) { return x, func() {} })
			if err != nil {
				t.Fatal(err)
			}
			defer stop()
			a := c.act
			a.Type, a.V, a.Actor, a.Via, a.Cwd, a.Session = "action", 1, "agent", "hook", "/r", "s"
			if a.Paths == nil {
				a.Paths = []string{}
			}
			ms, err := port("agent").Call(sentinel.Name, &a)
			if err != nil || len(ms) != 1 {
				t.Fatalf("%v %v", ms, err)
			}
			if v := ms[0].(*msg.Verdict); v.Allow == c.refused || v.Rule != c.rule || !strings.Contains(v.Cause+"\n"+v.Remedy, c.says) {
				t.Errorf("%+v; want refused %v by the rule %q with %q", v, c.refused, c.rule, c.says)
			}
		})
	}
}

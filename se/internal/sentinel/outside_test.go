package sentinel_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/sentinel"
)

// outsideWorld gives an SE project at /w/proj with the settings file project (se.yaml), a second repository
// /w/flow, a second SE project /w/other and the working folder /w/doc of the session (#2943).
func outsideWorld(t *testing.T, project string) (doorset.IO, *fakefiles.Fake) {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Home: "/home/p",
		Repo: "/w/proj", Temp: "/tmp/se"})
	tree.Repos = map[string]bool{"/w/flow": false, "/w/other": true}
	if err := tree.Seed("se.yaml", []byte(project)); err != nil {
		t.Fatal(err)
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	h := harness.NewFake(nil)
	h.Work = []string{"/w/doc"}
	return doorset.IO{Files: tree, VCS: g, Harness: h, Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}, tree
}

// guardWrite gives the sentinel's answer to a write of p by the tool (Write, or Bash with a redirect).
func guardWrite(t *testing.T, x doorset.IO, tool, p string) cli.Answer {
	args, _ := json.Marshal(map[string]string{"file_path": p, "content": "x"})
	if tool == "Bash" {
		args, _ = json.Marshal(map[string]string{"command": "echo x > " + p})
	}
	return Guard(t, x, sio.Event{Kind: "pre-tool", Name: tool, Cwd: "/w/proj", Args: string(args)})
}

// #2943: a write into another repository is judged by that repository: any repository lets it through, an SE project
// refuses a write to its settings as its own sentinel does. A folder in no repository passes when the harness names it
// as a working folder of the session; /etc stays refused.
func TestSentinelOutsideJudgedByItsRepository(t *testing.T) {
	x, _ := outsideWorld(t, "{}\n")
	for _, c := range []struct{ p, want string }{
		{"/w/flow/src/commands/a.go", "allow"},
		{"/w/flow/se.yaml", "allow"}, // no SE project: its se.yaml is a file like any other
		{"/w/other/notes/a.md", "allow"},
		{"/w/other/se.yaml", "refuse C04"},
		{"/w/other/.se/sessions/c1.yaml", "refuse C04"},
		{"/w/doc/a.md", "allow"},
		{"/w/docs/a.md", "refuse Q16"},
		{"/w/a.md", "refuse Q16"},
		{"/etc/hosts", "refuse Q16"},
		{"/w/proj/se.yaml", "refuse C04"},
	} {
		for _, tool := range []string{"Write", "Bash"} {
			if got := kind(guardWrite(t, x, tool, c.p)); got != c.want {
				t.Errorf("%s %s: %s, want %s", tool, c.p, got, c.want)
			}
		}
	}
	a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: `{"command": "cd /w/flow && echo x > src/b.go"}`})
	if a.Kind != cli.Done {
		t.Errorf("a cd into the second repository: %+v", a)
	}
	a = guardWrite(t, x, "Write", "/etc/hosts")
	if !strings.Contains(a.Note.Remedy, "rule.chk-122.level") {
		t.Errorf("the remedy names no switch: %+v", a.Note)
	}
}

// The repository of the target judges a write, also when the call's own folder is no SE project (a foreign repository,
// or none): the settings of an SE project stay the person's. All other calls there pass, and SE writes nothing (C13).
func TestSentinelFromAForeignFolder(t *testing.T) {
	for _, repo := range []bool{true, false} {
		x, tree := outsideWorld(t, "{}\n")
		tree.Delete("se.yaml")
		if !repo {
			x.VCS = vcs.NewFake(tree)
		}
		for _, c := range []struct{ p, want string }{
			{"/w/other/se.yaml", "refuse C04"},
			{"/w/other/.se/sessions/c1.yaml", "refuse C04"},
			{"/w/other/notes/a.md", "allow"},
			{"/w/flow/se.yaml", "allow"},
			{"/w/proj/se.yaml", "allow"}, // the folder's own: it is no SE project
			{"../other/se.yaml", "refuse C04"},
			{"/etc/hosts", "allow"},
		} {
			for _, tool := range []string{"Write", "Bash"} {
				if got := kind(guardWrite(t, x, tool, c.p)); got != c.want {
					t.Errorf("repo %v: %s %s: %s, want %s", repo, tool, c.p, got, c.want)
				}
			}
		}
		for line, want := range map[string]string{"cp x ../other/se.yaml": "refuse C04", "cd /w/other && cp /tmp/x se.yaml": "refuse C04",
			"git push -f": "allow", "gh issue close 7": "allow", "se hook prompt": "allow"} {
			args, _ := json.Marshal(map[string]string{"command": line})
			if got := kind(Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})); got != want {
				t.Errorf("repo %v: %s: %s, want %s", repo, line, got, want)
			}
		}
		if ps, err := tree.List(".se"); err == nil {
			t.Errorf("the sentinel wrote %v in a foreign project", ps)
		}
	}
}

// #2943: the rule is the sentinel rule files.outside; its level rule.chk-122.level in se.yaml switches it: off lets
// every write through (logged), warn lets it through with a warning. A level that is no level is block. A refusal of
// the lists (the project's settings) stays whatever the level.
func TestSentinelOutsideLevel(t *testing.T) {
	setting := func(v string) string { return level("files.outside", v) }
	x, _ := outsideWorld(t, setting("off"))
	for _, p := range []string{"/etc/hosts", "/w/a.md"} {
		if a := guardWrite(t, x, "Bash", p); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("off: %s: %+v", p, a)
		}
	}
	if a := guardWrite(t, x, "Write", "/w/proj/se.yaml"); kind(a) != "refuse C04" {
		t.Errorf("off: the project's settings: %+v", a)
	}
	etc := sio.Event{Kind: "pre-tool", Name: "Write", Args: `{"file_path": "/etc/hosts", "content": "x"}`}
	if _, log := answer(t, x, etc); !slices.Equal(log, []string{"override files.outside Write"}) {
		t.Errorf("off: the log has no line of the let-through: %q", log)
	}

	x, _ = outsideWorld(t, setting("warning"))
	a := guardWrite(t, x, "Write", "/etc/hosts")
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "sentinel rule files.outside warns") ||
		!strings.Contains(a.Warnings[0].Cause, "/etc/hosts is outside the repository") {
		t.Errorf("warn: %+v", a)
	}
	if _, log := answer(t, x, etc); !slices.Equal(log, []string{"finding files.outside (warn) Write"}) {
		t.Errorf("warn: the log has no warning: %q", log)
	}

	for _, v := range []string{"block", "loud"} {
		x, _ = outsideWorld(t, setting(v))
		if a := guardWrite(t, x, "Write", "/etc/hosts"); kind(a) != "refuse Q16" {
			t.Errorf("%s: %+v", v, a)
		}
	}
	x, _ = outsideWorld(t, "rule.chk-122.level: \"off\"\n") // a module's key at the top of se.yaml does not apply
	if a := guardWrite(t, x, "Write", "/etc/hosts"); kind(a) != "refuse Q16" {
		t.Errorf("a key at the top: %+v", a)
	}
}

// #2943: the chat layer sets the level for one chat.
func TestSentinelOutsideLevelOfTheChat(t *testing.T) {
	x, tree := outsideWorld(t, "{}\n")
	if err := tree.Seed(".se/sessions/c1.yaml", []byte("rule.chk-122.level: {value: \"off\", why: a test}\n")); err != nil {
		t.Fatal(err)
	}
	if err := tree.Seed(".se/sessions/c2.yaml", []byte("rule.chk-122.level: \"off\"\n")); err != nil { // no reason: not in force
		t.Fatal(err)
	}
	args := `{"file_path": "/etc/hosts", "content": "x"}`
	if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Write", Chat: "c1", Args: args}); a.Kind != cli.Done {
		t.Errorf("chat c1: %+v", a)
	}
	if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Write", Chat: "c2", Args: args}); kind(a) != "refuse Q16" {
		t.Errorf("chat c2: %+v", a)
	}
}

// #2943: the checks manifest declares files.outside, so rule.chk-122.level is a setting with the levels off, warning
// and block, default block.
func TestOutsideIsASentinelRule(t *testing.T) {
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		for _, r := range m.Rules {
			if r.Name == sentinel.Outside {
				if m.Element != "sentinel" || r.Level != "block" || len(r.Match) > 0 {
					t.Errorf("rule %+v of %s", r, m.Element)
				}
				return
			}
		}
	}
	t.Errorf("no manifest declares the sentinel rule %s", sentinel.Outside)
}

// F64: through the hook, an agent that closes an issue by hand is refused, and the refusal says where the person does it.
// serves: C1.b, F64.c
func TestAgentIsToldWhereToCloseAnIssue(t *testing.T) {
	x, _ := outsideWorld(t, "{}\n")
	a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: `{"command": "for n in 7 8; do gh issue close $n; done"}`})
	if a.Kind == cli.Done || a.Note.Remedy != `the person does it: on the page of the issue on GitHub, press "Close issue"` {
		t.Errorf("%+v; want a refusal that names the place", a)
	}
}

// A session in the folder above the project, as with several repositories, works there too: a line that also works in the
// project may write in that folder, and in no other one outside.
func TestSentinelFromTheFolderAboveTheProject(t *testing.T) {
	x, _ := outsideWorld(t, "{}\n")
	x.Dir = "/w"
	for line, want := range map[string]string{"cd proj && ls > ../list.txt": "allow", "cd proj && ls > /etc/list": "refuse Q16", "cd proj && echo x > se.yaml": "refuse C04"} {
		args, _ := json.Marshal(map[string]string{"command": line})
		if got := kind(Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w", Args: string(args)})); got != want {
			t.Errorf("%s: %s, want %s", line, got, want)
		}
	}
}

package checks

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
)

// outsideWorld gives an SE project at /w/proj with the settings file project (se.yaml), a second repository
// /w/flow, a second SE project /w/other and the working folder /w/doc of the session (#2943).
func outsideWorld(t *testing.T, project string) (sio.IO, *files.Fake) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local,
		Repo: "/w/proj", Temp: "/tmp/se"})
	tree.Repos = map[string]bool{"/w/flow": false, "/w/other": true}
	if err := tree.Seed("se.yaml", []byte(project)); err != nil {
		t.Fatal(err)
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	h := harness.NewFake(nil)
	h.Work = []string{"/w/doc"}
	return sio.IO{Files: tree, VCS: g, Harness: h, Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}, tree
}

// guardWrite gives the guard's answer to a write of p by the tool (Write, or Bash with a redirect).
func guardWrite(x sio.IO, tool, p string) cli.Answer {
	args, _ := json.Marshal(map[string]string{"file_path": p, "content": "x"})
	if tool == "Bash" {
		args, _ = json.Marshal(map[string]string{"command": "echo x > " + p})
	}
	return Guard(x, sio.Event{Kind: "pre-tool", Name: tool, Cwd: "/w/proj", Args: string(args)})
}

// #2943: a write into another repository is judged by that repository: any repository lets it through, an SE project
// refuses a write to its settings as its own guard does. A folder in no repository passes when the harness names it
// as a working folder of the session; /etc stays refused.
func TestGuardOutsideJudgedByItsRepository(t *testing.T) {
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
			if got := kind(guardWrite(x, tool, c.p)); got != c.want {
				t.Errorf("%s %s: %s, want %s", tool, c.p, got, c.want)
			}
		}
	}
	a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: `{"command": "cd /w/flow && echo x > src/b.go"}`})
	if a.Kind != cli.Done {
		t.Errorf("a cd into the second repository: %+v", a)
	}
	a = guardWrite(x, "Write", "/etc/hosts")
	if !strings.Contains(a.Note.Remedy, "guard.files.outside") {
		t.Errorf("the remedy names no switch: %+v", a.Note)
	}
}

// The repository of the target judges a write, also when the call's own folder is no SE project (a foreign repository,
// or none): the settings of an SE project stay the person's. All other calls there pass, and SE writes nothing (C13).
func TestGuardFromAForeignFolder(t *testing.T) {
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
			{"/etc/hosts", "allow"},
		} {
			for _, tool := range []string{"Write", "Bash"} {
				if got := kind(guardWrite(x, tool, c.p)); got != c.want {
					t.Errorf("repo %v: %s %s: %s, want %s", repo, tool, c.p, got, c.want)
				}
			}
		}
		for line, want := range map[string]string{"cp x ../other/se.yaml": "refuse C04", "cd /w/other && cp /tmp/x se.yaml": "refuse C04",
			"git push -f": "allow", "se hook prompt": "allow"} {
			args, _ := json.Marshal(map[string]string{"command": line})
			if got := kind(Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})); got != want {
				t.Errorf("repo %v: %s: %s, want %s", repo, line, got, want)
			}
		}
		if _, err := tree.Read(".se/op.log"); err == nil {
			t.Error("the guard wrote the op log in a foreign project")
		}
	}
}

// #2943: the rule is the sentinel rule files.outside; its level guard.files.outside in se.yaml switches it: off lets
// every write through (logged), warn lets it through with a warning. A level that is no level is block. A refusal of
// the lists (the project's settings) stays whatever the level.
func TestGuardOutsideLevel(t *testing.T) {
	setting := func(v string) string {
		return "components:\n  se:\n    config:\n      checks:\n        guard.files.outside: {value: " + v + ", why: a test}\n"
	}
	x, tree := outsideWorld(t, setting(`"off"`))
	for _, p := range []string{"/etc/hosts", "/w/a.md"} {
		if a := guardWrite(x, "Bash", p); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("off: %s: %+v", p, a)
		}
	}
	if a := guardWrite(x, "Write", "/w/proj/se.yaml"); kind(a) != "refuse C04" {
		t.Errorf("off: the project's settings: %+v", a)
	}
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "allowed\tguard.files.outside off: /etc/hosts is outside the repository") {
		t.Errorf("off: the op log has no line of the let-through:\n%s", b)
	}

	x, tree = outsideWorld(t, setting("warn"))
	a := guardWrite(x, "Write", "/etc/hosts")
	if a.Kind != cli.Done || len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "guard.files.outside warns") ||
		!strings.Contains(a.Warnings[0].Cause, "/etc/hosts is outside the repository") {
		t.Errorf("warn: %+v", a)
	}
	if b, _ := tree.Read(".se/op.log"); !strings.Contains(string(b), "warned\tmodule=files\tentry=outside the repository") {
		t.Errorf("warn: the op log has no warning:\n%s", b)
	}

	for _, v := range []string{"block", "loud"} {
		x, _ = outsideWorld(t, setting(v))
		if a := guardWrite(x, "Write", "/etc/hosts"); kind(a) != "refuse Q16" {
			t.Errorf("%s: %+v", v, a)
		}
	}
	x, _ = outsideWorld(t, "guard.files.outside: \"off\"\n") // a module's key at the top of se.yaml does not apply
	if a := guardWrite(x, "Write", "/etc/hosts"); kind(a) != "refuse Q16" {
		t.Errorf("a key at the top: %+v", a)
	}
}

// #2943: the chat layer sets the level for one chat.
func TestGuardOutsideLevelOfTheChat(t *testing.T) {
	x, tree := outsideWorld(t, "{}\n")
	if err := tree.Seed(".se/sessions/c1.yaml", []byte("guard.files.outside: {value: \"off\", why: a test}\n")); err != nil {
		t.Fatal(err)
	}
	if err := tree.Seed(".se/sessions/c2.yaml", []byte("guard.files.outside: \"off\"\n")); err != nil { // no reason: not in force
		t.Fatal(err)
	}
	args := `{"file_path": "/etc/hosts", "content": "x"}`
	if a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Write", Chat: "c1", Args: args}); a.Kind != cli.Done {
		t.Errorf("chat c1: %+v", a)
	}
	if a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Write", Chat: "c2", Args: args}); kind(a) != "refuse Q16" {
		t.Errorf("chat c2: %+v", a)
	}
}

// #2943: the checks manifest declares files.outside, so guard.files.outside is a setting with the levels off, warn
// and block, default block.
func TestOutsideIsASentinelRule(t *testing.T) {
	fsys, root := resolve.Builtin()
	ms, err := resolve.Load(fsys, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range ms {
		for _, r := range m.Sentinel {
			if r.Name == outside {
				if m.Element != "checks" || r.Level != "block" || len(r.Match) > 0 {
					t.Errorf("rule %+v of %s", r, m.Element)
				}
				return
			}
		}
	}
	t.Errorf("no manifest declares the sentinel rule %s", outside)
}

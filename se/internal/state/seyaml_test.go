package state

import (
	"strings"
	"testing"

	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/io/vcs"
	"se/internal/resolve"
	st "se/internal/settings"
)

// T2 (ST1.5, DEC-U13, DEC-U66): se.yaml marks an SE project; a folder with only se.toml is foreign.
func TestSeYamlMarksTheProject(t *testing.T) {
	x, tree, _ := project(t, "work")
	if m := Mode(x); m != "SE" {
		t.Fatalf("with se.yaml: %s", m)
	}
	_ = tree.Remove("se.yaml", st.ModuleName)
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	if m := Mode(x); m != "foreign" {
		t.Fatalf("with only se.toml: %s", m)
	}
	_ = tree.Seed("se.yaml", []byte("runme:\n  run: node $here/x.js\n"))
	if m := Mode(x); m != "foreign" {
		t.Fatalf("with only the section of another tool: %s", m)
	}
}

// T3 (ST1.5): the layers read se.yaml, nested and dotted keys; the chat file .se/sessions/<chat>.yaml beats it.
func TestLayersReadSeYaml(t *testing.T) {
	x, tree, _ := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("rule:\n  chk-035:\n    level: warning\nlearn.retro_every: 10\n"))
	in := Read(x, schema, "")
	if v, err := in.Get("rule.chk-035.level"); err != nil || v != (Value{"warning", "project"}) {
		t.Fatalf("nested: %+v %v", v, err)
	}
	if v, err := in.Get("learn.retro_every"); err != nil || v != (Value{10, "project"}) {
		t.Fatalf("dotted: %+v %v", v, err)
	}
	_ = tree.Seed(".se/sessions/c1.yaml", []byte("learn.retro_every: 5\n"))
	if v, err := Read(x, schema, "c1").Get("learn.retro_every"); err != nil || v != (Value{5, "chat"}) {
		t.Fatalf("chat: %+v %v", v, err)
	}
}

// T4 (ST1.5): se cfg set --project writes se.yaml; ST1.1's reader gives the value back; a nested key is changed
// where it is, and the comments stay.
func TestSetWritesSeYaml(t *testing.T) {
	x, tree, g := project(t, "work")
	_ = tree.Seed("se.yaml", []byte("# the team agreed\nrule:\n  chk-035:\n    level: warning # for now\n"))
	if _, err := g.CommitAll("hand", false); err != nil {
		t.Fatal(err)
	}
	for _, kv := range [][2]string{{"rule.chk-035.level", "error"}, {"learn.retro_every", "12"}} {
		if a := Config(x, schema, []string{"set", kv[0], kv[1], "--project", "--reason", "r"}); a.Kind != cli.Done {
			t.Fatalf("set %s: %+v", kv[0], a)
		}
	}
	b, err := tree.Read("se.yaml")
	if err != nil {
		t.Fatal(err)
	}
	got, probs := st.ParseProject(b)
	if len(probs) > 0 || got["rule.chk-035.level"].Value != "error" || got["learn.retro_every"].Value != 12 {
		t.Fatalf("se.yaml %q: %+v %v", b, got, probs)
	}
	if s := string(b); !strings.Contains(s, "# the team agreed") || !strings.Contains(s, "# for now") || !strings.Contains(s, "  chk-035:") {
		t.Fatalf("layout lost: %q", s)
	}
	if _, err := tree.Read("se.toml"); err == nil {
		t.Fatal("se.toml written")
	}
}

// T5 (ST1.5): se new makes se.yaml and no se.toml.
func TestNewWritesSeYaml(t *testing.T) {
	fs := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local})
	x := sio.IO{Files: fs, VCS: vcs.NewFake(fs)}
	if a := New(x, cli.Term{}, false, []string{"p"}); a.Kind != cli.Done {
		t.Fatalf("se new: %+v", a)
	}
	if b, err := fs.Read("se.yaml"); err != nil || sio.MarkOf(b) != sio.Marked || !strings.Contains(string(b), "  name: p\n") { // an empty folder: the project is made there
		t.Fatalf("se.yaml %q %v; want the key project: with the name", b, err)
	}
	if _, err := fs.Read("se.toml"); err == nil {
		t.Fatal("se.toml written")
	}
}

// C13: se new in a repository whose se.yaml is of another tool, or older than the mark, adds the key project: and keeps
// the rest. A second se new changes nothing.
func TestNewMarksASeYaml(t *testing.T) {
	for _, old := range []string{"", "{}\n", "# my project\n{}\n", "# my project\n\n{ } # none yet\n# end", "---\n{}\n", "runme:\n  run: x # mine", "# older\nlearn.retro_every: 10\n"} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Repo: "/w/Demo: x"})
		g := vcs.NewFake(tree)
		g.Init("main")
		x := sio.IO{Files: tree, VCS: g, Dir: "/w/Demo: x/sub"}
		_ = tree.Seed("se.yaml", []byte(old))
		if a := New(x, cli.Term{}, false, nil); a.Kind != cli.Done || !strings.Contains(a.Result, "wrote se.yaml") {
			t.Fatalf("%q: %+v", old, a)
		}
		b, _ := tree.Read("se.yaml")
		got, probs := st.ParseProject(b)
		if sio.MarkOf(b) != sio.Marked || got["project.name"].Value != "Demo: x" || len(probs) > 0 ||
			!strings.Contains(old, "}") && !strings.HasPrefix(string(b), old) || strings.Count(string(b), "#") != strings.Count(old, "#") {
			t.Errorf("%q: se.yaml %q %v", old, b, probs)
		}
		if a := New(x, cli.Term{}, false, nil); !strings.Contains(a.Result, "nothing is missing") {
			t.Errorf("%q: the second se new: %+v", old, a)
		}
	}
}

// C13: where the lines of the key project: would not be read, or would break the file, se new refuses and writes nothing.
func TestNewRefusesASeYamlItCannotMark(t *testing.T) {
	for _, old := range []string{"learn.retro_every: 10\n...\n", "{learn.retro_every: 10}\n", "--- {}\n"} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Repo: "/w/demo"})
		g := vcs.NewFake(tree)
		g.Init("main")
		_ = tree.Seed("se.yaml", []byte(old))
		a := New(sio.IO{Files: tree, VCS: g, Dir: "/w/demo"}, cli.Term{}, false, nil)
		var out, errs strings.Builder
		a.Write("se new", &out, &errs)
		if a.Kind != cli.Refusal || !strings.Contains(errs.String(), "remedy: add the key project: to se.yaml by hand, and in it name: demo") {
			t.Errorf("%q: %q", old, errs.String())
		}
		if b, _ := tree.Read("se.yaml"); string(b) != old {
			t.Errorf("%q: se new wrote %q", old, b)
		}
		if _, err := tree.Read(".gitignore"); err == nil {
			t.Errorf("%q: se new wrote .gitignore", old)
		}
	}
}

// C13: in a linked work tree the project has the name of the repository's main folder, not of the work tree.
func TestNewInALinkedWorkTree(t *testing.T) {
	for _, c := range []struct{ what, git, want string }{
		{"a work tree beside the main one", "gitdir: /w/main/.git/worktrees/lane-7\n", "main"},
		{"a bare repository", "gitdir: /w/app.git/worktrees/lane-7\n", "app"},
		{"a bare repository in the project's folder", "gitdir: /w/app/.bare/worktrees/lane-7\n", "app"},
		{"a submodule", "gitdir: ../.git/modules/x\n", "lane-7"},
	} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Repo: "/w/lane-7"})
		g := vcs.NewFake(tree)
		g.Init("main")
		if err := tree.Seed(".git", []byte(c.git)); err != nil {
			t.Fatal(err)
		}
		if a := New(sio.IO{Files: tree, VCS: g, Dir: "/w/lane-7/sub"}, cli.Term{}, false, nil); a.Kind != cli.Done {
			t.Fatalf("%s: %+v", c.what, a)
		}
		b, _ := tree.Read("se.yaml")
		if got, _ := st.ParseProject(b); got["project.name"].Value != c.want {
			t.Errorf("%s: se.yaml %q; want the name %s", c.what, b, c.want)
		}
	}
}

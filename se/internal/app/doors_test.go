package app

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"se/internal/checks"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/files"
	"se/internal/io/files/filerules"
	"se/internal/io/vcport"
	"se/internal/io/vcs"
	"se/internal/land"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/vc"
)

// In a project that se-flow manages, a card's work goes into the default branch by one door: the merge job of the flow,
// after the person's yes. This file is the table of SE's own doors to a remote, each on real Git with a bare remote. The
// Git commands of an agent are the sentinel's: TestSentinelFlow in se/internal/sentinel.

// flowProject is a project that se-flow manages, in a clone of a bare remote, on the card's branch work/12 with one
// commit. git runs Git in the clone, in any folder with -C.
type flowProject struct {
	x   doorset.IO
	far string // the folder of the remote
	git func(args ...string) string
}

// at gives the commit of the remote's branch; "" when the remote has none.
func (p flowProject) at(branch string) string {
	id, _, _ := strings.Cut(p.git("ls-remote", p.far, "refs/heads/"+branch), "\t")
	return id
}

// commit writes the file and commits it.
func (p flowProject) commit(t *testing.T, name, text string) {
	t.Helper()
	p.write(t, name, text)
	p.git("add", "-A")
	p.git("commit", "-qm", "docs: "+name)
}

func (p flowProject) write(t *testing.T, name, text string) {
	t.Helper()
	f := filepath.Join(p.x.Dir, filepath.FromSlash(name))
	if err := errors.Join(os.MkdirAll(filepath.Dir(f), 0o700), os.WriteFile(f, []byte(text), 0o600)); err != nil {
		t.Fatal(err)
	}
}

func newFlowProject(t *testing.T, flow bool) flowProject {
	t.Helper()
	x, _ := world(t, true)
	tmp := t.TempDir()
	dir, far := filepath.Join(tmp, "proj"), filepath.Join(tmp, "far.git")
	env := append(slices.DeleteFunc(os.Environ(), func(kv string) bool { return strings.HasPrefix(kv, "GIT_") }),
		"GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	p := flowProject{far: far, git: func(args ...string) string {
		c := exec.Command("git", args...)
		c.Dir, c.Env = dir, env
		b, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v %s", args, err, b)
		}
		return strings.TrimSpace(string(b))
	}}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	real := &vcs.Real{Dir: dir}
	t.Cleanup(func() { _ = real.Close() })
	x.VCS, x.Dir = real, dir
	x.Files = files.Real{Root: dir, Rules: filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Temp: tmp}}
	p.x = x
	p.git("init", "-q", "--bare", "-b", "main", far)
	p.git("init", "-q", "-b", "main")
	p.git("config", "user.name", "t")
	p.git("config", "user.email", "t@example.com")
	p.git("remote", "add", "origin", far)
	p.write(t, ".gitignore", "/.se/*\n!/.se/releases/\n")
	if flow {
		p.write(t, ".flow/flow.html", "the tool of the flow\n")
	}
	p.commit(t, "se.yaml", "project: {}\n")
	p.git("push", "-q", "-u", "origin", "main")
	p.git("checkout", "-qb", "work/12")
	p.commit(t, "docs/a.md", "# A\n")
	return p
}

// One line for each door. The remote's main stays where it is, whatever the answer is.
func TestFlowDoors(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: set SE_REAL=1")
	}
	push := func(want int, says ...string) func(t *testing.T, p flowProject) {
		return func(t *testing.T, p flowProject) {
			t.Helper()
			code, out, errs := run(p.x, "", "push")
			for _, s := range says {
				if code != want || !strings.Contains(out+errs, s) {
					t.Errorf("se push: %d %q %q; want %d and %q", code, out, errs, want, s)
				}
			}
		}
	}
	for _, d := range []struct {
		door string
		do   func(t *testing.T, p flowProject)
		main bool // the door may move the main of this folder; the remote's main never moves
	}{
		{door: "se push on the card's branch pushes that branch and names the hand-in", do: func(t *testing.T, p flowProject) {
			push(0, "to work/12", "origin/work/12 holds every commit of work/12", "next: ", "mcp__flow__push")(t, p)
			if got, want := p.at("work/12"), p.git("rev-parse", "HEAD"); got != want {
				t.Errorf("work/12 of the remote is %q, want %s", got, want)
			}
			if on := p.git("branch", "--show-current"); on != "work/12" {
				t.Errorf("on %s", on)
			}
			push(0, "nothing to push", "next: ")(t, p) // again: the hand-in is still what comes next
		}},
		{door: "se_push, the agent's tool", do: func(t *testing.T, p flowProject) {
			if text, isErr := callTool(t, p.x, "se_push", `{}`); isErr || !strings.Contains(text, "mcp__flow__push") {
				t.Errorf("se_push: %q", text)
			}
			if p.at("work/12") != p.git("rev-parse", "HEAD") {
				t.Error("the remote does not hold the work")
			}
		}},
		{door: "the push to dev that se push calls", do: func(t *testing.T, p flowProject) {
			if a := land.Push(p.x, schema(), ""); a.Kind != cli.Done || !strings.Contains(a.Result, "to work/12") {
				t.Errorf("%+v", a)
			}
		}},
		{door: "se push with uncommitted changes pushes the commits, and the changes stay", do: func(t *testing.T, p flowProject) {
			p.write(t, "docs/a.md", "# A\n\nMore.\n")
			push(0, "to work/12", "docs/a.md")(t, p)
			if s := p.git("status", "--porcelain"); s != "M docs/a.md" {
				t.Errorf("git status: %q", s)
			}
		}},
		{door: "se push after another commit on the card's branch of the remote", do: func(t *testing.T, p flowProject) {
			p.git("push", "-q", "origin", "work/12")
			p.git("commit", "-q", "--amend", "-m", "another commit")
			before := p.at("work/12")
			push(2, "origin/work/12 has commits that work/12 lacks", "git merge origin/work/12")(t, p)
			if p.at("work/12") != before {
				t.Error("the push overwrote the remote")
			}
		}},
		{door: "se push after main moved on takes the new main into its checks, and leaves both branches as they are", do: func(t *testing.T, p flowProject) {
			head := p.git("rev-parse", "HEAD")
			p.git("checkout", "-q", "main")
			p.commit(t, "docs/b.md", "# B\n")
			p.git("push", "-q", "origin", "main")
			p.git("reset", "-q", "--hard", "HEAD~1")
			p.git("checkout", "-q", "work/12")
			local := p.git("rev-parse", "main")
			push(0, "to work/12")(t, p)
			if p.at("work/12") != head || p.git("rev-parse", "main") != local {
				t.Error("se push moved more than work/12 of the remote")
			}
		}},
		{door: "se push of work that conflicts with the main of the remote", do: func(t *testing.T, p flowProject) {
			p.git("checkout", "-q", "main")
			p.commit(t, "docs/a.md", "# Another A\n")
			p.git("commit", "-q", "--amend", "-m", "docs: another A")
			p.git("push", "-q", "origin", "main")
			p.git("reset", "-q", "--hard", "HEAD~1")
			p.git("checkout", "-q", "work/12")
			push(2, "merge conflict with origin/main in docs/a.md", "merge origin/main into work/12")(t, p)
			if at := p.at("work/12"); at != "" {
				t.Errorf("work/12 is on the remote: %s", at)
			}
		}},
		{door: "se push of a handover", do: func(t *testing.T, p flowProject) {
			p.commit(t, "HANDOVER.md", "# Private\n")
			push(2, "a handover")(t, p)
			if at := p.at("work/12"); at != "" {
				t.Errorf("work/12 is on the remote: %s", at)
			}
		}},
		{door: "se push on main", main: true, do: func(t *testing.T, p flowProject) {
			p.git("checkout", "-q", "main")
			p.git("merge", "-q", "work/12") // a person did it by hand
			push(2, "you are on main", "git switch -c work/<id>")(t, p)
		}},
		{door: "se push on a branch of no card", do: func(t *testing.T, p flowProject) {
			p.git("checkout", "-qb", "side")
			push(2, "you are on side", "git switch -c work/<id>")(t, p)
			if at := p.at("side"); at != "" {
				t.Errorf("side is on the remote: %s", at)
			}
		}},
		{door: "se push on a branch from before the flow", do: func(t *testing.T, p flowProject) {
			p.git("rm", "-qr", ".flow")
			p.git("commit", "-qm", "without the tool")
			push(0, "to work/12", "next: ")(t, p)
		}},
		{door: "se push with no remote merges nothing here", do: func(t *testing.T, p flowProject) {
			p.git("remote", "remove", "origin")
			push(2, "no remote", "git remote add origin")(t, p)
		}},
		{door: "se release-run merges main into release, here only", do: func(t *testing.T, p flowProject) {
			if a := releaseRun(p.x, nil, cli.Term{}); a.Kind != cli.Done {
				t.Errorf("%+v", a)
			}
			if at := p.at("release"); at != "" {
				t.Errorf("release is on the remote: %s", at)
			}
		}},
		{door: "se release with a person's yes pushes release, and never main", do: func(t *testing.T, p flowProject) {
			var out strings.Builder
			if a := land.Release(p.x, schema(), cli.Term{In: strings.NewReader("y\n"), Out: &out, Err: &out}); a.Kind != cli.Done || !strings.Contains(a.Result, "pushed release") {
				t.Errorf("%+v %s", a, out.String())
			}
			if p.at("release") == "" {
				t.Error("no release on the remote")
			}
			p.git("merge-base", "--is-ancestor", "main", "release")
			if out := p.git("log", "--format=%s", "release"); strings.Contains(out, "docs: docs/a.md") {
				t.Errorf("the release holds the card's work: %s", out)
			}
		}},
		{door: "se release sends its files to a branch of their own, and never to main", main: true, do: func(t *testing.T, p flowProject) {
			p.x.Temp = t.TempDir()
			fs := p.x.Files.(files.Real)
			fs.Temp = p.x.Temp
			p.x.Files = fs
			p.x.Folder = func(d string) sio.Files {
				return files.Real{Root: d, Rules: filerules.Rules{Owners: filerules.Owners{filerules.Root: "sentinel"}}}
			}
			p.x.Repository = func(d string) vcport.VersionControl { return vcs.Beside(p.x.Dir, d) }
			p.git("checkout", "-q", "main")
			for _, place := range []string{"origin#main", "origin#pages"} {
				p.commit(t, "se.yaml", "project: {}\ncomponents: {se: {config: {sentinel: {release.artifacts: docs, release.places: \""+place+"\"}}}}\n")
				p.commit(t, "docs/"+strings.TrimPrefix(place, "origin#")+".md", "# Text\n")
				main := p.at("main")
				var out strings.Builder
				a := land.Release(p.x, schema(), cli.Term{In: strings.NewReader("y\n"), Out: &out, Err: &out})
				if refused := place == "origin#main"; refused != (a.Kind == cli.Refusal) || refused != (p.at("pages") == "") || p.at("main") != main {
					t.Errorf("%s: %+v %s", place, a, out.String())
				}
			}
			if out := p.git("--git-dir", p.far, "log", "--format=%s %an", "pages"); out != "release v0.1.0 t" {
				t.Errorf("the branch pages: %s", out)
			}
		}},
		{door: "the ask vc/read, the one that a program answers over Git, writes nothing", do: func(t *testing.T, p flowProject) {
			head := p.git("rev-parse", "HEAD")
			for _, args := range []map[string]any{
				{"op": "push", "branch": "main", "expect": head}, {"op": "merge", "branch": "work/12", "into": "main"},
			} {
				b, err := msg.Encode(&msg.Request{Type: "request", V: msg.Version("request"), Kind: "vc/read", Args: args, Actor: "agent", Session: "c1"})
				if err != nil {
					t.Fatal(err)
				}
				if m, err := vc.Serve(p.x.VCS, b); err == nil {
					t.Errorf("vc/read %v answers %+v", args, m)
				}
			}
		}},
		{door: "the checks of a push judge and merge nothing", do: func(t *testing.T, p flowProject) {
			if r, err := checks.Blocking(p.x, []string{"README.md"}); err != nil || len(r.Blocking) > 0 {
				t.Errorf("%+v %v", r, err)
			}
		}},
		{door: "the checkpoint of a step on main", do: func(t *testing.T, p flowProject) {
			p.git("checkout", "-q", "main")
			p.write(t, "docs/need.md", "# Need\n")
			if code, out, errs := run(p.x, "", "need"); code == 0 || !strings.Contains(out+errs, "the merge of the flow") {
				t.Errorf("se need: %d %q %q", code, out, errs)
			}
		}},
	} {
		t.Run(d.door, func(t *testing.T) {
			p := newFlowProject(t, true)
			before := p.git("rev-parse", "main")
			d.do(t, p)
			if out := p.git("--git-dir", p.far, "log", "--format=%s", "main"); strings.Contains(out, "docs: docs/a.md") || strings.Contains(out, "to dev") {
				t.Errorf("the remote's main holds the card's work: %s", out)
			}
			if now := p.git("rev-parse", "main"); !d.main && now != before {
				t.Errorf("main here moved from %s to %s", before, now)
			}
		})
	}
}

// Without the flow, se push stays the way into the default branch.
func TestPushWithoutTheFlow(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real git: set SE_REAL=1")
	}
	p := newFlowProject(t, false)
	if code, out, errs := run(p.x, "", "push"); code != 0 || !strings.Contains(out, "to main") || strings.Contains(out, "mcp__flow__push") {
		t.Errorf("se push: %d %q %q", code, out, errs)
	}
	if out := p.git("--git-dir", p.far, "log", "--format=%s", "main"); !strings.Contains(out, "docs: docs/a.md") {
		t.Errorf("the remote's main: %s", out)
	}
}

// No other code of SE sends commits to a remote or moves a branch: a new caller of these calls of Git needs a line in
// TestFlowDoors, and then a name here. RUNME takes a new version of a tool and never sends one.
func TestFlowDoorsAreAll(t *testing.T) {
	calls := regexp.MustCompile(`\.(Push|PushWithLease|FastForward|MergeInto)\(`)
	var got []string
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return err
		}
		b, err := os.ReadFile(p)
		if calls.Match(b) {
			got = append(got, strings.TrimPrefix(filepath.ToSlash(p), "../"))
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"gate/doors.go", // the door itself, for the modules that name it
		"land/dev.go", "land/release.go", "land/tree.go", "land/work.go",
		"release/merge.go",
		"release/place.go", // a branch for the files of a release alone: land/publish.go refuses the ones with work
		"vc/gatepush.go",   // no program calls it (cmd/se/testdata/unreached.yaml)
		"vc/serve.go",      // vc/write: no program answers it (the same file)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the files that push or move a branch: %q, want %q", got, want)
	}
	b, err := os.ReadFile("../../../RUNME.cmd")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "git push") {
		t.Error("RUNME.cmd pushes")
	}
}

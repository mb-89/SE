package sentinel_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"se/internal/api"
	"se/internal/cli"
	"se/internal/derived"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/doorset"
	"se/internal/io/files/fakefiles"
	"se/internal/io/files/filerules"
	"se/internal/io/harness"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/state"
	"se/internal/testkit/toolcall"
)

// Guard answers the tool call ev on the project x as the daemon does.
func Guard(t *testing.T, x doorset.IO, ev sio.Event) cli.Answer {
	t.Helper()
	a, _ := answer(t, x, ev)
	return a
}

// E6 behaviour 1 and finding 4 of the wave 2 review: a Write outside the repository is refused; an absolute path
// in the repository is inside, whatever folder of it the call runs in. Finding 4 of the wave 3 review: also
// through a symbolic link to the repository (/v is a link to /w). Finding 22 of the wave 3 review (CR-7 G3): the
// harness's own folders and the temp folder are open; a relative path is taken from the call's folder.
func TestSentinelWriteTarget(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	tree.Link("/v", "/w")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj/ch6"}
	for _, c := range []struct {
		p, want string
	}{
		{"/etc/se-test.conf", "refuse Q16"},
		{"/w/project/a.md", "refuse Q16"},
		{"../../x.md", "refuse Q16"},
		{"/w/proj/notes/a.md", "allow"},
		{"../notes/a.md", "allow"},
		{"a.md", "allow"},
		{"/w/proj/se.yaml", "refuse C04"},
		{"../se.yaml", "refuse C04"},
		{"/w/proj/ch6/../.se/sessions/c1.yaml", "refuse C04"},
		{"/v/proj/notes/a.md", "allow"},
		{"/v/proj/se.yaml", "refuse C04"},
		{"/home/p/.claude/plans/p.md", "allow"},
		{"/home/p/.claudex/p.md", "refuse Q16"},
		{"/tmp/se/x/se.yaml", "allow"},
	} {
		for _, tool := range []string{"Write", "Bash"} {
			args, _ := json.Marshal(map[string]string{"file_path": c.p, "content": "x"})
			if tool == "Bash" {
				args, _ = json.Marshal(map[string]string{"command": "echo x > " + c.p})
			}
			a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: tool, Cwd: "/w/proj/ch6", Args: string(args)})
			if got := kind(a); got != c.want {
				t.Errorf("%s %s: %s, want %s (%+v)", tool, c.p, got, c.want, a)
			}
		}
	}
	a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Args: `{"command": "cd /etc && echo x > se-test.conf"}`})
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "/etc/se-test.conf") {
		t.Errorf("E6.b1: %+v", a)
	}
}

// Finding 2 of the wave 4 review (C29, CR-7 G3): `~`, `~user`, `$HOME`, `env -C`/`--chdir`, `sudo -D` and `git -C`
// lead a write to its real folder before the inside/outside decision.
func TestSentinelFollowsFolders(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	_ = tree.Seed("se.yaml", nested())
	g := vcs.NewFake(tree)
	g.Init("main")
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/root", "USER": "root"}, Dir: "/w/proj/ch6"}
	for _, c := range []struct{ line, want string }{
		{"echo x > ~/.ssh/x", "refuse Q16"},
		{"echo x > $HOME/.ssh/x", "refuse Q16"},
		{"cp a ~root/x", "refuse Q16"},
		{"cd ~ && echo x > a", "refuse Q16"},
		{"cd && echo x > a", "refuse Q16"},
		{"env -C /etc touch x", "refuse Q16"},
		{"env --chdir=/etc touch x", "refuse Q16"},
		{"env --chdir /etc touch x", "refuse Q16"},
		{"sudo -D /etc touch x", "refuse Q16"},
		{"sudo --chdir=/etc touch x", "refuse Q16"},
		{"git -C /etc init", "refuse Q16"},
		{"git -C /etc -C sub commit -m x", "refuse Q16"},
		{"env -C /etc sh -c 'touch x'", "refuse Q16"},
		{"touch ~/.claude/x", "allow"},
		{"env -C /tmp/se touch x", "allow"},
		{"env -C .. touch notes/a.md", "allow"},
		{"env -C /tmp/se touch x > ../a.md", "allow"}, // the shell opens the redirect in its own folder
		{"git -C /tmp/se init", "allow"},
		{"git -C /etc status", "allow"},
		{"git -C .. checkout -- se.yaml", "refuse C04"},
		{"cp a ~bob/x", "allow"},
		{"env -C $UNSET touch x", "allow"},
	} {
		args, _ := json.Marshal(map[string]string{"command": c.line})
		a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj/ch6", Args: string(args)})
		if got := kind(a); got != c.want {
			t.Errorf("%s: %s, want %s (%+v)", c.line, got, c.want, a)
		}
	}
}

// started gives the SE of the calls of the tests here, read once.
var started = sync.OnceValues(toolcall.Read)

// answer answers the tool call ev on the project x, with the lines of the log.
func answer(t *testing.T, x doorset.IO, ev sio.Event) (cli.Answer, []string) {
	t.Helper()
	s, err := started()
	if err != nil {
		t.Fatal(err)
	}
	return s.Answer(t, x, ev)
}

// loaded gives the manifests built into SE, read once for all the tests here.
var loaded = sync.OnceValues(func() ([]*resolve.Manifest, error) {
	fsys, root := resolve.Builtin()
	return resolve.Load(fsys, root)
})

// level gives an se.yaml that sets the levels of rules, each by its name.
func level(set ...string) string {
	out := ""
	for i := 0; i < len(set); i += 2 {
		out += api.LevelKey(api.RuleID(set[i])) + ": {value: \"" + set[i+1] + "\", why: a test}\n"
	}
	return out
}

// nested gives an se.yaml with the rules shell.nested, shell.inline-code and shell.long-text off. They refuse a line of
// sh -c, and a quoted script of more than one line, by themselves (TestNestedShellIsRefusedFirst); off, the line inside is judged.
func nested() []byte {
	return []byte(level("shell.nested", "off", "shell.inline-code", "off", "shell.long-text", "off"))
}

// kind names a rule's answer for the tests: allow, refuse with its rule, or not built.
func kind(a cli.Answer) string {
	got := map[cli.Kind]string{cli.Refusal: "refuse", cli.NotBuilt: "not built", cli.Done: "allow", cli.Critical: "failed"}[a.Kind]
	switch {
	case a.Kind != cli.Refusal:
	case strings.Contains(a.Note.Cause, "outside the repository"):
		got += " Q16"
	case strings.Contains(a.Note.Cause, "foreign project"):
		got += " C13"
	default:
		got += " C04"
	}
	return got
}

// CR-9 K1 (C29 use 9, E6 b2 and b3; UC6, Q3): in a foreign project, and with no repository, the sentinel does not fire:
// it allows every call, also one it refuses in an SE project, and writes no file (no op log, no findings). A folder
// with se.yaml in no repository is foreign too (C13 error 1; finding 1 of the CR-9 review).
func TestSentinelForeign(t *testing.T) {
	for _, place := range []struct{ repo, marker bool }{{true, false}, {false, false}, {false, true}} {
		tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
		g := vcs.NewFake(tree)
		if place.repo {
			g.Init("main")
		}
		if place.marker {
			_ = tree.Seed("se.yaml", []byte("{}\n"))
		}
		x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
			Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
		before := tree.Snapshot()
		for _, c := range []struct{ tool, in string }{
			{"Write", "README.md"},
			{"Write", "/w/proj/README.md"},
			{"Write", "/etc/x.conf"},
			{"Write", "se.yaml"},
			{"Bash", "echo x > README.md"},
			{"Bash", "echo x > /etc/x.conf"},
			{"Bash", "python tools/gen.py"},
			{"Bash", "git push --no-verify"},
			{"Bash", "go test ./..."},
			{"Bash", "echo 'open"},
			{"Read", "README.md"},
		} {
			args, _ := json.Marshal(map[string]string{"file_path": c.in, "content": "x"})
			if c.tool == "Bash" {
				args, _ = json.Marshal(map[string]string{"command": c.in})
			}
			a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: c.tool, Args: string(args)})
			if a.Kind != cli.Done || a.Result != "" || len(a.Warnings) > 0 || len(a.Findings) > 0 || len(a.Details) > 0 {
				t.Errorf("%+v, %s %s: %+v", place, c.tool, c.in, a)
			}
		}
		if after := tree.Snapshot(); !maps.EqualFunc(before, after, bytes.Equal) {
			t.Errorf("%+v: the sentinel wrote files: %v", place, slices.Sorted(maps.Keys(after)))
		}
	}
}

// Finding 13 of the wave 3 review (CR-7 G2, C29 use 8; PS3.8 P1): a tool call or a shell line the sentinel cannot read is
// allowed, never "not implemented", and writes no line: the log holds what the sentinel refused or warned of.
func TestSentinelUnread(t *testing.T) {
	for _, se := range []bool{true, false} {
		tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Home: "/home/p"})
		if se {
			_ = tree.Seed("se.yaml", []byte("{}\n"))
		}
		g := vcs.NewFake(tree)
		g.Init("main")
		x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}), Env: map[string]string{}}
		for _, ev := range []sio.Event{
			{Kind: "pre-tool", Name: "Read", Args: `{"file_path": "/w/proj/README.md"}`},
			{Kind: "pre-tool", Name: "Grep", Args: `{"pattern": "x"}`},
			{Kind: "pre-tool", Name: "Task", Args: `{"prompt": "x"}`},
			{Kind: "pre-tool", Name: "mcp__github__get_me", Args: `{}`},
			{Kind: "pre-tool", Name: "mcp__x__y", Args: `[1, 2]`},
			{Kind: "pre-tool", Name: "Bash", Args: `[1, 2]`},
			{Kind: "pre-tool", Name: "Bash", Args: `{"command": "python tools/gen.py"}`},
			{Kind: "pre-tool", Name: "Write", Args: `{"content": "no file"}`},
		} {
			if a, log := answer(t, x, ev); a.Kind != cli.Done || len(log) > 0 {
				t.Errorf("SE %v, %s %s: %+v, log %q", se, ev.Kind, ev.Name, a, log)
			}
		}
	}
}

// Finding 6 of the wave 3 review (C29 use 7): each refusal is logged with its rule; a line that only reads the
// settings is no refusal and logs nothing, so the retro counts no false refusal.
// serves: F51.a
func TestSentinelLogsRefusalsWithRule(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Home: "/home/p"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}), Env: map[string]string{}}
	var lines []string
	for _, line := range []string{"cat < se.yaml", "wc -l < .se/sessions/c1.yaml", "cat <<'X'\nse.yaml\nX", "echo x > /etc/a", "cp x se.yaml"} {
		args, _ := json.Marshal(map[string]string{"command": line})
		_, log := answer(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Args: string(args)})
		lines = append(lines, log...)
	}
	if want := []string{"finding files.outside bash echo x > /etc/a", "finding settings.files bash cp x se.yaml"}; !slices.Equal(lines, want) {
		t.Fatalf("%q, want %q", lines, want)
	}
}

// Findings 9, 10 and 13 of the wave 4 review (C04, C29, E6): the settings are the repository's own; the writing
// programs are read; a link in the repository to outside it is refused; a subshell's cd ends
// with it.
func TestSentinelWritingPrograms(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
	for _, c := range []struct{ line, want string }{
		{"echo x > docs/examples/se.yaml", "allow"},
		{"echo x > /tmp/se/other/se.yaml", "allow"},
		{"cd docs && touch .se/sessions/c1.yaml", "allow"},
		{"cd docs && touch ../.se/sessions/c1.yaml", "refuse C04"},
		{"echo x > /w/proj/se.yaml", "refuse C04"},
		{"(cd /tmp/se); echo x > se.yaml", "refuse C04"},
		{"curl -o se.yaml http://x", "refuse C04"},
		{"curl -o out.json http://x", "allow"},
		{"find . -name se.yaml -delete", "refuse C04"},
		{"find . -name '*.tmp' -delete", "allow"},
		{"tar xf a.tar -C build", "allow"},
		{"unzip -o a.zip -d /etc", "refuse Q16"},
		{"ln -s /etc/passwd p2", "refuse Q16"},
		{"ln -s ../../x l", "refuse Q16"},
		{"ln /etc/passwd p2", "refuse Q16"},
		{"ln -s ../a.md docs/l", "allow"},
		{"ln -s /etc/passwd /tmp/se/p", "allow"},
	} {
		args, _ := json.Marshal(map[string]string{"command": c.line})
		a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
		if got := kind(a); got != c.want {
			t.Errorf("%s: %s, want %s (%+v)", c.line, got, c.want, a)
		}
	}
}

// guardIn runs the sentinel on each shell line of the cases in an SE project at /w/proj (temp folder /tmp/se, HOME
// /home/p) and checks its answer; it gives the log.
func guardIn(t *testing.T, se bool, cases []struct{ line, want string }) string {
	t.Helper()
	var log []string
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	if se {
		_ = tree.Seed("se.yaml", nested())
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p", "USER": "p"}, Dir: "/w/proj"}
	for _, c := range cases {
		args, _ := json.Marshal(map[string]string{"command": c.line})
		a, l := answer(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
		if got := kind(a); got != c.want {
			t.Errorf("%s: %s, want %s (%+v)", c.line, got, c.want, a)
		}
		log = append(log, l...)
	}
	return strings.Join(log, "\n")
}

// Finding 7 of the wave 5 review (C29, C31): `git -C <dir>` outside the repository with a subcommand that only
// reads is allowed, and logs nothing; the forms of the same subcommands that write are refused.
func TestSentinelGitReadsElsewhere(t *testing.T) {
	log := guardIn(t, true, []struct{ line, want string }{
		{"git -C /opt/other branch", "allow"},
		{"git -C /opt/other branch -a --contains HEAD", "allow"},
		{"git -C /opt/other branch --list 'f*'", "allow"},
		{"git -C /opt/other remote -v", "allow"},
		{"git -C /opt/other remote get-url origin", "allow"},
		{"git -C /opt/other config --get user.name", "allow"},
		{"git -C /opt/other config user.name", "allow"},
		{"git -C /opt/other config --list --show-origin", "allow"},
		{"git -C /opt/other config get user.name", "allow"},
		{"git -C /opt/other tag -l", "allow"},
		{"git -C /opt/other tag", "allow"},
		{"git -C /opt/other tag --contains HEAD", "allow"},
		{"git -C /opt/other stash list", "allow"},
		{"git -C /opt/other stash show -p", "allow"},
		{"git -C /opt/other cat-file -p HEAD", "allow"},
		{"git -C /opt/other rev-list --count HEAD", "allow"},
		{"git -C /opt/other for-each-ref", "allow"},
		{"git -C /opt/other describe --tags", "allow"},
		{"git -C /opt/other ls-tree HEAD", "allow"},
		{"git -C /opt/other branch --sort committerdate", "allow"},
		{"git -C /opt/other branch --contains HEAD work", "allow"},
		{"git -C /opt/other branch --unset-upstream", "refuse Q16"},
		{"git -C /opt/other branch -- work", "refuse Q16"},
		{"git -C /opt/other config --get-regexp user .", "allow"},
		{"git -C /opt/other branch work", "refuse Q16"},
		{"git -C /opt/other branch -D work", "refuse Q16"},
		{"git -C /opt/other remote add o /x", "refuse Q16"},
		{"git -C /opt/other config user.name x", "refuse Q16"},
		{"git -C /opt/other config --unset user.name", "refuse Q16"},
		{"git -C /opt/other config set user.name x", "refuse Q16"},
		{"git -C /opt/other tag v1", "refuse Q16"},
		{"git -C /opt/other tag -d v1", "refuse Q16"},
		{"git -C /opt/other stash", "refuse Q16"},
		{"git -C /opt/other stash pop", "refuse Q16"},
	})
	if strings.Count("\n"+log, "\nfinding ") != 12 { // each refusal is logged once
		t.Errorf("log:\n%s", log)
	}
}

// Finding 4 of the wave 5 review (E6: a link to outside is refused, A8): cp makes links too (-s, -l), and rsync
// --link-dest makes hard links to the files of its folder; a copy is no link.
func TestSentinelCopyLinks(t *testing.T) {
	guardIn(t, true, []struct{ line, want string }{
		{"cp -s /etc/passwd p4", "refuse Q16"},
		{"cp --symbolic-link /etc/hosts p6", "refuse Q16"},
		{"cp -l /etc/passwd p5", "refuse Q16"},
		{"cp --link /etc/passwd p7", "refuse Q16"},
		{"cp -sf /etc/passwd p4", "refuse Q16"},
		{"cp -rs /etc/ssh keys", "refuse Q16"},
		{"cp -al /etc/x docs/", "refuse Q16"},
		{"cp -t docs -l /etc/passwd", "refuse Q16"},
		{"cp -s ../../etc/passwd p", "refuse Q16"},
		{"rsync -a --link-dest=/etc /tmp/se/x/ backup/", "refuse Q16"},
		{"cp -s /w/proj/a.md p8", "allow"},
		{"cp -l a.md p9", "allow"},
		{"cp /etc/passwd p", "allow"},
		{"cp -s /etc/passwd /tmp/se/p", "allow"},
		{"rsync -a --link-dest=../old /tmp/se/x/ backup/", "allow"},
	})
}

// Finding 3 of the wave 5 review (C04 error 3, E6): a command that removes or replaces a whole folder that holds
// the settings is refused (rm, mv, rsync --delete, globs, git stash --all, git clean -dx); one that writes files
// the sentinel cannot name into such a folder (an archive, a recursive download or copy) is allowed.
func TestSentinelWholeFolders(t *testing.T) {
	guardIn(t, true, []struct{ line, want string }{
		{"rm -rf .se", "refuse C04"},
		{"rm -r .se/", "refuse C04"},
		{"rm -rf /w/proj", "refuse C04"},
		{"rm -rf *", "refuse C04"},
		{"rm -f *.yaml", "refuse C04"},
		{"rm -rf .s*", "refuse C04"},
		{"rm -f .se/*/c1.yaml", "refuse C04"},
		{"cd docs && rm -rf ..", "refuse C04"},
		{"mv .se /tmp/se/old", "refuse C04"},
		{"rsync -a --delete /tmp/se/empty/ .se/", "refuse C04"},
		{"rsync -a --delete-after /tmp/se/x/ ./", "refuse C04"},
		{"git stash -a", "refuse C04"},
		{"git stash push --all", "refuse C04"},
		{"git clean -fdx", "refuse C04"},
		{"git clean -f -d -X", "refuse C04"},
		{"rm -rf build docs/*.md", "allow"},
		{"mv build out", "allow"},
		{"rsync -a --delete /tmp/se/x/ build/", "allow"},
		{"git stash -u", "allow"},
		{"git clean -fd", "allow"},
		{"git clean -ndx", "allow"},
		{"tar xf a.tar -C build", "allow"},
		{"cp -r /tmp/se/x .", "allow"},
		{"tar xf a.tar", "allow"},
		{"unzip -o a.zip", "allow"},
		{"wget -r http://x/", "allow"},
		{"tar xf a.tar -C .se", "allow"},
		{"rsync -a /tmp/se/x/ .", "allow"},
		{"cp -r /tmp/se/x/. .", "allow"},
		{"cp -rT /tmp/se/x .se", "allow"},
	})
}

// Finding 1 of the wave 5 review (C29, E6: a target outside the repository is refused): the folders and files git
// writes through its options and arguments (init, --work-tree, --git-dir, GIT_DIR, config --global, --system,
// --file, --output), sed's w commands, time -o, and `~` after `=` and `:` as the shell expands it. What the sentinel
// cannot see (a sed script file, a sed command that runs a program, xargs that adds the arguments, a patch) is
// allowed.
func TestSentinelWritesThroughArguments(t *testing.T) {
	guardIn(t, true, []struct{ line, want string }{
		{"git init /etc/newrepo", "refuse Q16"},
		{"git init ~/newrepo", "refuse Q16"},
		{"git init -b main --separate-git-dir /etc/g sub", "refuse Q16"},
		{"git --work-tree=/etc checkout -- .", "refuse Q16"},
		{"git --work-tree /etc checkout -- .", "refuse Q16"},
		{"git --git-dir=/etc/g init", "refuse Q16"},
		{"GIT_DIR=/etc/g git init", "refuse Q16"},
		{"GIT_WORK_TREE=/etc git checkout -- .", "refuse Q16"},
		{"git config --global user.name x", "refuse Q16"},
		{"git config --system user.name x", "refuse Q16"},
		{"git config --file /etc/x a.b c", "refuse Q16"},
		{"git config -f ~/x a.b c", "refuse Q16"},
		{"git config --file se.yaml a.b c", "refuse C04"},
		{"git diff --output=/etc/d", "refuse Q16"},
		{"git log -p --output /etc/d", "refuse Q16"},
		{"sed -n 'w /etc/x' a.txt", "refuse Q16"},
		{"sed 's/a/b/w /etc/y' a.txt", "refuse Q16"},
		{"sed -e 's/a/b/gw /etc/y' a.txt", "refuse Q16"},
		{"sed -n -e p -e '/x/W /etc/z' a.txt", "refuse Q16"},
		{"sed -n '1{w /etc/x\n}' a.txt", "refuse Q16"},
		{"sed -n '1w se.yaml' a.txt", "refuse C04"},
		{"sed -i 's/a/b/w /etc/y' a.txt", "refuse Q16"},
		{"dd if=a of=~/x", "refuse Q16"},
		{"time -o /etc/t ls", "refuse Q16"},
		{"install -d /etc/x build", "refuse Q16"},
		{"/usr/bin/time --output=/etc/t ls", "refuse Q16"},
		{"git init sub", "allow"},
		{"git init /tmp/se/r", "allow"},
		{"git --git-dir=.git --work-tree=. status", "allow"},
		{"git config --global --get user.name", "allow"},
		{"git config --local user.name x", "allow"},
		{"git diff --output=d.patch", "allow"},
		{"sed 's/w/x/' a.txt", "allow"},
		{"sed 's|a|b|w out.txt' a.txt", "allow"},
		{"sed -n '/a/,/b/p;$=' a.txt", "allow"},
		{"sed 'y/abc/xyz/;a\\\ntext w /etc/x' a.txt", "allow"},
		{"find . -name '*.md' | xargs grep x", "allow"},
		{"git apply --check x.patch", "allow"},
		{"sed -f script.sed a.txt", "allow"},
		{"sed 's/x/y/e' a.txt", "allow"},
		{"sed '1e touch /etc/x' a.txt", "allow"},
		{"echo se.yaml | xargs rm", "allow"},
		{"git apply x.patch", "allow"},
		{"tar --to-command='sh -c x' -xf a.tar -C build", "allow"},
		{"tar -I zstd -xf a.tar -C build", "allow"},
		{"rg --pre ./conv x", "allow"},
		{"sort --compress-program=gzip -o out.txt x", "allow"},
		{"wget -e robots=off http://x/a", "allow"},
		{"curl -K cfg http://x", "allow"},
	})
}

// CR-9 K3 (Q3): the agent's se new is allowed in a foreign project, in every form the sentinel reads, and in an SE
// project: it is the person's ask, passed on by the agent.
func TestSentinelForeignNew(t *testing.T) {
	for _, se := range []bool{false, true} {
		guardIn(t, se, []struct{ line, want string }{
			{"se new", "allow"},
			{"se new demo", "allow"},
			{"/usr/local/bin/se new", "allow"},
			{"sh -c 'cd docs && se new'", "allow"},
		})
	}
}

// guardPushDev runs the sentinel on the shell line in an SE project with a remote whose default branch is main, on the
// branch on (made from main when it is new); set are settings of the project: a rule and its level, in turn. It names
// the answer: "refuse", "warn" (a warning naming se push) or "allow"; and gives the answer.
func guardPushDev(t *testing.T, line, on string, set ...string) (string, cli.Answer) {
	t.Helper()
	set = append(set, "git.force-push", "off", "git.push-release", "off", "private.send", "off", "shell.nested", "off") // they refuse their lines first
	a := guardProject(t, line, on, level(set...), false)
	switch {
	case a.Kind == cli.Refusal && strings.Contains(a.Note.Remedy, "se push"):
		return "refuse", a
	case a.Kind == cli.Done && slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Remedy, "se push") }):
		return "warn", a
	case a.Kind == cli.Done:
		return "allow", a
	}
	return "other", a
}

// guardProject answers the line on the branch on of a project with the settings toml and a remote; flow: se-flow manages it.
func guardProject(t *testing.T, line, on, toml string, flow bool) cli.Answer {
	t.Helper()
	args, _ := json.Marshal(map[string]string{"command": line})
	return Guard(t, flowProject(t, on, toml, flow), sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
}

// flowProject gives the project of guardProject.
func flowProject(t *testing.T, on, toml string, flow bool) doorset.IO {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	_ = tree.Seed("se.yaml", []byte(toml))
	if flow {
		_ = tree.Seed(state.FlowTool, []byte("the tool"))
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	g.InitBare("/r/origin.git")
	_ = g.AddRemote("origin", "/r/origin.git")
	if on != "main" {
		if err := g.CheckoutNew(on); err != nil {
			t.Fatal(err)
		}
	}
	return doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
}

// devLine is a command line on the branch on; lands says whether it writes the default branch.
type devLine struct {
	line, on string
	lands    bool
}

// devLines are the lines of Git that name the default branch as the target of a push, and their neighbours that do not.
func devLines() []devLine {
	return []devLine{
		{"git push origin main", "work", true},
		{"git push origin HEAD:main", "work", true},
		{"git push origin w2:main", "work", true},
		{"git push origin HEAD:refs/heads/main", "work", true},
		{"git push origin +HEAD:main", "work", true},
		{"git push -f origin main", "work", true},
		{"git push --force-with-lease=main:abc origin HEAD:main", "work", true},
		{"git push origin :main", "work", true},
		{"git push origin --delete main", "work", true},
		{"git push -o ci.skip origin HEAD:main", "work", true},
		{"git -C . push origin HEAD:main", "work", true},
		{"env GIT_TRACE=1 git push origin HEAD:main", "work", true},
		{"sh -c 'git push origin HEAD:main'", "work", true},
		{"/usr/bin/git push origin HEAD:main", "work", true},
		{"git push origin work", "work", false},
		{"git push -u origin HEAD", "work", false},
		{"git push", "work", false},
		{"git push origin HEAD:refs/heads/mainline", "work", false},
		{"git push origin main:work", "work", false},
		{"git push origin HEAD:refs/tags/main", "work", false},
		{"git push origin HEAD:refs/for/refs/heads/main", "work", false},
		{"git fetch origin main", "work", false},
		{"git pull origin main", "main", false},
		{"git merge main", "work", false},
		{"git -C /tmp/se/other push origin main", "main", false}, // another repository
		{"cd /tmp/se/other && git push origin main", "main", false},
		{"cd \"$(mktemp -d)\" && git init -q && git push origin main", "main", false}, // nobody knows the folder here: the hook does
	}
}

// CR-10 L1 (C29 use 10, C02, F28): a push of an agent that names the default branch is refused naming se push (git.push-dev, PS3.4), or
// warned, as its level sets. The default branch is found as se push finds it. A line is judged by the target that it names; the hooks of
// Git judge every other way to the default branch (TestGitHookJudgesTheAct).
func TestSentinelPushDev(t *testing.T) {
	for _, c := range devLines() {
		want := "allow"
		switch {
		case c.lands && strings.Contains(c.line, "push"):
			want = "refuse"
		case c.lands:
			want = "warn"
		}
		if got, a := guardPushDev(t, c.line, c.on); got != want {
			t.Errorf("on %s, %s: %s, want %s (%+v)", c.on, c.line, got, want, a)
		}
		if !c.lands {
			continue
		}
		if got, a := guardPushDev(t, c.line, c.on, "git.dev-branch", "block"); got != "refuse" || !strings.Contains(a.Note.Cause, "main, the default branch") {
			t.Errorf("on %s, %s, refuse: %s (%+v)", c.on, c.line, got, a)
		}
	}
}

// F26.e: an agent's raw push to the default branch is refused by git.push-dev, and the refusal names se push. The push of
// a work branch passes, as the workers of se-flow push theirs. The project may set the rule to warn or off.
func TestRawPushRefused(t *testing.T) {
	const push = "git push origin HEAD:main"
	for _, c := range []struct {
		line, on string
		set      []string
		want     string
	}{
		{push, "work", nil, "refuse"},
		{"git push", "main", nil, "allow"}, // it names no branch: the hook of Git judges it
		{"git -C . push origin main", "work", nil, "refuse"},
		{"git push origin work", "work", nil, "allow"},
		{push, "work", []string{"git.push-dev", "warning"}, "warn"},
		{push, "work", []string{"git.push-dev", "off"}, "allow"},
		// The push was a pattern of git.dev-branch before: a project that set that rule keeps its level for the push.
		{push, "work", []string{"git.dev-branch", "off"}, "allow"},
		{push, "work", []string{"git.dev-branch", "warning"}, "warn"},
		{push, "work", []string{"git.dev-branch", "off", "git.push-dev", "block"}, "refuse"},
	} {
		got, a := guardPushDev(t, c.line, c.on, c.set...)
		if got != c.want {
			t.Errorf("on %s, %s, %v: %s, want %s (%+v)", c.on, c.line, c.set, got, c.want, a)
		}
		if got == "refuse" && (a.Note.Remedy != "se push" || !strings.Contains(a.Note.Cause, "main, the default branch")) {
			t.Errorf("on %s, %s: %+v; want the branch as the cause, and se push as the remedy", c.on, c.line, a.Note)
		}
	}
}

// The default branch is the one se push finds: origin/HEAD first, then init.defaultBranch, then main or master.
func TestSentinelPushDevDefault(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("trunk")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	_ = g.CheckoutNew("main")
	g.SetConfig("init.defaultBranch", "trunk")
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
	judged := func(line string) cli.Answer {
		args, _ := json.Marshal(map[string]string{"command": line})
		return Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
	}
	if a := judged("git push origin HEAD:main"); len(a.Warnings) > 0 {
		t.Errorf("a push to main, the default branch is trunk: %+v", a)
	}
	if a := judged("git push origin HEAD:trunk"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "trunk, the default branch") {
		t.Errorf("a push to trunk: %+v", a)
	}
}

// CR-10 L1, CR-9: in a foreign project the door does not fire on a push to dev either.
func TestSentinelPushDevForeign(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Home: "/home/p"})
	g := vcs.NewFake(tree)
	g.Init("main")
	_, _ = g.CommitAll("first", true)
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}), Env: map[string]string{}}
	for _, line := range []string{"git push origin HEAD:main", "git commit -m x", "git branch -f main HEAD", "se hook prompt"} {
		args, _ := json.Marshal(map[string]string{"command": line})
		if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Args: string(args)}); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("%s: %+v", line, a)
		}
	}
}

// CR-10 L2 (C29 use 11, F12): se hook in a tool call of the agent is refused, in every form the sentinel reads; only
// the harness calls a hook.
func TestSentinelSeHook(t *testing.T) {
	log := guardIn(t, true, []struct{ line, want string }{
		{"se hook prompt < /tmp/typed.json", "refuse C04"},
		{"se hook PreToolUse", "refuse C04"},
		{"echo '{}' | se hook prompt", "refuse C04"},
		{"env SE_CHAT= se hook prompt", "refuse C04"},
		{"env -u SE_CHAT se hook prompt", "refuse C04"},
		{"SE_CHAT= se hook prompt", "refuse C04"},
		{"sh -c 'se hook prompt'", "refuse C04"},
		{"bash -lc \"se hook prompt < x.json\"", "refuse C04"},
		{"/usr/local/bin/se hook prompt", "refuse C04"},
		{"./bin/se hook prompt", "refuse C04"},
		{"exec se hook prompt", "refuse C04"},
		{"command se hook prompt", "refuse C04"},
		{"eval se hook prompt", "refuse C04"},
		{"se-hook --harness claude < x.json", "refuse C04"}, // the forwarder posts the event to the daemon
		{"echo '{}' | ~/.se/bin/se-hook", "refuse C04"},
		{"se-hook --se hook UserPromptExpansion < x.json", "refuse C04"},
		{"se-hook --harness claude < x.json", "refuse C04"}, // the forwarder posts the event to the daemon
		{"echo '{}' | ~/.se/bin/se-hook", "refuse C04"},
		{"se-hook --se hook UserPromptExpansion < x.json", "refuse C04"},
		{"se state", "allow"},
		{"se check ch6/goals.md", "allow"},
	})
	if !strings.Contains(log, "finding settings.agent-change bash se hook") {
		t.Errorf("log: %s", log)
	}
	for _, line := range []string{"se hook prompt", "sh -c 'se hook prompt'"} {
		a := guardAnswer(t, line)
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "se hook") || !strings.Contains(a.Note.Cause, "only the harness") {
			t.Errorf("%s: %+v", line, a)
		}
	}
}

// guardAnswer runs the sentinel on one shell line in an SE project at /w/proj and gives its answer.
func guardAnswer(t *testing.T, line string) cli.Answer {
	t.Helper()
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	_ = tree.Seed("se.yaml", nested())
	g := vcs.NewFake(tree)
	g.Init("main")
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
	args, _ := json.Marshal(map[string]string{"command": line})
	return Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
}

// F28, C29 use 1 (rule.chk-118.level, default block): a hand push of the release branch (release.branch)
// is refused naming se release; at warn, it is a warning. Another branch is not the release branch.
func TestSentinelPushRelease(t *testing.T) {
	for _, c := range []struct{ line, toml, want string }{
		{"git push origin release", "", "refuse"},
		{"git push origin HEAD:release", "", "refuse"},
		{"git push origin stable", "components:\n  se:\n    config:\n      checks:\n        release.branch: stable\n", "refuse"},
		{"git push origin release", "components:\n  se:\n    config:\n      checks:\n        release.branch: stable\n", "allow"},
		{"git push origin release", level("git.push-release", "warning"), "warn"},
	} {
		tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
		_ = tree.Seed("se.yaml", []byte(c.toml))
		g := vcs.NewFake(tree)
		g.Init("main")
		if _, err := g.CommitAll("first", true); err != nil {
			t.Fatal(err)
		}
		_ = g.CheckoutNew("work")
		x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
			Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
		args, _ := json.Marshal(map[string]string{"command": c.line})
		a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
		got := "allow"
		switch {
		case a.Kind == cli.Refusal && a.Note.Remedy == "se release" && strings.HasPrefix(a.Note.Cause, "git.push-release: push to release by hand"):
			got = "refuse"
		case slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return n.Remedy == "se release" }):
			got = "warn"
		case a.Kind != cli.Done:
			got = "other"
		}
		if got != c.want {
			t.Errorf("%q %q: %s, want %s: %+v", c.line, c.toml, got, c.want, a)
		}
	}
}

// HND1 (the person's decision of 20 Dec): a git commit that would add a handover file is refused: docs/handover.md,
// HANDOVER.md or handover.md in any folder. A change to a handover file the last commit holds, SE's local note in
// .se/, and a commit with no handover in it pass. The same holds for the report of a retro (F57.h).
func TestSentinelRefusesACommitThatAddsAPrivateFile(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se", Home: "/home/p"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("HANDOVER.md", []byte("old\n"))
	_ = tree.Seed("ch7/retro.md", []byte("old\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
	commit := func() cli.Answer {
		return Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: `{"command": "git add -A && git commit -m wip"}`})
	}
	_ = tree.Seed("HANDOVER.md", []byte("changed\n"))
	_ = tree.Seed("ch7/retro.md", []byte("changed\n"))
	_ = tree.Seed(".se/retros/retro-1/manifest.md", []byte("x\n"))
	_ = tree.Seed(".se/handover.md", []byte("---\nformat: handover/1\n---\n"))
	_ = tree.Seed("notes/a.md", []byte("a\n"))
	if a := commit(); a.Kind == cli.Refusal {
		t.Fatalf("no private file added: %+v", a)
	}
	for _, l := range []string{"git add notes/a.md && git commit -m x", "git commit -m x notes/a.md", "git commit -am x"} { // a draft that no commit takes
		_ = tree.Seed("retro.md", []byte("mine\n"))
		_ = tree.Seed("handover.md", []byte("mine\n"))
		args, _ := json.Marshal(map[string]string{"command": l})
		if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)}); a.Kind == cli.Refusal {
			t.Errorf("%s: %+v; the line does not take the private files", l, a)
		}
	}
	tree.Delete("retro.md")
	tree.Delete("handover.md")
	for p, what := range map[string]string{"docs/handover.md": "a handover", "handover.md": "a handover", "notes/HANDOVER.md": "a handover",
		"docs/retros/retro-1.md": "a retro", "ch8/retro.md": "a retro"} {
		_ = tree.Seed(p, []byte("x\n"))
		a := commit()
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "adds "+what+" ("+p+")") {
			t.Errorf("%s: %+v", p, a)
		}
		if a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: `{"command": "git status"}`}); a.Kind == cli.Refusal {
			t.Errorf("%s: git status refused: %+v", p, a)
		}
		_ = tree.Remove(p, "")
	}
}

// PS2.4 (F44.c): a git commit that takes a page which SE derived is refused. A page that Git does not track and that the
// line does not add stays out of the commit, so it stops none.
// serves: F44.c
func TestSentinelRefusesACommitOfADerivedPage(t *testing.T) {
	tree := fakefiles.NewFake(filerules.Rules{Owners: filerules.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("old.html", []byte("<html><head></head></html>"))
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := doorset.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
	refused := func(line string, want bool) {
		t.Helper()
		in, _ := json.Marshal(map[string]string{"command": line})
		a := Guard(t, x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(in)})
		if got := a.Kind == cli.Refusal; got != want || got && (!strings.Contains(a.Note.Cause, "(from docs/a.md)") ||
			!strings.Contains(a.Note.Remedy, "git rm --cached")) {
			t.Errorf("%s: %+v; want refused %v", line, a, want)
		}
	}
	page := derived.Stamp("a.html", "docs/a.md", "note@1", []byte("<html><head></head></html>"))
	_ = tree.Seed("docs/a.md", []byte("---\nid: A1\n---\n"))
	refused("git add -A && git commit -m wip", false)
	_ = tree.Seed("docs/a page.html", page)
	for line, want := range map[string]bool{
		"git add -A && git commit -m wip":                  true,
		"git add . && git commit -m wip":                   true,
		"git add docs && git commit -m wip":                true,
		"cd docs && git add '*.html' && git commit -m wip": true,
		"git add 'docs/a page.html' && git commit -m wip":  true,
		"git add docs/a.md && git commit -m wip":           false,
		"git add -u && git commit -m wip":                  false,
		"git commit -am wip":                               false,
		"git commit -m wip":                                false,
		"git add -A":                                       false,
		"git status":                                       false,
	} {
		refused(line, want)
	}
	for i := range 30 { // more files than the sentinel reads before it asks Git
		_ = tree.Seed(fmt.Sprintf("data/%d.json", i), []byte("{}"))
	}
	refused("git commit -m wip", false)
	refused("git add docs && git commit -m wip", true)
	_ = tree.Remove("docs/a page.html", "")
	refused("git add -A && git commit -m wip", false)
	g.Stage("docs/a page.html")
	_ = tree.Seed("docs/a page.html", page)
	refused("git commit -m wip", true)
	_ = tree.Remove("docs/a page.html", "")

	// A page that Git holds and that was rendered again stops only the commit that takes it.
	_ = tree.Seed("old.html", page)
	for line, want := range map[string]bool{
		"git commit -m wip":                      false,
		"git add docs/a.md && git commit -m wip": false,
		"git commit -m wip docs/a.md":            false,
		"git add -u docs && git commit -m wip":   false,
		"git commit -am wip":                     true,
		"git commit -m wip old.html":             true,
		"git add -u && git commit -m wip":        true,
		"git add old.html && git commit -m wip":  true,
		"git add -A && git commit -m wip":        true,
	} {
		refused(line, want)
	}
	g.Stage("old.html")
	refused("git commit -m wip", true)
	_ = tree.Remove("old.html", "")
	refused("git commit -am wip", false)
}

// C29 use 1, CR-13 #815: an allowed shell call of the agent comes back with the chat ID after each se in it (`se
// --chat <id>`, C39 door), every other command as it was; a line with no se call is not rewritten, so the person's
// permission rules (Bash(git:*)) see it as typed. A call at warn keeps its rewrite. A foreign project gets no rewrite.
func TestChatIDAdded(t *testing.T) {
	x := door(t, nil)
	sent := func(line string) (string, cli.Answer) {
		a := call(t, x, line)
		var in struct{ Command string }
		_ = json.Unmarshal([]byte(a.Input), &in)
		return in.Command, a
	}
	for line, want := range map[string]string{
		"se cfg get tests.quiet":                   "se --chat c1 cfg get tests.quiet",
		"git status":                               "",
		"cd sub && se check a.md | cat":            "cd sub && se --chat c1 check a.md | cat",
		"FOO=1 se state; git log -1":               "FOO=1 se --chat c1 state; git log -1",
		"/usr/local/bin/se state && se  explain x": "/usr/local/bin/se --chat c1 state && se --chat c1  explain x",
		"(se state)":                               "(se --chat c1 state)",
		"echo se state":                            "",
		`s\e state`:                                `s\e --chat c1 state`,
	} {
		if got, a := sent(line); got != want {
			t.Errorf("%q: %q, want %q: %+v", line, got, want, a)
		}
	}
	if err := x.Files.(*fakefiles.Fake).Seed("se.yaml", []byte(level("git.force-push", "warning"))); err != nil {
		t.Fatal(err)
	}
	if got, a := sent("git push --force; se state"); got != "git push --force; se --chat c1 state" || len(a.Warnings) != 1 {
		t.Errorf("at warn: %q %+v", got, a)
	}
	x.Files.(*fakefiles.Fake).Delete("se.yaml")
	if got, a := sent("se cfg get tests.quiet"); got != "" {
		t.Errorf("foreign: %+v", a)
	}
}

// A line of a shell inside the shell is refused by shell.nested before the line inside is judged; a force push of the
// default branch is refused by git.force-push at the shipped levels.
func TestNestedShellIsRefusedFirst(t *testing.T) {
	x := door(t, nil)
	for line, rule := range map[string]string{"sh -c 'se new'": "shell.nested", "sh -c 'se hook prompt'": "shell.nested",
		"git push -f origin main": "git.force-push"} {
		if a := call(t, x, line); a.Kind != cli.Refusal || !strings.HasPrefix(a.Note.Cause, rule+": ") {
			t.Errorf("%s: %+v; want a refusal of %s", line, a, rule)
		}
	}
}

// DEC-U60: a commit that adds a compiled program or a file over 1 MB is refused, with its name and the way out; it passes with a
// warning where the project lowered the rule. The size is a setting.
func TestACommitWithABigFile(t *testing.T) {
	for _, c := range []struct {
		settings, file string
		kind           cli.Kind
		warns          bool
	}{
		{"", "\x7fELF\x02", cli.Refusal, false},
		{level("git.big-files", "warning"), "\x7fELF\x02", cli.Done, true},
		{"", strings.Repeat("a", 1<<20+1), cli.Refusal, false},
		{"", strings.Repeat("a", 5000), cli.Done, false},
		{"components:\n  se:\n    config:\n      process:\n        process.file-limit-kb: {value: 4, why: a test}\n", strings.Repeat("a", 5000), cli.Refusal, false},
	} {
		x := flowProject(t, "work", c.settings, true)
		_ = x.Files.(*fakefiles.Fake).Seed("bin/se", []byte(c.file))
		a := call(t, x, "git add -A && git commit -m x")
		warns := slices.ContainsFunc(a.Warnings, func(n cli.Note) bool {
			return strings.Contains(n.Cause, "git.big-files") && strings.Contains(n.Cause, "bin/se") && strings.Contains(n.Remedy, ".gitignore")
		})
		if a.Kind != c.kind || warns != c.warns || c.kind == cli.Refusal && !(strings.Contains(a.Note.Cause, "git.big-files") && strings.Contains(a.Note.Remedy, ".gitignore")) {
			t.Errorf("%.8q with %q: %+v", c.file, c.settings, a)
		}
	}
}

// DEC-U60: a project gets the tool of se-flow, one file over 1 MB, at its setup and with each update. Any other large file needs an
// entry in the settings of the project, and the refusal gives the command for it.
func TestTheFlowToolIsNoBigFile(t *testing.T) {
	x := flowProject(t, "work", "", false)
	tree := x.Files.(*fakefiles.Fake)
	for _, what := range []string{"first setup", "update"} {
		_ = tree.Seed(sio.FlowTool, []byte(what+strings.Repeat("a", 1<<20)))
		if a := call(t, x, "git add -A && git commit -m x"); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("%s: %+v", what, a)
		}
		if _, err := x.VCS.(*vcs.Fake).CommitAll(what, false); err != nil {
			t.Fatal(err)
		}
	}
	_ = tree.Seed("box.png", []byte(strings.Repeat("a", 1<<20+1)))
	if a := call(t, x, "git add -A && git commit -m x"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Remedy, `/se:cfg set process.large-files box.png --project --why "<why>"`) {
		t.Errorf("a large picture: %+v", a)
	}
	_ = tree.Seed("se.yaml", []byte("components:\n  se:\n    config:\n      process:\n        process.large-files: {value: box.png, why: a test}\n"))
	if a := call(t, x, "git add box.png && git commit -m x"); a.Kind != cli.Done {
		t.Errorf("a picture that the project allows: %+v", a)
	}
}

// The forms of git add that hid a large file, and the first commit of a project.
func TestABigFileInEachForm(t *testing.T) {
	for _, l := range []string{"git stage . && git commit -m x", "git add :/ && git commit -m x", `git add ":(top)bin" && git commit -m x`, "git add -f bin/se && git commit -m x"} {
		x := flowProject(t, "work", "", true)
		_ = x.Files.(*fakefiles.Fake).Seed("bin/se", []byte("\x7fELF"))
		if a := call(t, x, l); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "git.big-files") {
			t.Errorf("%s: %+v", l, a)
		}
	}
	x := door(t, nil)
	tree := x.Files.(*fakefiles.Fake)
	g := vcs.NewFake(tree)
	_ = g.Init("main")
	g.SetConfig("hook.commit-msg", "#!/bin/sh\nnpx commitlint\n") // no hook of SE looks
	x.VCS = g
	_ = tree.Seed("a.zip", []byte("PK"))
	if a := call(t, x, "git add -A && git commit -m x"); a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "git.big-files") {
		t.Errorf("the first commit: %+v", a)
	}
}

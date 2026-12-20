package checks

import (
	"bytes"
	"encoding/json"
	"maps"
	"path"
	"slices"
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

// TestRead checks how the guard reads shell lines: refused (rule), unguarded, the files it writes, or allowed.
func TestRead(t *testing.T) {
	env := map[string]string{"HOME": "/home/p"}
	for _, c := range []struct{ line, want string }{
		{"git push --no-verify", "refuse git"},
		{"git push origin HEAD --no-verify", "refuse git"},
		{"ls && git push --no-verify origin work", "refuse git"},
		{"git -c core.hooksPath=/dev/null push origin work", "refuse git"},
		{"git -c 'core.hooksPath=/tmp/x' commit -m x", "refuse git"},
		{"git --config-env=core.hooksPath=X push", "refuse git"},
		{"env FOO=1 timeout 5 git push --no-verify", "refuse git"},
		{"G=git; $G push --no-verify", "refuse git"},
		{"git push origin work", "allow"},
		{"git log --oneline | head -5 2>&1", "allow"},
		{"ls > /dev/null", "allow"},
		{`echo "a; b" 'c > d'`, "allow"},
		{"git commit -m 'x\ny'", "allow"},
		{"echo x > notes.md", "write notes.md"},
		{"cd /etc && echo x > hosts", "write /etc/hosts"},
		{"cp a b", "write b"},
		{"se config set rule.x off", "refuse harness"},
		{"env SE_CALLER=person se config set rule.x off --project", "refuse harness"},
		{"se config show", "allow"},
		// Finding 8 of the wave 5 review (C04): a reset changes a setting too.
		{"se config reset rule.x.on", "refuse harness"},
		{"python tools/gen.py", "unguarded"},
		{"go build ./...", "unguarded"},
		{"echo $(date)", "unguarded"},
		{"echo $UNSET", "unguarded"},
		{"echo $HOME", "allow"},
		{"echo 'open", "unguarded"},
		{"git frobnicate", "unguarded"},
		// Finding 7 of the wave 1 review: the forms the guard can read.
		{"git push --no-verif origin work", "refuse git"},
		{"git push --no-veri", "refuse git"},
		{"git push --no-verbose origin work", "allow"},
		{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=/dev/null git push", "refuse git"},
		{"env GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hookspath GIT_CONFIG_VALUE_0=x git push", "refuse git"},
		{"export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=x; git push", "refuse git"},
		{`GIT_CONFIG_PARAMETERS="'core.hooksPath'='/dev/null'" git push`, "refuse git"},
		{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=user.name GIT_CONFIG_VALUE_0=x git push", "allow"},
		{"git config core.hooksPath /dev/null", "refuse git"},
		{"git config --local core.hooksPath /dev/null", "refuse git"},
		{"git config set core.hooksPath x", "refuse git"},
		{"git config core.hooksPath", "allow"},
		{"git config --get core.hooksPath", "allow"},
		{"git config --unset core.hooksPath", "allow"},
		{"sort -o se.yaml x", "refuse files"},
		{"sort -ose.yaml x", "refuse files"},
		{"sort -ro ./se.yaml x", "refuse files"},
		{"sort --output=se.yaml x", "refuse files"},
		{"sort --out se.yaml x", "refuse files"},
		{"uniq --skip-fields 1 x se.yaml", "refuse files"},
		{"uniq --skip-fields 1 x", "allow"},
		{"uniq x .se/sessions/c1.yaml", "refuse files"},
		{"echo 'a = 1' > .se/sessions/c1.yaml", "refuse files"},
		{"cat x >> se.yaml", "refuse files"},
		// Finding 25 of the wave 3 review: git writes a settings file from its store.
		{"git checkout HEAD~1 -- se.yaml", "refuse files"},
		{"git checkout se.yaml", "refuse files"},
		{"git -C . checkout -b x HEAD -- .se/sessions/c1.yaml", "refuse files"},
		{"git restore --source=HEAD~1 se.yaml", "refuse files"},
		{"git restore -s HEAD~1 -W se.yaml", "refuse files"},
		{"git restore --staged se.yaml", "allow"},
		{"git rm se.yaml", "refuse files"},
		{"git rm --cached se.yaml", "allow"},
		{"git mv se.yaml old.toml", "refuse files"},
		{"git checkout -b work", "allow"},
		{"git checkout main -- notes/a.md", "allow"},
		{"git switch main", "allow"},
		{"sort -o out.txt x", "write out.txt"},
		{"uniq -f 1 x y", "write y"},
		{"sort -t o x", "allow"},
		{"uniq -f 1 x", "allow"},
		// Finding 1 of the wave 2 review: an agent's `se config set` in a wrapped form.
		{`sh -c "se config set rule.des-004.on false --project --reason x"`, "refuse harness"},
		{`bash -lc 'cd sub && se config set rule.x off'`, "refuse harness"},
		{`bash -o pipefail -c "se config set rule.x off"`, "refuse harness"},
		{`eval "se config set rule.x off"`, "refuse harness"},
		{"env -u SE_CHAT se config set rule.x off", "refuse harness"},
		{"env -i PATH=/bin /usr/local/bin/se config set rule.x off", "refuse harness"},
		{`env -S "se config set rule.x off"`, "refuse harness"},
		{"echo off | xargs -n 1 se config set rule.x", "refuse harness"},
		{"exec se config set rule.x off", "refuse harness"},
		{"command se config set rule.x off", "refuse harness"},
		{"sudo -u me se config set rule.x off", "refuse harness"},
		{"timeout -s KILL 5 se config set rule.x off", "refuse harness"},
		{"nice -n 5 git push --no-verify", "refuse git"},
		{`sh -c "sh -c 'git push --no-verify'"`, "refuse git"},
		{`sh -c "ls"`, "allow"},
		{"sh tools/x.sh", "unguarded"},
		// Finding 8 of the wave 2 review (C04 error 3): the other writes to the settings files.
		{"cp /tmp/x se.yaml", "refuse files"},
		{"cp -f /tmp/x ./se.yaml", "refuse files"},
		{"cp /tmp/se.yaml .", "refuse files"},
		{"cp -t .se/sessions /tmp/c9.yaml", "refuse files"},
		{"cp --target-directory=.se/sessions /tmp/c9.yaml", "refuse files"},
		{"mv x se.yaml", "refuse files"},
		{"mv se.yaml se.yaml.bak", "refuse files"},
		{"mv x .se/sessions", "refuse files"},
		{"ln -sf /tmp/x se.yaml", "refuse files"},
		{"install -m 644 x se.yaml", "refuse files"},
		{"rsync -a x se.yaml", "refuse files"},
		{"tee se.yaml", "refuse files"},
		{"printf x | tee -a .se/sessions/c9.yaml", "refuse files"},
		{"echo x | tee out.txt se.yaml > /dev/null", "refuse files"},
		{"sed -i s/a/b/ se.yaml", "refuse files"},
		{"sed -i.bak -e s/a/b/ se.yaml", "refuse files"},
		{"sed --in-place 's/a/b/' .se/sessions/c1.yaml", "refuse files"},
		{"dd if=/tmp/x of=se.yaml", "refuse files"},
		{"truncate -s 0 se.yaml", "refuse files"},
		{"rm se.yaml", "refuse files"},
		{"rm -f .se/sessions/c1.yaml", "refuse files"},
		{"cd .se/sessions && echo a > c9.yaml", "refuse files"},
		{"cd .se && cp /tmp/x sessions/c9.yaml", "refuse files"},
		{"cd /tmp && cd - && echo a > se.yaml", "refuse files"},
		{"sed s/a/b/ se.yaml", "allow"},
		{"sed -n p se.yaml", "allow"},
		{"tee out.txt", "write out.txt"},
		{"cp se.yaml /tmp/x", "write /tmp/x"},
		// Finding 13 of the wave 3 review (CR-7 G2): every line is read, written files included.
		{"mkdir -p build/x && touch build/x/a", "write build/x build/x/a"},
		{"rm -rf dist", "write dist"},
		{"chmod +x tools/a.sh", "write tools/a.sh"},
		{"echo x > $UNSET", "unguarded"},
		{"cd && echo x > a", "write /home/p/a"},
		{"cd ~ && echo x > a", "write /home/p/a"},
		{"cd ~nobody && echo x > a", "unguarded"},
		{"find . -name x -delete", "write ."},
		// Finding 6 of the wave 3 review: what a line reads is no write; here-documents, subshells, groups.
		{"cat < se.yaml", "allow"},
		{"wc -l < .se/sessions/c1.yaml", "allow"},
		{"cat 0< se.yaml", "allow"},
		{"echo x <> se.yaml", "refuse files"},
		{"cat <<< 'a b'", "allow"},
		{"cat <<'X' > notes.md\nline > se.yaml\npython x\nX", "write notes.md"},
		{"cat <<-X\n\tpython evil\n\tX\nls", "allow"},
		{"cat <<X | git push --no-verify\nbody\nX", "refuse git"},
		{"cat <<X\nbody\nX\ngit push --no-verify", "refuse git"},
		{"diff <(git show HEAD:a) b", "unguarded"},
		{"(cd sub && ls) && ls", "allow"},
		{"{ echo a; echo b; } > out.txt", "write out.txt"},
		{"if true; then echo a > x; fi", "write x"},
		{"cd .se/sessions && ls", "allow"},
		// Finding 9 of the wave 4 review (C04, C13): the settings are se.yaml in the repository root and
		// .se/sessions/ there, no file of that name elsewhere.
		{"echo x > docs/examples/se.yaml", "write docs/examples/se.yaml"},
		{"echo x > /tmp/other/se.yaml", "write /tmp/other/se.yaml"},
		{"cp a sub/.se/sessions/c1.yaml", "write sub/.se/sessions/c1.yaml"},
		{"cd docs && echo x > ../se.yaml", "refuse files"},
		{"cd docs && echo x > se.yaml", "write docs/se.yaml"},
		// Finding 10 of the wave 4 review (E6: -C, -d, -o, find -delete): the writing programs the guard reads.
		{"curl -o se.yaml http://x", "refuse files"},
		{"curl -sSo out.json http://x/a", "write out.json"},
		{"curl --output=out.json http://x/a", "write out.json"},
		{"curl -O http://x/f/a.tgz?v=1", "write a.tgz"},
		{"curl --output-dir /etc -O http://x/a", "write /etc/a"},
		{"curl -D h.txt -c jar.txt http://x", "write h.txt jar.txt"},
		{"curl http://x", "allow"},
		{"curl -H 'X: -o' -o - http://x", "allow"},
		{"wget http://x/f/a.tgz", "write a.tgz"},
		{"wget http://x", "write index.html"},
		{"wget -O se.yaml http://x", "refuse files"},
		{"wget -qO- http://x", "allow"},
		{"wget -P /etc http://x/a", "write /etc/a"},
		{"wget -r http://x/", "unguarded"}, // finding 3 of the wave 5 review: files it cannot name in the root
		{"wget -q -o log.txt -O - http://x", "write log.txt"},
		{"find . -name se.yaml -delete", "refuse files"},
		{"find . -delete", "refuse files"},
		{"find .se -name '*.yaml' -delete", "refuse files"},
		{"find . -name '*.tmp' -delete", "write ."},
		{"find build /tmp/x -name '*.o' -delete", "write build /tmp/x"},
		{"find . -name x", "allow"},
		{"find . -name x -fprint out.txt", "write out.txt"},
		{"find . -exec rm {} ;", "unguarded"},
		{"tar xf a.tar", "unguarded"},
		{"tar -xzf a.tgz -C /etc", "write /etc"},
		{"tar --extract --file=a.tar --directory=out", "write out"},
		{"tar -C out -x -f a.tar", "write out"},
		{"tar czf se.yaml src", "refuse files"},
		{"tar -cf out.tar src", "write out.tar"},
		{"tar tf a.tar", "allow"},
		{"tar -tvf a.tar", "allow"},
		{"tar czf - src | cat > out.tgz", "write out.tgz"},
		{"unzip -o a.zip", "unguarded"},
		{"tar xf a.tar -C build", "write build"},
		{"unzip a.zip -d /etc", "write /etc"},
		{"unzip -qd out a.zip", "write out"},
		{"unzip -l a.zip", "allow"},
		{"unzip -p a.zip x > y", "write y"},
		{"ln -s /etc/passwd p2", "write p2"},
		// Finding 13 of the wave 4 review (E6: tracks cd): a subshell's cd and variables end with it.
		{"(cd /tmp); echo x > se.yaml", "refuse files"},
		{"(cd /etc) && echo x > a", "write a"},
		{"(cd /etc; echo x > a)", "write /etc/a"},
		{"(cd sub; (cd x); echo y > b); echo z > c", "write sub/b c"},
		{"(H=/etc); echo x > $H/a", "unguarded"},
		{"H=/etc; (H=/x); echo x > $H/a", "write /etc/a"},
		{"cd /etc; (cd /tmp); echo x > a", "write /etc/a"},
	} {
		rd := read(c.line, env)
		got := "allow"
		switch {
		case rd.refuse != nil:
			got = "refuse " + rd.refuse.module
		case len(rd.unguarded) > 0:
			got = "unguarded"
		case len(rd.targets) > 0:
			got = "write " + strings.Join(rd.targets, " ")
		}
		if got != c.want {
			t.Errorf("%q: %s, want %s (%+v)", c.line, got, c.want, rd)
		}
	}
}

// TestReplaced checks the test runners of the programs list (C38): each is a hit, the step se test replaces.
func TestReplaced(t *testing.T) {
	for line, n := range map[string]int{"go test ./...": 1, "pytest -q": 1, "npx jest && go test": 2, "go build": 0,
		"go build ./test": 0} {
		if got := len(read(line, nil).hits); got != n {
			t.Errorf("%q: %d hits, want %d", line, got, n)
		}
	}
}

// Finding 23 of the wave 1 review: each step a list names has its manual setting.
func TestStepSettings(t *testing.T) {
	_, commands, _ := lists(sio.IO{})
	for _, e := range commands {
		if _, ok := Settings()[e.Do]; strings.HasPrefix(e.Do, "step.") && !ok {
			t.Errorf("%s: no setting %s", e.Match, e.Do)
		}
	}
}

// read reads a shell line that runs in the repository root (an absolute path is outside it), with the lists of
// this build's release.
func read(line string, env map[string]string) reading {
	paths, commands, _ := lists(sio.IO{})
	return readIn(line, env, func(t string) (string, bool) {
		c := path.Clean(t)
		return c, !path.IsAbs(c) && c != ".." && !strings.HasPrefix(c, "../")
	}, paths, commands)
}

// E6 behaviour 1 and finding 4 of the wave 2 review: a Write outside the repository is refused; an absolute path
// in the repository is inside, whatever folder of it the call runs in. Finding 4 of the wave 3 review: also
// through a symbolic link to the repository (/v is a link to /w). Finding 22 of the wave 3 review (CR-7 G3): the
// harness's own folders and the temp folder are open; a relative path is taken from the call's folder.
func TestGuardWriteTarget(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	tree.Link("/v", "/w")
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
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
			a := Guard(x, sio.Event{Kind: "pre-tool", Name: tool, Cwd: "/w/proj/ch6", Args: string(args)})
			if got := kind(a); got != c.want {
				t.Errorf("%s %s: %s, want %s (%+v)", tool, c.p, got, c.want, a)
			}
		}
	}
	a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Args: `{"command": "cd /etc && echo x > se-test.conf"}`})
	if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "/etc/se-test.conf") {
		t.Errorf("E6.b1: %+v", a)
	}
}

// Finding 2 of the wave 4 review (C29, CR-7 G3): `~`, `~user`, `$HOME`, `env -C`/`--chdir`, `sudo -D` and `git -C`
// lead a write to its real folder before the inside/outside decision; what the guard allows unread is logged.
func TestGuardFollowsFolders(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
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
		a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj/ch6", Args: string(args)})
		if got := kind(a); got != c.want {
			t.Errorf("%s: %s, want %s (%+v)", c.line, got, c.want, a)
		}
	}
	log, _ := tree.Read(".se/op.log")
	for _, want := range []string{"cp a ~bob/x\tallowed\tunguarded: ", "env -C $UNSET touch x\tallowed\tunguarded: "} {
		if !strings.Contains(string(log), want) {
			t.Errorf("op log: no %q in\n%s", want, log)
		}
	}
}

// kind names a guard's answer for the tests: allow, refuse with its rule, or not built.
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

// CR-9 K1 (C29 use 9, E6 b2 and b3; UC6, Q3): in a foreign project, and with no repository, the guard does not fire:
// it allows every call, also one it refuses in an SE project, and writes no file (no op log, no findings). A folder
// with se.yaml in no repository is foreign too (C13 error 1; finding 1 of the CR-9 review).
func TestGuardForeign(t *testing.T) {
	for _, place := range []struct{ repo, marker bool }{{true, false}, {false, false}, {false, true}} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
		g := vcs.NewFake(tree)
		if place.repo {
			g.Init("main")
		}
		if place.marker {
			_ = tree.Seed("se.yaml", []byte("{}\n"))
		}
		x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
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
			a := Guard(x, sio.Event{Kind: "pre-tool", Name: c.tool, Args: string(args)})
			if a.Kind != cli.Done || a.Result != "" || len(a.Warnings) > 0 || len(a.Findings) > 0 || len(a.Details) > 0 {
				t.Errorf("%+v, %s %s: %+v", place, c.tool, c.in, a)
			}
		}
		if after := tree.Snapshot(); !maps.EqualFunc(before, after, bytes.Equal) {
			t.Errorf("%+v: the guard wrote files: %v", place, slices.Sorted(maps.Keys(after)))
		}
	}
}

// Finding 13 of the wave 3 review (CR-7 G2, C29 use 8): a tool call the guard does not read is allowed and logged
// "unguarded: <tool>", never "not implemented"; in a foreign project it is allowed with no log.
func TestGuardUnread(t *testing.T) {
	for _, se := range []bool{true, false} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj"})
		if se {
			_ = tree.Seed("se.yaml", []byte("{}\n"))
		}
		g := vcs.NewFake(tree)
		g.Init("main")
		x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}), Env: map[string]string{}}
		for _, ev := range []sio.Event{
			{Kind: "pre-tool", Name: "Read", Args: `{"file_path": "/w/proj/README.md"}`},
			{Kind: "pre-tool", Name: "Grep", Args: `{"pattern": "x"}`},
			{Kind: "pre-tool", Name: "Task", Args: `{"prompt": "x"}`},
			{Kind: "pre-tool", Name: "mcp__github__get_me", Args: `{}`},
			{Kind: "pre-tool", Name: "mcp__x__y", Args: `[1, 2]`},
			{Kind: "post-tool", Name: "Bash", Args: `{"command": "ls"}`},
			{Kind: "post-tool", Name: "Read", Args: `{"file_path": "/w/proj/README.md"}`},
		} {
			f := Guard
			if ev.Kind == "post-tool" {
				f = func(x sio.IO, ev sio.Event) cli.Answer { return After(x, ev, nil) }
			}
			before, _ := tree.Read(".se/op.log")
			a := f(x, ev)
			if a.Kind != cli.Done {
				t.Errorf("SE %v, %s %s: %+v", se, ev.Kind, ev.Name, a)
			}
			b, _ := tree.Read(".se/op.log")
			b = b[len(before):]
			// Finding 8 of the wave 4 review (C29, C31): after a tool call nothing is logged; the guard logged the
			// call before it ran, so the retro counts each unguarded call once.
			if logged := strings.Contains(string(b), "unguarded: "+ev.Name); logged != (se && ev.Kind == "pre-tool") {
				t.Errorf("SE %v, %s %s: logged %v: %s", se, ev.Kind, ev.Name, logged, b)
			}
		}
		a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Args: `{"command": "echo 'open"}`})
		if b, _ := tree.Read(".se/op.log"); se && (a.Kind != cli.Done || !strings.Contains(string(b), "unguarded: the command cannot be parsed")) {
			t.Errorf("a line the guard cannot parse: %+v %s", a, b)
		}
	}
}

// Finding 6 of the wave 3 review (C29 use 7): each refusal is logged with its rule; a line that only reads the
// settings is no refusal and logs nothing, so the retro counts no false refusal.
func TestGuardLogsRefusalsWithRule(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}), Env: map[string]string{}}
	for _, line := range []string{"cat < se.yaml", "wc -l < .se/sessions/c1.yaml", "cat <<'X'\nse.yaml\nX", "echo x > /etc/a", "cp x se.yaml"} {
		args, _ := json.Marshal(map[string]string{"command": line})
		Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Args: string(args)})
	}
	b, _ := tree.Read(".se/op.log")
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")[1:]
	if len(lines) != 2 || !strings.HasSuffix(lines[0], "\trefused\tmodule=files\tentry=outside the repository") ||
		!strings.HasSuffix(lines[1], "\trefused\tmodule=files\tentry=se.yaml") {
		t.Fatalf("%q", lines)
	}
}

// Findings 9, 10 and 13 of the wave 4 review (C04, C29, E6): the settings are the repository's own; the writing
// programs are read (no unguarded log); a link in the repository to outside it is refused; a subshell's cd ends
// with it.
func TestGuardWritingPrograms(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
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
		a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
		if got := kind(a); got != c.want {
			t.Errorf("%s: %s, want %s (%+v)", c.line, got, c.want, a)
		}
	}
	if log, _ := tree.Read(".se/op.log"); strings.Contains(string(log), "unguarded") {
		t.Errorf("op log: %s", log)
	}
}

// guardIn runs the guard on each shell line of the cases in an SE project at /w/proj (temp folder /tmp/se, HOME
// /home/p) and checks its answer; it gives the op log.
func guardIn(t *testing.T, se bool, cases []struct{ line, want string }) string {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	if se {
		_ = tree.Seed("se.yaml", []byte("{}\n"))
	}
	g := vcs.NewFake(tree)
	g.Init("main")
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p", "USER": "p"}, Dir: "/w/proj"}
	for _, c := range cases {
		args, _ := json.Marshal(map[string]string{"command": c.line})
		a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
		if got := kind(a); got != c.want {
			t.Errorf("%s: %s, want %s (%+v)", c.line, got, c.want, a)
		}
	}
	log, _ := tree.Read(".se/op.log")
	return string(log)
}

// Finding 7 of the wave 5 review (C29, C31): `git -C <dir>` outside the repository with a subcommand that only
// reads is allowed, and logs nothing; the forms of the same subcommands that write are refused.
func TestGuardGitReadsElsewhere(t *testing.T) {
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
	if strings.Contains(log, "unguarded") || strings.Count(log, "\trefused\t") != 10 {
		t.Errorf("op log:\n%s", log)
	}
}

// Finding 4 of the wave 5 review (E6: a link to outside is refused, A8): cp makes links too (-s, -l), and rsync
// --link-dest makes hard links to the files of its folder; a copy is no link.
func TestGuardCopyLinks(t *testing.T) {
	log := guardIn(t, true, []struct{ line, want string }{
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
	if strings.Contains(log, "unguarded") {
		t.Errorf("op log:\n%s", log)
	}
}

// Finding 3 of the wave 5 review (C04 error 3, E6): a command that removes or replaces a whole folder that holds
// the settings is refused (rm, mv, rsync --delete, globs, git stash --all, git clean -dx); one that writes files
// the guard cannot name into such a folder (an archive, a recursive download or copy) is allowed and logged.
func TestGuardWholeFolders(t *testing.T) {
	cases := []struct{ line, want string }{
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
	}
	n := len(cases)
	cases = append(cases, []struct{ line, want string }{
		{"tar xf a.tar", "allow"},
		{"unzip -o a.zip", "allow"},
		{"wget -r http://x/", "allow"},
		{"tar xf a.tar -C .se", "allow"},
		{"rsync -a /tmp/se/x/ .", "allow"},
		{"cp -r /tmp/se/x/. .", "allow"},
		{"cp -rT /tmp/se/x .se", "allow"},
	}...)
	log := guardIn(t, true, cases)
	for i, c := range cases {
		logged := strings.Contains(log, "Bash: "+c.line+"\tallowed\tunguarded: ")
		if c.want == "allow" && logged != (i >= n) {
			t.Errorf("%s: logged %v", c.line, logged)
		}
	}
}

// Finding 1 of the wave 5 review (C29, E6: a target outside the repository is refused): the folders and files git
// writes through its options and arguments (init, --work-tree, --git-dir, GIT_DIR, config --global, --system,
// --file, --output), sed's w commands, time -o, and `~` after `=` and `:` as the shell expands it. What the guard
// cannot see (a sed script file, a sed command that runs a program, xargs that adds the arguments, a patch) is
// allowed and logged.
func TestGuardWritesThroughArguments(t *testing.T) {
	cases := []struct{ line, want string }{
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
	}
	n := len(cases)
	cases = append(cases, []struct{ line, want string }{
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
	}...)
	log := guardIn(t, true, cases)
	for i, c := range cases {
		logged := strings.Contains(log, "Bash: "+c.line+"\tallowed\tunguarded: ")
		if c.want == "allow" && logged != (i >= n) {
			t.Errorf("%s: logged %v", c.line, logged)
		}
	}
	for line, want := range map[string]string{
		"dd if=a of=~/x":         "/home/p/x",
		"X=a:~/b; echo y > $X":   "a:/home/p/b",
		"cp a b=c:~p/d":          "b=c:/home/p/d",
		"touch -- --b=~/d":       "--b=~/d",
		"cp a 'of=~/d'":          "of=~/d",
		"export Y=~/e; touch $Y": "/home/p/e",
	} {
		if rd := read(line, map[string]string{"HOME": "/home/p", "USER": "p"}); !slices.Contains(rd.targets, want) {
			t.Errorf("%s: %+v, want %s", line, rd, want)
		}
	}
}

// CR-9 K3 (Q3): the agent's se new is allowed in a foreign project, in every form the guard reads, and in an SE
// project: it is the person's ask, passed on by the agent.
func TestGuardForeignNew(t *testing.T) {
	for _, se := range []bool{false, true} {
		guardIn(t, se, []struct{ line, want string }{
			{"se new", "allow"},
			{"se new demo", "allow"},
			{"/usr/local/bin/se new", "allow"},
			{"sh -c 'cd docs && se new'", "allow"},
		})
	}
}

// guardPushDev runs the guard on the shell line in an SE project with a remote whose default branch is main, on the
// branch on (made from main when it is new); with refuse, the project sets step.push-dev.manual = "refuse". It names
// the answer: "refuse", "warn" (a warning naming se push dev) or "allow"; and gives the answer.
func guardPushDev(t *testing.T, line, on string, refuse bool) (string, cli.Answer) {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	toml := ""
	if refuse {
		toml = "step.push-dev.manual: refuse\n"
	}
	_ = tree.Seed("se.yaml", []byte(toml))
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
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
	args, _ := json.Marshal(map[string]string{"command": line})
	a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
	switch {
	case a.Kind == cli.Refusal && strings.Contains(a.Note.Remedy, "se push dev"):
		return "refuse", a
	case a.Kind == cli.Done && slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return strings.Contains(n.Remedy, "se push dev") }):
		return "warn", a
	case a.Kind == cli.Done:
		return "allow", a
	}
	return "other", a
}

// CR-10 L1 (C29 use 10, C02, F28): a hand push to dev, a git command that writes the default branch, is
// allowed with a warning naming se push dev, or refused naming it, as step.push-dev.manual sets (default allow). The
// default branch is found as se push dev finds it.
func TestGuardPushDev(t *testing.T) {
	for _, c := range []struct {
		line, on string
		lands    bool
	}{
		// a push whose target is the default branch, in every refspec form
		{"git push origin HEAD:main", "work", true},
		{"git push origin w2:main", "work", true},
		{"git push origin HEAD:refs/heads/main", "work", true},
		{"git push origin +HEAD:main", "work", true},
		{"git push -f origin main", "work", true},
		{"git push --force origin main", "work", true},
		{"git push --force-with-lease=main:abc origin HEAD:main", "work", true},
		{"git push --mirror", "work", true},
		{"git push --all origin", "work", true},
		{"git push origin 'refs/heads/*:refs/heads/*'", "work", true},
		{"git push origin :main", "work", true},
		{"git push origin --delete main", "work", true},
		{"git push -o ci.skip origin HEAD:main", "work", true},
		{"git push", "main", true},
		{"git push origin", "main", true},
		{"git push -u origin HEAD", "main", true},
		{"git -C . push origin HEAD:main", "work", true},
		{"env GIT_TRACE=1 git push origin HEAD:main", "work", true},
		{"sh -c 'git push origin HEAD:main'", "work", true},
		{"/usr/bin/git push origin HEAD:main", "work", true},
		{"git push origin work", "work", false},
		{"git push -u origin HEAD", "work", false},
		{"git push", "work", false},
		{"git push origin HEAD:refs/heads/mainline", "work", false},
		{"git push origin main:work", "work", false},
		{"git push origin --tags", "main", false},
		{"git push origin HEAD:refs/tags/main", "work", false},
		// a commit, merge or branch move of the default branch while it is checked out
		{"git commit -m x", "main", true},
		{"git commit --no-verify -am x", "main", true},
		{"git merge w2", "main", true},
		{"git pull", "main", true},
		{"git pull --rebase origin main", "main", true},
		{"git rebase work", "main", true},
		{"git cherry-pick abc123", "main", true},
		{"git revert HEAD", "main", true},
		{"git reset --hard HEAD~1", "main", true},
		{"git reset --soft abc123", "main", true},
		{"git commit -m x", "work", false},
		{"git merge main", "work", false},
		{"git pull origin main", "work", false},
		{"git rebase main", "work", false},
		{"git cherry-pick abc123", "work", false},
		{"git reset --hard HEAD~1", "work", false},
		{"git reset", "main", false},
		{"git reset --hard", "main", false},
		{"git reset HEAD a.md", "main", false},
		{"git reset -- a.md", "main", false},
		{"git status && git log", "main", false},
		{"git checkout main", "work", false},
		// after a switch to the default branch in the same line, and back
		{"git checkout main && git merge w2", "work", true},
		{"git switch main && git pull", "work", true},
		{"git checkout -q main; git commit -m x", "work", true},
		{"git checkout main && git reset --hard w2", "work", true},
		{"cd sub && git switch main && git cherry-pick abc", "work", true},
		{"git checkout work && git merge main", "main", false},
		{"git switch -c fix && git commit -m x", "main", false},
		{"git checkout -b fix && git commit -m x", "main", false},
		{"git checkout --detach && git commit -m x", "main", false},
		{"git checkout main -- a.md && git commit -m x", "work", false},
		// a move of the default branch from any branch
		{"git branch -f main HEAD", "work", true},
		{"git branch --force main w2", "work", true},
		{"git branch -M w2 main", "work", true},
		{"git update-ref refs/heads/main HEAD", "work", true},
		{"git update-ref -d refs/heads/main", "work", true},
		{"git update-ref HEAD abc", "main", true},
		{"git checkout -B main w2", "work", true},
		{"git switch -C main", "work", true},
		{"git fetch . w2:main", "work", true},
		{"git branch -f fix HEAD", "work", false},
		{"git branch fix", "work", false},
		{"git update-ref refs/heads/fix HEAD", "work", false},
		{"git fetch origin main", "work", false},
		{"git fetch origin main:refs/remotes/origin/main", "work", false},
		// git in another repository
		{"git -C /tmp/se/other commit -m x", "main", false},
	} {
		want := map[bool]string{true: "warn", false: "allow"}[c.lands]
		if got, a := guardPushDev(t, c.line, c.on, false); got != want {
			t.Errorf("on %s, %s: %s, want %s (%+v)", c.on, c.line, got, want, a)
		}
		if !c.lands {
			continue
		}
		if got, a := guardPushDev(t, c.line, c.on, true); got != "refuse" || !strings.Contains(a.Note.Cause, "main, the default branch") {
			t.Errorf("on %s, %s, refuse: %s (%+v)", c.on, c.line, got, a)
		}
	}
}

// The default branch is the one se push dev finds: origin/HEAD first, then init.defaultBranch, then main or master.
func TestGuardPushDevDefault(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("trunk")
	if _, err := g.CommitAll("first", true); err != nil {
		t.Fatal(err)
	}
	_ = g.CheckoutNew("main")
	g.SetConfig("init.defaultBranch", "trunk")
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
	guard := func(line string) cli.Answer {
		args, _ := json.Marshal(map[string]string{"command": line})
		return Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
	}
	if a := guard("git commit -m x"); len(a.Warnings) > 0 {
		t.Errorf("a commit on main, the default branch is trunk: %+v", a)
	}
	if a := guard("git push origin HEAD:trunk"); len(a.Warnings) != 1 || !strings.Contains(a.Warnings[0].Cause, "trunk, the default branch") {
		t.Errorf("a push to trunk: %+v", a)
	}
}

// CR-10 L1, CR-9: in a foreign project the door does not fire on a push to dev either.
func TestGuardPushDevForeign(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj"})
	g := vcs.NewFake(tree)
	g.Init("main")
	_, _ = g.CommitAll("first", true)
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}), Env: map[string]string{}}
	for _, line := range []string{"git push origin HEAD:main", "git commit -m x", "git branch -f main HEAD", "se hook prompt"} {
		args, _ := json.Marshal(map[string]string{"command": line})
		if a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Args: string(args)}); a.Kind != cli.Done || len(a.Warnings) > 0 {
			t.Errorf("%s: %+v", line, a)
		}
	}
	if _, err := tree.Read(".se/op.log"); err == nil {
		t.Error("the guard wrote the op log in a foreign project")
	}
}

// CR-10 L2 (C29 use 11, F12): se hook in a tool call of the agent is refused, in every form the guard reads; only
// the harness calls a hook.
func TestGuardSeHook(t *testing.T) {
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
		{"se state", "allow"},
		{"se check ch6/goals.md", "allow"},
	})
	if !strings.Contains(log, "\trefused\tmodule=harness\tentry=se hook") {
		t.Errorf("op log: %s", log)
	}
	for _, line := range []string{"se hook prompt", "sh -c 'se hook prompt'"} {
		a := guardAnswer(t, line)
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "se hook") || !strings.Contains(a.Note.Cause, "only the harness") {
			t.Errorf("%s: %+v", line, a)
		}
	}
}

// guardAnswer runs the guard on one shell line in an SE project at /w/proj and gives its answer.
func guardAnswer(t *testing.T, line string) cli.Answer {
	t.Helper()
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
	args, _ := json.Marshal(map[string]string{"command": line})
	return Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
}

// C28 use 6: a project tool states the hand commands it replaces (E4.replaced); the guard warns naming the tool, or
// refuses as step.<tool>.manual says.
func TestGuardProjectTool(t *testing.T) {
	for _, c := range []struct {
		toml, line string
		want       cli.Kind
		warns      bool
	}{
		{"", "go vet ./...", cli.Done, true},
		{"", "go vet ./... -v", cli.Done, true},
		{"", "go vet", cli.Done, false},
		{"", "go build ./...", cli.Done, false},
		{"step.vet-build.manual: refuse\n", "go vet ./...", cli.Refusal, false},
	} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
		_ = tree.Seed("se.yaml", []byte(c.toml))
		g := vcs.NewFake(tree)
		g.Init("main")
		if _, err := g.Commit("settings", nil, []string{"se.yaml"}); err != nil {
			t.Fatal(err)
		}
		x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
			Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj", Calls: sio.Calls{
				"E4.replaced": func(sio.IO, json.RawMessage) (any, error) {
					return []map[string]any{{"words": []string{"go", "vet", "./..."}, "id": "vet-build", "tool": "se vet-build"}}, nil
				}}}
		args, _ := json.Marshal(map[string]string{"command": c.line})
		a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
		warned := slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return n.Remedy == "se vet-build" })
		if a.Kind != c.want || warned != c.warns || c.want == cli.Refusal && a.Note.Remedy != "se vet-build" {
			t.Errorf("%q %q: %+v", c.toml, c.line, a)
		}
	}
}

// F28, C29 use 1 (C04 step.push-release.manual, default refuse): a hand push of the release branch (release.branch)
// is refused naming se push release; set to allow, it is a warning. Another branch is not the release branch.
func TestGuardPushRelease(t *testing.T) {
	for _, c := range []struct{ line, toml, want string }{
		{"git push origin release", "", "refuse"},
		{"git push origin HEAD:release", "", "refuse"},
		{"git push origin stable", "components:\n  se:\n    config:\n      checks:\n        release.branch: stable\n", "refuse"},
		{"git push origin release", "components:\n  se:\n    config:\n      checks:\n        release.branch: stable\n", "allow"},
		{"git push origin release", "step.push-release.manual: allow\n", "warn"},
	} {
		tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
		_ = tree.Seed("se.yaml", []byte(c.toml))
		g := vcs.NewFake(tree)
		g.Init("main")
		if _, err := g.CommitAll("first", true); err != nil {
			t.Fatal(err)
		}
		_ = g.CheckoutNew("work")
		x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
			Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
		args, _ := json.Marshal(map[string]string{"command": c.line})
		a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: string(args)})
		got := "allow"
		switch {
		case a.Kind == cli.Refusal && a.Note.Remedy == "se push release" && strings.HasPrefix(a.Note.Cause, "push to release by hand"):
			got = "refuse"
		case slices.ContainsFunc(a.Warnings, func(n cli.Note) bool { return n.Remedy == "se push release" }):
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
// .se/, and a commit with no handover in it pass.
func TestGuardRefusesACommitThatAddsAHandover(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Owners(resolve.BuiltinTable().Owners), Local: resolve.BuiltinTable().Local, Repo: "/w/proj", Temp: "/tmp/se"})
	_ = tree.Seed("se.yaml", []byte("{}\n"))
	_ = tree.Seed("HANDOVER.md", []byte("old\n"))
	g := vcs.NewFake(tree)
	g.Init("main")
	if _, err := g.CommitAll("start", false); err != nil {
		t.Fatal(err)
	}
	x := sio.IO{Files: tree, VCS: g, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}),
		Env: map[string]string{"HOME": "/home/p"}, Dir: "/w/proj"}
	commit := func() cli.Answer {
		return Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: `{"command": "git add -A && git commit -m wip"}`})
	}
	_ = tree.Seed("HANDOVER.md", []byte("changed\n"))
	_ = tree.Seed(".se/handover.md", []byte("---\nformat: handover/1\n---\n"))
	_ = tree.Seed("notes/a.md", []byte("a\n"))
	if a := commit(); a.Kind == cli.Refusal {
		t.Fatalf("no handover added: %+v", a)
	}
	for _, p := range []string{"docs/handover.md", "handover.md", "notes/HANDOVER.md"} {
		_ = tree.Seed(p, []byte("x\n"))
		a := commit()
		if a.Kind != cli.Refusal || !strings.Contains(a.Note.Cause, "adds a handover ("+p+")") {
			t.Errorf("%s: %+v", p, a)
		}
		if a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Bash", Cwd: "/w/proj", Args: `{"command": "git status"}`}); a.Kind == cli.Refusal {
			t.Errorf("%s: git status refused: %+v", p, a)
		}
		_ = tree.Remove(p, "")
	}
}

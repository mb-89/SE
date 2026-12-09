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
)

// TestRead checks how the guard reads shell lines: refused (rule), not built yet, unguarded, or allowed.
func TestRead(t *testing.T) {
	env := map[string]string{"HOME": "/home/p"}
	for _, c := range []struct{ line, want string }{
		{"git push --no-verify", "refuse A8"},
		{"git push origin HEAD --no-verify", "refuse A8"},
		{"ls && git push --no-verify origin work", "refuse A8"},
		{"git -c core.hooksPath=/dev/null push origin work", "refuse A8"},
		{"git -c 'core.hooksPath=/tmp/x' commit -m x", "refuse A8"},
		{"git --config-env=core.hooksPath=X push", "refuse A8"},
		{"env FOO=1 timeout 5 git push --no-verify", "refuse A8"},
		{"G=git; $G push --no-verify", "refuse A8"},
		{"git push origin work", "allow"},
		{"git log --oneline | head -5 2>&1", "allow"},
		{"ls > /dev/null", "allow"},
		{`echo "a; b" 'c > d'`, "allow"},
		{"git commit -m 'x\ny'", "allow"},
		{"echo x > notes.md", "not built"},
		{"cd /etc && echo x > hosts", "not built"},
		{"cp a b", "not built"},
		{"se config set rule.x off", "refuse C04"},
		{"env SE_CALLER=person se config set rule.x off --project", "refuse C04"},
		{"se config show", "not built"},
		{"python tools/gen.py", "unguarded"},
		{"go build ./...", "unguarded"},
		{"echo $(date)", "unguarded"},
		{"echo $UNSET", "unguarded"},
		{"echo $HOME", "allow"},
		{"echo 'open", "unguarded"},
		{"git frobnicate", "unguarded"},
		// Finding 7 of the wave 1 review: the forms the guard can read.
		{"git push --no-verif origin work", "refuse A8"},
		{"git push --no-veri", "refuse A8"},
		{"git push --no-verbose origin work", "allow"},
		{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=/dev/null git push", "refuse A8"},
		{"env GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hookspath GIT_CONFIG_VALUE_0=x git push", "refuse A8"},
		{"export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=x; git push", "refuse A8"},
		{`GIT_CONFIG_PARAMETERS="'core.hooksPath'='/dev/null'" git push`, "refuse A8"},
		{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=user.name GIT_CONFIG_VALUE_0=x git push", "allow"},
		{"git config core.hooksPath /dev/null", "refuse A8"},
		{"git config --local core.hooksPath /dev/null", "refuse A8"},
		{"git config set core.hooksPath x", "refuse A8"},
		{"git config core.hooksPath", "allow"},
		{"git config --get core.hooksPath", "allow"},
		{"git config --unset core.hooksPath", "allow"},
		{"sort -o se.toml x", "refuse C04"},
		{"sort -ose.toml x", "refuse C04"},
		{"sort -ro ./se.toml x", "refuse C04"},
		{"sort --output=se.toml x", "refuse C04"},
		{"sort --out se.toml x", "refuse C04"},
		{"uniq --skip-fields 1 x se.toml", "refuse C04"},
		{"uniq --skip-fields 1 x", "allow"},
		{"uniq x .se/sessions/c1.toml", "refuse C04"},
		{"echo 'a = 1' > .se/sessions/c1.toml", "refuse C04"},
		{"cat x >> se.toml", "refuse C04"},
		{"sort -o out.txt x", "not built"},
		{"uniq -f 1 x y", "not built"},
		{"sort -t o x", "allow"},
		{"uniq -f 1 x", "allow"},
		// Finding 1 of the wave 2 review: an agent's `se config set` in a wrapped form.
		{`sh -c "se config set rule.des-004.on false --project --reason x"`, "refuse C04"},
		{`bash -lc 'cd sub && se config set rule.x off'`, "refuse C04"},
		{`bash -o pipefail -c "se config set rule.x off"`, "refuse C04"},
		{`eval "se config set rule.x off"`, "refuse C04"},
		{"env -u SE_CHAT_ID se config set rule.x off", "refuse C04"},
		{"env -i PATH=/bin /usr/local/bin/se config set rule.x off", "refuse C04"},
		{`env -S "se config set rule.x off"`, "refuse C04"},
		{"echo off | xargs -n 1 se config set rule.x", "refuse C04"},
		{"exec se config set rule.x off", "refuse C04"},
		{"command se config set rule.x off", "refuse C04"},
		{"sudo -u me se config set rule.x off", "refuse C04"},
		{"timeout -s KILL 5 se config set rule.x off", "refuse C04"},
		{"nice -n 5 git push --no-verify", "refuse A8"},
		{`sh -c "sh -c 'git push --no-verify'"`, "refuse A8"},
		{`sh -c "ls"`, "allow"},
		{"sh tools/x.sh", "unguarded"},
		// Finding 8 of the wave 2 review (C04 error 3): the other writes to the settings files.
		{"cp /tmp/x se.toml", "refuse C04"},
		{"cp -f /tmp/x ./se.toml", "refuse C04"},
		{"cp /tmp/se.toml .", "refuse C04"},
		{"cp -t .se/sessions /tmp/c9.toml", "refuse C04"},
		{"cp --target-directory=.se/sessions /tmp/c9.toml", "refuse C04"},
		{"mv x se.toml", "refuse C04"},
		{"mv se.toml se.toml.bak", "refuse C04"},
		{"mv x .se/sessions", "refuse C04"},
		{"ln -sf /tmp/x se.toml", "refuse C04"},
		{"install -m 644 x se.toml", "refuse C04"},
		{"rsync -a x se.toml", "refuse C04"},
		{"tee se.toml", "refuse C04"},
		{"printf x | tee -a .se/sessions/c9.toml", "refuse C04"},
		{"echo x | tee out.txt se.toml > /dev/null", "refuse C04"},
		{"sed -i s/a/b/ se.toml", "refuse C04"},
		{"sed -i.bak -e s/a/b/ se.toml", "refuse C04"},
		{"sed --in-place 's/a/b/' .se/sessions/c1.toml", "refuse C04"},
		{"dd if=/tmp/x of=se.toml", "refuse C04"},
		{"truncate -s 0 se.toml", "refuse C04"},
		{"rm se.toml", "refuse C04"},
		{"rm -f .se/sessions/c1.toml", "refuse C04"},
		{"cd .se/sessions && echo a > c9.toml", "refuse C04"},
		{"cd .se && cp /tmp/x sessions/c9.toml", "refuse C04"},
		{"cd /tmp && cd - && echo a > se.toml", "refuse C04"},
		{"sed s/a/b/ se.toml", "not built"},
		{"sed -n p se.toml", "not built"},
		{"tee out.txt", "not built"},
		{"cp se.toml /tmp/x", "not built"},
		{"cd .se/sessions && ls", "allow"},
	} {
		rd := read(c.line, env)
		got := "allow"
		switch {
		case rd.refuse != nil:
			got = "refuse " + rd.refuse.rule
		case rd.notBuilt:
			got = "not built"
		case len(rd.unguarded) > 0:
			got = "unguarded"
		}
		if got != c.want {
			t.Errorf("%q: %s, want %s (%+v)", c.line, got, c.want, rd)
		}
	}
}

// TestReplaced checks the map of replaced commands.
func TestReplaced(t *testing.T) {
	for line, n := range map[string]int{"go test ./...": 1, "pytest -q": 1, "npx jest && go test": 2, "go build": 0} {
		if got := len(read(line, nil).steps); got != n {
			t.Errorf("%q: %d steps, want %d", line, got, n)
		}
	}
}

// Finding 23 of the wave 1 review: the map of replaced commands is data (replaced.json), and each step has its
// manual setting.
func TestReplacedIsData(t *testing.T) {
	steps := replaced()
	if len(steps) == 0 || steps[0].ID == "" || len(steps[0].Words) == 0 || steps[0].Tool == "" {
		t.Fatalf("%+v", steps)
	}
	if Settings()["step."+steps[0].ID+".manual"] != manualDefault {
		t.Fatalf("%v", Settings())
	}
}

// E6 behaviour 1 and finding 4 of the wave 2 review: a Write outside the repository is refused; an absolute path
// in the repository is inside, whatever folder of it the call runs in. Finding 4 of the wave 3 review: also
// through a symbolic link to the repository (/v is a link to /w).
func TestGuardWriteTarget(t *testing.T) {
	tree := files.NewFake(files.Rules{Owners: files.Default(), Repo: "/w/proj"})
	tree.Link("/v", "/w")
	_ = tree.Seed("se.toml", []byte("format = \"settings/1\"\n"))
	x := sio.IO{Files: tree, Harness: harness.NewFake(nil), Clock: clock.NewFake(time.Time{}), Env: map[string]string{}}
	for _, c := range []struct {
		p, want string
	}{
		{"/etc/se-test.conf", "refuse Q16"},
		{"/w/project/a.md", "refuse Q16"},
		{"../x.md", "refuse Q16"},
		{"/w/proj/notes/a.md", "not built"},
		{"a/../notes/a.md", "not built"},
		{"/w/proj/se.toml", "refuse C04"},
		{"/w/proj/ch6/../.se/sessions/c1.toml", "refuse C04"},
		{"/v/proj/notes/a.md", "not built"},
		{"/v/proj/se.toml", "refuse C04"},
	} {
		args, _ := json.Marshal(map[string]string{"file_path": c.p, "content": "x"})
		a := Guard(x, sio.Event{Kind: "pre-tool", Name: "Write", Cwd: "/w/proj/ch6", Args: string(args)})
		got := map[cli.Kind]string{cli.Refusal: "refuse", cli.NotBuilt: "not built", cli.Done: "allow"}[a.Kind]
		if a.Kind == cli.Refusal {
			got += " " + map[bool]string{true: "Q16", false: "C04"}[strings.Contains(a.Note.Cause, "outside the repository")]
		}
		if got != c.want {
			t.Errorf("%s: %s, want %s (%+v)", c.p, got, c.want, a)
		}
	}
}

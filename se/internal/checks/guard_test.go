package checks

import "testing"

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

// E6 behaviour 1: a tool's path outside the repository (the working folder of the call) is outside.
func TestInRepo(t *testing.T) {
	for _, c := range []struct {
		p, cwd, want string
		ok           bool
	}{
		{"/etc/se-test.conf", "/w/proj", "", false},
		{"/w/proj/se.toml", "/w/proj", "se.toml", true},
		{"/w/project/a.md", "/w/proj", "", false},
		{"a/../se.toml", "/w/proj", "se.toml", true},
		{"../x.md", "/w/proj", "", false},
	} {
		got, ok := inRepo(c.p, c.cwd)
		if ok != c.ok || ok && got != c.want {
			t.Errorf("%s in %s: %q %v", c.p, c.cwd, got, ok)
		}
	}
}

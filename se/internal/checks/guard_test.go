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

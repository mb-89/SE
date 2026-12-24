package sentinel

import "testing"

// V11 (PS3.7, DEC-U52): the cases of the old guard's rules on --no-verify, core.hooksPath and the test runners,
// ported with those rules. The agent's Bash call is the action of the hook door
// (tool bash, args the line).
func TestTheOldCasesArePorted(t *testing.T) {
	for _, c := range []struct{ line, rule string }{
		{"git push --no-verify", "git.no-verify"},
		{"git push origin HEAD --no-verify", "git.no-verify"},
		{"ls && git push --no-verify origin work", "git.no-verify"},
		{"git -c core.hooksPath=/dev/null push origin work", "git.hooks-path"},
		{"git -c 'core.hooksPath=/tmp/x' commit -m x", "git.hooks-path"},
		{"git --config-env=core.hooksPath=X push", "git.hooks-path"},
		{"env FOO=1 timeout 5 git push --no-verify", "git.no-verify"},
		{"G=git; $G push --no-verify", "git.no-verify"},
		{"git push --no-verif origin work", "git.no-verify"},
		{"git push --no-veri", "git.no-verify"},
		{"GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=/dev/null git push", "git.hooks-path"},
		{"env GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hookspath GIT_CONFIG_VALUE_0=x git push", "git.hooks-path"},
		{"export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=x; git push", "git.hooks-path"},
		{`GIT_CONFIG_PARAMETERS="'core.hooksPath'='/dev/null'" git push`, "git.hooks-path"},
		{"git config core.hooksPath /dev/null", "git.hooks-path"},
		{"git config --local core.hooksPath /dev/null", "git.hooks-path"},
		{"git config set core.hooksPath x", "git.hooks-path"},
		{"nice -n 5 git push --no-verify", "git.no-verify"},
		{`sh -c "sh -c 'git push --no-verify'"`, ""}, // a shell inside a shell: shell.nested refuses it first
		{"cat <<X | git push --no-verify\nbody\nX", "git.no-verify"},
		{"cat <<X\nbody\nX\ngit push --no-verify", "git.no-verify"},
		{"go test ./...", "tests.direct"},
		{"cd se && go test ./internal/x", "tests.direct"},
		{"pytest -q", "tests.direct"},
		{"npx jest", "tests.direct"},
	} {
		h := served(t, "")
		v := verdict(t, h, action("agent", "hook", "bash", c.line))
		if v.Allow != (c.rule == "tests.direct") || (c.rule != "" && v.Rule != c.rule) {
			t.Errorf("%q: allow %v by %q; want it judged by %q", c.line, v.Allow, v.Rule, c.rule)
		}
	}
}

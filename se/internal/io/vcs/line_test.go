package vcs

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"se/internal/io/vcs/gitwords"
)

func TestLine(t *testing.T) {
	for in, want := range map[string]string{
		"To /tmp/r/.git/remote.git\n ! [remote rejected] main -> main (pre-receive hook declined)\nerror: failed to push some refs to '/tmp/r/.git/remote.git'": "! [remote rejected] main -> main (pre-receive hook declined)",
		"remote: closed today\nTo /r.git\n ! [remote rejected] main -> main (pre-receive hook declined)":                                                        "remote: closed today",
		"error: Your local changes to the following files would be overwritten by checkout:\n\tch6/contracts.json\nAborting":                                    "error: Your local changes to the following files would be overwritten by checkout: ch6/contracts.json",
		"\nhint: see x\nfatal: no branch\n": "fatal: no branch",
		"fatal: expected 'acknowledgments', received 'packfile'\nwarning: push negotiation failed; proceeding anyway with push\nTo .git/remote.git\n ! [remote rejected] main -> main (pre-receive hook declined)\nerror: failed to push some refs to '.git/remote.git'": "! [remote rejected] main -> main (pre-receive hook declined)",
		"hint: only hints": "hint: only hints",
	} {
		if got := gitwords.Line(errors.New(in)); got != want {
			t.Errorf("Line(%q) = %q, want %q", in, got, want)
		}
	}
}

// With the line ends of Windows (core.autocrlf), git warns of each file before it says why it fails: an error of the
// door begins with the cause, for SE shows its first line.
func TestRealAnErrorBeginsWithItsCause(t *testing.T) {
	if os.Getenv("SE_REAL") != "1" {
		t.Skip("real module: set SE_REAL=1")
	}
	d := t.TempDir()
	g := &Real{Dir: d, Env: []string{"HOME=" + d, "GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=core.autocrlf", "GIT_CONFIG_VALUE_0=true", "GIT_CONFIG_KEY_1=user.useConfigOnly", "GIT_CONFIG_VALUE_1=true"}}
	t.Cleanup(func() { _ = g.Close() })
	if err := g.run("", "init", "-q"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(d, "a.md"), []byte("a\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := g.Commit("a", nil, []string{"a.md"}); err == nil || !strings.HasPrefix(err.Error(), "Author identity unknown") {
		t.Errorf("a commit with no identity: %v; want the cause first", err)
	}
}

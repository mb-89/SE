package vcs

import (
	"errors"
	"os/exec"
	"testing"

	"se/internal/io/vcs/gitwords"
)

// With no git on the machine, each way to start it gives ErrNoGit, with the words of the system. None takes it as an answer.
func TestNoGitOnTheMachine(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	r := &Real{Dir: t.TempDir()}
	_, asked := r.git("", "status")
	kept := started(r.command(nil, nil, "cat-file", "--batch-command"))
	for name, err := range map[string]error{"a call": asked, "the kept process": kept} {
		if !errors.Is(err, gitwords.ErrNoGit) || !errors.Is(err, exec.ErrNotFound) || !gitwords.None(err) {
			t.Errorf("%s: %v; want ErrNoGit", name, err)
		}
		if want := exec.Command("git").Err; err == nil || want == nil || err.Error() != want.Error() {
			t.Errorf("%s: %v; want the words of the system: %v", name, err, want)
		}
	}
	if gitwords.None(errors.New("fatal: bad object")) || gitwords.None(nil) {
		t.Error("another error is taken as no git")
	}
}

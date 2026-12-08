package git

import (
	"errors"
	"testing"
)

func TestLine(t *testing.T) {
	for in, want := range map[string]string{
		"To /tmp/r/.git/remote.git\n ! [remote rejected] main -> main (pre-receive hook declined)\nerror: failed to push some refs to '/tmp/r/.git/remote.git'": "! [remote rejected] main -> main (pre-receive hook declined)",
		"remote: closed today\nTo /r.git\n ! [remote rejected] main -> main (pre-receive hook declined)":                                                        "remote: closed today",
		"error: Your local changes to the following files would be overwritten by checkout:\n\tch6/contracts.json\nAborting":                                    "error: Your local changes to the following files would be overwritten by checkout:",
		"\nhint: see x\nfatal: no branch\n": "fatal: no branch",
		"fatal: expected 'acknowledgments', received 'packfile'\nwarning: push negotiation failed; proceeding anyway with push\nTo .git/remote.git\n ! [remote rejected] main -> main (pre-receive hook declined)\nerror: failed to push some refs to '.git/remote.git'": "! [remote rejected] main -> main (pre-receive hook declined)",
		"hint: only hints": "hint: only hints",
	} {
		if got := Line(errors.New(in)); got != want {
			t.Errorf("Line(%q) = %q, want %q", in, got, want)
		}
	}
}

package app

import (
	"fmt"
	"strings"
	"testing"

	sio "se/internal/io"
	"se/internal/io/vcs"
	"se/internal/state"
)

// passing is a project without the flow tool whose gate-5 waits for the person, on the branch, with a remote or none.
func passing(t *testing.T, branch, remote string) (x sio.IO, write func(p, text string), bare *vcs.Bare) {
	t.Helper()
	x, write = gates(t, nil, false)
	g := x.VCS.(*vcs.Fake)
	if err := g.SetIdentity("kim", "kim@example.com"); err != nil {
		t.Fatal(err)
	}
	if remote != "" {
		bare = g.InitBare(remote)
		if err := x.VCS.AddRemote("origin", remote); err != nil {
			t.Fatal(err)
		}
	}
	if err := x.VCS.CheckoutNew(branch); err != nil {
		t.Fatal(err)
	}
	overTheGate(t, x, write)
	return x, write, bare
}

// serves: F4.b, F61.d
// Only a gate pushes (DEC-U82): a step commits, and the yes of the person to a gate sends the work to the remote as se push does. What is not
// committed stays behind, and the answer names it.
func TestAGatePushes(t *testing.T) {
	x, write, bare := passing(t, "work", "/remote.git")
	if len(bare.Refs) != 0 {
		t.Fatalf("a step pushed: %v", bare.Refs)
	}
	x.Env["SE_CHAT"] = "c1"
	ends(t, x, "", "gate-5", "ready for the person")
	delete(x.Env, "SE_CHAT")
	if len(bare.Refs) != 0 {
		t.Fatalf("an agent's call pushed: %v", bare.Refs)
	}
	write("notes.txt", "a file that nobody committed\n")
	code, out, errs := run(x, "y\n", "gate-5")
	head, err := x.VCS.Head("HEAD")
	if code != 0 || err != nil || bare.Refs["work"] != head.ID || !strings.Contains(out, "gate-5: passed") || !strings.Contains(out, "not committed, so not pushed: notes.txt") {
		t.Fatalf("%d %q %q; the remote has %v, and here is %s (%v)", code, out, errs, bare.Refs, head.ID, err)
	}
	write("ch6/a/a.md", "the next chapter")
	ends(t, x, "", "6.1", "committed")
	if bare.Refs["work"] != head.ID {
		t.Error("the step after the gate pushed")
	}
}

// serves: F4.b
// A remote that fell silent may have the work: the answer to the yes does not say that it is not pushed.
func TestAGateWhoseRemoteFallsSilent(t *testing.T) {
	x, _, _ := passing(t, "work", "/remote.git")
	x.VCS = silent{x.VCS.(*vcs.Fake)}
	code, out, errs := run(x, "y\n", "gate-5")
	if code != 0 || !strings.Contains(out, "gate-5: passed") || !strings.Contains(errs, "the gate has passed; whether the work is on the remote is not known: ") ||
		strings.Contains(errs, "not pushed") || !strings.Contains(errs, "se push") {
		t.Errorf("%d %q %q", code, out, errs)
	}
}

// silent is a remote that takes a push and never answers.
type silent struct{ *vcs.Fake }

func (silent) Push(string, string) error { return fmt.Errorf("git push: %w", vcs.ErrSilent) }

// serves: F4.b
// What se push refuses the gate does not push either. The yes stands, and the answer says in one sentence that the work is not on the remote, why,
// and that se push is the way on.
func TestAGateThatIsNotPushed(t *testing.T) {
	for name, c := range map[string]struct {
		branch, remote string
		before         func(x sio.IO, write func(p, text string), bare *vcs.Bare)
		says           string
	}{
		"no remote": {"work", "", nil, "remote"},
		"a file that never goes out": {"work", "/remote.git", func(x sio.IO, write func(p, text string), _ *vcs.Bare) {
			write("docs/handover.md", "what I was at\n")
			if _, err := x.VCS.Commit("a note", nil, []string{"docs/handover.md"}); err != nil {
				t.Fatal(err)
			}
		}, "handover"},
		"a hook of the remote": {"work", "/remote.git", func(_ sio.IO, _ func(p, text string), bare *vcs.Bare) {
			bare.Refuse("the private check found a name")
		}, "the private check found a name"},
		"the release branch": {"release", "/remote.git", nil, "release is the release branch, and only a release moves it"},
	} {
		x, write, bare := passing(t, c.branch, c.remote)
		if c.before != nil {
			c.before(x, write, bare)
		}
		code, out, errs := run(x, "y\n", "gate-5")
		st, err := state.ReadStatus(x)
		if code != 0 || !strings.Contains(out, "gate-5: passed") || !strings.Contains(errs, "the gate has passed, and it is not pushed: ") || !strings.Contains(errs, c.says) ||
			c.branch == "work" && !strings.Contains(errs, "se push is the way on") || strings.Contains(errs, "git push") {
			t.Errorf("%s: %d %q %q", name, code, out, errs)
		}
		if err != nil || st.Gate["gate-5"] != "passed" || strings.Contains(st.Local, "git push") {
			t.Errorf("%s: the gate is %q, and the state says %q (%v)", name, st.Gate["gate-5"], st.Local, err)
		}
		if bare != nil && len(bare.Refs) != 0 {
			t.Errorf("%s: the remote has %v", name, bare.Refs)
		}
	}
}

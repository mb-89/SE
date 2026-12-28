package app

import (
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
// Only a gate pushes (DEC-U82): a step commits, and the yes of the person to a gate sends the branch that is checked out to the remote. A push that
// fails is a warning, and the gate stands.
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
	ends(t, x, "y\n", "gate-5", "pushed work to origin")
	head, err := x.VCS.Head("HEAD")
	if err != nil || bare.Refs["work"] != head.ID {
		t.Errorf("the remote has %v, and here is %s (%v)", bare.Refs, head.ID, err)
	}
	if st, err := state.ReadStatus(x); err != nil || strings.Contains(st.Local, "gate-5") {
		t.Errorf("a gate that is on the remote: %q %v", st.Local, err)
	}
	write("ch6/a/a.md", "the next chapter")
	ends(t, x, "", "6.1", "committed")
	if bare.Refs["work"] != head.ID {
		t.Error("the step after the gate pushed")
	}
}

// serves: F4.b
// What keeps the gate from the remote is said at the gate, and se state names the gate where there is a remote.
func TestAGateThatIsNotOnTheRemote(t *testing.T) {
	for name, c := range map[string]struct {
		branch, remote string
		refuse         bool
		says, state    string
	}{
		"no remote":          {"work", "", false, "not pushed: the repository has no remote", ""},
		"refused":            {"work", "/remote.git", true, "not pushed: the push of work to origin was refused: ", "of gate gate-5; remedy: push work"},
		"the release branch": {"release", "/remote.git", false, "not pushed: release is the release branch, and only se release moves it", "of gate gate-5"},
	} {
		x, _, bare := passing(t, c.branch, c.remote)
		if c.refuse {
			bare.Refuse("the private check found a name")
		}
		code, out, errs := run(x, "y\n", "gate-5")
		st, err := state.ReadStatus(x)
		if code != 0 || !strings.Contains(out, "gate-5: passed") || !strings.Contains(errs, c.says) || c.refuse && !strings.Contains(errs, "the private check found a name") {
			t.Errorf("%s: %d %q %q", name, code, out, errs)
		}
		if err != nil || st.Gate["gate-5"] != "passed" || c.state == "" && strings.Contains(st.Local, "gate") || !strings.Contains(st.Local, c.state) {
			t.Errorf("%s: the gate is %q, and the state says %q (%v)", name, st.Gate["gate-5"], st.Local, err)
		}
		if bare != nil && len(bare.Refs) != 0 {
			t.Errorf("%s: the remote has %v", name, bare.Refs)
		}
	}
}

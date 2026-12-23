package stories

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The variables that choose what the container gets. Before a push to main, play the way of the next session with
//
//	SE_REAL=1 SE_AGENT=recorded SE_PLAY_SE=<commit> SE_PLAY_FLOW=<flow.html> se test se/tests/stories/flow_test.go
const (
	playSE   = "SE_PLAY_SE"   // a commit of this repository; "": the commit that is checked out, with the changes of its files
	playFlow = "SE_PLAY_FLOW" // the file of the flow tool that SE's main has then; "": the one of that commit
)

// setupLine is the setup script of the cloud environment, as tools/cloud-setup.sh gives it.
const setupLine = "git -C SE fetch -q origin main && git -C SE show FETCH_HEAD:tools/cloud-setup.sh | sh -s -- SE || true"

// container gives the machine of a new session in the cloud: the folder dir with the clone of SE on main, SE installed from
// there by the setup script of the environment, and a Git that knows the person.
func container(t *testing.T) (m *Machine, dir string) {
	t.Helper()
	m = NewMachine(t)
	dir = folder(t, m, "work")
	git := func(at string, args ...string) string {
		t.Helper()
		out, code := m.Run(t, at, "", append([]string{"git"}, args...)...)
		if code != 0 {
			t.Fatalf("git %v: %d\n%s", args, code, out)
		}
		return strings.TrimSpace(out)
	}
	if err := os.WriteFile(filepath.Join(m.Home, ".gitconfig"), []byte("[user]\n\tname = Test Person\n\temail = person@example.com\n[protocol \"file\"]\n\tallow = always\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	top, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	commit := os.Getenv(playSE)
	if commit == "" { // the test runs what is in the checkout, also before a commit of it
		if commit = git(top, "stash", "create"); commit == "" {
			commit = "HEAD"
		}
	}
	origin := filepath.Join(m.Home, "origin.git")
	git(m.Home, "init", "-q", "--bare", "-b", "main", origin)
	git(origin, "config", "receive.shallowUpdate", "true") // a job of GitHub has no whole history
	git(top, "push", "-q", "--no-verify", origin, commit+"^{commit}:refs/heads/main")
	se := filepath.Join(dir, "SE")
	git(dir, "clone", "-q", "file://"+filepath.ToSlash(origin), "SE")
	if f := os.Getenv(playFlow); f != "" {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(se, ".flow", "flow.html"), b, 0o644); err != nil {
			t.Fatal(err)
		}
		git(se, "commit", "-q", "--allow-empty", "-am", "the flow tool to play")
		git(se, "push", "-q", "--no-verify", "origin", "main")
	}
	setups.Lock()
	defer setups.Unlock()
	defer func() { m.Run(t, m.Home, "", "se", "status") }() // the hub holds its port from now on
	if out, code := m.Run(t, dir, "", "sh", "-c", setupLine); code != 0 || !strings.Contains(out, "SE from main (") || !strings.Contains(out, "is installed") {
		t.Fatalf("the setup script of the environment: %d\n%s", code, out)
	}
	return m, dir
}

// The setup line that the test runs is the one that the owner put into the environment.
func TestTheSetupLineIsTheEnvironments(t *testing.T) {
	b, err := os.ReadFile("../../../tools/cloud-setup.sh")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "\n#   "+setupLine+"\n") {
		t.Errorf("tools/cloud-setup.sh does not give the line %s", setupLine)
	}
}

// needsNode skips the test where Node is missing, and gives it.
func needsNode(t *testing.T) string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("the flow tool needs node")
	}
	return node
}

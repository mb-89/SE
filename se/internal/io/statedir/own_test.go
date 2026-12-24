package statedir

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	sio "se/internal/io/port"
)

// rig is a machine in a folder of the test.
type rig struct {
	t   *testing.T
	tmp string
}

func (r rig) put(p string) string {
	r.t.Helper()
	p = filepath.Join(r.tmp, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
		r.t.Fatal(err)
	}
	return p
}

func (r rig) env(given string) map[string]string {
	home := filepath.Join(r.tmp, "home")
	return map[string]string{"HOME": home, "USERPROFILE": home, "XDG_RUNTIME_DIR": filepath.Join(r.tmp, "run"), sio.HubDirEnv: given}
}

// home gives the folder of the hub of the program se, which got the folder given; "" for that of the machine.
func (r rig) home(se, given string) string {
	r.t.Helper()
	r.t.Setenv(sio.HubDirEnv, given)
	env := r.env(given)
	Settle(env, se)
	if now := os.Getenv(sio.HubDirEnv); now != env[sio.HubDirEnv] {
		r.t.Errorf("the process has %q, and its environment %q", now, env[sio.HubDirEnv])
	}
	if own := owner(env[sio.HubDirEnv]) != ""; (Beside(env) != "") != own {
		r.t.Errorf("%s: the notes go to %q", se, Beside(env))
	}
	return env[sio.HubDirEnv]
}

// HUB1.10: only the installed SE uses the hub of the machine. Any other program gets a home that its path names, and leaves a folder
// alone that a person or a test set.
func TestAProgramBesideTheInstalledOneHasItsHome(t *testing.T) {
	r := rig{t, t.TempDir()}
	build, other := r.put("wt/se"), r.put("wt2/se")
	mine := r.home(build, "")
	if owner(mine) != build || mine == r.home(other, "") {
		t.Errorf("the home of a build: %q", mine)
	}
	se := r.put("home/.se/bin/se")
	for _, given := range []string{"", mine} { // its hub starts its module host and the hub after it with its home
		if d := r.home(build, given); d != mine {
			t.Errorf("an SE is installed now, and the home of the build is %q, no more %q", d, mine)
		}
	}
	if d := r.home(se, mine); d != "" {
		t.Errorf("the installed SE that a build started has the home %s", d)
	}
	if d := r.home(other, mine); owner(d) != other {
		t.Errorf("a build that another one started has the home %s", d)
	}
	if link := filepath.Join(r.tmp, "link"); os.Symlink(se, link) == nil && r.home(link, "") != "" {
		t.Error("a link to the installed SE has a home")
	}
	for _, set := range []string{"set", "x/at/hub"} {
		if set = filepath.Join(r.tmp, filepath.FromSlash(set)); r.home(build, set) != set {
			t.Errorf("the folder %s that a person set is another one", set)
		}
	}
	if err := os.RemoveAll(mine); err != nil {
		t.Fatal(err)
	}
	if d := r.home(se, mine); d != "" {
		t.Errorf("the installed SE keeps the home %s, which is gone", d)
	}
	r.home(build, "")
	_ = os.Remove(other)
	r.home(r.put("wt3/se"), "")
	if left, _ := filepath.Glob(filepath.Join(r.tmp, "run", "se", homes, "*")); len(left) != 2 {
		t.Errorf("%d homes; want those of the two builds that are there", len(left))
	}
}

// Many programs start at once: none removes the home of another one that is there, and none reads a home half written.
func TestStartsAtOnceKeepEachHome(t *testing.T) {
	t.Setenv(sio.HubDirEnv, "")
	r := rig{t, t.TempDir()}
	var ses []string
	for _, n := range strings.Fields("a b c d e f g h") {
		ses = append(ses, r.put(n+"/se"))
	}
	for round := range 50 {
		var wg sync.WaitGroup
		dirs := make([]string, len(ses))
		for i, se := range ses {
			wg.Go(func() {
				env := r.env("")
				Settle(env, se)
				dirs[i] = env[sio.HubDirEnv]
			})
		}
		wg.Wait()
		for i, d := range dirs {
			if owner(d) != ses[i] {
				t.Fatalf("round %d: the home of %s is of %q", round, ses[i], owner(d))
			}
			if left, _ := os.ReadDir(d); len(left) != 1 {
				t.Fatalf("round %d: %d files in a home", round, len(left))
			}
		}
		_ = os.RemoveAll(filepath.Join(r.tmp, "run"))
	}
}

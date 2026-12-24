package statedir

import (
	"os"
	"path/filepath"
	"testing"

	sio "se/internal/io"
)

// HUB1.10: only the installed SE uses the hub of the machine, while there is one. Any other program gets a home that its path names,
// and leaves a folder alone that a person or a test set.
func TestAProgramBesideTheInstalledOneHasItsHome(t *testing.T) {
	tmp := t.TempDir()
	put := func(p string) string {
		p = filepath.Join(tmp, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	build, other := put("wt/se"), put("wt2/se")
	home := func(se, given string) string {
		t.Setenv(sio.HubDirEnv, given)
		env := map[string]string{"HOME": filepath.Join(tmp, "home"), "USERPROFILE": filepath.Join(tmp, "home"), "XDG_RUNTIME_DIR": filepath.Join(tmp, "run"), sio.HubDirEnv: given}
		Settle(env, se)
		if now := os.Getenv(sio.HubDirEnv); now != env[sio.HubDirEnv] {
			t.Errorf("the process has %q, and its environment %q", now, env[sio.HubDirEnv])
		}
		if (Beside(env) != "") != isHome(env[sio.HubDirEnv]) {
			t.Errorf("%s: the notes go to %q", se, Beside(env))
		}
		return env[sio.HubDirEnv]
	}
	if d := home(build, ""); d != "" {
		t.Errorf("no SE is installed, and a build has the home %s", d)
	}
	se := put("home/.se/bin/se")
	mine := home(build, "")
	if !isHome(mine) || mine != home(build, "") || mine == home(other, "") {
		t.Errorf("the home of a build: %q", mine)
	}
	if d := home(se, mine); d != "" {
		t.Errorf("the installed SE that a build started has the home %s", d)
	}
	if d := home(other, mine); d == mine || !isHome(d) {
		t.Errorf("a build that another one started has the home %s", d)
	}
	if d := home(build, filepath.Join(tmp, "set")); d != filepath.Join(tmp, "set") {
		t.Errorf("a folder that a person set became %s", d)
	}
	_ = os.Remove(other)
	home(put("wt3/se"), "")
	if left, _ := filepath.Glob(filepath.Join(tmp, "run", "se", homes, "*")); len(left) != 2 {
		t.Errorf("%d homes; want those of the two builds that are there", len(left))
	}
}

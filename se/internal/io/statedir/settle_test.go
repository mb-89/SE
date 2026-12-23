package statedir

import (
	"os"
	"path/filepath"
	"testing"

	sio "se/internal/io"
)

// HUB1.10: a program that is not at the path of the installed SE works in a runtime folder of its own, and each program that it
// starts finds its own one: the same for a program of the same build, another one for each other. SE_HUB_DIR stays as a person set it.
func TestAProgramAtAnotherPathHasItsOwnFolder(t *testing.T) {
	home, bin := t.TempDir(), t.TempDir()
	plain := func() map[string]string {
		return map[string]string{"HOME": home, "USERPROFILE": home, "XDG_RUNTIME_DIR": filepath.Join(home, "run"), "LOCALAPPDATA": filepath.Join(home, "run")}
	}
	at := filepath.FromSlash(sio.InstalledSE(plain()))
	one, two, link := filepath.Join(bin, "one", "se"), filepath.Join(bin, "two", "se"), filepath.Join(bin, "link", "se")
	for _, p := range []string{at, one, two, link} {
		if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(p), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	shared := OfHub(plain())
	env := plain()
	if got := Settle(env, at); got != at || env[sio.HubDirEnv] != "" || !IsInstalled(env, at) || Keeper(env, at) != "" {
		t.Errorf("the installed SE: %q in %q", got, env[sio.HubDirEnv])
	}
	env = plain()
	if got := Settle(env, one); got != one || env[sio.HubDirEnv] != Own(shared, one) || OwnOf(env, one) == "" || IsInstalled(env, one) || Keeper(env, one) != at {
		t.Errorf("a program beside it: %q in %q, its notes are kept by %q", got, env[sio.HubDirEnv], Keeper(env, one))
	}
	if Settle(env, one); env[sio.HubDirEnv] != Own(shared, one) {
		t.Errorf("a program of the same build, started by it: %q", env[sio.HubDirEnv])
	}
	if err := Claim(Own(shared, one), one, "hub"); err != nil {
		t.Fatal(err)
	}
	if Settle(env, two); env[sio.HubDirEnv] != Own(shared, two) {
		t.Errorf("a program of another build, started by it: %q; want its own folder", env[sio.HubDirEnv])
	}
	env = plain()
	Settle(env, one)
	if got := Settle(env, at); got != at || env[sio.HubDirEnv] != "" {
		t.Errorf("the installed SE, started by it: %q in %q; want the folder of the machine", got, env[sio.HubDirEnv])
	}
	env = plain()
	env[sio.HubDirEnv] = filepath.Join(home, "given")
	if Settle(env, one); env[sio.HubDirEnv] != filepath.Join(home, "given") || OwnOf(env, one) != "" || Keeper(env, one) != "" {
		t.Errorf("with SE_HUB_DIR: %q", env[sio.HubDirEnv])
	}
	if err := os.Remove(at); err != nil {
		t.Fatal(err)
	}
	env = plain()
	if Settle(env, one); Keeper(env, one) != "" {
		t.Errorf("with no installed SE the notes are kept by %q", Keeper(env, one))
	}
	if os.Symlink(link, at) == nil { // Windows gives few the right
		env = plain()
		if got := Settle(env, link); got != at || env[sio.HubDirEnv] != "" {
			t.Errorf("the build that the installed SE links to: %q in %q; want the installed one", got, env[sio.HubDirEnv])
		}
	}
}

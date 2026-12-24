package statedir

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"se/internal/io/statedir/place"

	sio "se/internal/io/port"
)

// The hub of the machine belongs to the installed SE, ~/.se/bin/se. A program se at another path, such as a build in a worktree or
// one of go run, has a home of its own, as a test has with SE_HUB_DIR: its hub, its port and its records stand in a folder that its
// path names. So it never takes, stops or answers for the hub of the installed one. The path alone decides, also where no SE is installed
// yet: a hub, its module host and the hub that follows it then say the same, whatever is installed meanwhile.

// The folder below the runtime folder with the homes of these programs, and the file in each with the path of its program.
const (
	homes   = "at"
	program = "program"
)

// installed gives the path of the installed SE, for a program with the ending of se.
func installed(env map[string]string, se string) string {
	return filepath.Join(sio.Home(env), ".se", "bin", "se"+filepath.Ext(se))
}

// isInstalled says whether the program se is the installed one, or a link to it.
func isInstalled(env map[string]string, se string) bool {
	at := installed(env, se)
	if at == se {
		return true
	}
	a, err := os.Stat(at)
	if err != nil {
		return false
	}
	b, err := os.Stat(se)
	return err == nil && os.SameFile(a, b)
}

// owner gives the program whose home dir is; "" for a folder that a person or a test set, and for a home that is gone.
func owner(dir string) string {
	b, _ := os.ReadFile(filepath.Join(dir, program))
	return string(b)
}

// Leave takes a home that comes from the program that started this one out of the environment of this process and out of env. It gives
// the folder of the homes.
func Leave(env map[string]string) (all string) {
	d := env[sio.HubDirEnv]
	delete(env, sio.HubDirEnv)
	all = filepath.Join(place.Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir()), homes)
	if d != "" && filepath.Dir(d) != all && owner(d) == "" { // a person or a test set it
		env[sio.HubDirEnv] = d
		return all
	}
	_ = os.Unsetenv(sio.HubDirEnv)
	return all
}

// Settle gives the program se its home, in the environment of this process and in env. It is the first act of se, se-hub and se-hook.
func Settle(env map[string]string, se string) {
	all := Leave(env)
	if env[sio.HubDirEnv] != "" || isInstalled(env, se) {
		return
	}
	sum := sha256.Sum256([]byte(se))
	dir := filepath.Join(all, hex.EncodeToString(sum[:8]))
	env[sio.HubDirEnv] = dir
	_ = os.Setenv(sio.HubDirEnv, dir)
	if owner(dir) == se {
		return
	}
	left, _ := filepath.Glob(filepath.Join(all, "*", program))
	for _, f := range left { // each go run has a path of its own: the homes of programs that are gone go
		if by := owner(filepath.Dir(f)); by != "" {
			if _, err := os.Stat(by); os.IsNotExist(err) {
				_ = os.RemoveAll(filepath.Dir(f))
			}
		}
	}
	if os.MkdirAll(dir, 0o700) != nil {
		return
	}
	f, err := os.CreateTemp(dir, program+".*") // whole at once: another start reads it meanwhile
	if err != nil {
		return
	}
	_, err = f.WriteString(se)
	if f.Close() != nil || err != nil || os.Rename(f.Name(), filepath.Join(dir, program)) != nil {
		_ = os.Remove(f.Name())
	}
}

// Beside gives the installed SE for a program that has a home of its own, "" for any other. What a person says to it belongs to
// that one: a home goes with its program.
func Beside(env map[string]string) string {
	se := owner(env[sio.HubDirEnv])
	if se == "" {
		return ""
	}
	at := installed(env, se)
	if _, err := os.Stat(at); err != nil {
		return "the installed SE, which RUNME.cmd install brings"
	}
	return at
}

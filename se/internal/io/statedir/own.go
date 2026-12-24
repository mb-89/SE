package statedir

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"

	sio "se/internal/io"
)

// The hub of the machine belongs to the installed SE, ~/.se/bin/se. A program se at another path, such as a build in a worktree or
// one of go run, has a home of its own, as a test has with SE_HUB_DIR: its hub, its port and its records stand in a folder that its
// path names. So it never takes, stops or answers for the hub of the installed one. Where no SE is installed, the hub is that of
// any program se.

// The folder below the runtime folder with the homes of these programs, and the file in each with the path of its program.
const (
	homes   = "at"
	program = "program"
)

// installed gives the path of the installed SE that is not the program se; "" for none, and where se is that one, or a link to it.
func installed(env map[string]string, se string) string {
	at := filepath.Join(sio.Home(env), ".se", "bin", "se"+filepath.Ext(se))
	a, err := os.Stat(at)
	if err != nil || at == se {
		return ""
	}
	if b, err := os.Stat(se); err == nil && os.SameFile(a, b) {
		return ""
	}
	return at
}

// isHome says whether dir is the home that a program gave itself, and not a folder that a person or a test set.
func isHome(dir string) bool { return filepath.Base(filepath.Dir(dir)) == homes }

// Settle gives the program se its home, in the environment of this process and in env. It is the first act of se and se-hub. A home
// that comes from the program that started this one is no home of this one.
func Settle(env map[string]string, se string) {
	if d := env[sio.HubDirEnv]; d != "" {
		if !isHome(d) {
			return
		}
		delete(env, sio.HubDirEnv)
		_ = os.Unsetenv(sio.HubDirEnv)
	}
	if installed(env, se) == "" {
		return
	}
	sum := sha256.Sum256([]byte(se))
	all := filepath.Join(Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir()), homes)
	dir := filepath.Join(all, hex.EncodeToString(sum[:8]))
	env[sio.HubDirEnv] = dir
	_ = os.Setenv(sio.HubDirEnv, dir)
	if _, err := os.Stat(filepath.Join(dir, program)); err == nil {
		return
	}
	left, _ := filepath.Glob(filepath.Join(all, "*", program))
	for _, f := range left { // each go run has a path of its own: the homes of programs that are gone go
		if b, err := os.ReadFile(f); err == nil {
			if _, err := os.Stat(string(b)); os.IsNotExist(err) {
				_ = os.RemoveAll(filepath.Dir(f))
			}
		}
	}
	if os.MkdirAll(dir, 0o700) == nil {
		_ = os.WriteFile(filepath.Join(dir, program), []byte(se), 0o600)
	}
}

// Beside gives the installed SE for a program that has a home of its own, "" for any other. What a person says to it belongs to
// that one: a home goes with its program.
func Beside(env map[string]string) string {
	d := env[sio.HubDirEnv]
	if !isHome(d) {
		return ""
	}
	se, _ := os.ReadFile(filepath.Join(d, program))
	return installed(env, string(se))
}

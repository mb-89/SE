package statedir

import (
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	sio "se/internal/io"
	"se/internal/io/files"
)

// Which hub a program uses. The hub of the machine belongs to the installed SE: its program se is at the one path that the
// hooks and the MCP entry of the plugin name too (sio.InstalledSE). A program se at another path, such as a build in a
// worktree or a `go run`, works as with SE_HUB_DIR: in a runtime folder of its own, with a hub of its own. So it takes no
// place and judges no hook of the installed one. se-hub is of the program se beside it, so each of the two finds the same folder
// by itself.

// The runtime folders of the programs that are not the installed SE, and in each one the file with the path of its program.
const (
	ownFolders = "at"
	ownFile    = "program"
)

// OfHub gives the runtime folder of the hub of this machine for the environment env.
func OfHub(env map[string]string) string {
	return Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
}

// Own gives the runtime folder of the program at path, which is not the installed SE, under the runtime folder run.
func Own(run, path string) string {
	sum := sha256.Sum256([]byte(path))
	return filepath.Join(run, ownFolders, hex.EncodeToString(sum[:8]))
}

// Start is the first act of a program of SE: se is the path of its program se. It sets the runtime folder of its own in the
// environment of this process, and gives the path of se: the one of the installed SE, where se leads there.
func Start(se string) string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	before := env[sio.HubDirEnv]
	se = Settle(env, se)
	switch now := env[sio.HubDirEnv]; {
	case now == before:
	case now == "":
		_ = os.Unsetenv(sio.HubDirEnv)
	default:
		_ = os.Setenv(sio.HubDirEnv, now)
	}
	return se
}

// Settle is Start for the environment env. SE_HUB_DIR stays as a person set it; the folder that another program of SE set for
// itself, which started this one, goes.
func Settle(env map[string]string, se string) string {
	if d := env[sio.HubDirEnv]; d != "" {
		if filepath.Base(filepath.Dir(d)) != ownFolders || files.Gone(filepath.Join(d, ownFile)) && d != OwnOf(env, se) {
			return se
		}
		delete(env, sio.HubDirEnv)
	}
	if at := installed(env, se); files.OnePath(se, at) {
		return at
	}
	env[sio.HubDirEnv] = Own(OfHub(env), se)
	return se
}

// installed gives the path of the installed SE, with the ending of the program se.
func installed(env map[string]string, se string) string {
	return filepath.FromSlash(sio.InstalledSE(env)) + filepath.Ext(se)
}

// IsInstalled says whether the program se is the installed SE, whose hub is the one of the machine.
func IsInstalled(env map[string]string, se string) bool {
	return env[sio.HubDirEnv] == "" && files.OnePath(se, installed(env, se))
}

// OwnOf gives the runtime folder of the program se when it is one of its own (Settle); "" for the installed SE, and where a
// person set SE_HUB_DIR.
func OwnOf(env map[string]string, se string) string {
	d := env[sio.HubDirEnv]
	if d == "" {
		return ""
	}
	plain := maps.Clone(env)
	delete(plain, sio.HubDirEnv)
	if d != Own(OfHub(plain), se) {
		return ""
	}
	return d
}

// Keeper gives the installed SE, which keeps the notes of the person in place of the program se beside it; "" when that one
// keeps them: it is the installed one, SE_HUB_DIR is set, or no SE is installed.
func Keeper(env map[string]string, se string) string {
	at := installed(env, se)
	if OwnOf(env, se) == "" || files.Gone(at) {
		return ""
	}
	return at
}

// Claim names the program at path in its folder own, for the element owner, and removes the folders of programs that are
// gone.
func Claim(own, path, owner string) error {
	err := files.Private(own, map[string]string{ownFile: owner}).Write(ownFile, []byte(path), owner)
	all, _ := filepath.Glob(filepath.Join(filepath.Dir(own), "*", ownFile))
	for _, f := range all {
		if b, no := os.ReadFile(f); no == nil {
			_ = Leave(filepath.Dir(f), string(b))
		}
	}
	return err
}

// Leave removes the folder own of the program at path when that program is gone.
func Leave(own, path string) error {
	if !files.Gone(path) {
		return nil
	}
	return os.RemoveAll(own)
}

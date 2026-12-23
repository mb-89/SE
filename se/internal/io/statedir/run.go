package statedir

import (
	"os"
	"path/filepath"
	"runtime"

	sio "se/internal/io"
)

// OpenNotes is the file in the state folder of a workspace that holds the number of its open notes.
const OpenNotes = "notes-open"

// Run is the runtime folder of the hub: SE_HUB_DIR, else $XDG_RUNTIME_DIR/se, else %LOCALAPPDATA%\se on Windows, else the
// user cache folder's se/run, else the temporary folder temp's se/run. A main gives cache and temp (os.UserCacheDir,
// os.TempDir).
func Run(env map[string]string, goos string, cache func() (string, error), temp string) string {
	if d := env[sio.HubDirEnv]; d != "" {
		return d
	}
	if d := env["XDG_RUNTIME_DIR"]; d != "" {
		return filepath.Join(d, "se")
	}
	if d := env["LOCALAPPDATA"]; d != "" && goos == "windows" {
		return filepath.Join(d, "se")
	}
	if d, err := cache(); err == nil && d != "" {
		return filepath.Join(d, "se", "run")
	}
	return filepath.Join(temp, "se", "run")
}

// OfHub gives the hub's runtime folder on this machine for the environment env.
func OfHub(env map[string]string) string {
	return Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
}

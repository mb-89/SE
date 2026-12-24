package statedir

import (
	"path/filepath"

	sio "se/internal/io/port"
	"se/internal/io/statedir/where"
)

// OpenNotes is where.OpenNotes.
const OpenNotes = where.OpenNotes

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

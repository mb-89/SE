package place

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	sio "se/internal/io/port"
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

// Root gives the state folder of a workspace: $XDG_STATE_HOME/se/<workspace>, else $HOME/.local/state/se/<workspace>;
// on Windows %LOCALAPPDATA%\se\<workspace>.
func Root(o sio.OS, workspace string) (string, error) {
	if workspace == "" || workspace == "." || workspace == ".." || strings.ContainsAny(workspace, `/\:`) {
		return "", fmt.Errorf("the workspace %q is no folder name", workspace)
	}
	name, _, err := o.Name()
	if err != nil {
		return "", err
	}
	env := func(k string) string {
		v, ok, _ := o.Env(k)
		if !ok {
			return ""
		}
		return v
	}
	var base []string
	switch {
	case name == "windows" && env("LOCALAPPDATA") != "":
		base = []string{env("LOCALAPPDATA")}
	case name == "windows":
		return "", errors.New("LOCALAPPDATA is not set: SE finds no state folder")
	case env("XDG_STATE_HOME") != "":
		base = []string{env("XDG_STATE_HOME")}
	case env("HOME") != "":
		base = []string{env("HOME"), ".local", "state"}
	default:
		return "", errors.New("neither XDG_STATE_HOME nor HOME is set: SE finds no state folder")
	}
	return o.Join(append(base, "se", workspace)...)
}

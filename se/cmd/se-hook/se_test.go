package main

import (
	"path/filepath"
	"testing"

	sio "se/internal/io"
)

// The installed SE answers the hooks, wherever this se-hook is. With SE_HUB_DIR it is the se beside se-hook.
func TestWhichSEAnswersTheHooks(t *testing.T) {
	near, err := beside("se")
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"HOME": t.TempDir(), "USERPROFILE": t.TempDir()}
	installed := filepath.FromSlash(sio.InstalledSE(env)) + filepath.Ext(near)
	if got, err := se(env); err != nil || got != installed {
		t.Errorf("%q %v; want %q", got, err, installed)
	}
	env[sio.HubDirEnv] = t.TempDir()
	if got, err := se(env); err != nil || got != near {
		t.Errorf("with SE_HUB_DIR: %q %v; want %q", got, err, near)
	}
}

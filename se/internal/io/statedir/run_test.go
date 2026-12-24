package statedir

import (
	"errors"
	"path/filepath"
	"testing"

	sio "se/internal/io/port"
)

func TestRun(t *testing.T) {
	cache := func() (string, error) { return "/home/u/.cache", nil }
	for _, c := range []struct {
		name, goos string
		env        map[string]string
		want       string
	}{
		{"set by SE_HUB_DIR", "linux", map[string]string{sio.HubDirEnv: "/tmp/h", "XDG_RUNTIME_DIR": "/run/user/1"}, "/tmp/h"},
		{"Linux runtime folder", "linux", map[string]string{"XDG_RUNTIME_DIR": "/run/user/1"}, filepath.Join("/run/user/1", "se")},
		{"Linux without one", "linux", map[string]string{}, filepath.Join("/home/u/.cache", "se", "run")},
		{"Windows", "windows", map[string]string{"LOCALAPPDATA": `C:\Users\u\AppData\Local`}, filepath.Join(`C:\Users\u\AppData\Local`, "se")},
		{"LOCALAPPDATA off Windows counts for nothing", "linux", map[string]string{"LOCALAPPDATA": "/x"}, filepath.Join("/home/u/.cache", "se", "run")},
	} {
		if got := Run(c.env, c.goos, cache, "/tmp"); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got := Run(map[string]string{}, "linux", func() (string, error) { return "", errors.New("no home") }, "/tmp"); got != filepath.Join("/tmp", "se", "run") {
		t.Errorf("no cache folder: %q", got)
	}
}

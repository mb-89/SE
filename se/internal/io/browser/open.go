package browser

import (
	"os"
	"path/filepath"
	"strings"

	"se/internal/io/programs"
)

// Command gives the program that opens url in the person's browser on the system goos, and its words. "" is a machine
// where SE can open none: a cloud session, or a Linux with no screen. there says whether a file is there.
func Command(goos string, env map[string]string, url string, there func(path string) bool) (exe string, args []string) {
	switch {
	case env["CLAUDE_CODE_REMOTE"] != "":
	case goos == "windows":
		return env["SystemRoot"] + `\System32\rundll32.exe`, []string{"url.dll,FileProtocolHandler", url}
	case goos == "darwin":
		return "/usr/bin/open", []string{url}
	case env["DISPLAY"] != "" || env["WAYLAND_DISPLAY"] != "":
		for _, dir := range strings.Split(env["PATH"], ":") {
			if p := filepath.Join(dir, "xdg-open"); dir != "" && there(p) {
				return p, []string{url}
			}
		}
	}
	return "", nil
}

// Open opens url in the person's browser and says whether it could.
func Open(goos string, env map[string]string, url string) bool {
	exe, args := Command(goos, env, url, func(p string) bool { _, err := os.Stat(p); return err == nil })
	return exe != "" && programs.Process{}.Detached(exe, args, os.Environ()) == nil
}

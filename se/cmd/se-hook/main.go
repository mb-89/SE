// Command se-hook is the thin hook forwarder of AB1.5 (DEC-U84, H10): it reads the hook event on standard input and
// hands it to the local door's forwarder (se/internal/io/localdoor), which posts it to SE's daemon; it prints the
// answer. Claude Code runs it only on SessionStart, which has no HTTP hook; Copilot runs it on each event.
package main

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"

	sio "se/internal/io"
	"se/internal/io/harness"
	"se/internal/io/localdoor"
	"se/internal/io/programs"
)

// beside gives the path of the program name beside se-hook, with se-hook's own suffix (".exe" on Windows).
func beside(name string) (string, error) {
	self, err := programs.Process{}.Exe()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(self), name) + filepath.Ext(self), nil
}

// se gives the program that answers the hooks: the installed SE, wherever this se-hook is (a plugin of a worktree build),
// for the door is the one of its hub. With SE_HUB_DIR it is the one beside se-hook.
func se(env map[string]string) (string, error) {
	exe, err := beside("se")
	if err == nil && env[sio.HubDirEnv] == "" {
		exe = filepath.FromSlash(sio.InstalledSE(env)) + filepath.Ext(exe)
	}
	return exe, err
}

// spawn starts the hub of that se, detached, as se starts it (AB1.2 A8).
func spawn(env map[string]string) func() error {
	return func() error {
		exe, err := se(env)
		if err != nil {
			return err
		}
		hub, args := programs.HubOf(exe)
		return programs.Process{}.Detached(hub, args, os.Environ())
	}
}

// direct answers an event with the se program, where no daemon can.
func direct(env map[string]string) func(in []byte) string {
	return func(in []byte) string {
		exe, err := se(env)
		if err != nil {
			return ""
		}
		var out strings.Builder
		_, _ = programs.Real{Tools: filepath.Dir(exe)}.Tool(exe, []string{"hook", localdoor.Event(in)}, bytes.NewReader(in), &out, os.Stderr)
		return out.String()
	}
}

// shell puts the folder of se on the PATH of the agent's shell.
func shell(env map[string]string) func() error {
	return func() error {
		exe, err := se(env)
		if err != nil {
			return err
		}
		return harness.Real{}.Path(env, filepath.ToSlash(filepath.Dir(exe)))
	}
}

func main() {
	dialect := "claude"
	for i, a := range os.Args[1:] {
		if a == "--harness" && i+2 < len(os.Args) {
			dialect = os.Args[i+2]
		}
	}
	in, _ := io.ReadAll(io.LimitReader(os.Stdin, localdoor.MaxBody)) // an unreadable input passes
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	os.Stdout.WriteString(localdoor.Forward(localdoor.RealWorld(dialect, env, spawn(env), direct(env), shell(env)), in))
}

// Command se-hook is the thin hook forwarder of AB1.5 (DEC-U84, H10): it reads the hook event on standard input and
// hands it to the local door's forwarder (se/internal/io/localdoor), which posts it to SE's daemon; it prints the
// answer. Claude Code runs it only on SessionStart, which has no HTTP hook; Copilot runs it on each event.
package main

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"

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

// spawn starts `se hub` from the se program beside se-hook, detached, as se starts it (AB1.2 A8).
func spawn(env []string) func() error {
	return func() error {
		exe, err := beside("se")
		if err != nil {
			return err
		}
		return programs.Process{}.Detached(exe, []string{"hub"}, env)
	}
}

// direct answers an event with the se program beside se-hook, where no daemon can.
func direct(in []byte) string {
	exe, err := beside("se")
	if err != nil {
		return ""
	}
	var out strings.Builder
	_, _ = programs.Real{Tools: filepath.Dir(exe)}.Tool(exe, []string{"hook", localdoor.Event(in)}, bytes.NewReader(in), &out, os.Stderr)
	return out.String()
}

// build gives the build of the se program beside se-hook, as hub.Build in JSON.
func build() string {
	exe, err := beside("se")
	if err != nil {
		return ""
	}
	b, _ := json.Marshal(map[string]string{"program": exe, "stamp": programs.StampOf(exe)})
	return string(b)
}

// shell puts the folder of se on the PATH of the agent's shell.
func shell(env map[string]string) func() error {
	return func() error {
		exe, err := beside("se")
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
	w := localdoor.RealWorld(dialect, env, spawn(os.Environ()), direct, shell(env))
	w.Build = build
	os.Stdout.WriteString(localdoor.Forward(w, in))
}

// Command se-hook is the thin hook forwarder of AB1.5 (DEC-U84, H10): it reads the hook event on standard input and
// hands it to the local door's forwarder (se/internal/io/localdoor), which posts it to SE's daemon; it prints the
// answer. Claude Code runs it only on SessionStart, which has no HTTP hook; Copilot runs it on each event.
package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"se/internal/io/localdoor"
	"se/internal/io/programs"
)

// spawn starts `se hub` from the se program beside se-hook, detached, as se starts it (AB1.2 A8).
func spawn(env []string) func() error {
	return func() error {
		self, err := programs.Process{}.Exe()
		if err != nil {
			return err
		}
		exe := filepath.Join(filepath.Dir(self), "se") + filepath.Ext(self) // ".exe" where programs carry it
		return programs.Process{}.Detached(exe, []string{"hub"}, env)
	}
}

func main() {
	harness := "claude"
	for i, a := range os.Args[1:] {
		if a == "--harness" && i+2 < len(os.Args) {
			harness = os.Args[i+2]
		}
	}
	in, _ := io.ReadAll(io.LimitReader(os.Stdin, localdoor.MaxBody)) // an unreadable input passes
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	os.Stdout.WriteString(localdoor.Forward(localdoor.RealWorld(harness, env, spawn(os.Environ())), in))
}

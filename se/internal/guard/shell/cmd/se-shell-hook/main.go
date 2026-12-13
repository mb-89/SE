// Command se-shell-hook is the interim shell hook of the build sessions (SH1.2): a Claude Code PreToolUse hook that
// stops the risky shell forms of DEC-U28. See ch7/i2/packages/SH1.2.md for the settings lines.
package main

import (
	"io"
	"os"
	"strings"

	"se/internal/guard/shell"
)

func main() {
	in, _ := io.ReadAll(os.Stdin) // an unreadable input passes (fail open)
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	code, out, errs := shell.Hook(in, env)
	os.Stdout.WriteString(out)
	os.Stderr.WriteString(errs)
	os.Exit(code)
}

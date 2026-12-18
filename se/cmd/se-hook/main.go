// Command se-hook is the thin hook forwarder of AB1.5 (DEC-U84, H10): it reads the hook event on standard input and
// hands it to the local door's forwarder (se/internal/io/localdoor), which posts it to SE's daemon; it prints the
// answer. Claude Code runs it only on SessionStart, which has no HTTP hook; Copilot runs it on each event. With
// --se it runs the se program beside it instead, as the shell guard's hook (CI1.3).
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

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

// runSE runs the se program exe (the one beside se-hook) with args, the hook event on stdin, and prints its output:
// the shell door (C29) on every system (CI1.3, before hooks/pre.sh). Exit 0 and 2 are se's answer and pass through.
// Any other end, a missing program too, means SE cannot run: the call passes with the critical line (C25).
func runSE(exe string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	code := 1
	if exe != "" {
		var out bytes.Buffer
		if c, err := (programs.Process{}).Sibling(exe, args, stdin, &out, stderr); err == nil {
			code = c
		}
		if s := strings.TrimRight(out.String(), "\n"); s != "" {
			fmt.Fprintln(stdout, s)
		}
	}
	if code == 0 || code == 2 {
		return code
	}
	fmt.Fprintf(stdout, "critical: SE is not running (exit %d); remedy: RUNME setup repair\n", code)
	return 0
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

func main() {
	if len(os.Args) > 1 && os.Args[1] == "--se" {
		exe, _ := beside("se") // "": no se to run
		os.Exit(runSE(exe, os.Args[2:], os.Stdin, os.Stdout, os.Stderr))
	}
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

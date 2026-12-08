// Command se is SE's one binary: it builds the real I/O modules and calls app.Run (E10). The work is in
// internal/app.
package main

import (
	"os"
	"strings"

	"se/internal/app"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/programs"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	x := sio.IO{
		Files:    files.Real{Root: dir, Rules: files.Rules{Owners: files.Default, Temp: os.TempDir()}},
		Git:      git.Real{Dir: dir},
		Programs: programs.Real{Dir: dir},
		Harness:  harness.Real{},
		Clock:    clock.Real{},
		Env:      env,
	}
	os.Exit(app.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, x))
}

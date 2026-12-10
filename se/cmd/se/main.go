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
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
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
	os.Exit(app.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, modules(dir, env)))
}

// modules are the real modules of the repository that holds the folder dir, rooted at its top folder (C13: the
// marker file is in the repository root, wherever in it se runs); a relative path of the call is dir's.
// The installed SE is ~/.se (C01).
func modules(dir string, env map[string]string) sio.IO {
	top := git.Top(dir)
	home := env["HOME"]
	if home == "" {
		home = env["USERPROFILE"]
	}
	install := home + "/.se"
	return sio.IO{
		Files: files.Real{Root: top, Rules: files.Rules{Owners: files.Default(), Temp: os.TempDir(), Install: install, Home: home},
			Clock: clock.Real{}},
		Git:      git.Real{Dir: top},
		Programs: programs.Real{Dir: top},
		Harness:  harness.NewReal(top, env),
		Clock:    clock.Real{},
		OS:       osdoor.Real{},
		Releases: releases.Real{},
		Home:     home,
		Install:  install,
		Env:      env,
		Dir:      dir,
		Temp:     os.TempDir(),
		At:       func(d string) sio.IO { return modules(d, env) },
	}
}

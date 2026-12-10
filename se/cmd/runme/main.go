// Command runme is the program behind the RUNME script (E1, C21): `RUNME setup` installs, upgrades, lists,
// repairs and removes SE; every other RUNME command routes to se. The work is in internal/runme.
package main

import (
	"os"
	"strings"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/runme"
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
	os.Exit(runme.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, modules(dir, env)))
}

// modules are the real modules of the repository that holds the folder dir, rooted at its top folder, as se main
// builds them. The installed SE is ~/.se (C01).
func modules(dir string, env map[string]string) sio.IO {
	home := env["HOME"]
	if home == "" {
		home = env["USERPROFILE"]
	}
	install, top := home+"/.se", git.Top(dir)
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

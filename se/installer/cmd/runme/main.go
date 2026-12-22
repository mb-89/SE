// Command runme is the program behind the RUNME script (E1, C21): `RUNME setup` installs, upgrades, lists,
// repairs and removes SE; every other RUNME command routes to se. The work is in installer/runme.
//
// serves: C21
package main

import (
	"os"
	"strings"

	"se/installer/runme"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/vcs"
	"se/internal/resolve"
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
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads, closed when SE stops (VC1.1)
	code := runme.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, modules(dir, env, &opened))
	for _, g := range opened {
		_ = g.Close()
	}
	os.Exit(code)
}

// modules are the real modules of the repository that holds the folder dir, rooted at its top folder, as se main
// builds them. The installed SE is ~/.se (C01).
func modules(dir string, env map[string]string, opened *[]*vcs.Real) sio.IO {
	home := env["HOME"]
	if home == "" {
		home = env["USERPROFILE"]
	}
	install, top := home+"/.se", vcs.Top(dir)
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	vc := &vcs.Real{Dir: top, Local: owned.Local}
	*opened = append(*opened, vc)
	return sio.IO{
		Files: files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: os.TempDir(), Install: install, Home: home},
			Clock: clock.Real{}},
		VCS:      vc,
		Identity: vcs.RealIdentity{},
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
		At:       func(d string) sio.IO { return modules(d, env, opened) },
		Answers:  localdoor.Answers,
	}
}

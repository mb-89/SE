// Command runme is the program behind the RUNME script (E1, C21): `RUNME setup` installs, upgrades, lists,
// repairs and removes SE; every other RUNME command routes to se. The work is in internal/runme.
package main

import (
	"os"
	"strings"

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
	"se/internal/runme"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	env := environment()
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads, closed when SE stops (VC1.1)
	code := runme.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, modules(dir, env, &opened))
	for _, g := range opened {
		_ = g.Close()
	}
	os.Exit(code)
}

// environment gives the environment that SE was given, and takes out of it what RUNME.cmd set for its own way to this
// program: on Windows these two stop the bash from making a path of a word such as /x. The agent that SE starts must not
// get them: its own bash would hand /c/... to a Windows program as it is.
func environment() map[string]string {
	for _, k := range []string{"MSYS_NO_PATHCONV", "MSYS2_ARG_CONV_EXCL"} {
		osdoor.Real{}.Forget(k)
	}
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	return env
}

// modules are the real modules of the repository that holds the folder dir, rooted at its top folder, as se main
// builds them. The installed SE is ~/.se (C01).
func modules(dir string, env map[string]string, opened *[]*vcs.Real) sio.IO {
	home := sio.Home(env)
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

// Command runme is the program behind the RUNME script (E1, C21): `RUNME setup` installs, upgrades, lists,
// repairs and removes SE; every other RUNME command routes to se. The work is in internal/runme.
package main

import (
	"os"
	"path/filepath"
	"runtime"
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
	"se/internal/io/statedir"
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
	install, top, own := home+"/.se", vcs.Top(dir), own(env, home)
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	vc := &vcs.Real{Dir: top, Local: owned.Local}
	*opened = append(*opened, vc)
	return sio.IO{
		Files: files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: os.TempDir(), Install: install, Own: own, Home: home},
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
		Own:      own,
		Env:      env,
		Dir:      dir,
		Temp:     os.TempDir(),
		At:       func(d string) sio.IO { return modules(d, env, opened) },
		Answers:  localdoor.Answers,
	}
}

// own gives SE's folders on this machine beside the installation: the runtime folder of the hub, the state with the logs
// and the notes, and the settings. A hub of its own folder (SE_HUB_DIR: a test or development hub) is not the machine's.
func own(env map[string]string, home string) []string {
	if env[statedir.HubDirEnv] != "" {
		return nil
	}
	run := statedir.Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
	if filepath.Base(run) == "run" { // <cache>/se/run
		run = filepath.Dir(run)
	}
	out := []string{run, filepath.Dir(filepath.FromSlash(localdoor.ConfigPath(env, runtime.GOOS, home)))}
	if state, err := statedir.Root(osdoor.Real{}, "hub"); err == nil {
		out = append(out, filepath.Dir(state))
	}
	return out
}

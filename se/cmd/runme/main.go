// Command runme is the program behind the RUNME script (E1, C21): `RUNME setup` installs, upgrades, lists,
// repairs and removes SE; every other RUNME command routes to se. The work is in internal/runme.
package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"

	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/localdoor"
	"se/internal/io/localdoor/talk"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/statedir"
	"se/internal/io/statedir/where"
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/runme"
	testselpart "se/internal/testsel/part"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	env := environment()
	statedir.Leave(env)    // the setup is of the installed SE, whatever program started this one
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads, closed when SE stops (VC1.1)
	code := runme.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, modules(dir, env, &opened), testselpart.Tests{})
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
	vc := vcs.At(dir)
	install, top, own := home+"/.se", vc.Dir, own(env, home)
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	vc.Local = owned.Local
	*opened = append(*opened, vc)
	return sio.IO{
		Files: files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: os.TempDir(), Install: install, Own: own, Home: home, Clone: env["here"]},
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
		Origin:   func(d string) (string, error) { return sio.Origin(&vcs.Real{Dir: d}) },
		Temp:     os.TempDir(),
		At:       func(d string) sio.IO { return modules(d, env, opened) },
		Calls:    testselpart.Calls(),
		Answers:  localdoor.Answers,
	}
}

// own gives SE's folders on this machine beside the installation: the runtime folder of the hub, the state with the logs
// and the notes, and the settings. A hub of its own folder (SE_HUB_DIR: a test or development hub) is not the machine's.
func own(env map[string]string, home string) []string {
	if env[sio.HubDirEnv] != "" {
		return nil
	}
	run := where.Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
	if filepath.Base(run) == "run" { // <cache>/se/run
		run = filepath.Dir(run)
	}
	out := []string{run, filepath.Dir(filepath.FromSlash(talk.ConfigPath(env, runtime.GOOS, home)))}
	if state, err := where.Root(osdoor.Real{}, "hub"); err == nil {
		out = append(out, filepath.Dir(state))
	}
	return out
}

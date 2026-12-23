// Command se-modules is the module host of SE (MOD1.9.2, MOD2): the hub starts it once, and it runs the parts of all modules
// and the commands that the program se sends. It builds the real I/O modules for them.
package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"time"

	"se/internal/hub"
	"se/internal/hub/core"
	"se/internal/install"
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
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/release"
	"se/internal/resolve"
	"se/internal/tools"
)

func main() {
	door := &localdoor.Socket{File: programs.Process{}.Door()}
	os.Exit(module.MainHost(hostParts(door), os.Args[1:], core.Revive(self())))
}

// self gives the path of this program's file. On Linux it follows a file that is moved aside, so the module host takes it as
// its first act: later, the new build is at that path, and not where the old one went.
func self() string {
	exe, err := programs.Process{}.Exe()
	if err != nil {
		return os.Args[0]
	}
	return exe
}

// modules are the real modules of the repository that holds the folder dir, rooted at its top folder (C13: the
// marker file is in the repository root, wherever in it se runs); a relative path of the call is dir's.
// The installed SE is ~/.se (C01). env is the environment that counts for the call; hubOf gives the hub of the project at top.
func modules(dir string, env map[string]string, opened *[]*vcs.Real, hubOf func(top string) sio.Hub, mem *files.Memory) sio.IO {
	vc := vcs.In(mem, dir)
	top := vc.Dir
	home := sio.Home(env)
	install := home + "/.se"
	copyDir := seCopy()
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	vc.Local, vc.Env = owned.Local, vcs.EnvOf(env)
	*opened = append(*opened, vc)
	return sio.IO{
		Files: files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: sio.Temp(env), Install: install, Home: home},
			Clock: clock.Real{}, Memory: mem},
		VCS:      vc,
		Identity: vcs.RealIdentity{Dir: top, Env: vc.Env},
		Programs: programs.Real{Dir: top, Env: programs.EnvOf(env), Tools: filepath.Join(copyDir, filepath.FromSlash(tools.Cache))},
		Harness:  harness.NewReal(top, env),
		Clock:    clock.Real{},
		OS:       osdoor.With{Vars: env},
		Releases: releases.Real{},
		Home:     home,
		Install:  install,
		Modules:  world.Modules(env),
		Env:      env,
		Dir:      dir,
		Temp:     sio.Temp(env),
		At:       func(d string) sio.IO { return modules(d, env, opened, hubOf, mem) },
		Folder: func(d string) sio.Files {
			return files.Real{Root: d, Rules: files.Rules{Owners: files.Owners{files.Root: release.Owner}}, Clock: clock.Real{}}
		},
		Repository: func(d string) sio.VersionControl { return vcs.Beside(top, d) },
		Copy:       copyDir,
		CopyFiles: files.Real{Root: copyDir, Rules: files.Rules{Owners: files.Owners{tools.Cache: tools.Owner},
			Temp: sio.Temp(env)}, Clock: clock.Real{}},
		Hub:     hubOf(top),
		Answers: localdoor.Answers,
	}
}

// seCopy gives the folder of the copy of SE that runs: the folder above the folder of this program (TL1.1 L3). Its
// tools/ holds the side tools, whatever the current folder is.
func seCopy() string {
	exe, err := programs.Process{}.Installed()
	if err != nil {
		return ""
	}
	return tools.CopyOf(exe)
}

// updatesEvery is how often SE asks RUNME for a new version of SE, after the one time at its start.
const updatesEvery = time.Hour

// updatesPart is the part of the module install: it asks RUNME for a new version of SE, for the star on the band. A test or
// development hub (SE_HUB_DIR) has no installation.
func updatesPart(h module.Host) (func(), error) {
	done := make(chan struct{})
	stop := func() { close(done) }
	if h.Env[hub.DirEnv] != "" {
		return stop, nil
	}
	x := world.Installation(h.Env)
	x.Programs = programs.Real{}
	go func() {
		for next := 5 * time.Second; ; next = updatesEvery { // the install that started this hub writes its record last
			select {
			case <-done:
				return
			case <-clock.Real{}.After(next):
				_ = install.Look(x)
			}
		}
	}()
	return stop, nil
}

// disk is the files port of the repository at top, or of no repository when top is "".
func disk(mem *files.Memory, env map[string]string, top string) sio.Files {
	return world.Disk(mem, env, top)
}

// hubDir is the hub's runtime folder on this machine.
func hubDir(env map[string]string) string {
	return statedir.Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
}

// openCount keeps how many notes of a project are open in the project's state folder: RUNME setup remove reads it, and
// starts nothing for it. A test or development hub (SE_HUB_DIR) keeps none.
func openCount(env map[string]string) func(top string, n int) {
	if env[hub.DirEnv] != "" {
		return nil
	}
	return func(top string, n int) {
		dir, err := statedir.Root(osdoor.Real{}, hub.Workspace(top))
		if err != nil {
			return
		}
		if d, err := statedir.Open(dir, top); err == nil {
			now := []byte(strconv.Itoa(n))
			if old, err := d.Read(statedir.OpenNotes); err != nil && n == 0 || string(old) == string(now) {
				return
			}
			_ = d.Write(statedir.OpenNotes, now)
		}
	}
}

package start

import (
	"os"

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

// Disk gives the real files module of the repository whose top folder is top, with the owned and local paths of
// the modules (MOD1.5).
func Disk(env map[string]string, top string) files.Real {
	home := Home(env)
	owned := resolve.BuiltinTable()
	return files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local,
		Temp: os.TempDir(), Install: home + "/.se", Home: home}, Clock: clock.Real{}}
}

// Modules are the real modules of the repository that holds the folder dir, rooted at its top folder (C13: the
// marker file is in the repository root, wherever in it the program runs); a relative path of the call is dir's.
// Each git module it opens keeps a git process for its reads and goes into opened, to be closed when SE stops
// (VC1.1). more, when given, adds a program's own modules for the top folder; the modules of another folder (At)
// get them too.
func Modules(dir string, env map[string]string, opened *[]*vcs.Real, more func(top string, x *sio.IO)) sio.IO {
	home, top := Home(env), vcs.Top(dir)
	vc := &vcs.Real{Dir: top, Local: resolve.BuiltinTable().Local}
	*opened = append(*opened, vc)
	x := sio.IO{
		Files:    Disk(env, top),
		VCS:      vc,
		Identity: vcs.RealIdentity{},
		Programs: programs.Real{Dir: top},
		Harness:  harness.NewReal(top, env),
		Clock:    clock.Real{},
		OS:       osdoor.Real{},
		Releases: releases.Real{},
		Home:     home,
		Install:  home + "/.se",
		Env:      env,
		Dir:      dir,
		Temp:     os.TempDir(),
		At:       func(d string) sio.IO { return Modules(d, env, opened, more) },
		Answers:  localdoor.Answers,
	}
	if more != nil {
		more(top, &x)
	}
	return x
}

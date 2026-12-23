package core

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/module/world"
)

// Build is the build of SE that a program of it runs. SE is two programs in one folder, se and se-hub, so a build is both.
type Build struct {
	SE     string // the path of se; the one of the installed SE, where se leads there (statedir.Settle)
	Hub    bool   // this program is se-hub; else it is se
	stamps [2]string
	id     func() string // reads the programs at the first ask; "": one of them is another one now
}

// Here gives the build of this program, which is se-hub or se itself, with se at the path se. A main takes it as one of its first
// acts: a new install can take the files at any time.
func Here(se string, isHub bool) Build {
	b := Build{SE: se, Hub: isHub, stamps: stampsOf(se)}
	own := 0
	if isHub {
		own = 1
	}
	b.stamps[own] = programs.Process{}.Stamp() // its own file can be a newer one from the first moment on
	b.id = sync.OnceValue(func() string {
		var ids []string
		for i, p := range beside(se) {
			id := ""
			switch {
			case b.stamps[i] == "":
				continue
			case i == own:
				id = programs.Process{}.BuildID(b.stamps[i])
			default:
				id = programs.BuildID(p, b.stamps[i])
			}
			if id == "" {
				return ""
			}
			ids = append(ids, id)
		}
		return strings.Join(ids, " ")
	})
	return b
}

// beside gives the paths of the two programs of the build whose se is at se.
func beside(se string) [2]string {
	return [2]string{se, programs.HubBeside(se)}
}

func stampsOf(se string) (out [2]string) {
	for i, p := range beside(se) {
		out[i] = programs.StampOf(p)
	}
	return out
}

// stamp gives the stamps as one; "": se is gone. A program that is not there has none: se does its work then.
func stamp(of [2]string) string {
	if of[0] == "" {
		return ""
	}
	return strings.Join(slices.DeleteFunc(of[:], func(s string) bool { return s == "" }), " ")
}

// Kept names the build in what it keeps on disk: a copy of the programs takes that as its own.
func (b Build) Kept() string {
	if b.id == nil {
		return ""
	}
	return cmp.Or(b.id(), stamp(b.stamps))
}

// doors are the real doors of the hub (DEC-U63). The hub follows the files that it runs from (HUB1.10): se, and se-hub
// beside it. On Windows a new install moves a running file aside (HUB1.12), so the running image's own name would show
// no change.
func (b Build) doors(env map[string]string) hub.Doors {
	d := hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{},
		Lock: osdoor.Real{}.TryLock, Procs: programs.Modules{},
		Modules: hub.ModulesIn(world.ModulesDir(env), world.Modules(env), programs.Real{}.File, programs.StampOf),
		Runs:    stamp(b.stamps), ID: b.id, Try: b.try,
		Program: func() string { return stamp(stampsOf(b.SE)) },
		Gone:    func() bool { return files.Gone(b.SE) }}
	if statedir.IsInstalled(env, b.SE) {
		mark := filepath.Join(sio.InstallDir(env), sio.RemovedMark)
		d.Removed = func() bool { return programs.StampOf(mark) != "" }
		d.Stops = programs.Process{}.Stop
	}
	return d
}

// tryWait is how long the hub of new program files may take in a try, and tryIdle how long it stands idle, where nothing ends it
// before.
const (
	tryWait = 30 * time.Second
	tryIdle = "15s"
)

// try starts the hub of the program files beside this one, in a new runtime folder of its own, until its door answers there and
// each of its programs serves (hub.Serves). So a build whose sentinel does not start gets no place either. Each build of SE knows both variables.
func (b Build) try() error {
	exe, args := programs.HubOf(b.SE)
	env := func(dir string) []string {
		return append(osdoor.Real{}.Environ(), hub.DirEnv+"="+dir, IdleEnv+"="+tryIdle)
	}
	return programs.Process{}.Try(exe, args, env, func(dir string) bool { return hub.Doors{Files: files.Private}.Serves(dir) && localdoor.Serves(dir) }, tryWait)
}

// next starts the hub that takes the place of this one: of the program files, else of the program that runs. Then hooks are
// checked also while the files are no programs.
func (b Build) next(start func(exe string, args []string) error) error {
	err := start(programs.HubOf(b.SE)) // the new build may be the first one with a se-hub
	again := programs.Process{}.Running()
	if err == nil || again == "" {
		return err
	}
	if b.Hub {
		return start(again, nil)
	}
	return start(again, []string{"hub"})
}

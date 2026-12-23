package main

// Which hub a program uses. The hub of the machine belongs to the installed SE: its program is at the one path that the
// hooks and the MCP entry of the plugin name too (sio.InstalledSE). A program at another path, such as a build in a
// worktree or a `go run`, works as with SE_HUB_DIR: in a runtime folder of its own, with a hub of its own. So it takes no
// place and judges no hook of the installed one. That hub ends when it is idle or when its program file is gone.

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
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
)

// program is this program as it runs.
type program struct {
	path      string        // of its file
	stamp     string        // of the build that runs
	id        func() string // of the same build; the first ask reads it
	installed string        // the folder of the installed SE that this program is of; "" for another program
	own       string        // the runtime folder of its own; "" for the installed one, and with SE_HUB_DIR
}

// running gives this program under env, and sets the runtime folder of its own there. main calls it first: a new install
// can take the file at any time.
func running(env map[string]string) program {
	stamp := programs.Process{}.Stamp()
	p := program{path: self(), stamp: stamp, id: sync.OnceValue(func() string { return programs.Process{}.BuildID(stamp) })}
	if env[hub.DirEnv] != "" {
		return p
	}
	se := filepath.FromSlash(sio.InstalledSE(env)) + filepath.Ext(p.path)
	if files.OnePath(p.path, se) {
		p.path, p.installed = se, sio.InstallDir(env)
		return p
	}
	p.own = statedir.Own(hubDir(env), p.path)
	env[hub.DirEnv] = p.own
	return p
}

// kept names the build in what it keeps on disk: a copy of the program takes that as its own.
func (p program) kept() string {
	if p.id == nil {
		return ""
	}
	return cmp.Or(p.id(), p.stamp)
}

// keeper gives the installed SE, which keeps the notes of the person in place of this program beside it; "" when this one
// keeps them: it is the installed one, SE_HUB_DIR is set, or no SE is installed.
func (p program) keeper(env map[string]string) string {
	se := filepath.FromSlash(sio.InstalledSE(env)) + filepath.Ext(p.path)
	if p.own == "" || files.Gone(se) {
		return ""
	}
	return se
}

// outer is env as the programs that this one starts get it: another one finds its own runtime folder by itself.
func (p program) outer(env map[string]string) map[string]string {
	if p.own == "" {
		return env
	}
	env = maps.Clone(env)
	delete(env, hub.DirEnv)
	return env
}

// machine is the machine as this program reaches its hub on it.
func (p program) machine(env map[string]string) (hub.Real, error) {
	return hub.ForSE(hubDir(env), p.outer(env), p.doors())
}

// doors are the real doors of the hub (DEC-U63). The daemon follows the file it started from (HUB1.10): on
// Windows a new install moves the running file aside (HUB1.12), so the running image's own name would show no change.
func (p program) doors() hub.Doors {
	d := hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{},
		Lock: osdoor.Real{}.TryLock, Procs: hostProcs{of: p}, Runs: p.stamp, ID: p.id, Try: p.try,
		Program: func() string { return programs.StampOf(p.path) }, Gone: func() bool { return files.Gone(p.path) }}
	if p.installed != "" {
		d.Removed = func() bool { return programs.StampOf(filepath.Join(p.installed, sio.RemovedMark)) != "" }
		d.Stops = programs.Process{}.Stop
	}
	return d
}

// tryWait is how long the hub of a new program file may take in a try.
const tryWait = 30 * time.Second

// try starts the hub of the program file beside this one, in a new runtime folder of its own, where it stands, is idle and
// ends. Each build of SE knows both variables.
func (p program) try() error {
	env := func(dir string) []string {
		return append(osdoor.Real{}.Environ(), hub.DirEnv+"="+dir, IdleEnv+"=100ms")
	}
	made := filepath.Base(localdoor.ConfigPath(map[string]string{hub.DirEnv: "."}, "", ""))
	return programs.Process{}.Try(p.path, []string{"hub"}, env, made, tryWait)
}

// hostProcs starts the programs of the hub. The module host is of the build of the hub, also when the program file is gone
// or another one now.
type hostProcs struct {
	programs.Modules
	of program
}

func (h hostProcs) Start(program string, args []string, env map[string]string, exited func(code int, text string)) (sio.Proc, error) {
	if program == h.of.path && programs.StampOf(program) != h.of.stamp {
		if program = (programs.Process{}).Running(); program == "" {
			return nil, fmt.Errorf("the file at %s is of another build of SE", h.of.path)
		}
	}
	return h.Modules.Start(program, args, env, exited)
}

// successor starts the hub that takes the place of this one: of the program file, else of the program that runs. Then hooks
// are checked also while the file is no program.
func (p program) successor(env []string, left []byte, socket *localdoor.Socket, stop <-chan struct{}) error {
	err := programs.Process{}.Successor(p.path, []string{"hub"}, env, left, socket.File, stop)
	if again := (programs.Process{}).Running(); err != nil && !errors.Is(err, programs.ErrStopped) && again != "" {
		err = programs.Process{}.Successor(again, []string{"hub"}, env, left, socket.File, stop)
	}
	return err
}

// claimOwn names this program in the runtime folder of its own, and removes the ones of programs that are gone.
func (p program) claimOwn() {
	if p.own != "" {
		_ = statedir.Claim(p.own, p.path, hub.ModuleName)
	}
}

// leaveOwn removes the runtime folder of a program that is gone.
func (p program) leaveOwn() {
	if p.own != "" {
		_ = statedir.Leave(p.own, p.path)
	}
}

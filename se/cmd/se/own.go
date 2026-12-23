package main

// Which hub a program uses. The hub of the machine belongs to the installed SE: its program is at the one path that the
// hooks and the MCP entry of the plugin name too (sio.InstalledSE). A program at another path, such as a build in a
// worktree or a `go run`, works as with SE_HUB_DIR: in a runtime folder of its own, with a hub of its own. So it takes no
// place and judges no hook of the installed one. That hub ends when it is idle or when its program file is gone.

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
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
	if oneFile(p.path, se) {
		p.path, p.installed = se, sio.InstallDir(env)
		return p
	}
	sum := sha256.Sum256([]byte(p.path))
	p.own = filepath.Join(hubDir(env), ownFolders, hex.EncodeToString(sum[:8]))
	env[hub.DirEnv] = p.own
	return p
}

// oneFile says whether two paths lead to one file. A file that is away for a moment is found by its folder.
func oneFile(a, b string) bool {
	if a == b {
		return true
	}
	if !strings.EqualFold(filepath.Base(a), filepath.Base(b)) && !link(b) {
		return false
	}
	real := func(p string) string {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return r
		}
		if r, err := filepath.EvalSymlinks(filepath.Dir(p)); err == nil {
			return filepath.Join(r, filepath.Base(p))
		}
		return p
	}
	return real(a) == real(b)
}

func link(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.Mode()&os.ModeSymlink != 0
}

// kept names the build in what it keeps on disk: a copy of the program takes that as its own.
func (p program) kept() string {
	if p.id == nil {
		return ""
	}
	return cmp.Or(p.id(), p.stamp)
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
	dir, err := os.MkdirTemp("", "se-try-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	run := filepath.Join(dir, "run")
	env := append(os.Environ(), hub.DirEnv+"="+run, IdleEnv+"=100ms")
	if err := (programs.Process{}).Ends(p.path, []string{"hub"}, env, tryWait); err != nil {
		return err
	}
	if _, err := os.Stat(localdoor.ConfigPath(map[string]string{hub.DirEnv: run}, "", "")); err != nil {
		return errors.New("it ended before it stood")
	}
	return nil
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
func (p program) successor(env []string, left []byte, door *os.File, stop <-chan struct{}) error {
	err := programs.Process{}.Successor(p.path, []string{"hub"}, env, left, door, stop)
	if again := (programs.Process{}).Running(); err != nil && !errors.Is(err, programs.ErrStopped) && again != "" {
		err = programs.Process{}.Successor(again, []string{"hub"}, env, left, door, stop)
	}
	return err
}

// The runtime folders of the programs that are not the installed SE, and in each one the file with the path of its program.
const (
	ownFolders = "at"
	ownFile    = "program"
)

// claimOwn names this program in the runtime folder of its own, and removes the ones of programs that are gone.
func (p program) claimOwn() {
	if p.own == "" {
		return
	}
	_ = files.Private(p.own, map[string]string{ownFile: hub.ModuleName}).Write(ownFile, []byte(p.path), hub.ModuleName)
	all, _ := filepath.Glob(filepath.Join(filepath.Dir(p.own), "*", ownFile))
	for _, f := range all {
		if b, err := os.ReadFile(f); err == nil && files.Gone(string(b)) {
			_ = os.RemoveAll(filepath.Dir(f))
		}
	}
}

// leaveOwn removes the runtime folder of a program that is gone.
func (p program) leaveOwn() {
	if p.own != "" && files.Gone(p.path) {
		_ = os.RemoveAll(p.own)
	}
}

// Command se is SE's one binary: it builds the real I/O modules and calls app.Run (E10). The work is in
// internal/app.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"se/internal/app"
	"se/internal/hub"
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
	"se/internal/log"
	"se/internal/module"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/tools"
	"se/internal/vc"
	"se/internal/work"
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
	if len(os.Args) == 2 && os.Args[1] == "hub" { // the hub daemon that the first se call spawns (HUB1.1)
		os.Exit(serveHub(env))
	}
	if len(os.Args) >= 2 && os.Args[1] == hostCommand { // the module host that the hub starts (MOD1.9.2)
		os.Exit(module.MainHost(hostParts(), os.Args[2:], reviveHub(self())))
	}
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads, closed when SE stops (VC1.1)
	code := app.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, modules(dir, env, &opened, hub.NewStatic(clock.Real{})))
	for _, g := range opened {
		_ = g.Close()
	}
	os.Exit(code)
}

// modules are the real modules of the repository that holds the folder dir, rooted at its top folder (C13: the
// marker file is in the repository root, wherever in it se runs); a relative path of the call is dir's.
// The installed SE is ~/.se (C01).
func modules(dir string, env map[string]string, opened *[]*vcs.Real, static *hub.Static) sio.IO {
	top := vcs.Top(dir)
	home := env["HOME"]
	if home == "" {
		home = env["USERPROFILE"]
	}
	install := home + "/.se"
	copyDir := seCopy()
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	vc := &vcs.Real{Dir: top, Local: owned.Local}
	*opened = append(*opened, vc)
	h := seHub(env, top, static)
	return sio.IO{
		Files: files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: os.TempDir(), Install: install, Home: home},
			Clock: clock.Real{}},
		VCS:      vc,
		Identity: vcs.RealIdentity{Dir: top},
		Programs: programs.Real{Dir: top, Hub: h.ChildEnv, Tools: filepath.Join(copyDir, filepath.FromSlash(tools.Cache))},
		Harness:  harness.NewReal(top, env),
		Clock:    clock.Real{},
		OS:       osdoor.Real{},
		Releases: releases.Real{},
		Home:     home,
		Install:  install,
		Env:      env,
		Dir:      dir,
		Temp:     os.TempDir(),
		At:       func(d string) sio.IO { return modules(d, env, opened, static) },
		Copy:     copyDir,
		CopyFiles: files.Real{Root: copyDir, Rules: files.Rules{Owners: files.Owners{tools.Cache: tools.Owner},
			Temp: os.TempDir()}, Clock: clock.Real{}},
		Hub:     h,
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

// seHub is the machine's hub for the project at top (HUB1.2). It connects at the first port an element opens, so
// a command that uses no hub starts none; it loads the wiring built into se first. With SE_HUB_OFF=1 it starts
// and joins no hub: the bus runs on static, the one static router of the process (HUB1.3).
func seHub(env map[string]string, top string, static *hub.Static) *hub.Lazy {
	return hub.NewLazy(func() (*hub.Bus, error) {
		c, err := hub.Embedded()
		if err != nil {
			return nil, err
		}
		// the project's se.yaml may move ports (components.se.connect): the whole wiring is checked again, and
		// any error stops the start (MOD1.2)
		if b, err := (files.Real{Root: top}).Read(settings.ProjectFile); err == nil {
			if c, err = c.ForProject(b); err != nil {
				return nil, err
			}
		}
		if hub.Off(env) { // the benchmark's run with the hub off (HUB1.3): route inside this process
			b, err := hub.OpenSE(nil, clock.Real{}, env, top, c, hub.Options{Static: static})
			if err == nil { // no daemon: this process runs the daemon's parts of one workspace itself (PS1.5)
				startSettings(disk(env, top), b, clock.Real{})
				startSteps(disk(env, top), b)
				startVCRead(env, top, b, vc.NewIDs())
				for _, a := range app.Answerers() {
					startAnswers(env, top, b, a)
				}
				startItems(env, top, b, false)
				work.Start(top, disk(env, top), b)
			}
			return b, err
		}
		m, err := hub.ForSE(hubDir(env), env, hubDoors())
		if err != nil {
			return nil, err
		}
		return hub.OpenSE(m, clock.Real{}, env, top, c, hub.Options{})
	})
}

// IdleEnv sets the idle time of a hub that runs in its own folder (SE_HUB_DIR): the real tests of HUB1.11 wait
// past it. The person's hub always takes hub.IdleStop.
const IdleEnv = "SE_HUB_IDLE"

// daemonParts gives the parts that still run in the daemon's process.
func daemonParts(env map[string]string, socket *localdoor.Socket) []hub.Part {
	parts := []hub.Part{sentinel(env), band(env), stepsPart(env), vcPart(env), log.Part(openCount(env)), itemsPart(env)}
	for _, a := range app.Answerers() {
		parts = append(parts, answers(env, a))
	}
	return append(parts, localDoor(env, socket))
}

// serveHub runs the machine's hub daemon until a signal ends it or it stands idle (hub.IdleStop). It is not a tool
// of the registry: se starts it, detached, on first use.
func serveHub(env map[string]string) int {
	start, runs := self(), programs.Process{}.Stamp() // first: a new install can take the file at any time
	b, handle, _ := programs.Process{}.Left()         // what the daemon left whose place this one takes (hub.HandsOver)
	socket := &localdoor.Socket{File: handle, Keep: programs.Process{}.PassesHandles()}
	left := hub.LeftOf(b, env)
	osdoor.Real{}.Forget(hub.WhyEnv) // told once: no child of this daemon tells it again
	// The call that started this daemon may be a hook of git, or of an agent that joined another workspace.
	for _, k := range slices.Concat(vcs.Bound(), hub.ClientEnv(), []string{hub.LeftEnv}) {
		osdoor.Real{}.Forget(k)
		delete(env, k)
	}
	vcs.Sweep(clock.Real{}.Now())
	done := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(done) }()
	record := env[hub.RecordEnv]
	if record == "" { // the install record of the installed SE (C01, DEC-U47)
		home := env["HOME"]
		if home == "" {
			home = env["USERPROFILE"]
		}
		record = filepath.Join(home, ".se", hub.RecordFile)
	}
	idle := hub.IdleStop
	if d, err := time.ParseDuration(env[IdleEnv]); err == nil && env[hub.DirEnv] != "" && d > 0 {
		idle = d // a test or development hub of its own folder only (HUB1.11 R1)
	}
	doors := hubDoors()
	doors.Runs, doors.Env = runs, env
	doors.Left = left
	doors.Store = hubStore(env)
	doors.Folder = folderStamp
	doors.ModuleHost = append([]string{start, hostCommand}, resolve.BuiltinTable().Parts...)
	err := hub.Serve(hubDir(env), idle, done, doors, record, daemonParts(env, socket)...)
	if hub.HandsOver(err) { // another daemon takes over, with the lock now free
		next := left.InEnv(os.Environ())
		if errors.Is(err, hub.ErrStuck) {
			next, _ = hub.AgainEnv(next, err.Error(), clock.Real{}.Now())
		}
		b, _ := json.Marshal(left)
		for try := 1; ; try++ { // a file that is still written does not start; the start claim outlasts these tries
			err := programs.Process{}.Successor(start, []string{"hub"}, next, b, socket.File, done)
			if err == nil {
				return 0
			}
			select {
			case <-done: // a person ends the hub
			case <-clock.Real{}.After(time.Second):
				if try < 4 {
					continue
				}
				fmt.Fprintln(os.Stderr, "se hub: the next hub did not start:", err)
			}
			hub.Real{Dir: hubDir(env), Doors: doors}.Release() // the next command starts one, and does not wait
			return 1
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "se hub:", err)
		if hub.HubRuns(err) {
			return hub.ExitHubRuns
		}
		return 1
	}
	return 0
}

// reviveHub starts the hub again after a crash: with only hooks open, nothing else would, and each call would pass with
// no check. Its values are gone (DEC-U73): stand says what it had open, so the new hub opens it and the writers derive
// their values again. A client that starts one at the same moment is no matter: one hub gets
// the lock.
func reviveHub(start string) func(stand []byte) {
	return func(stand []byte) {
		if env, ok := hub.AgainEnv(os.Environ(), "it crashed; its values are derived again", clock.Real{}.Now()); ok {
			_ = programs.Process{}.Successor(start, []string{"hub"}, env, stand, nil, nil)
		}
	}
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

// hubStore is the hub's JetStream store folder: <state>/se/hub/jetstream, where the log and the local notes are kept
// (LOG1.4 L5). A hub of its own folder (SE_HUB_DIR: a test or development hub) keeps it there instead, so that it
// never touches the person's records. "": the state folder is unknown; the store is then in the runtime folder.
func hubStore(env map[string]string) string {
	if env[hub.DirEnv] != "" {
		return ""
	}
	root, err := statedir.Root(osdoor.Real{}, "hub")
	if err != nil {
		return ""
	}
	return filepath.Join(root, "jetstream")
}

// hubDoors are the real doors of the hub (DEC-U63). The daemon follows the file it started from (HUB1.10): on
// Windows a new install moves the running file aside (HUB1.12), so the running image's own name would show no change.
func hubDoors() hub.Doors {
	start := self()
	return hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{},
		Lock: osdoor.Real{}.TryLock, Procs: &programs.Modules{}, Redial: programs.Redial,
		Program: func() string { return programs.StampOf(start) }}
}

// folderStamp is hub.Doors.Stamp: it holds whether the folder top is an SE project, and the time at which git made the
// repository. That is the time of a file that git writes at its init or clone only: the description, or the file .git
// of a linked worktree and of a submodule.
func folderStamp(top string) string {
	if programs.StampOf(top) == "" {
		return ""
	}
	git := filepath.Join(top, ".git")
	made := programs.StampOf(filepath.Join(git, "description"))
	if programs.StampOf(filepath.Join(git, "HEAD")) == "" { // .git is a file
		made = programs.StampOf(git)
	}
	return fmt.Sprint(programs.StampOf(filepath.Join(top, settings.ProjectFile)) != "", " ", made)
}

// self gives the path of this program's file. On Linux it follows a file that is moved aside, so a program that lives on
// takes it as its first act: later, the new build is at that path, and not where the old one went.
func self() string {
	exe, err := programs.Process{}.Exe()
	if err != nil {
		return os.Args[0]
	}
	return exe
}

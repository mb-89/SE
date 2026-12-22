// Command se is SE's one binary: it builds the real I/O modules and calls app.Run (E10). The work is in
// internal/app.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/metrics"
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
	"se/internal/io/vcs"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/tools"
	"se/internal/vc"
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
	if len(os.Args) == 2 && os.Args[1] == "hub" { // the resident that the first se call spawns (HUB1.1)
		os.Exit(serveHub(env))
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
		Identity: vcs.RealIdentity{},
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

// seHub is the machine's hub for the project at top (HUB1.2). It connects at the first port an element opens, so a
// command that uses no hub starts no resident. The resident holds the values and runs the parts; this process is its
// client. With SE_HUB_OFF=1 it starts and joins none: the bus runs on static, the one router of the process (HUB1.3).
func seHub(env map[string]string, top string, static *hub.Static) *hub.Lazy {
	if hub.Off(env) {
		return hub.NewLazy(func() (*hub.Bus, error) { return offBus(env, top, static) })
	}
	h := hub.NewLazy(func() (*hub.Client, error) {
		m, err := hub.ForSE(hubDir(env), env, hubDoors())
		if err != nil {
			return nil, err
		}
		return hub.NewClient(m, clock.Real{}, env, top), nil
	})
	h.Remote = true
	return h
}

// offBus is the hub of a process with the hub off: it runs the settings, the steps and the vc/read
// parts itself (PS1.5).
func offBus(env map[string]string, top string, static *hub.Static) (*hub.Bus, error) {
	c, err := hub.Embedded()
	if err != nil {
		return nil, err
	}
	// the project's se.yaml may move ports (components.se.connect): the whole wiring is checked again, and any error
	// stops the start (MOD1.2)
	if b, err := (files.Real{Root: top}).Read(settings.ProjectFile); err == nil {
		if c, err = c.ForProject(b); err != nil {
			return nil, err
		}
	}
	b, err := hub.OpenOff(static, clock.Real{}, env, top, c, hub.Options{})
	if err == nil {
		startSettings(disk(env, top), b, clock.Real{})
		startSteps(disk(env, top), b, clock.Real{})
		startVCRead(env, top, b, vc.NewIDs())
	}
	return b, err
}

// IdleEnv sets the idle time of a hub that runs in its own folder (SE_HUB_DIR): the real tests of HUB1.11 wait
// past it. The person's hub always takes hub.IdleStop.
const IdleEnv = "SE_HUB_IDLE"

// serveHub runs the machine's resident until a signal ends it or it stands idle (hub.IdleStop). It is not a tool of
// the registry: se starts it, detached, on first use; a resident whose program was replaced starts it as its
// successor, with the socket of the door (programs.TakeEnv).
func serveHub(env map[string]string) int {
	done := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(done) }()
	idle := hub.IdleStop
	if d, err := time.ParseDuration(env[IdleEnv]); err == nil && env[hub.DirEnv] != "" && d > 0 {
		idle = d // a test or development hub of its own folder only (HUB1.11 R1)
	}
	doors := hubDoors()
	var take *hub.Take
	var from programs.Inherited
	if h := env[programs.TakeEnv]; h != "" {
		var err error
		if from, err = (programs.Process{}).Inherit(h); err != nil {
			fmt.Fprintln(os.Stderr, "se hub: the socket of the resident before:", err)
			return 1
		}
		take = &hub.Take{State: from.State, Serving: from.Serving}
		delete(env, programs.TakeEnv)
	}
	doors.Env = env
	doors.Door = door(env, from)
	doors.Succeed = succeed
	doors.Memory = memory
	err := hub.Serve(hubDir(env), idle, done, doors, parts(env), take)
	if errors.Is(err, hub.ErrReplaced) { // the handover failed: the new build starts from nothing, with the lock free
		if err := (programs.Process{}).Detached(self(), []string{"hub"}, os.Environ()); err != nil {
			fmt.Fprintln(os.Stderr, "se hub: the new build did not start:", err)
			return 1
		}
		return 0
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

// succeed starts the program's file as the next resident, with the socket of the door d.
func succeed(d hub.Door) (hub.Successor, error) {
	r, ok := d.(*localdoor.Running)
	if !ok {
		return nil, errors.New("no local door to hand over")
	}
	f, err := r.File()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	next, err := programs.Process{}.Succeed(self(), []string{"hub"}, os.Environ(), f)
	if err != nil {
		return nil, err
	}
	return next, nil
}

// memory gives the memory that this process holds from the system.
func memory() uint64 {
	s := []metrics.Sample{{Name: "/memory/classes/total:bytes"}, {Name: "/memory/classes/heap/released:bytes"}}
	metrics.Read(s)
	return s[0].Value.Uint64() - s[1].Value.Uint64()
}

// hubDir is the hub's runtime folder on this machine.
func hubDir(env map[string]string) string {
	return hub.Dir(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
}

// hubDoors are the real doors of the hub (DEC-U63). The resident follows the file it started from (HUB1.10): on
// Windows a new install moves the running file aside (HUB1.12), so the running image's own name would show no change.
func hubDoors() hub.Doors {
	start := self()
	return hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{},
		Lock: osdoor.Real{}.TryLock, Program: func() string { return programs.StampOf(start) },
		Post: func(port int, token, route string, body []byte, wait time.Duration) ([]byte, error) {
			b, err := localdoor.Post(port, token, route, body, wait)
			if errors.Is(err, localdoor.ErrDown) {
				err = hub.ErrDown
			}
			return b, err
		}}
}

// self gives the path of this program's file, which a new install has replaced with the new build.
func self() string {
	exe, err := programs.Process{}.Exe()
	if err != nil {
		return os.Args[0]
	}
	return exe
}

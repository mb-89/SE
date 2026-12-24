// Command se is SE's one binary: it builds the real I/O modules and calls app.Run (E10). The work is in
// internal/app.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"se/internal/io/localdoor/talk"
	"se/internal/io/statedir/where"
	"strconv"
	"strings"
	"syscall"
	"time"

	"se/internal/app"
	"se/internal/cli"
	"se/internal/gate"
	"se/internal/hub"
	"se/internal/hub/core"
	"se/internal/install"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/forge"
	"se/internal/io/harness"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/mcp/follow"
	"se/internal/module"
	"se/internal/module/host"
	"se/internal/module/world"
	"se/internal/module/world/mygit"
	"se/internal/process"
	processpart "se/internal/process/part"
	"se/internal/release"
	"se/internal/resolve"
	"se/internal/settings"
	testselpart "se/internal/testsel/part"
	"se/internal/toolfile"
	"se/internal/tools"
	"se/internal/vc"
	"se/internal/work"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	env := environ()
	statedir.Settle(env, self())
	if len(os.Args) == 2 && os.Args[1] == "hub" { // the hub daemon that the first se call spawns (HUB1.1)
		os.Exit(core.Serve(coreProgram(env)))
	}
	if len(os.Args) >= 2 && os.Args[1] == core.HostCommand { // the module host that the hub starts (MOD1.9.2)
		door := &localdoor.Socket{File: programs.Process{}.Door()}
		revive := core.Revive(self(), hubDir(env), env, door)
		if env[module.NameEnv] != module.HostName { // the module host does it, which knows what was open
			revive = nil
		}
		os.Exit(module.MainHost(hostParts(door), os.Args[2:], revive))
	}
	if isLSP(os.Args[1:]) { // the editor starts it, and it stays as long as the editor
		os.Exit(serveLSP(env))
	}
	if len(os.Args) == 2 && os.Args[1] == "mcp" && !hub.Off(env) { // it stays as long as the session
		go guardHub(env)
	}
	mem := newMemory(env)
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads, closed when SE stops (VC1.1)
	x := modules(dir, env, &opened, hub.NewStatic(clock.Real{}), mem, hookEnd(os.Args[1:], clock.Real{}.Now()))
	code := 0
	run := func(in io.Reader, out io.Writer) error {
		code = app.Run(os.Args[1:], in, out, os.Stderr, x, testselpart.Tests{})
		return nil
	}
	if len(os.Args) == 2 && os.Args[1] == "mcp" {
		if err := following().Serve(os.Stdin, os.Stdout, run); err != nil && code == 0 {
			fmt.Fprintln(os.Stderr, cli.RefusedLine(err))
			code = 1
		}
	} else {
		var in io.Reader = os.Stdin
		var read bytes.Buffer // what a hook of Git gives on stdin, for its second run
		ofGit := app.IsGitHook(os.Args[1:])
		if ofGit {
			in = io.TeeReader(in, &read)
		}
		_ = run(in, os.Stdout)
		if code == app.NoVerdict && !hub.Off(env) && ofGit { // this process judges the act of Git by itself, with no hub
			env[hub.OffEnv] = "1"
			x = modules(dir, env, &opened, hub.NewStatic(clock.Real{}), mem, time.Time{})
			_ = run(&read, os.Stdout)
		}
	}
	mem.End()
	for _, g := range opened {
		_ = g.Close()
	}
	os.Exit(code)
}

// newMemory gives the memory of this process. It keeps what git said, for the next process (vcs.Keep): in the state folder,
// or for a test or development hub in the folder of that one.
func newMemory(env map[string]string) *files.Memory {
	mem := files.NewMemory()
	dir, err := filepath.Join(env[hub.DirEnv], "git"), error(nil)
	if env[hub.DirEnv] == "" {
		dir, err = where.Root(osdoor.Real{}, "git")
	}
	if err == nil {
		vcs.Keep(mem, dir)
	}
	return mem
}

// following keeps the MCP server of an open session the one of the installed SE (package follow of internal/mcp).
func following() follow.Follow {
	start := self()
	door := programs.Real{Tools: filepath.Dir(start)}
	return follow.Follow{Runs: programs.Process{}.Stamp(), Stamp: func() string { return programs.StampOf(start) }, Every: 2 * time.Second, Clock: clock.Real{},
		Start: func(in io.Reader, out io.Writer) error {
			_, err := door.Tool(start, []string{"mcp"}, in, out, os.Stderr)
			return err
		}}
}

// environ gives the environment of this process.
func environ() map[string]string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	return env
}

// hookEnd gives when the hook of the agent that args name waits no longer for a hub that starts: one time for all its
// calls. Zero for every other command, which waits as long as a start may take.
func hookEnd(args []string, now time.Time) time.Time {
	if len(args) < 2 || args[0] != "hook" {
		return time.Time{}
	}
	if args[1] == "SessionStart" { // it may be the first call of the day
		return now.Add(talk.StartWait)
	}
	return now.Add(talk.HookWait)
}

// modules are the real modules of the repository that holds the folder dir, rooted at its top folder (C13: the
// marker file is in the repository root, wherever in it se runs); a relative path of the call is dir's.
// The installed SE is ~/.se (C01).
func modules(dir string, env map[string]string, opened *[]*vcs.Real, static *hub.Static, mem *files.Memory, until time.Time) sio.IO {
	vc := vcs.In(mem, dir)
	top := vc.Dir
	home := sio.Home(env)
	install := home + "/.se"
	copyDir := seCopy()
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	vc.Local = owned.Local
	*opened = append(*opened, vc)
	h := seHub(env, top, static, mem, until)
	if folder, err := indexFolder(env, top); err == nil {
		mem.Recall(folder, memoryFile, top, owned.Local)
	}
	called := testselpart.Calls()
	called[toolfile.Call] = toolfile.Of(seHas)
	return sio.IO{
		Files: files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local, Temp: os.TempDir(), Install: install, Home: home},
			Clock: clock.Real{}, Memory: mem},
		VCS:      vc,
		Identity: vcs.RealIdentity{Dir: top},
		Programs: programs.Real{Dir: top, Hub: h.ChildEnv, Tools: filepath.Join(copyDir, filepath.FromSlash(tools.Cache))},
		Harness:  harness.NewReal(top, env),
		Clock:    clock.Real{},
		OS:       osdoor.Real{},
		Releases: releases.Real{},
		Home:     home,
		Install:  install,
		Modules:  world.Modules(env),
		Calls:    called,
		Env:      env,
		Dir:      dir,
		Temp:     os.TempDir(),
		At:       func(d string) sio.IO { return modules(d, env, opened, static, mem, until) },
		Folder: func(d string) sio.Files {
			return files.Real{Root: d, Rules: files.Rules{Owners: files.Owners{files.Root: release.Owner}}, Clock: clock.Real{}}
		},
		Repository: func(d string) sio.VersionControl { return vcs.Beside(top, d) },
		Origin:     func(d string) (string, error) { return sio.Origin(mygit.Of(nil, d)) },
		Copy:       copyDir,
		CopyFiles: files.Real{Root: copyDir, Rules: files.Rules{Owners: files.Owners{tools.Cache: tools.Owner},
			Temp: os.TempDir()}, Clock: clock.Real{}},
		Forge:   forge.Ask(forge.API, clock.Real{}.Now),
		Hub:     settings.Fresh(h, cli.ModuleName, clock.Real{}),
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
// and joins no hub: the bus runs on static, the one static router of the process (HUB1.3). until is hub.Options.Until.
func seHub(env map[string]string, top string, static *hub.Static, mem *files.Memory, until time.Time) *hub.Lazy {
	return hub.NewLazy(func() (*hub.Bus, error) {
		c, err := hub.With(resolve.ReadInstalled(world.Modules(env)))
		if err != nil {
			return nil, err
		}
		// the project's se.yaml may move ports (components.se.connect): the whole wiring is checked again, and
		// any error stops the start (MOD1.2)
		if b, err := (files.Real{Root: top, Memory: mem}).Read(settings.ProjectFile); err == nil {
			if c, err = c.ForProject(b); err != nil {
				return nil, err
			}
		}
		if hub.Off(env) { // the benchmark's run with the hub off (HUB1.3): route inside this process
			b, err := hub.OpenSE(nil, clock.Real{}, env, top, c, hub.Options{Static: static})
			if err == nil { // no daemon: this process runs the daemon's parts of one workspace itself (PS1.5)
				startSettings(disk(settings.ModuleName, mem, env, top, nil), b, clock.Real{})
				x := gate.For(process.ModuleName, sio.IO{Env: env, Files: world.Disk(mem, env, top), VCS: gitOf(mem, top)})
				processpart.Steps(x.Files, x.VCS, b)
				theSentinel().Start(mem, env, top, b, nil, nil)
				_, _ = hub.ServeServices(b, releases.This(), nil)
				startVCRead(gitOf(mem, top), mem, env, top, b, vc.NewIDs(), nil)
				for _, a := range append(app.Answerers(), pagesAnswers(), helpAnswers()) {
					startAnswers(mem, env, top, b, a, nil)
				}
				startItems(mem, env, top, b, false, nil)
				work.Start(top, disk(work.ModuleName, mem, env, top, nil), process.Source{}, b)
			}
			return b, err
		}
		m, err := core.Machine(self(), hubDir(env), env)
		if err != nil {
			return nil, err
		}
		return hub.OpenSE(m, clock.Real{}, env, top, c, hub.Options{Until: until})
	})
}

// updatesEvery is how often SE asks RUNME for a new version of SE, after the one time at its start.
const updatesEvery = time.Hour

// updatesPart is the part of the module install: it asks RUNME for a new version of SE, for the star on the band. A test or
// development hub (SE_HUB_DIR) has no installation.
func updatesPart(h host.Host, looked func()) (func(), error) {
	done := make(chan struct{})
	stop := func() { close(done) }
	if h.Env[hub.DirEnv] != "" {
		return stop, nil
	}
	x := world.Installation(h.Env)
	x.Programs, x.Refused = programs.Real{}, h.Refused
	x = gate.For(install.ModuleName, x)
	go func() {
		for next := 5 * time.Second; ; next = updatesEvery { // the install that started this hub writes its record last
			select {
			case <-done:
				return
			case <-clock.Real{}.After(next):
				_ = install.Look(x)
				looked()
			}
		}
	}()
	return stop, nil
}

// disk is, for the module, the files port of the repository at top, or of no repository when top is "". told hears each
// refusal of the gate; nil in a process with no daemon.
func disk(module string, mem *files.Memory, env map[string]string, top string, told func(error)) sio.Files {
	return gate.Files(module, env, world.Disk(mem, env, top), told)
}

// guardHub keeps a hub on the machine while this program runs (hub.Guard).
func guardHub(env map[string]string) {
	m, err := core.Machine(self(), hubDir(env), env)
	if err != nil {
		return
	}
	g := hub.Guard{Machine: m, Clock: clock.Real{}, Program: m.Program, Gone: m.Gone, Again: func(why string) (hub.Machine, bool) {
		next, ok := hub.AgainEnv(m.Env, why, clock.Real{}.Now())
		m.Env = next
		return m, ok
	}}
	g.Run(nil)
}

// coreProgram is this program as the hub: a copy of SE with no se-hub beside se runs the hub in se.
func coreProgram(env map[string]string) core.Program {
	done, sig := make(chan struct{}), make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(done) }()
	return core.Program{SE: self(), Dir: hubDir(env), Env: env, Done: done, Errs: os.Stderr}
}

// hubDir is the hub's runtime folder on this machine.
func hubDir(env map[string]string) string {
	return where.Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
}

// openCount keeps how many notes of a project are open in the project's state folder: RUNME setup remove reads it, and
// starts nothing for it. A test or development hub (SE_HUB_DIR) keeps none.
func openCount(env map[string]string) func(top string, n int) {
	if env[hub.DirEnv] != "" {
		return nil
	}
	return func(top string, n int) {
		dir, err := where.Root(osdoor.Real{}, hub.Workspace(top))
		if err != nil {
			return
		}
		if d, err := statedir.Open(dir, top); err == nil {
			now := []byte(strconv.Itoa(n))
			if old, err := d.Read(where.OpenNotes); err != nil && n == 0 || string(old) == string(now) {
				return
			}
			_ = d.Write(where.OpenNotes, now)
		}
	}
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

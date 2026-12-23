// Command se is SE's one binary: it builds the real I/O modules and calls app.Run (E10). The work is in
// internal/app.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"se/internal/agent/statusbar"
	"se/internal/app"
	"se/internal/cli"
	"se/internal/hub"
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
	"se/internal/log"
	"se/internal/mcp"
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
	env := environ()
	me := running()
	if len(os.Args) == 2 && os.Args[1] == "hub" { // the hub daemon that the first se call spawns (HUB1.1)
		os.Exit(serveHub(env, me))
	}
	if len(os.Args) >= 2 && os.Args[1] == hostCommand { // the module host that the hub starts (MOD1.9.2)
		os.Exit(module.MainHost(hostParts(), os.Args[2:], me.Stamp, reviveHub(me.Program)))
	}
	serves := len(os.Args) == 2 && os.Args[1] == "mcp" // it stays as long as the session
	var guard *hub.Guard
	w := way{me: me, until: hookEnd(os.Args[1:], clock.Real{}.Now())}
	if !hub.Off(env) {
		if serves {
			guard = guardHub(env, me)
		} else {
			first, code, done := me.instead(env)
			if done {
				os.Exit(code)
			}
			w.first = first
		}
	}
	mem := files.NewMemory()
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads, closed when SE stops (VC1.1)
	x := modules(dir, env, &opened, hub.NewStatic(clock.Real{}), mem, w)
	code := 0
	run := func(in io.Reader, out io.Writer) error {
		code = app.Run(os.Args[1:], in, out, os.Stderr, x)
		return nil
	}
	if serves {
		if err := follow(guard, me).Serve(os.Stdin, os.Stdout, run); err != nil && code == 0 {
			fmt.Fprintln(os.Stderr, cli.RefusedLine(err))
			code = 1
		}
	} else {
		_ = run(os.Stdin, os.Stdout)
	}
	mem.End()
	for _, g := range opened {
		_ = g.Close()
	}
	os.Exit(code)
}

// program is this program as it runs.
type program struct {
	hub.Build               // with no ID
	id        func() string // gives the ID, which the first ask reads
}

// running gives this program. main calls it first: a new install can take the file at any time.
func running() program {
	stamp := programs.Process{}.Stamp()
	return program{hub.Build{Program: self(), Stamp: stamp}, sync.OnceValue(func() string { return programs.Process{}.BuildID(stamp) })}
}

// kept names the build in what it keeps on disk: a copy of the program takes that as its own.
func (p program) kept() string {
	if p.id == nil {
		return ""
	}
	return cmp.Or(p.id(), p.Stamp)
}

// way is how a process comes to the hub.
type way struct {
	me    program       // zero: the process opens no hub, for it is the hub
	until time.Time     // hub.Options.Until
	first *hub.Standing // the standing file as this process read it at its start; nil: it read none
}

// machine is the real machine whose first look at the standing file is the one of the start of the process, so a command
// reads it no second time.
type machine struct {
	hub.Real
	first *atomic.Pointer[hub.Standing]
}

func (m machine) Standing() (hub.Standing, error) {
	if st := m.first.Swap(nil); st != nil {
		return *st, nil
	}
	return m.Real.Standing()
}

// instead runs this command with the program of the hub, when that one is of a newer build (hub.Build): done, with its
// exit code. The person reads which program it was. Else it gives the standing file that it read.
func (p program) instead(env map[string]string) (first *hub.Standing, code int, done bool) {
	m, err := hub.ForSE(hubDir(env), env, p.doors())
	if err != nil {
		return nil, 0, false
	}
	first, newer := m.Instead()
	if newer == "" {
		return first, 0, false
	}
	fmt.Fprintln(os.Stderr, "se: this se is of an older build than the hub: "+newer+" runs the command")
	code, err = programs.Real{Tools: filepath.Dir(newer)}.Tool(newer, os.Args[1:], os.Stdin, os.Stdout, os.Stderr)
	return nil, code, err == nil
}

// follow keeps the MCP server of an open session the one of the hub, or of the installed SE while no hub stands
// (mcp.Follow).
func follow(g *hub.Guard, me program) mcp.Follow {
	return mcp.Follow{Runs: me.Stamp, Every: 2 * time.Second, Clock: clock.Real{},
		Now: func() (stamp, program string) {
			if g != nil {
				if b := g.Now(); b.Stamp != "" {
					return b.Stamp, b.Program
				}
			}
			return programs.StampOf(me.Program), me.Program
		},
		Start: func(program string, in io.Reader, out io.Writer) error {
			_, err := programs.Real{Tools: filepath.Dir(program)}.Tool(program, []string{"mcp"}, in, out, os.Stderr)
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
		return now.Add(localdoor.StartWait)
	}
	return now.Add(localdoor.HookWait)
}

// modules are the real modules of the repository that holds the folder dir, rooted at its top folder (C13: the
// marker file is in the repository root, wherever in it se runs); a relative path of the call is dir's.
// The installed SE is ~/.se (C01).
func modules(dir string, env map[string]string, opened *[]*vcs.Real, static *hub.Static, mem *files.Memory, w way) sio.IO {
	vc := vcs.In(mem, dir)
	top := vc.Dir
	home := sio.Home(env)
	install := home + "/.se"
	copyDir := seCopy()
	owned := resolve.BuiltinTable() // the owned and local paths of the modules (MOD1.5)
	vc.Local = owned.Local
	*opened = append(*opened, vc)
	h := seHub(env, top, static, mem, w)
	if folder, err := indexFolder(env, top); err == nil {
		mem.Recall(folder, memoryFile, top, owned.Local)
	}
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
		Env:      env,
		Dir:      dir,
		Temp:     os.TempDir(),
		At:       func(d string) sio.IO { return modules(d, env, opened, static, mem, w) },
		Copy:     copyDir,
		CopyFiles: files.Real{Root: copyDir, Rules: files.Rules{Owners: files.Owners{tools.Cache: tools.Owner},
			Temp: os.TempDir()}, Clock: clock.Real{}},
		Hub:     &fresh{Hub: h, clock: clock.Real{}},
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
func seHub(env map[string]string, top string, static *hub.Static, mem *files.Memory, w way) *hub.Lazy {
	first := new(atomic.Pointer[hub.Standing])
	first.Store(w.first)
	return hub.NewLazy(func() (*hub.Bus, error) {
		c, err := hub.Embedded()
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
				startSettings(disk(mem, env, top), b, clock.Real{})
				startSteps(disk(mem, env, top), gitOf(mem, top), b)
				startVCRead(gitOf(mem, top), mem, env, top, b, vc.NewIDs())
				for _, a := range answerers() {
					startAnswers(mem, env, top, b, a)
				}
				startItems(mem, env, top, b, w.me, false)
				work.Start(top, disk(mem, env, top), b)
			}
			return b, err
		}
		m, err := hub.ForSE(hubDir(env), env, w.me.doors())
		if err != nil {
			return nil, err
		}
		return hub.OpenSE(machine{m, first}, clock.Real{}, env, top, c, hub.Options{Until: w.until})
	})
}

// IdleEnv sets the idle time of a hub that runs in its own folder (SE_HUB_DIR): the real tests of HUB1.11 wait
// past it. The person's hub always takes hub.IdleStop.
const IdleEnv = "SE_HUB_IDLE"

// daemonParts gives the parts that still run in the daemon's process, each with what keeps gives it.
func daemonParts(env map[string]string, me program, socket *localdoor.Socket, makes func(hub.Build) bool, keeps func(hub.Part) hub.Part) []hub.Part {
	parts := []hub.Part{sentinel(env), stepsPart(env), vcPart(env), log.Part(openCount(env)), itemsPart(env, me)}
	for _, a := range answerers() {
		parts = append(parts, answers(env, a))
	}
	x := installed(env)
	above := &statusbar.Above{Files: x.Files, Path: x.Install + "/" + statusbar.FoldersFile, Door: socket.Port, Same: files.Same,
		Date: func() string { return install.Date(x) }, On: func() bool { return install.Installed(x) }}
	parts = append(parts, localDoor(env, socket, makes, above), band(env, socket.Port, above)) // the band names the door that opened
	for i, p := range parts {
		parts[i] = keeps(p)
	}
	return parts
}

// serveHub runs the machine's hub daemon until a signal ends it or it stands idle (hub.IdleStop). It is not a tool
// of the registry: se starts it, detached, on first use.
func serveHub(env map[string]string, me program) int {
	start := me.Program
	b, handle, _ := programs.Process{}.Left() // what the daemon left whose place this one takes (hub.HandsOver)
	socket := &localdoor.Socket{File: handle}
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
		record = filepath.Join(sio.Home(env), ".se", hub.RecordFile)
	}
	idle := hub.IdleStop
	if d, err := time.ParseDuration(env[IdleEnv]); err == nil && env[hub.DirEnv] != "" && d > 0 {
		idle = d // a test or development hub of its own folder only (HUB1.11 R1)
	}
	doors := me.doors()
	doors.Place, doors.Env = make(chan hub.Build, 1), env
	doors.Left = left
	doors.Store = hubStore(env)
	mem := files.NewMemory()
	doors.Folder = func(top string) string { return folderStamp(mem, top) }
	doors.ModuleHost = append([]string{start, hostCommand}, resolve.BuiltinTable().Parts...)
	go lookForUpdates(env, done)
	err := hub.Serve(hubDir(env), idle, done, doors, record, daemonParts(env, me, socket,
		func(b hub.Build) bool { return doors.Makes(b, doors.Place) }, remembers(mem))...)
	if hub.HandsOver(err) { // another daemon takes over, with the lock now free
		next := left.InEnv(os.Environ())
		if errors.Is(err, hub.ErrStuck) {
			next, _ = hub.AgainEnv(next, err.Error(), clock.Real{}.Now())
		}
		b, _ := json.Marshal(left)
		m := &nextHub{Real: hub.Real{Dir: hubDir(env), Doors: doors}, start: func() error {
			return programs.Process{}.Successor(start, []string{"hub"}, next, b, socket.File, done)
		}}
		if next := hub.Next(err, start); next != start { // a newer build; this one goes on when it does not start
			own := start
			if start = next; m.Spawn() == nil {
				return 0
			}
			start = own
		}
		file := ""
		for range 4 { // a file that is still written does not start; the start claim outlasts these tries
			file = doors.Program()
			if m.Spawn() == nil {
				return 0
			}
			select {
			case <-done: // a person ends the hub
			case <-clock.Real{}.After(time.Second):
			}
		}
		// The file takes longer. Others may start a hub now, and a hook gets an error at once: it does not wait in a socket
		// that nobody serves.
		m.Release()
		if socket.File != nil {
			_ = socket.File.Close()
			socket.File = nil
		}
		g := hub.Guard{Machine: m, Clock: doors.Clock, Program: doors.Program, Gone: doors.Gone,
			Again: func(string) (hub.Machine, bool) { return m, true }}
		if !g.Bring(file, done) {
			return 1
		}
		if !m.started { // the hub of another program stands: a next hub gives it what this one left, and ends
			_ = m.Spawn()
		}
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, cli.RefusedLine(err))
		if hub.HubRuns(err) {
			return hub.ExitHubRuns
		}
		return 1
	}
	return 0
}

// updatesEvery is how often the hub asks RUNME for a new version of SE, after the one time at its start.
const updatesEvery = time.Hour

// installed is the I/O of the installation.
func installed(env map[string]string) sio.IO {
	home := sio.Home(env)
	return sio.IO{Install: home + "/.se", Programs: programs.Real{},
		Files: files.Real{Root: home, Rules: files.Rules{Install: home + "/.se", Home: home}, Clock: clock.Real{}}}
}

// lookForUpdates asks RUNME for a new version of SE until done, for the star on the band. A test or development hub
// (SE_HUB_DIR) has no installation.
func lookForUpdates(env map[string]string, done <-chan struct{}) {
	if env[hub.DirEnv] != "" {
		return
	}
	x := installed(env)
	<-clock.Real{}.After(5 * time.Second) // the install that started this hub writes its record last
	for {
		_ = install.Look(x)
		select {
		case <-done:
			return
		case <-clock.Real{}.After(updatesEvery):
		}
	}
}

// nextHub is the machine on which a hub that leaves starts the next one, which gets what it left.
type nextHub struct {
	hub.Real
	start   func() error
	started bool
}

func (n *nextHub) Spawn() error {
	err := n.start()
	n.started = err == nil
	return err
}

// reviveHub starts the hub again after a crash: with only hooks open, nothing else would, and each call would pass with
// no check. Its values are gone (DEC-U73): stand says what it had open, so the new hub opens it and the writers derive
// their values again. A client that starts one at the same moment is no matter: one hub gets the lock.
func reviveHub(start string) func(stand []byte) {
	return func(stand []byte) {
		if env, ok := hub.AgainEnv(os.Environ(), "it crashed; its values are derived again", clock.Real{}.Now()); ok {
			_ = programs.Process{}.Successor(start, []string{"hub"}, env, stand, nil, nil)
		}
	}
}

// guardHub keeps a hub on the machine while this program runs (hub.Guard); nil when it cannot.
func guardHub(env map[string]string, me program) *hub.Guard {
	m, err := hub.ForSE(hubDir(env), env, me.doors())
	if err != nil {
		return nil
	}
	g := &hub.Guard{Machine: m, Clock: clock.Real{}, Program: m.Program, Gone: m.Gone, Again: func(why string) (hub.Machine, bool) {
		next, ok := hub.AgainEnv(m.Env, why, clock.Real{}.Now())
		m.Env = next
		return m, ok
	}}
	go g.Run(nil)
	return g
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

// doors are the real doors of the hub (DEC-U63). The daemon follows the file it started from (HUB1.10): on
// Windows a new install moves the running file aside (HUB1.12), so the running image's own name would show no change.
func (p program) doors() hub.Doors {
	start := p.Program
	return hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{},
		Lock: osdoor.Real{}.TryLock, Procs: programs.Modules{},
		Runs: p.Stamp, Path: start, StampOf: programs.StampOf, ID: p.idOf,
		Program: func() string { return programs.StampOf(start) }, Gone: func() bool { return files.Gone(start) }}
}

// idOf is hub.Doors.ID.
func (p program) idOf(b hub.Build) string {
	if b.Stamp == p.Stamp {
		return p.id()
	}
	return programs.BuildID(b.Program, b.Stamp)
}

// folderStamp is hub.Doors.Folder: it holds whether the folder top is an SE project, and the time at which git made the
// repository. That is the time of a file that git writes at its init or clone only: the description, or the file .git
// of a linked worktree and of a submodule. The daemon asks it all the time, so the answer opens no file that it knows.
func folderStamp(mem *files.Memory, top string) string {
	if programs.StampOf(top) == "" {
		return ""
	}
	git := filepath.Join(top, ".git")
	made := programs.StampOf(filepath.Join(git, "description"))
	if programs.StampOf(filepath.Join(git, "HEAD")) == "" { // .git is a file
		made = programs.StampOf(git)
	}
	return fmt.Sprint(sio.IsProject(files.Real{Root: top, Memory: mem}), " ", made)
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

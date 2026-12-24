// Package core is the program of the hub (MOD2): the hub, the start of the modules, their descriptions and contracts, and
// the socket of the local door. It names no module and runs no part of one. The program se-hub is this package; a copy of
// SE that has no se-hub beside se runs it as se hub.
package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"time"

	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/resolve"
)

// IdleEnv sets the idle time of a hub that runs in its own folder (SE_HUB_DIR): the real tests of HUB1.11 wait
// past it. The person's hub always takes hub.IdleStop.
const IdleEnv = "SE_HUB_IDLE"

// Program is the program that runs the hub.
type Program struct {
	SE   string            // the path of the program se, which runs the parts of the modules
	Hub  string            // the path of se-hub; "": se itself runs the hub
	Dir  string            // the runtime folder of the hub
	Env  map[string]string // its environment, which Serve takes the hub's own variables out of
	Done <-chan struct{}   // closes when a person ends the hub
	Errs io.Writer
}

// Machine is the machine as a client of the hub needs it, which may start the hub: se is the path of its program.
func Machine(se, dir string, env map[string]string) (hub.Real, error) {
	exe, args := programs.HubOf(se)
	return hub.ForSE(dir, exe, args, env, doorsOf(se, env))
}

// Serve runs the machine's hub until a signal ends it or it stands idle (hub.IdleStop), and gives the exit code. se starts
// it, detached, on first use.
func Serve(p Program) int {
	env, start, done := p.Env, p.SE, p.Done
	runs := p.stamp()                                                                                       // first: a new install can take the file at any time
	b, handle, took := programs.Process{}.Left()                                                            // what the daemon left whose place this one takes (hub.HandsOver)
	door := localdoor.Hold(&localdoor.Held{Env: env, Write: files.WritePrivate, Modules: programs.WithDoor, // the module host serves it
		Runs: func(env map[string]string) bool { return env[module.NameEnv] == module.HostName }}, handle)
	left := hub.LeftOf(b, env)
	osdoor.Real{}.Forget(hub.WhyEnv) // told once: no child of this daemon tells it again
	// The call that started this daemon may be a hook of git, or of an agent that joined another workspace.
	for _, k := range slices.Concat(vcs.Bound(), hub.ClientEnv(), []string{hub.LeftEnv}) {
		osdoor.Real{}.Forget(k)
		delete(env, k)
	}
	vcs.Sweep(clock.Real{}.Now())
	record := env[hub.RecordEnv]
	if record == "" { // the install record of the installed SE (C01, DEC-U47)
		record = filepath.Join(sio.Home(env), ".se", hub.RecordFile)
	}
	idle := hub.IdleStop
	if d, err := time.ParseDuration(env[IdleEnv]); err == nil && env[hub.DirEnv] != "" && d > 0 {
		idle = d // a test or development hub of its own folder only (HUB1.11 R1)
	}
	doors := doorsOf(start, env)
	doors.Runs, doors.Env = runs, env
	doors.Left = left
	doors.Store = hubStore(env)
	ends := programs.Ends{Dir: p.Dir} // beside the store, which outlives a restart of the machine
	if doors.Store != "" {
		ends.Dir = filepath.Dir(doors.Store)
	}
	doors.Ends = ends
	doors.Procs = door
	doors.Yield = func() {
		if f := door.Take(); f != nil {
			_ = f.Close()
		}
	}
	mem := files.NewMemory()
	doors.Folder = func(top string) string { return folderStamp(mem, top) }
	table := resolve.BuiltinTable()
	doors.ModuleHost, doors.Apart = append([]string{start, HostCommand}, table.Parts...), table.Apart
	err := hub.Serve(p.Dir, idle, done, doors, record)
	if hub.HandsOver(err) { // another daemon takes over, with the lock now free
		next := left.InEnv(osdoor.Real{}.Environ())
		if errors.Is(err, hub.ErrStuck) {
			next, _ = hub.AgainEnv(next, err.Error(), clock.Real{}.Now())
		}
		b, _ := json.Marshal(left)
		socket := door.Take()
		m := &nextHub{Real: hub.Real{Dir: p.Dir, Doors: doors}, start: func() error {
			exe, args := programs.HubOf(start) // the new build may be the first one with a se-hub
			return programs.Process{}.Successor(exe, args, next, b, socket, done)
		}}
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
		if socket != nil {
			_ = socket.Close()
			socket = nil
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
		fmt.Fprintln(p.Errs, resolve.RefusedLine(err))
		if hub.HubRuns(err) {
			return hub.ExitHubRuns
		}
		ends.Say(resolve.RefusedLine(err))
		if took { // it took the place of a hub, and cannot stand now, as with a full disk: nobody else brings a hub back
			back := make(chan struct{})
			go func() { defer close(back); Revive(start, p.Dir, env, &localdoor.Socket{File: door.Take()})(b) }()
			select {
			case <-back:
			case <-done: // a person ends it
			}
		}
		return 1
	}
	return 0
}

// HostCommand is the command of the module host: se modules <module>... runs the parts of the modules named (MOD1.9.2 P2).
const HostCommand = "modules"

// stamp gives the stamp of the build that this program runs. Its own file can be a newer one from the first moment on.
func (p Program) stamp() string {
	own := programs.Process{}.Stamp()
	if p.Hub == "" {
		return build(own, programs.StampOf(programs.HubBeside(p.SE)))
	}
	return build(programs.StampOf(p.SE), own)
}

// build gives the stamp of a build whose se and se-hub have these stamps; core is "" where there is no se-hub. "": se is
// gone.
func build(se, core string) string {
	if se == "" || core == "" {
		return se
	}
	return se + " " + core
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

// Revive gives what starts the hub again after a crash (hub.Reviver). Its values are gone (DEC-U73): stand says what it had open, so the new hub opens it and the writers derive
// their values again. A client that starts one at the same moment is no matter: one hub gets the lock.
//
// door is the socket of the local door in this program: the new hub gets it, so the calls that come meanwhile wait there. Where the hub
// must wait, they hear that nobody checked them.
func Revive(se, dir string, env map[string]string, door *localdoor.Socket) func(stand []byte) {
	return func(stand []byte) {
		shut := func() {
			if door.File != nil {
				_ = door.File.Close()
				door.File = nil
			}
		}
		m, err := Machine(se, dir, env)
		if err != nil {
			return
		}
		hub.Reviver{Machine: m, Clock: clock.Real{}, Env: osdoor.Real{}.Environ(),
			Removed: func() bool { return m.Program() == "" && m.Gone() },
			Away: func() func() {
				quiet, err := localdoor.Away(door.File)
				if err != nil { // a hook gets an error at once: it does not wait in a socket that nobody serves
					shut()
					return func() {}
				}
				return quiet
			},
			Yield: shut, Starting: m.Starting,
			Start: func(env []string, alone bool) error {
				if alone {
					shut()
				}
				exe, args := programs.HubOf(se)
				return programs.Process{}.Successor(exe, args, env, stand, door.File, nil)
			}}.Run(stand)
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

// doorsOf are the real doors of the hub (DEC-U63) for the program se. The hub follows the files that it runs from (HUB1.10):
// se, and se-hub beside it. On Windows a new install moves a running file aside (HUB1.12), so the running image's own name
// would show no change.
func doorsOf(se string, env map[string]string) hub.Doors {
	return hub.Doors{Stamp: programs.StampOf, Files: files.Private, Process: programs.Process{}, Clock: clock.Real{},
		Lock: osdoor.Real{}.TryLock, Procs: programs.Modules{},
		Modules: hub.ModulesIn(world.ModulesDir(env), world.Modules(env), programs.Real{}.File, programs.StampOf),
		Program: func() string { return build(programs.StampOf(se), programs.StampOf(programs.HubBeside(se))) },
		Gone:    func() bool { return files.Gone(se) }}
}

// folderStamp is hub.Doors.Folder: it holds whether the folder top is an SE project, the installed modules that the project
// names, and the time at which git made the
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
	project, _ := files.Real{Root: top, Memory: mem}.Read(sio.ProjectFile)
	return fmt.Sprint(sio.IsProject(files.Real{Root: top, Memory: mem}), " ", resolve.Named(project), " ", made)
}

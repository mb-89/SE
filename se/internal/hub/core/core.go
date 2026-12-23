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
	"se/internal/resolve"
)

// IdleEnv sets the idle time of a hub that runs in its own folder (SE_HUB_DIR): the real tests of HUB1.11 wait
// past it. The person's hub always takes hub.IdleStop.
const IdleEnv = "SE_HUB_IDLE"

// Program is the program that runs the hub.
type Program struct {
	Build                   // the build of it, whose se runs the parts of the modules
	Dir   string            // the runtime folder of the hub
	Env   map[string]string // its environment, which Serve takes the hub's own variables out of
	Done  <-chan struct{}   // closes when a person ends the hub
	Errs  io.Writer
}

// Machine is the machine as a client of the hub needs it, which may start the hub: b is the build of its program.
func Machine(b Build, dir string, env map[string]string) (hub.Real, error) {
	exe, args := programs.HubOf(b.SE)
	return hub.ForSE(dir, exe, args, env, b.doors(env))
}

// Serve runs the machine's hub until a signal ends it or it stands idle (hub.IdleStop), and gives the exit code. se starts
// it, detached, on first use.
func Serve(p Program) int {
	env, start, done := p.Env, p.SE, p.Done
	held := programs.Hold(start)                                                                        // before an install takes it: it is of the build of this hub
	b, handle, _ := programs.Process{}.Left()                                                           // what the daemon left whose place this one takes (hub.HandsOver)
	door := localdoor.Hold(&localdoor.Held{Env: env, Write: files.WritePrivate, Modules: held.WithDoor, // the module host serves it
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
		record = filepath.Join(sio.InstallDir(env), hub.RecordFile)
	}
	idle := hub.IdleStop
	if d, err := time.ParseDuration(env[IdleEnv]); err == nil && env[hub.DirEnv] != "" && d > 0 {
		idle = d // a test or development hub of its own folder only (HUB1.11 R1)
	}
	if own := statedir.OwnOf(env, start); own != "" {
		_ = statedir.Claim(own, start, hub.ModuleName)
		defer func() { _ = statedir.Leave(own, start) }() // of a program that is gone
	}
	doors := p.doors(env)
	doors.Env, doors.Left = env, left
	doors.Store = hubStore(env, start)
	doors.Procs = door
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
			return p.next(func(exe string, args []string) error {
				return programs.Process{}.Successor(exe, args, next, b, socket, done)
			})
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
		return 1
	}
	return 0
}

// HostCommand is the command of the module host: se modules <module>... runs the parts of the modules named (MOD1.9.2 P2).
const HostCommand = "modules"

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

// Revive gives what starts the hub again after a crash: with only hooks open, nothing else would, and each call would pass with
// no check. Its values are gone (DEC-U73): stand says what it had open, so the new hub opens it and the writers derive
// their values again. A client that starts one at the same moment is no matter: one hub gets the lock.
//
// door is the socket of the local door in this program: the new hub gets it, so the calls that come meanwhile wait there.
func Revive(b Build, door *localdoor.Socket) func(stand []byte) {
	return func(stand []byte) {
		if env, ok := hub.AgainEnv(osdoor.Real{}.Environ(), "it crashed; its values are derived again", clock.Real{}.Now()); ok {
			_ = b.next(func(exe string, args []string) error {
				return programs.Process{}.Successor(exe, args, env, stand, door.File, nil)
			})
		}
	}
}

// hubStore is the hub's JetStream store folder: <state>/se/hub/jetstream, where the log and the local notes are kept
// (LOG1.4 L5). A hub of its own folder (SE_HUB_DIR: a test or development hub) keeps it there instead, so that it
// never touches the person's records. "": the state folder is unknown; the store is then in the runtime folder.
// So does a program beside the installed SE, which takes no note (statedir.Keeper). With no installed SE it keeps the notes of
// the person: its store is in the state folder, by its path, and stays when the program goes. It uses that one from then on.
func hubStore(env map[string]string, se string) string {
	own := statedir.OwnOf(env, se) != ""
	if env[hub.DirEnv] != "" && !own {
		return ""
	}
	root, err := statedir.Root(osdoor.Real{}, "hub")
	if err != nil {
		return ""
	}
	if !own {
		return filepath.Join(root, "jetstream")
	}
	dir := statedir.Own(root, se)
	if statedir.Keeper(env, se) != "" && files.Gone(dir) {
		return ""
	}
	return filepath.Join(dir, "jetstream")
}

// Counts names the store of the program se in the folder where RUNME setup remove reads the number of notes: "" for the store of
// the installed SE. false: nobody asks, for its store goes with it.
func Counts(env map[string]string, se string) (name string, ok bool) {
	if env[hub.DirEnv] == "" {
		return "", true
	}
	return "-" + filepath.Base(env[hub.DirEnv]), hubStore(env, se) != ""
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

package main

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"se/internal/agent/bridgehead"
	"se/internal/agent/typed"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/osdoor"
	"se/internal/io/statedir"
	"se/internal/localdoor"
)

// localDoor is the part of the daemon that runs SE's local door (AB1.5) with the agent's hook route. The program
// hands it to hub.Serve; the hub names neither (DEC-U88).
func localDoor(env map[string]string) hub.Part {
	return func(h hub.Host) (func(), error) {
		home, _ := os.UserHomeDir()
		var mu sync.Mutex
		places := map[string]bridgehead.Place{} // by cwd: git and the state folder are read once per folder
		tops := map[string]string{}             // by cwd, also for a folder of no workspace
		b := bridgehead.Bridge{Env: env, At: func(cwd string) (bridgehead.Place, bool) {
			if cwd == "" {
				return bridgehead.Place{}, false
			}
			mu.Lock()
			p, ok := places[cwd]
			top, seen := tops[cwd]
			mu.Unlock()
			if ok {
				return p, true
			}
			if !seen {
				top = git.Top(cwd)
				mu.Lock()
				tops[cwd] = top
				mu.Unlock()
			}
			hb, ok := h.Workspace(top)
			if !ok { // not cached: the workspace may register later
				return bridgehead.Place{}, false
			}
			p = bridgehead.Place{Hub: hb, Files: disk(env, top), Notes: stateNotes(top)}
			mu.Lock()
			places[cwd] = p
			mu.Unlock()
			return p, true
		}}
		return localdoor.Open(localdoor.Setup{Env: env, GOOS: runtime.GOOS, Home: home, Read: os.ReadFile,
			Write: func(p string, b []byte) error {
				if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
					return err
				}
				return os.WriteFile(p, b, 0o600)
			},
			Listen: func(a string) (net.Listener, error) { return net.Listen("tcp", a) },
			Routes: map[string]localdoor.Route{"hook": b.Route}, Touch: h.Touch, Refuse: h.Refuse})
	}
}

// disk is the files port of the repository at top, with the home folder and the installed SE (~/.se); the route
// only reads through it (AB1.3).
func disk(env map[string]string, top string) sio.Files {
	h := bridgehead.Home(env)
	return files.Real{Root: top, Rules: files.Rules{Owners: files.Default(), Temp: os.TempDir(), Install: h + "/.se", Home: h},
		Clock: clock.Real{}}
}

// stateNotes opens the state folder of the project at top for the agent's note (AB6 T5); nil when it cannot.
func stateNotes(top string) typed.Notes {
	root, err := statedir.Root(osdoor.Real{}, hub.Workspace(top))
	if err != nil {
		return nil
	}
	n, err := statedir.Open(root, top)
	if err != nil {
		return nil
	}
	return n
}

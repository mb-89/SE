// Command se is SE's one binary: it builds the real I/O modules and calls app.Run (E10). The work is in
// internal/app.
package main

import (
	"os"
	"path/filepath"

	"se/cmd/internal/start"
	"se/internal/app"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/module"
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
	env := start.Environ()
	if len(os.Args) == 2 && os.Args[1] == "hub" { // the hub daemon that the first se call spawns (HUB1.1)
		os.Exit(serveHub(env))
	}
	if len(os.Args) >= 2 && os.Args[1] == hostCommand { // the module host that the hub starts (MOD1.9.2)
		os.Exit(module.MainHost(hostParts(), os.Args[2:]))
	}
	var opened []*vcs.Real // the git modules: each keeps a git process for its reads, closed when SE stops (VC1.1)
	code := app.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, modules(dir, env, &opened, hub.NewStatic(clock.Real{})))
	for _, g := range opened {
		_ = g.Close()
	}
	os.Exit(code)
}

// modules are the real modules of the repository that holds the folder dir (start.Modules), with se's own: the
// side tools of SE's copy (TL1.1) and the machine's hub (HUB1.2).
func modules(dir string, env map[string]string, opened *[]*vcs.Real, static *hub.Static) sio.IO {
	return start.Modules(dir, env, opened, func(top string, x *sio.IO) {
		copyDir := seCopy()
		h := seHub(env, top, static)
		x.Programs = programs.Real{Dir: top, Hub: h.ChildEnv, Tools: filepath.Join(copyDir, filepath.FromSlash(tools.Cache))}
		x.Copy = copyDir
		x.CopyFiles = files.Real{Root: copyDir, Rules: files.Rules{Owners: files.Owners{tools.Cache: tools.Owner},
			Temp: os.TempDir()}, Clock: clock.Real{}}
		x.Hub = h
	})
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
			if err == nil { // no daemon: this process runs the daemon's steps and vc/read parts itself (PS1.5)
				startSteps(start.Disk(env, top), b, clock.Real{})
				startVCRead(env, top, b, vc.NewIDs())
			}
			return b, err
		}
		m, err := hub.ForSE(start.Dir(env), env, start.Doors())
		if err != nil {
			return nil, err
		}
		return hub.OpenSE(m, clock.Real{}, env, top, c, hub.Options{})
	})
}

// serveHub runs the machine's hub daemon with se's parts until a signal ends it or it stands idle (hub.IdleStop).
// It is not a tool of the registry: se starts it, detached, on first use.
func serveHub(env map[string]string) int {
	doors := start.Doors()
	doors.ModuleHost = append([]string{start.Self(), hostCommand}, resolve.BuiltinTable().Parts...)
	return start.Serve("se hub", env, doors, []string{"hub"},
		sentinel(), band(env), stepsPart(env), vcPart(env), localDoor(env))
}

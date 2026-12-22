// Package part is the part of the Checks module (MOD1.9.2 H2). It is a package of its own: the programs door's tests
// use testsel.
package part

import (
	"se/internal/checks"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/harness"
	"se/internal/io/programs"
	"se/internal/io/vcs"
	"se/internal/module"
	"se/internal/resolve"
	"se/internal/settings"
	"se/internal/testsel"
)

// Run is the part of the Checks module (MOD1.9.2 H2): its background work in each workspace (CK3.3 L1, L2). The
// clock part writes clock/minute, and in an SE project the checks part starts the element, which checks each file when
// it changes and tests the files once they are quiet. It runs in the module host, or in the daemon until MOD1.12.
func Run(h module.Host) (func(), error) {
	env := h.Env
	h.Each(Minutes(clock.Real{}))
	h.Each(Checker(func(top string) (sio.IO, bool) { return WorkspaceIO(h.Memory, env, top) }, startChecks))
	return func() {}, nil
}

// Minutes gives the starter of the clock part: clock/minute on the bus of each workspace, on the clock c (CL1),
// until its stop. It is the one writer of clock/minute in a running SE.
func Minutes(c sio.Clock) func(top string, h sio.Hub) func() {
	return func(_ string, h sio.Hub) func() {
		p, err := h.Port(clock.ModuleName)
		if err != nil {
			return func() {}
		}
		w, err := clock.Start(c, p)
		if err != nil {
			return func() {}
		}
		return w.Stop
	}
}

// Checker gives the starter of the checks part: for the workspace at top, the I/O of io(top), and only where io
// says it is an SE project (C13: SE keeps nothing in a foreign project), it runs start.
func Checker(io func(top string) (sio.IO, bool), start func(top string, x sio.IO, h sio.Hub) func()) func(string, sio.Hub) func() {
	return func(top string, h sio.Hub) func() {
		x, ok := io(top)
		if !ok {
			return func() {}
		}
		return start(top, x, h)
	}
}

// Disk gives the files of the workspace at top, with the owned and local paths of the modules (MOD1.5).
func Disk(mem *files.Memory, env map[string]string, top string) sio.Files {
	h := home(env)
	owned := resolve.BuiltinTable()
	return files.Real{Root: top, Rules: files.Rules{Owners: files.Owners(owned.Owners), Local: owned.Local,
		Temp: TempDir(env), Install: h + "/.se", Home: h}, Clock: clock.Real{}, Memory: mem}
}

// home gives the person's home folder from env.
func home(env map[string]string) string {
	if h := env["HOME"]; h != "" {
		return h
	}
	return env["USERPROFILE"]
}

// TempDir gives the folder of temporary files that env names, as the OS does: TMPDIR, TEMP or TMP, else /tmp.
func TempDir(env map[string]string) string {
	for _, k := range []string{"TMPDIR", "TEMP", "TMP"} {
		if d := env[k]; d != "" {
			return d
		}
	}
	return "/tmp"
}

// WorkspaceIO gives the I/O modules of the workspace at top that the element needs, and whether it is an SE
// project.
func WorkspaceIO(mem *files.Memory, env map[string]string, top string) (sio.IO, bool) {
	fs := Disk(mem, env, top)
	if _, err := fs.Read(settings.ProjectFile); err != nil {
		return sio.IO{}, false
	}
	return sio.IO{Files: fs, VCS: &vcs.Real{Dir: top, Local: resolve.BuiltinTable().Local}, Clock: clock.Real{},
		Programs: programs.Real{Dir: top}, Harness: harness.NewReal(top, env), Env: env, Dir: top,
		Calls: sio.Calls{"E7.io_stale": testsel.IOStaleCall}}, true
}

// startChecks starts the element on the checks port of the workspace bus h, and with it the owner of the findings
// (checks.Own).
func startChecks(_ string, x sio.IO, h sio.Hub) func() {
	x.Hub = h
	p, err := h.Port(checks.ModuleName)
	if err != nil {
		return func() {}
	}
	x.Files = files.Patient(x.Files) // it reads the whole project, in the background
	b := testsel.NewBackground(x)
	var stopOwner func()
	b.Checks = func(on bool) {
		switch {
		case on && stopOwner == nil:
			stopOwner, _ = checks.Own(x, p)
		case !on && stopOwner != nil:
			stopOwner()
			stopOwner = nil
		}
	}
	stop, err := b.Start(p, func(fs []checks.Finding) { _ = checks.Apply(x, fs) })
	if err != nil {
		return func() {}
	}
	return stop
}

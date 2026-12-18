// Package start holds what SE's programs share as they start: the environment as a map, the home folder, the path
// of the running program, the real modules of a repository and the run of the machine's hub daemon (HUB1.1). It
// names no module (its imports are the doors, the hub and the resolver): se-hub imports it (MOD1.9.1).
package start

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
)

// IdleEnv sets the idle time of a hub that runs in its own folder (SE_HUB_DIR): the real tests of HUB1.11 wait
// past it. The person's hub always takes hub.IdleStop.
const IdleEnv = "SE_HUB_IDLE"

// Environ gives the program's environment as a map.
func Environ() map[string]string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok && k != "" {
			env[k] = v
		}
	}
	return env
}

// Home gives the person's home folder: HOME, else USERPROFILE (Windows).
func Home(env map[string]string) string {
	if h := env["HOME"]; h != "" {
		return h
	}
	return env["USERPROFILE"]
}

// Self gives the path of this program's file, which a new install has replaced with the new build.
func Self() string {
	exe, err := programs.Process{}.Exe()
	if err != nil {
		return os.Args[0]
	}
	return exe
}

// Dir is the hub's runtime folder on this machine.
func Dir(env map[string]string) string {
	return hub.Dir(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
}

// Doors are the real doors of the hub (DEC-U63). The daemon follows the file it started from (HUB1.10): on Windows
// a new install moves the running file aside (HUB1.12), so the running image's own name would show no change.
func Doors() hub.Doors {
	start := Self()
	return hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{},
		Lock: osdoor.Real{}.TryLock, Procs: &programs.Modules{}, Redial: programs.Redial,
		Program: func() string { return programs.StampOf(start) }}
}

// Serve runs the machine's hub daemon with the doors and the parts until a signal ends it or it stands idle
// (hub.IdleStop), and gives the exit code. name prefixes its error lines; again are the arguments that start the
// new build of this program when a new install replaces it.
func Serve(name string, env map[string]string, doors hub.Doors, again []string, parts ...hub.Part) int {
	done := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(done) }()
	record := env[hub.RecordEnv]
	if record == "" { // the install record of the installed SE (C01, DEC-U47); MOD1.11 takes it out of the core
		record = filepath.Join(Home(env), ".se", hub.RecordFile)
	}
	idle := hub.IdleStop
	if d, err := time.ParseDuration(env[IdleEnv]); err == nil && env[hub.DirEnv] != "" && d > 0 {
		idle = d // a test or development hub of its own folder only (HUB1.11 R1)
	}
	doors.Env = env
	err := hub.Serve(Dir(env), idle, done, doors, record, parts...)
	if errors.Is(err, hub.ErrReplaced) { // a new install: the new build takes over, with the lock now free (HUB1.10)
		if err := (programs.Process{}).Detached(Self(), again, os.Environ()); err != nil {
			fmt.Fprintln(os.Stderr, name+": the new build did not start:", err)
			return 1
		}
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, name+":", err)
		if hub.HubRuns(err) {
			return hub.ExitHubRuns
		}
		return 1
	}
	return 0
}

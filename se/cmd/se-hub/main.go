// Command se-hub is SE's core program (MOD1 D2, MOD1.9.1): the hub, the configuration, the catalog and the
// resolver. It names no module: it imports only the hub, the resolver, the catalog, the doors it needs and the
// modules' files. It runs the machine's hub daemon until a signal ends it or it stands idle. The modules' parts run
// in the module host, `se modules`, which it starts with the modules that have a part (MOD1.9.2).
package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"se/internal/errid"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/localdoor"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/module"
	"se/internal/module/world"
	"se/internal/msg"
	"se/internal/resolve"
)

// IdleEnv sets the idle time of a hub that runs in its own folder (SE_HUB_DIR), as `se hub` reads it.
const IdleEnv = "SE_HUB_IDLE"

func main() { os.Exit(run(environ())) }

// environ gives the program's environment as a map.
func environ() map[string]string {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := cutEnv(kv); ok {
			env[k] = v
		}
	}
	return env
}

func cutEnv(kv string) (string, string, bool) {
	for i := 0; i < len(kv); i++ {
		if kv[i] == '=' {
			return kv[:i], kv[i+1:], i > 0
		}
	}
	return "", "", false
}

// run serves the hub with no module part and gives the exit code.
func run(env map[string]string) int {
	runs := programs.Process{}.Stamp() // first: a new install can take the file at any time
	for _, k := range hub.ClientEnv() {
		osdoor.Real{}.Forget(k)
	}
	done := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(done) }()
	record := env[hub.RecordEnv]
	if record == "" { // the install record of the installed SE (C01, DEC-U47); MOD1.11 takes it out of the core
		record = filepath.Join(sio.Home(env), ".se", hub.RecordFile)
	}
	idle := hub.IdleStop
	if d, err := time.ParseDuration(env[IdleEnv]); err == nil && env[hub.DirEnv] != "" && d > 0 {
		idle = d
	}
	dir := statedir.Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir())
	start := self()
	door := localdoor.Hold(&localdoor.Held{Env: env, Write: files.WritePrivate, Modules: programs.WithDoor, // the module host serves it
		Runs: func(env map[string]string) bool { return env[module.NameEnv] == module.HostName }}, nil)
	doors := hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{},
		Lock: osdoor.Real{}.TryLock, Procs: door,
		Runs: runs, Program: func() string { return programs.StampOf(start) },
		Gone: func() bool { return files.Gone(start) }, Env: env,
		Modules:    hub.ModulesIn(world.ModulesDir(env), world.Modules(env), programs.Real{}.File, programs.StampOf),
		ModuleHost: append([]string{hostProgram(start), "modules"}, resolve.BuiltinTable().Parts...)}
	err := hub.Serve(dir, idle, done, doors, record)
	if hub.HandsOver(err) { // the next hub takes over (HUB1.10)
		if err := (programs.Process{}).Detached(start, nil, os.Environ()); err != nil {
			fmt.Fprintln(os.Stderr, notStarted(err))
			return 1
		}
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, resolve.RefusedLine(err))
		if hub.HubRuns(err) {
			return hub.ExitHubRuns
		}
		return 1
	}
	return 0
}

// notStarted gives the line of a hub that leaves and cannot start the next one.
func notStarted(err error) string {
	return resolve.RefusedLine(msg.Refuse(errid.HubStartFailed, "the next hub did not start: "+err.Error(),
		"a hub that leaves starts the hub of the new build", "check that the se program can run, then run se status, which starts a hub"))
}

// hostProgram gives the module host's program: the se binary beside se-hub.
func hostProgram(start string) string {
	name := "se"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	return filepath.Join(filepath.Dir(start), name)
}

// self gives the path of this program's file, which a new install has replaced with the new build.
func self() string {
	exe, err := programs.Process{}.Exe()
	if err != nil {
		return os.Args[0]
	}
	return exe
}

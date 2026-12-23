// Command se-hub is SE's core program (MOD1 D2, MOD1.9.1, MOD2): the hub, the configuration, the catalog and the resolver.
// It names no module. It runs the machine's hub until a signal ends it or it stands idle. The parts of the modules run in
// the module host, se modules, and in a program for each installed module.
package main

import (
	"os"
	"os/signal"
	"strings"
	"syscall"

	"se/internal/hub/core"
	"se/internal/io/programs"
	"se/internal/io/statedir"
)

func main() {
	self, err := programs.Process{}.Exe()
	if err != nil {
		self = os.Args[0]
	}
	build := core.Here(statedir.Start(programs.SEBeside(self)), true) // first: a new install can take the files at any time
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	os.Exit(run(build, env))
}

// run serves the hub and gives the exit code.
func run(build core.Build, env map[string]string) int {
	done, sig := make(chan struct{}), make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(done) }()
	return core.Serve(core.Program{Build: build, Dir: statedir.OfHub(env),
		Env: env, Done: done, Errs: os.Stderr})
}

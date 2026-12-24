// Command se-hub is SE's core program (MOD1 D2, MOD1.9.1, MOD2): the hub, the configuration, the catalog and the resolver.
// It names no module. It runs the machine's hub until a signal ends it or it stands idle. The parts of the modules run in
// the module host, se modules, and in a program for each installed module.
package main

import (
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"se/internal/hub/core"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/io/statedir/where"
)

func main() {
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	os.Exit(run(env))
}

// run serves the hub and gives the exit code.
func run(env map[string]string) int {
	self, err := programs.Process{}.Exe()
	if err != nil {
		self = os.Args[0]
	}
	se := programs.SEBeside(self)
	statedir.Settle(env, se)
	done, sig := make(chan struct{}), make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(done) }()
	return core.Serve(core.Program{SE: se, Hub: self, Dir: where.Run(env, runtime.GOOS, os.UserCacheDir, os.TempDir()),
		Env: env, Done: done, Errs: os.Stderr})
}

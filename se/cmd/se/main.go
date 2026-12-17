// Command se is SE's one binary: it builds the real I/O modules and calls app.Run (E10). The work is in
// internal/app.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"se/internal/app"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/git"
	"se/internal/io/harness"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/releases"
	"se/internal/io/statedir"
	"se/internal/io/watch"
	"se/internal/items"
	"se/internal/tools"
)

func main() {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	if len(os.Args) == 2 && os.Args[1] == "hub" { // the hub daemon that the first se call spawns (HUB1.1)
		os.Exit(serveHub(env))
	}
	if len(os.Args) == 3 && os.Args[1] == "module" && os.Args[2] == "items" { // the index in its own process (IT1.6)
		os.Exit(serveItems(dir, env))
	}
	var opened []*git.Real // the git modules: each keeps a git process for its reads, closed when SE stops (VC1.1)
	code := app.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, modules(dir, env, &opened, hub.NewStatic()))
	for _, g := range opened {
		_ = g.Close()
	}
	os.Exit(code)
}

// modules are the real modules of the repository that holds the folder dir, rooted at its top folder (C13: the
// marker file is in the repository root, wherever in it se runs); a relative path of the call is dir's.
// The installed SE is ~/.se (C01).
func modules(dir string, env map[string]string, opened *[]*git.Real, static *hub.Static) sio.IO {
	top := git.Top(dir)
	home := env["HOME"]
	if home == "" {
		home = env["USERPROFILE"]
	}
	install := home + "/.se"
	copyDir := seCopy()
	vc := &git.Real{Dir: top}
	*opened = append(*opened, vc)
	h := seHub(env, top, static)
	return sio.IO{
		Files: files.Real{Root: top, Rules: files.Rules{Owners: files.Default(), Temp: os.TempDir(), Install: install, Home: home},
			Clock: clock.Real{}},
		Git:      vc,
		Identity: git.RealIdentity{},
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
		At:       func(d string) sio.IO { return modules(d, env, opened, static) },
		Copy:     copyDir,
		CopyFiles: files.Real{Root: copyDir, Rules: files.Rules{Owners: files.Owners{tools.Cache: tools.Owner},
			Temp: os.TempDir()}, Clock: clock.Real{}},
		Hub: h,
	}
}

// seCopy gives the folder of the copy of SE that runs: the folder above the folder of this program (TL1.1 L3). Its
// tools/ holds the side tools, whatever the current folder is.
func seCopy() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return tools.CopyOf(exe)
}

// seHub is the machine's hub for the project at top (HUB1.2). It connects at the first port an element opens, so
// a command that uses no hub starts none; it loads the wiring built into se first. With SE_HUB_OFF=1 it starts
// and joins no hub: the bus runs on static, the one static router of the process (HUB1.3).
func seHub(env map[string]string, top string, static *hub.Static) *hub.Lazy {
	return hub.NewLazy(func() (*hub.Bus, error) {
		if hub.Off(env) { // the benchmark's run with the hub off (HUB1.3): route inside this process
			return hub.OpenSE(nil, clock.Real{}, env, top, hub.Embedded(), hub.Options{Static: static})
		}
		m, err := hub.ForSE(env, runtime.GOOS)
		if err != nil {
			return nil, err
		}
		return hub.OpenSE(m, clock.Real{}, env, top, hub.Embedded(), hub.Options{})
	})
}

// serveHub runs the machine's hub daemon until a signal ends it or it stands idle (hub.IdleStop). It is not a tool
// of the registry: se starts it, detached, on first use.
func serveHub(env map[string]string) int {
	done := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	go func() { <-sig; close(done) }()
	if err := hub.Serve(hub.Dir(env, runtime.GOOS, os.UserCacheDir), hub.IdleStop, done); err != nil {
		fmt.Fprintln(os.Stderr, "se hub:", err)
		return 1
	}
	return 0
}

// serveItems runs the index as its own module process until a signal ends it (IT1.6 X1). It joins the hub of the
// workspace as a client and answers items/get, items/query and items/put. Its saved index is a file of its own in
// the workspace's state folder (X6). It is not a tool of the registry: the hub starts it (HUB1.4).
func serveItems(dir string, env map[string]string) int {
	var opened []*git.Real
	x := modules(dir, env, &opened, hub.NewStatic())
	defer func() {
		x.Hub.Close()
		for _, g := range opened {
			_ = g.Close()
		}
	}()
	fail := func(err error) int {
		fmt.Fprintln(os.Stderr, "se module items:", err)
		return 1
	}
	top := git.Top(dir)
	folder, err := items.Folder(osdoor.Real{}, hub.Workspace(top))
	if err != nil {
		return fail(err)
	}
	store, err := statedir.Open(folder, top)
	if err != nil {
		return fail(err)
	}
	port, err := x.Hub.Port("items")
	if err != nil {
		return fail(err)
	}
	src, err := watch.Open(top)
	if err != nil {
		return fail(err)
	}
	defer func() { _ = src.Close() }()
	m, err := items.StartModule(items.ModuleOptions{Port: port, Tree: x.Files, Store: store, Root: top, Source: src,
		Clock: clock.Real{}})
	if err != nil {
		return fail(err)
	}
	defer m.Close()
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	return 0
}

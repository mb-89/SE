// Command se-hook is the hook client of AB1.2 (AB1 D2): the harness starts it once per hook event. The logic is in
// package hookclient (BM1.1 B2); this program opens the project's hub and calls hookclient.Run.
package main

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"se/internal/agent/hookclient"
	"se/internal/agent/typed"
	"se/internal/hub"
	sio "se/internal/io"
	"se/internal/io/clock"
	"se/internal/io/files"
	"se/internal/io/osdoor"
	"se/internal/io/programs"
	"se/internal/io/statedir"
	"se/internal/io/vcs"
)

func main() {
	in, _ := io.ReadAll(os.Stdin) // an unreadable input passes
	env := map[string]string{}
	for _, kv := range os.Environ() {
		if k, v, ok := strings.Cut(kv, "="); ok {
			env[k] = v
		}
	}
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	top := vcs.Top(dir)
	h := seHub(env, top)
	fs := disk(env, top)
	code, out, errs := hookclient.RunWith(in, env, h, fs, stateNotes(top), fs)
	h.Close()
	os.Stdout.WriteString(out)
	os.Stderr.WriteString(errs)
	os.Exit(code)
}

// disk is the files port of the repository at top, with the home folder and the installed SE (~/.se), as se has
// it (cmd/se). The client reads through it, and writes the status band's feed (AB5).
func disk(env map[string]string, top string) sio.Files {
	h := hookclient.Home(env)
	return files.Real{Root: top, Rules: files.Rules{Owners: files.Default(), Temp: os.TempDir(), Install: h + "/.se", Home: h},
		Clock: clock.Real{}}
}

// seHub is the hub of the project at top, as se opens it (cmd/se), with the call wait of D2. The daemon is the se
// program beside se-hook: the client starts no hub program of its own (A8). With SE_HUB_OFF=1 it routes in this
// process (HUB1.3).
func seHub(env map[string]string, top string) *hub.Lazy {
	return hub.NewLazy(func() (*hub.Bus, error) {
		o := hub.Options{Wait: hookclient.Wait}
		c, err := hub.Embedded() // the full contracts, as in every program of SE (MSG1.4)
		if err != nil {
			return nil, err
		}
		if hub.Off(env) {
			return hub.OpenSE(nil, clock.Real{}, env, top, c, o)
		}
		doors := hub.Doors{Files: files.Private, Process: programs.Process{}, Clock: clock.Real{}}
		m, err := hub.ForSE(hub.Dir(env, runtime.GOOS, os.UserCacheDir, os.TempDir()), env, doors)
		if err != nil {
			return nil, err
		}
		m.Exe = filepath.Join(filepath.Dir(m.Exe), "se") // the process door refuses to start a missing program
		if runtime.GOOS == "windows" {
			m.Exe += ".exe"
		}
		return hub.OpenSE(m, clock.Real{}, env, top, c, o)
	})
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

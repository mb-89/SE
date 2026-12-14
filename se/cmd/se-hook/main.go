// Command se-hook is the hook client of AB1.2 (AB1 D2): the harness starts it once per hook event. The logic is in
// package hookclient (BM1.1 B2); this program opens the project's hub and calls hookclient.Run.
package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"se/internal/agent/hookclient"
	"se/internal/hub"
	"se/internal/io/clock"
	"se/internal/io/git"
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
	h := seHub(env, git.Top(dir))
	code, out, errs := hookclient.Run(in, env, h)
	h.Close()
	os.Stdout.WriteString(out)
	os.Stderr.WriteString(errs)
	os.Exit(code)
}

// seHub is the hub of the project at top, as se opens it (cmd/se), with the call wait of D2. The daemon is the se
// program beside se-hook: the client starts no hub program of its own (A8). With SE_HUB_OFF=1 it routes in this
// process (HUB1.3).
func seHub(env map[string]string, top string) *hub.Lazy {
	return hub.NewLazy(func() (*hub.Bus, error) {
		o := hub.Options{Wait: hookclient.Wait}
		if hub.Off(env) {
			return hub.OpenSE(nil, clock.Real{}, env, top, hub.Embedded(), o)
		}
		m, err := hub.ForSE(env, runtime.GOOS)
		if err != nil {
			return nil, err
		}
		m.Exe = filepath.Join(filepath.Dir(m.Exe), "se")
		if runtime.GOOS == "windows" {
			m.Exe += ".exe"
		}
		if _, err := os.Stat(m.Exe); err != nil {
			return nil, errors.New("no se program beside se-hook at " + m.Exe + " to start the hub")
		}
		return hub.OpenSE(m, clock.Real{}, env, top, hub.Embedded(), o)
	})
}

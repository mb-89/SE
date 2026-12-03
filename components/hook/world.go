package hook

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"se/components/delegation"
	"se/components/delivery"
	"se/components/template"
	"se/components/wrapup"
)

// Real is the World of a hook the host runs: the process's environment and folders, the wall
// clock, detached starts, and the gate, the beat, the stop check and the session's own end in this
// process; kern is the caller's, as only the binary holds kern's command line.
func Real(kern func(root, event string, payload []byte, stop bool) (string, int)) World {
	pwd, _ := os.Getwd()
	return World{Env: os.LookupEnv, Pwd: pwd, Now: time.Now, After: time.After, Kern: kern, Start: start, Look: Look,
		Refuse: template.CommandLayer,
		Gate: func(se string, payload []byte) string {
			return template.Gate(string(payload), template.GateOptions{SE: se})
		},
		Wrapup: wrapup.HookEvent, Beat: beat, Stop: stop}
}

// stop is the stop check of one payload in this process, as `se delivery stop-check` runs it from
// SE's checkout se: the scripts it names and the host table it reads are se's, as they were the
// Python original's that ran from se.
func stop(se string, payload []byte, stderr io.Writer) (string, int) {
	if se != "" {
		os.Setenv("SE_ROOT", se)
	}
	return delivery.StopCheck(payload, stderr)
}

// beat is one beat of the claim in root through gh, as `se issues beat` runs it.
func beat(root string) string {
	said, err := delegation.Beat(context.Background(), root, delegation.NewGh(root, io.Discard), time.Now())
	if err != nil {
		return "error: " + err.Error()
	}
	return said
}

// environ is the hook's environment with the program's variables over it.
func environ(given []string) []string {
	env := os.Environ()
	for _, entry := range given {
		name, _, _ := strings.Cut(entry, "=")
		env = slicesDeleteName(env, name)
		env = append(env, entry)
	}
	return env
}

func slicesDeleteName(env []string, name string) []string {
	kept := env[:0:0]
	for _, entry := range env {
		if n, _, _ := strings.Cut(entry, "="); !(n == name || runtime.GOOS == "windows" && strings.EqualFold(n, name)) {
			kept = append(kept, entry)
		}
	}
	return kept
}

// start starts p in a session (on Windows a process group) of its own, so the end of the hook
// leaves it running.
func start(p Program) error {
	cmd := exec.Command(p.Argv[0], p.Argv[1:]...)
	cmd.Env = environ(p.Env)
	cmd.SysProcAttr = detachedAttr()
	if p.StdinFile != "" {
		in, err := os.Open(p.StdinFile)
		if err != nil {
			return err
		}
		defer in.Close()
		cmd.Stdin = in
	}
	if p.Append != "" {
		out, err := os.OpenFile(p.Append, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return err
		}
		defer out.Close()
		cmd.Stdout, cmd.Stderr = out, out
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// Look finds name on path as a shell does: the first folder holding an executable file of that
// name (on Windows with .exe too); "" where none does.
func Look(name, path string) string {
	names := []string{name}
	if runtime.GOOS == "windows" {
		names = append(names, name+".exe")
	}
	for _, dir := range filepath.SplitList(path) {
		if dir == "" {
			continue
		}
		for _, n := range names {
			if candidate := filepath.Join(dir, n); executable(candidate) {
				return candidate
			}
		}
	}
	return ""
}

// executable says whether path is a file this user may run; on Windows, which keeps no execute
// bit, as Git Bash's `test -x` judges it: a name ending in .exe, .com or .bat, or a text that
// starts with `#!`.
func executable(path string) bool {
	st, err := os.Stat(path)
	if err != nil || st.IsDir() {
		return false
	}
	if runtime.GOOS != "windows" {
		return st.Mode().Perm()&0o111 != 0
	}
	switch strings.ToLower(filepath.Ext(path)) {
	case ".exe", ".com", ".bat":
		return true
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	head := make([]byte, 2)
	_, err = io.ReadFull(f, head)
	return err == nil && string(head) == "#!"
}

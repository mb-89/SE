// Package osdoor is the OS door (C44, E10, CR-12 M1): everything that depends on the operating system. Real is the
// door of the machine SE runs on; Fake is an operating system a test names. Both share the rules of a system
// (separator, line ending, package manager) in sys.
package osdoor

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

// sys is what an operating system decides: its name, separator, line ending and package manager.
type sys string

func (s sys) sep() string {
	if s == "windows" {
		return `\`
	}
	return "/"
}

func (s sys) join(parts ...string) string {
	var keep []string
	for _, p := range parts {
		if p != "" {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, s.sep())
}

// lines splits on the line ending of the system: \r\n on Windows, \n elsewhere. A last line ending gives no empty line.
func (s sys) lines(b []byte) []string {
	t := strings.TrimSuffix(string(b), "\n")
	if t == "" {
		return []string{}
	}
	l := strings.Split(t, "\n")
	if s == "windows" {
		for i := range l {
			l[i] = strings.TrimSuffix(l[i], "\r")
		}
	}
	return l
}

// shell gives the shell of the system and its flag for a command line.
func (s sys) shell() (string, string) {
	if s == "windows" {
		return "powershell", "-Command"
	}
	return "bash", "-c"
}

// manager gives the package manager of the system and its install line for the package ("git" or "git=2.43").
func (s sys) manager(pkg string) (string, []string) {
	if s == "windows" {
		name, version, _ := strings.Cut(pkg, "=")
		args := []string{"install", "--id", sio.WingetID(name), "--exact", "--silent", "--accept-source-agreements", "--accept-package-agreements"}
		if version != "" {
			args = append(args, "--version", version)
		}
		return "winget", args
	}
	return "apt", []string{"install", "-y", pkg}
}

// remover gives the package manager of the system and its remove line for the package.
func (s sys) remover(pkg string) (string, []string) {
	if s == "windows" {
		return "winget", []string{"uninstall", "--id", sio.WingetID(pkg), "--exact", "--silent"}
	}
	return "apt", []string{"remove", "-y", pkg}
}

// removed gives the packages that apt-get -s remove names in its output, but pkg: "Remv git-lfs [3.4.1-1]".
func removed(out, pkg string) []string {
	var also []string
	for _, l := range strings.Split(out, "\n") {
		if f := strings.Fields(l); len(f) > 1 && f[0] == "Remv" && f[1] != pkg && !slices.Contains(also, f[1]) {
			also = append(also, f[1])
		}
	}
	return also
}

func noManager() error {
	return &sio.Refused{Msg: "no system package manager found (winget or apt); remedy: install apt (Linux) or winget (Windows) first"}
}

// run runs a line of the package manager through start; a failure gives its first meaningful line (C44 error 2).
func run(m string, args []string, start func(string, []string) (sio.Result, error)) error {
	r, err := start(m, args)
	if err != nil {
		return err
	}
	if r.Exit == 0 {
		return nil
	}
	return fmt.Errorf("%s", firstLine(r.Stderr+"\n"+r.Stdout, r.Exit))
}

// firstLine gives the first line of the output that says something: not empty, not apt's CLI warning.
func firstLine(out string, exit int) string {
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimSpace(l)
		if l != "" && !strings.HasPrefix(l, "WARNING: apt does not have a stable CLI") {
			return l
		}
	}
	return fmt.Sprintf("exit %d", exit)
}

// Fake is the OS door a test names (C44 use 8): an operating system (linux or windows) with its separator, line
// ending, shell and package manager, and a table of taught programs. It can be told that a package operation fails
// (and what it then prints), which packages are on the machine with their versions, that the machine has no package
// manager, and how long a package operation takes on the fake clock. It starts no process: a taught program is done
// when Start returns.
type Fake struct {
	OS        string            // "linux" or "windows"
	Version   string            // the version Name gives
	Fail      []string          // package operations that fail: "install git", "remove git"
	Installed map[string]string // packages on the machine, with their versions
	Needed    map[string]string // the program that needs a package, by the package: Users gives it
	NoManager bool              // the machine has no package manager
	Takes     map[string]int    // the seconds a package operation takes on the fake clock: "install git": 130 (C40, C43.u8)
	FailOut   map[string]string // the output a failing package operation gives: "install git": "E: ..." (C21.e2)
	// Clock takes the time of a package operation (Takes); nil: no time
	Clock  interface{ Sleep(time.Duration) }
	mu     sync.Mutex // guards the maps below and Installed: two parts of SE use the system at the same time
	taught map[string]sio.Result
	env    map[string]string
	locked map[string]bool
}

// NewFake gives the fake of the operating system name.
func NewFake(name string) *Fake {
	v := map[string]string{"linux": "Ubuntu 24.04", "windows": "11 24H2"}[name]
	return &Fake{OS: name, Version: v, Installed: map[string]string{}, Takes: map[string]int{}, FailOut: map[string]string{},
		taught: map[string]sio.Result{}, env: map[string]string{}, locked: map[string]bool{}}
}

// Teach makes the fake answer a program run: line is the program and its arguments, joined with spaces. A run
// answers from the longest taught line that is the run's line or its first words.
func (f *Fake) Teach(line string, r sio.Result) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.taught[line] = r
}

// SetEnv sets a variable of the fake's process environment.
func (f *Fake) SetEnv(key, value string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.env[key] = value
}

func (f *Fake) Name() (string, string, error) { return f.OS, f.Version, nil }

func (f *Fake) Join(parts ...string) (string, error) { return sys(f.OS).join(parts...), nil }

// Abs takes a relative path from the fake's working folder: /work on Linux, C:\work on Windows.
func (f *Fake) Abs(p string) (string, error) {
	if strings.HasPrefix(p, "/") || (len(p) > 2 && p[1] == ':') {
		return p, nil
	}
	root := map[string]string{"windows": `C:\work`}[f.OS]
	if root == "" {
		root = "/work"
	}
	return sys(f.OS).join(root, p), nil
}

func (f *Fake) Start(program string, args []string, _ map[string]string, _ string) (sio.Result, error) {
	line := strings.TrimSpace(program + " " + strings.Join(args, " "))
	f.mu.Lock()
	defer f.mu.Unlock()
	var keys []string
	for k := range f.taught {
		if line == k || strings.HasPrefix(line, k+" ") {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
		// The fake's machine has uv, npm, Git and curl, which bring obs (DEC-U92): a test that wants them to fail teaches it.
		if program == "uv" || program == "npm" || program == "curl" || program == "git" && len(args) > 0 && slices.Contains([]string{"init", "-C"}, args[0]) {
			return sio.Result{}, nil
		}
		// The fake's own shell answers echo.
		if sh, flag := sys(f.OS).shell(); program == sh && len(args) == 2 && args[0] == flag && strings.HasPrefix(args[1], "echo ") {
			end := map[string]string{"windows": "\r\n"}[f.OS]
			if end == "" {
				end = "\n"
			}
			return sio.Result{Stdout: strings.TrimPrefix(args[1], "echo ") + end}, nil
		}
		return sio.Result{}, fmt.Errorf("not taught: %s", line)
	}
	sort.Slice(keys, func(i, j int) bool { return len(keys[i]) > len(keys[j]) })
	return f.taught[keys[0]], nil
}

func (f *Fake) Env(key string) (string, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	v, ok := f.env[key]
	return v, ok, nil
}

// Lock takes the lock of the path; a second lock before unlock is an error (the fake does not wait).
func (f *Fake) Lock(path string) (func(), error) {
	unlock, held, _ := f.TryLock(path)
	if held {
		return nil, fmt.Errorf("%s is locked", path)
	}
	return unlock, nil
}

// TryLock takes the lock of the path at once; held when it is taken and not unlocked.
func (f *Fake) TryLock(path string) (func(), bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.locked[path] {
		return nil, true, nil
	}
	f.locked[path] = true
	return func() {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.locked, path)
	}, false, nil
}

// Mode sets the mode of a file on disk; a path that is not on disk is a file of the files fake: nothing to set.
func (f *Fake) Mode(path string, mode uint32) error {
	if err := chmod(path, mode); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (f *Fake) Lines(b []byte) ([]string, error) { return sys(f.OS).lines(b), nil }

// Install starts the package manager of the system as a taught program; untaught, it installs; "git=2.43" names
// the version. A package told to fail gives its output (FailOut, or the manager's "unable to locate" line).
func (f *Fake) Install(pkg string) error {
	name, version, _ := strings.Cut(pkg, "=")
	m, args := sys(f.OS).manager(pkg)
	if err := f.op("install", name, m, args); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case version != "":
		f.Installed[name] = version
	case f.Installed[name] == "":
		f.Installed[name] = "1.0"
	}
	return nil
}

// Remove starts the remove line of the package manager as a taught program.
func (f *Fake) Remove(pkg string) error {
	m, args := sys(f.OS).remover(pkg)
	if err := f.op("remove", pkg, m, args); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.Installed, pkg)
	return nil
}

// Users: see sio.OS.
func (f *Fake) Users(pkg string) ([]string, error) {
	if u := f.Needed[pkg]; u != "" {
		return []string{u}, nil
	}
	return nil, nil
}

// Packages gives the packages on the machine.
func (f *Fake) Packages() (map[string]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return maps.Clone(f.Installed), nil
}

// op runs one package operation ("install git"): refused with no package manager, failed as told, after the fake
// time it takes.
func (f *Fake) op(verb, name, m string, args []string) error {
	if f.NoManager {
		return noManager()
	}
	op := verb + " " + name
	if f.Clock != nil && f.Takes[op] > 0 {
		f.Clock.Sleep(time.Duration(f.Takes[op]) * time.Second)
	}
	return run(m, args, func(m string, args []string) (sio.Result, error) {
		if out, ok := f.FailOut[op]; ok || slices.Contains(f.Fail, op) {
			if !ok && verb == "install" {
				out = "E: Unable to locate package " + name
			}
			return sio.Result{Exit: 100, Stderr: out}, nil
		}
		r, err := f.Start(m, args, nil, "")
		if err != nil && strings.HasPrefix(err.Error(), "not taught: ") {
			return sio.Result{}, nil // untaught, the package manager does its work
		}
		return r, err
	})
}

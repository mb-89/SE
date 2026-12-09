// Package osdoor is the OS door (C44, E10, CR-12 M1): everything that depends on the operating system. Real is the
// door of the machine SE runs on; Fake is an operating system a test names. Both share the rules of a system
// (separator, line ending, package manager) in sys.
package osdoor

import (
	"fmt"
	"sort"
	"strings"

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

// manager gives the package manager of the system and its install line for the package.
func (s sys) manager(pkg string) (string, []string) {
	if s == "windows" {
		return "winget", []string{"install", "--id", pkg, "--exact", "--silent", "--accept-source-agreements", "--accept-package-agreements"}
	}
	return "apt", []string{"install", "-y", pkg}
}

func noManager() error {
	return &sio.Refused{Msg: "no system package manager found (winget or apt); remedy: install apt (Linux) or winget (Windows) first"}
}

// install runs the install line of the package manager through start; a failure gives its first meaningful line.
func (s sys) install(pkg string, start func(string, []string) (sio.Result, error)) error {
	m, args := s.manager(pkg)
	r, err := start(m, args)
	if err != nil {
		return err
	}
	if r.Exit == 0 {
		return nil
	}
	return fmt.Errorf("%s install %s failed: %s", m, pkg, firstLine(r.Stderr+"\n"+r.Stdout, r.Exit))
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
	Fail      []string          // package operations that fail: "install vale", "remove vale"
	Installed map[string]string // packages on the machine, with their versions
	NoManager bool              // the machine has no package manager
	Takes     map[string]int    // the seconds a package operation takes on the fake clock: "install vale": 130 (C40, C43.u8)
	FailOut   map[string]string // the output a failing package operation gives: "install vale": "E: ..." (C21.e3)
	taught    map[string]sio.Result
	env       map[string]string
	locked    map[string]bool
}

// NewFake gives the fake of the operating system name.
func NewFake(name string) *Fake {
	v := map[string]string{"linux": "Ubuntu 24.04", "windows": "11 24H2"}[name]
	return &Fake{OS: name, Version: v, Installed: map[string]string{}, Takes: map[string]int{}, FailOut: map[string]string{},
		taught: map[string]sio.Result{}, env: map[string]string{}, locked: map[string]bool{}}
}

// Teach makes the fake answer a program run: line is the program and its arguments, joined with spaces. A run
// answers from the longest taught line that is the run's line or its first words.
func (f *Fake) Teach(line string, r sio.Result) { f.taught[line] = r }

// SetEnv sets a variable of the fake's process environment.
func (f *Fake) SetEnv(key, value string) { f.env[key] = value }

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
	var keys []string
	for k := range f.taught {
		if line == k || strings.HasPrefix(line, k+" ") {
			keys = append(keys, k)
		}
	}
	if len(keys) == 0 {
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
	v, ok := f.env[key]
	return v, ok, nil
}

// Lock takes the lock of the path; a second lock before unlock is an error (the fake does not wait).
func (f *Fake) Lock(path string) (func(), error) {
	if f.locked[path] {
		return nil, fmt.Errorf("%s is locked", path)
	}
	f.locked[path] = true
	return func() { delete(f.locked, path) }, nil
}

// Mode sets the mode of the file on disk: the files a test hands the fake are real temporary files.
func (f *Fake) Mode(path string, mode uint32) error { return chmod(path, mode) }

func (f *Fake) Lines(b []byte) ([]string, error) { return sys(f.OS).lines(b), nil }

// Install starts the package manager of the system as a taught program; untaught, it installs. A package told to
// fail gives its output (FailOut, or the manager's "unable to locate" line).
func (f *Fake) Install(pkg string) error {
	if f.NoManager {
		return noManager()
	}
	op := "install " + pkg
	err := sys(f.OS).install(pkg, func(m string, args []string) (sio.Result, error) {
		for _, x := range f.Fail {
			if x == op {
				out, ok := f.FailOut[op]
				if !ok {
					out = "E: Unable to locate package " + pkg
				}
				return sio.Result{Exit: 100, Stderr: out}, nil
			}
		}
		r, err := f.Start(m, args, nil, "")
		if err != nil && strings.HasPrefix(err.Error(), "not taught: ") {
			return sio.Result{}, nil
		}
		return r, err
	})
	if err == nil && f.Installed[pkg] == "" {
		f.Installed[pkg] = "1.0"
	}
	return err
}

// Package osdoor is the OS door (C44, E10, CR-12): the stand-in before the build. Every operation of the real door
// and of its fake answers "not implemented" (7.4); chapter 8 builds them.
package osdoor

import (
	"fmt"
	"slices"
	"strings"
	"time"

	sio "se/internal/io"
)

// Real is the OS door of the machine SE runs on.
type Real struct{}

// Fake is the OS door a test names (C44 use 8): an operating system (linux or windows) with its separator, line
// ending, shell and package manager, and a table of taught programs. It can be told that a package operation fails
// (and what it then prints), which packages are on the machine with their versions, that the machine has no package
// manager, and how long a package operation takes on the fake clock.
type Fake struct {
	OS        string            // "linux" or "windows"
	Fail      []string          // package operations that fail: "install vale", "remove vale"
	Installed map[string]string // packages on the machine already, with their versions
	NoManager bool              // the machine has no package manager
	Takes     map[string]int    // the seconds a package operation takes on the fake clock: "install vale": 130 (C40, C43.u8)
	FailOut   map[string]string // the output a failing package operation gives: "install vale": "E: ..." (C21.e3)
	// Clock takes the time of a package operation (Takes); nil: no time
	Clock  interface{ Sleep(time.Duration) }
	taught map[string]sio.Result
}

// NewFake gives the fake of the operating system name.
func NewFake(name string) *Fake {
	return &Fake{OS: name, Installed: map[string]string{}, Takes: map[string]int{}, FailOut: map[string]string{},
		taught: map[string]sio.Result{}}
}

func stub(op string) error { return fmt.Errorf("os.%s: %w", op, sio.ErrNotImplemented) }

func (Real) Name() (string, string, error)    { return "", "", stub("name") }
func (Real) Join(...string) (string, error)   { return "", stub("join") }
func (Real) Abs(string) (string, error)       { return "", stub("abs") }
func (Real) Env(string) (string, bool, error) { return "", false, stub("env") }
func (Real) Lock(string) (func(), error)      { return nil, stub("lock") }
func (Real) Mode(string, uint32) error        { return stub("mode") }
func (Real) Lines([]byte) ([]string, error)   { return nil, stub("lines") }
func (Real) Install(string) error             { return stub("packages.install") }
func (Real) Remove(string) error              { return stub("packages.remove") }
func (Real) Packages() (map[string]string, error) {
	return nil, stub("packages.list")
}
func (Real) Start(string, []string, map[string]string, string) (sio.Result, error) {
	return sio.Result{}, stub("start")
}

// Name gives the operating system the test named, with a version.
func (f *Fake) Name() (string, string, error) {
	return f.OS, map[string]string{"linux": "Ubuntu 24.04", "windows": "11 24H2"}[f.OS], nil
}
func (*Fake) Join(...string) (string, error)   { return "", stub("join") }
func (*Fake) Abs(string) (string, error)       { return "", stub("abs") }
func (*Fake) Env(string) (string, bool, error) { return "", false, stub("env") }
func (*Fake) Lock(string) (func(), error)      { return nil, stub("lock") }
func (*Fake) Mode(string, uint32) error        { return stub("mode") }
func (*Fake) Lines([]byte) ([]string, error)   { return nil, stub("lines") }

// Start answers a taught program run: the line taught, else the longest taught line it starts with.
func (f *Fake) Start(program string, args []string, _ map[string]string, _ string) (sio.Result, error) {
	line := strings.Join(append([]string{program}, args...), " ")
	best, ok := "", false
	for l := range f.taught {
		if (line == l || strings.HasPrefix(line, l+" ")) && len(l) >= len(best) {
			best, ok = l, true
		}
	}
	if !ok {
		return sio.Result{}, fmt.Errorf("not taught: %s", line)
	}
	return f.taught[best], nil
}

// Teach makes the fake answer a program run (C44 use 8: a table of taught programs).
func (f *Fake) Teach(line string, r sio.Result) { f.taught[line] = r }

// manager is the package manager of the system.
func (f *Fake) manager() string {
	return map[string]string{"windows": "winget"}[f.OS] + map[string]string{"linux": "apt"}[f.OS]
}

// Install installs pkg ("vale" or "vale=3.10") through the package manager of the system.
func (f *Fake) Install(pkg string) error {
	name, version, _ := strings.Cut(pkg, "=")
	if version == "" {
		version = "1.0"
	}
	if err := f.op("install", name); err != nil {
		return err
	}
	f.Installed[name] = version
	return nil
}

// Remove removes pkg through the package manager of the system.
func (f *Fake) Remove(pkg string) error {
	if err := f.op("remove", pkg); err != nil {
		return err
	}
	delete(f.Installed, pkg)
	return nil
}

// Packages gives the packages on the machine.
func (f *Fake) Packages() (map[string]string, error) {
	out := map[string]string{}
	for k, v := range f.Installed {
		out[k] = v
	}
	return out, nil
}

// op runs one package operation: refused with no package manager, failed as told, else the manager's line.
func (f *Fake) op(verb, name string) error {
	if f.NoManager {
		return &sio.Refused{Msg: sio.NoManager + "; remedy: install apt (Linux) or winget (Windows) first"}
	}
	key := verb + " " + name
	if f.Clock != nil && f.Takes[key] > 0 {
		f.Clock.Sleep(time.Duration(f.Takes[key]) * time.Second)
	}
	if out, ok := f.FailOut[key]; ok || slices.Contains(f.Fail, key) {
		if !ok {
			out = "E: " + key + " failed"
		}
		return fmt.Errorf("%s", firstLine(out))
	}
	r, err := f.Start(f.manager(), []string{verb, name}, nil, "")
	if err == nil && r.Exit != 0 {
		err = fmt.Errorf("%s", firstLine(r.Stderr+"\n"+r.Stdout))
	}
	return err
}

// firstLine gives the first line of s that is not blank (C43).
func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) != "" {
			return strings.TrimSpace(l)
		}
	}
	return ""
}

// SetEnv sets a variable of the fake's process environment.
func (*Fake) SetEnv(key, value string) {}

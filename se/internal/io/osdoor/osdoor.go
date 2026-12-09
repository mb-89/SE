// Package osdoor is the OS door (C44, E10, CR-12): the stand-in before the build. Every operation of the real door
// and of its fake answers "not implemented" (7.4); chapter 8 builds them.
package osdoor

import (
	"fmt"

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
}

// NewFake gives the fake of the operating system name.
func NewFake(name string) *Fake {
	return &Fake{OS: name, Installed: map[string]string{}, Takes: map[string]int{}, FailOut: map[string]string{}}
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
func (Real) Start(string, []string, map[string]string, string) (sio.Result, error) {
	return sio.Result{}, stub("start")
}

func (*Fake) Name() (string, string, error)    { return "", "", stub("name") }
func (*Fake) Join(...string) (string, error)   { return "", stub("join") }
func (*Fake) Abs(string) (string, error)       { return "", stub("abs") }
func (*Fake) Env(string) (string, bool, error) { return "", false, stub("env") }
func (*Fake) Lock(string) (func(), error)      { return nil, stub("lock") }
func (*Fake) Mode(string, uint32) error        { return stub("mode") }
func (*Fake) Lines([]byte) ([]string, error)   { return nil, stub("lines") }
func (*Fake) Install(string) error             { return stub("packages.install") }
func (*Fake) Start(string, []string, map[string]string, string) (sio.Result, error) {
	return sio.Result{}, stub("start")
}

// Teach makes the fake answer a program run (C44 use 8: a table of taught programs).
func (*Fake) Teach(line string, r sio.Result) {}

// SetEnv sets a variable of the fake's process environment.
func (*Fake) SetEnv(key, value string) {}

var (
	_ sio.OS = Real{}
	_ sio.OS = (*Fake)(nil)
)

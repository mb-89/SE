// Package programs is the programs I/O module (C38). Real runs a program with os/exec; Fake answers from a table of
// taught commands and fails on a command nobody taught. Both refuse a program that is not on the list.
package programs

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"

	sio "se/internal/io"
)

// List gives the programs SE may run (C38): one adapter each. A new program is a new adapter here.
// claude and copilot are the harness programs (E5 delegation, E9 retro).
func List() []string {
	return []string{"apm", "winget", "apt", "vale", "contextgit", "pytest", "go", "jest", "lefthook", "git-cliff", "claude", "copilot"}
}

func onList(list []string, name string) error {
	for _, p := range list {
		if p == name {
			return nil
		}
	}
	return &sio.Refused{Msg: name + " is not on the program list of SE; a new program needs a new adapter in SE"}
}

func missing(name string) error {
	return fmt.Errorf("%s is not installed; run se install --repair", name)
}

// Real runs programs on this machine. Env, if set, is the whole environment of the program.
type Real struct {
	List []string // nil: the default List
	Dir  string
	Env  []string
}

func (r Real) Run(name string, args []string, stdin string) (sio.Result, error) {
	list := r.List
	if list == nil {
		list = List()
	}
	if err := onList(list, name); err != nil {
		return sio.Result{}, err
	}
	p, err := exec.LookPath(name)
	if err != nil {
		return sio.Result{}, missing(name)
	}
	c := exec.Command(p, args...)
	c.Dir, c.Stdin = r.Dir, strings.NewReader(stdin)
	if r.Env != nil {
		c.Env = r.Env
	}
	var o, e bytes.Buffer
	c.Stdout, c.Stderr = &o, &e
	err = c.Run()
	res := sio.Result{Stdout: o.String(), Stderr: e.String()}
	var x *exec.ExitError
	if errors.As(err, &x) {
		res.Exit = x.ExitCode()
		return res, nil
	}
	return res, err
}

// Program is a taught program that answers any arguments.
type Program func(args []string, stdin string) sio.Result

// Fake answers from what the test taught it. It behaves like Real for the list and for a missing program.
type Fake struct {
	List     []string // nil: the default List
	lines    map[string]sio.Result
	programs map[string]Program
	missing  map[string]bool
}

func NewFake() *Fake {
	return &Fake{lines: map[string]sio.Result{}, programs: map[string]Program{}, missing: map[string]bool{}}
}

// Line is the command line as the fake keys it: the name and the arguments, joined by spaces.
func Line(name string, args []string) string {
	return strings.TrimSpace(name + " " + strings.Join(args, " "))
}

// Teach gives the answer to one command line ("go version").
func (f *Fake) Teach(line string, r sio.Result) { f.lines[line] = r }

// TeachProgram gives a program that answers every command line of that name.
func (f *Fake) TeachProgram(name string, p Program) { f.programs[name] = p }

// Missing marks a program as not installed.
func (f *Fake) Missing(name string) { f.missing[name] = true }

// Taught lists the taught command lines and programs, for a test's message.
func (f *Fake) Taught() []string {
	var out []string
	for l := range f.lines {
		out = append(out, l)
	}
	for p := range f.programs {
		out = append(out, p+" *")
	}
	sort.Strings(out)
	return out
}

func (f *Fake) Run(name string, args []string, stdin string) (sio.Result, error) {
	list := f.List
	if list == nil {
		list = List()
	}
	if err := onList(list, name); err != nil {
		return sio.Result{}, err
	}
	if f.missing[name] {
		return sio.Result{}, missing(name)
	}
	line := Line(name, args)
	if r, ok := f.lines[line]; ok {
		return r, nil
	}
	if p, ok := f.programs[name]; ok {
		return p(args, stdin), nil
	}
	return sio.Result{}, notTaught(line)
}

// notTaught is the answer to a command nobody taught: the fake world does not have it, so it is "not implemented"
// there (sio.ErrNotImplemented); a case that needs the real program runs in real mode.
type notTaught string

func (n notTaught) Error() string { return "not taught: " + string(n) }
func (n notTaught) Unwrap() error { return sio.ErrNotImplemented }

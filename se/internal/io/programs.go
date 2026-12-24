package io

import (
	stdio "io"
	"time"
)

// Result of a program run (C38).
type Result struct {
	Exit           int
	Stdout, Stderr string
}

// Proc is a started module program of the hub (HUB1.4 S17).
type Proc interface {
	Kill()
}

// Procs is the port that starts the module programs of the hub (S17): os/exec in the door, goroutines in the fake.
type Procs interface {
	// Start runs program with the variables env. exited is called once, when the process ends, with its exit
	// code and the last lines it wrote to its error stream.
	Start(program string, args []string, env map[string]string, exited func(code int, text string)) (Proc, error)
}

// Process is this program as a process (C38, DEC-U63): its path and id, and the start of a program that outlives
// it. The hub starts its daemon through it.
type Process interface {
	// Exe gives the path of this program.
	Exe() (string, error)
	// Pid gives the id of this process.
	Pid() int
	// Detached starts the program exe with args and env as its whole environment, with no standard streams, in a
	// session of its own (on Windows through a starter that ends at once), so the end of its caller leaves it
	// standing. It does not wait. A missing exe is an error.
	Detached(exe string, args, env []string) error
}

// Lines is a program that stays and answers one line for each line that it gets (TF2). It starts at the first ask, and
// again at the next one after it ended.
type Lines interface {
	// Ask gives the line that the program answers. A program that ended gives an error with its exit code and its last words,
	// one that takes longer than limit is ended and gives a *Late.
	Ask(line []byte, limit time.Duration) ([]byte, error)
	// End ends the program after the answer that it works on, Kill at once.
	End()
	Kill()
}

// Late is the error of a program that did not answer in time.
type Late struct{ Limit time.Duration }

func (l *Late) Error() string { return "no answer within " + l.Limit.String() }

// Programs (C38): one adapter per program behind it.
type Programs interface {
	Run(name string, args []string, stdin string) (Result, error)
	// Sealed runs a program as Run does, cut off from git and the network: no git on its PATH, every proxy
	// variable leads nowhere, no cgo (C9: the tests outside the I/O modules' suites run so).
	Sealed(name string, args []string, stdin string) (Result, error)
	// Interactive runs a program with the terminal handed over: stdin, stdout and stderr go straight through, and
	// it answers the program's exit code (an agent session, C21; CR-13 #845). A failing program is an exit code, not
	// an error; a missing program and a program not on the list are errors, as for Run.
	Interactive(name string, args []string, stdin stdio.Reader, stdout, stderr stdio.Writer) (exit int, err error)
	// Tool runs a side tool that se tool built (TL1.1 L7) with the terminal handed over, as Interactive does. path
	// is the built program's absolute path; it must be inside the door's tool cache, else the call is refused.
	Tool(path string, args []string, stdin stdio.Reader, stdout, stderr stdio.Writer) (exit int, err error)
	// Script runs a tool file of the project (TF2), a script at a path of the project, with Node in the caller's folder and
	// terminal, as Interactive does.
	Script(file string, args []string, stdin stdio.Reader, stdout, stderr stdio.Writer) (exit int, err error)
	// Detach starts SE itself (this program) with the arguments in the background and does not wait for it (F30).
	Detach(args []string) error
	// Terminal says whether stdin is a terminal: false headless (a pipe, a file, a benchmark), where no person can
	// answer and no interactive program can run.
	Terminal(stdin stdio.Reader) bool
	// OnPath says whether the program name is found on the PATH that env gives (its PATH variable), as a shell
	// finds it. Any program: this runs nothing.
	OnPath(name string, env map[string]string) bool
	// Where gives the absolute path of the program name on the PATH of this process, as a start finds it; false when it is
	// not there. This runs nothing.
	Where(name string) (path string, ok bool)
	// File gives the file name of the program name on this system: name.exe on Windows, else name (CI1.2). Each
	// place that names an installed program gets its file name here.
	File(name string) string
}

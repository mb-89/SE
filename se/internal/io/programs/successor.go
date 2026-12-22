package programs

import (
	"io"
	"os"
	"os/exec"
	"slices"
	"time"
)

// successorEnv marks a program that takes the place of another one: "door" with a handle on its socket, else "none".
const successorEnv = "SE_SUCCESSOR"

// leaveWait ends the wait for a successor that does not read what it is left.
const leaveWait = 5 * time.Second

// Successor starts exe detached, as Detached does, to take the place of this program: exe gets left on its standard
// input, and a handle on the socket door (nil: none). It gives back once exe has read left. On Windows, whose
// starter passes no handle, exe starts with neither.
func (p Process) Successor(exe string, args, env []string, left []byte, door *os.File) error {
	if !passesHandles {
		return p.Detached(exe, args, env)
	}
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer w.Close()
	cmd := detached(exec.Command(exe, args...))
	mark := "none"
	if door != nil {
		cmd.ExtraFiles, mark = []*os.File{door}, "door"
	}
	cmd.Env = append(slices.Clone(env), successorEnv+"="+mark)
	cmd.Stdin, cmd.Dir = r, os.TempDir() // as Detached
	err = cmd.Start()
	_ = r.Close()
	if err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	_ = w.SetWriteDeadline(time.Now().Add(leaveWait))
	_, err = w.Write(left)
	return err
}

// PassesHandles says whether a successor gets a handle on this program's socket: not on Windows.
func (Process) PassesHandles() bool { return passesHandles }

// Forget takes the variable name out of this program's environment: its children do not see it.
func (Process) Forget(name string) { _ = os.Unsetenv(name) }

// Left gives what the program left whose place this one takes: its input and its socket. ok is false for a program
// that takes nobody's place. It takes the mark out of the environment and closes the socket to its children.
func (Process) Left() (left []byte, door *os.File, ok bool) {
	mark := os.Getenv(successorEnv)
	if mark == "" {
		return nil, nil, false
	}
	_ = os.Unsetenv(successorEnv)
	if mark == "door" {
		door = inherited()
	}
	left, _ = io.ReadAll(os.Stdin) // a part of it does not decode, and then counts as nothing
	return left, door, true
}

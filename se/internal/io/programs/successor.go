package programs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"
)

// successorEnv marks a program that takes the place of another one. It names the handles that the program gets beside its
// input, in their order: "door" is its socket, and "word" takes one byte, which says that the program knows the handover.
const successorEnv = "SE_SUCCESSOR"

// takeWait is how long a successor may take to say that it knows the handover, and then to read what it gets, and how
// long an older build may take to end. A new build says it as its first act.
const takeWait = 3 * time.Second

// ErrStopped is Successor's error when a person ended this program before another one took its place.
var ErrStopped = errors.New("a person ended the program: nothing takes its place")

// Successor starts exe to take the place of this program, and exe lives on after it: exe gets left on its standard
// input, and a handle on the socket door (nil: none), which it closes here. When exe does not start, or ends before its
// first act, door stays open for another try. It gives back once exe has read left. A build that does not know the
// handover would hold the socket and answer nobody: it is ended and started with neither. Once stop closes, a person has
// ended this program, and no program takes its place: a start that is on its way ends too, and the error is ErrStopped.
func (p Process) Successor(exe string, args, env []string, left []byte, door *os.File, stop <-chan struct{}) error {
	stopped := func() bool {
		select {
		case <-stop:
			return true
		default:
			return false
		}
	}
	if stopped() {
		return ErrStopped
	}
	in, out, err := os.Pipe()
	if err != nil {
		return err
	}
	defer out.Close()
	word, says, err := os.Pipe()
	if err != nil {
		return err
	}
	defer word.Close()
	cmd := exec.Command(exe, args...)
	cmd.Env = append(slices.Clone(env), successorEnv+"="+handOver(cmd, door, says))
	cmd.Stdin, cmd.Dir = in, os.TempDir() // as Detached
	err = cmd.Start()
	_, _ = in.Close(), says.Close()
	if err != nil {
		return err
	}
	ended, said := make(chan struct{}), make(chan error, 1)
	go func() { defer close(ended); _ = cmd.Wait() }()
	finish := func() {
		if cmd.Process.Signal(syscall.SIGTERM) == nil { // it frees the lock and ends its own programs
			select {
			case <-ended:
			case <-time.After(takeWait):
			}
		}
		_ = cmd.Process.Kill()
		<-ended
	}
	go func() { _, err := word.Read(make([]byte, 1)); said <- err }() // a pipe of Windows takes no deadline
	select {
	case err = <-said:
		if err != nil { // its end of the pipe is closed, so it has ended
			return fmt.Errorf("%s ended at once", exe)
		}
	case <-time.After(takeWait):
		finish()
		if stopped() {
			return ErrStopped
		}
		if door != nil {
			_ = door.Close() // before the next start: it takes the port anew
		}
		return p.Detached(exe, args, env)
	}
	stuck := time.AfterFunc(takeWait, func() { _ = cmd.Process.Kill() }) // which ends the write
	defer stuck.Stop()
	_, err = out.Write(left)
	if stopped() {
		finish()
		return ErrStopped
	}
	if err == nil && door != nil {
		_ = door.Close()
	}
	return err
}

// PassesHandles says whether a successor gets a handle on this program's socket: not on Windows.
func (Process) PassesHandles() bool { return passesHandles }

// Left gives what the program left whose place this one takes: its input and its socket. ok is false for a program
// that takes nobody's place. It takes the mark out of the environment and closes the socket to its children.
func (Process) Left() (left []byte, door *os.File, ok bool) {
	mark := os.Getenv(successorEnv)
	if mark == "" {
		return nil, nil, false
	}
	_ = os.Unsetenv(successorEnv)
	for i, name := range strings.Split(mark, ",") {
		switch name {
		case "door":
			door = inherited(3 + i)
		case "word":
			says := inherited(3 + i)
			_, _ = says.Write([]byte{1})
			_ = says.Close()
		}
	}
	left, _ = io.ReadAll(os.Stdin) // a part of it does not decode, and then counts as nothing
	return left, door, true
}

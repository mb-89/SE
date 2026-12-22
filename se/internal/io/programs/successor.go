package programs

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// successorEnv marks a program that takes the place of another one. It gives the numbers of its handles beyond the
// standard streams, as "word=3,door=4": "word" takes one byte, which says that the program knows the handover, and "door"
// is its socket.
const successorEnv = "SE_SUCCESSOR"

// takeWait is how long a successor may take to say that it knows the handover, and an older build to end. A new build
// says it as its first act.
const takeWait = 3 * time.Second

// Successor starts exe detached, as Detached does, to take the place of this program: exe gets left on its standard
// input, and a handle on the socket door (nil: none), which it closes here. When exe does not start, or ends before its
// first act, door stays open for another try. It gives back once exe has read left. A build that does not know the
// handover would hold the socket and answer nobody: it is ended and started with neither.
func (p Process) Successor(exe string, args, env []string, left []byte, door *os.File) error {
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
	mark := fmt.Sprint("word=", passOn(cmd, says))
	if door != nil {
		mark += fmt.Sprint(",door=", passOn(cmd, door))
	}
	cmd.Env = append(slices.Clone(env), successorEnv+"="+mark)
	cmd.Stdin, cmd.Dir = in, os.TempDir() // as Detached
	err = cmd.Start()
	_, _ = in.Close(), says.Close()
	if err != nil {
		return err
	}
	ended := make(chan struct{})
	go func() { defer close(ended); _ = cmd.Wait() }()
	err = inTime(func() error { _, err := word.Read(make([]byte, 1)); return err })
	if errors.Is(err, io.EOF) { // its end of the pipe is closed, so it has ended
		return fmt.Errorf("%s ended at once", exe)
	}
	if err != nil {
		if cmd.Process.Signal(syscall.SIGTERM) != nil { // it frees the lock and ends its own programs
			_ = cmd.Process.Kill() // Windows has no such signal
		}
		select {
		case <-ended:
		case <-time.After(takeWait):
			_ = cmd.Process.Kill()
			<-ended
		}
		if door != nil {
			_ = door.Close() // before the next start: it takes the port anew
		}
		return p.Detached(exe, args, env)
	}
	err = inTime(func() error { _, err := out.Write(left); return err })
	if err == nil && door != nil {
		_ = door.Close()
	}
	return err
}

// inTime does do, for at most takeWait: a pipe of Windows has no deadline of its own.
func inTime(do func() error) error {
	done := make(chan error, 1)
	go func() { done <- do() }()
	select {
	case err := <-done:
		return err
	case <-time.After(takeWait):
		return os.ErrDeadlineExceeded
	}
}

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
	for _, one := range strings.Split(mark, ",") {
		name, at, _ := strings.Cut(one, "=")
		n, _ := strconv.Atoi(at)
		switch name {
		case "door":
			door = inherited(n)
		case "word":
			says := inherited(n)
			_, _ = says.Write([]byte{1})
			_ = says.Close()
		}
	}
	left, _ = io.ReadAll(os.Stdin) // a part of it does not decode, and then counts as nothing
	return left, door, true
}

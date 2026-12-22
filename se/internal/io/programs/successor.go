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

// successorEnv marks a program that takes the place of another one. It names the handles beyond the standard streams,
// in their order: "door" is its socket, and "word" takes one byte, which says that the program knows the handover.
const successorEnv = "SE_SUCCESSOR"

// takeWait is how long a successor may take to say that it knows the handover, and an older build to end. A new build
// says it as its first act.
const takeWait = 3 * time.Second

// Successor starts exe detached, as Detached does, to take the place of this program: exe gets left on its standard
// input, and a handle on the socket door (nil: none), which it closes here. When exe does not start, or ends before its
// first act, door stays open for another try. It gives back once exe has read left. A build that does not know the
// handover would hold the socket and answer nobody: it is ended and started with neither. On Windows, whose starter
// passes no handle, exe starts with neither.
func (p Process) Successor(exe string, args, env []string, left []byte, door *os.File) error {
	if !passesHandles {
		return p.Detached(exe, args, env)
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
	cmd := detached(exec.Command(exe, args...))
	mark := "word"
	if door != nil {
		cmd.ExtraFiles, mark = []*os.File{door}, "door,word"
	}
	cmd.ExtraFiles = append(cmd.ExtraFiles, says)
	cmd.Env = append(slices.Clone(env), successorEnv+"="+mark)
	cmd.Stdin, cmd.Dir = in, os.TempDir() // as Detached
	err = cmd.Start()
	_, _ = in.Close(), says.Close()
	if err != nil {
		return err
	}
	ended := make(chan struct{})
	go func() { defer close(ended); _ = cmd.Wait() }()
	_ = word.SetReadDeadline(time.Now().Add(takeWait))
	_, err = word.Read(make([]byte, 1))
	if errors.Is(err, io.EOF) { // its end of the pipe is closed, so it has ended
		return fmt.Errorf("%s ended at once", exe)
	}
	if err != nil {
		_ = cmd.Process.Signal(syscall.SIGTERM) // it frees the lock and ends its own programs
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
	_ = out.SetWriteDeadline(time.Now().Add(takeWait))
	if _, err = out.Write(left); err == nil && door != nil {
		_ = door.Close()
	}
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

package programs

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"time"
)

// TakeEnv tells a resident that it takes over from the one that started it: the value is the handle of the listening
// socket that it inherited. The state comes on its standard input, and it answers on its standard output.
const TakeEnv = "SE_HUB_TAKE"

// The lines of the successor.
const (
	warmLine    = "warm"
	servingLine = "serving"
)

// warmWait is how long the successor may take to get warm, and then to serve.
const warmWait = 15 * time.Second

// Next is the program that takes over: started, warm, and waiting for the state.
type Next struct {
	run   *exec.Cmd
	in    io.WriteCloser
	lines chan string
}

// Succeed starts exe with args and env in a session of its own and gives it socket, the listening socket. It waits
// until the program is warm; a program that ends or hangs before gives an error, and is killed.
func (Process) Succeed(exe string, args, env []string, socket *os.File) (*Next, error) {
	run := exec.Command(exe, args...)
	run.Env = env
	give(run, socket)
	in, err := run.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := run.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := run.Start(); err != nil {
		return nil, err
	}
	n := &Next{run: run, in: in, lines: make(chan string, 2)}
	go func() {
		for s := bufio.NewScanner(out); s.Scan(); {
			n.lines <- s.Text()
		}
		close(n.lines)
		_ = run.Wait()
	}()
	return n, n.want(warmLine)
}

// Give hands the state to the program and waits until it serves.
func (n *Next) Give(state []byte) error {
	if _, err := n.in.Write(state); err != nil {
		return err
	}
	if err := n.in.Close(); err != nil {
		return err
	}
	return n.want(servingLine)
}

// want waits for line; it kills a program that says something else, ends or hangs.
func (n *Next) want(line string) error {
	select {
	case got, ok := <-n.lines:
		if got == line {
			return nil
		}
		_ = n.run.Process.Kill()
		if !ok {
			return errors.New("it ended before it was " + line)
		}
		return fmt.Errorf("it said %q, not %q", got, line)
	case <-time.After(warmWait):
		_ = n.run.Process.Kill()
		return fmt.Errorf("it was not %s within %v", line, warmWait)
	}
}

// Inherited is the successor's side: the listening socket of TakeEnv's value handle. State says that this program is
// warm and reads the state; Serving says that it serves.
type Inherited struct{ Listener net.Listener }

// Inherit takes the socket with the handle, and takes TakeEnv out of the environment: a program that this one starts
// takes over nothing.
func (Process) Inherit(handle string) (Inherited, error) {
	_ = os.Unsetenv(TakeEnv)
	h, err := strconv.ParseUint(handle, 10, 64)
	if err != nil {
		return Inherited{}, err
	}
	f := os.NewFile(uintptr(h), "the local door")
	defer f.Close() // FileListener takes a copy
	l, err := net.FileListener(f)
	return Inherited{l}, err
}

// State says that this program is warm, and waits for the state.
func (Inherited) State() ([]byte, error) {
	if _, err := fmt.Println(warmLine); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(os.Stdin)
	if err == nil && len(b) == 0 {
		err = errors.New("the resident before gave no state")
	}
	return b, err
}

// Serving says that this program serves.
func (Inherited) Serving() { fmt.Println(servingLine) }

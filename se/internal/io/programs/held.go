package programs

import (
	"fmt"
	"os"

	sio "se/internal/io"
)

// Held are program files as they were when this program started. A program of the hub is of the build of the hub, also when
// another one took its file since: Linux starts the held file, and no other system can.
type Held struct{ of map[string]held }

type held struct {
	stamp string
	file  *os.File // nil where the system starts no open file: there it would only keep an install from its place
}

// Hold holds the program files at paths.
func Hold(paths ...string) *Held {
	h := &Held{of: map[string]held{}}
	for _, p := range paths {
		x := held{stamp: StampOf(p)}
		if StampOf(runningFile) != "" {
			x.file, _ = os.Open(p)
		}
		h.of[p] = x
	}
	return h
}

// Path gives the path that starts the held program at path: its file, else the held one. A program that is not held is its
// path.
func (h *Held) Path(path string) (string, error) {
	x, ok := h.of[path]
	switch {
	case !ok, x.stamp != "" && StampOf(path) == x.stamp:
		return path, nil
	case x.stamp == "" || x.file == nil:
		return "", fmt.Errorf("the file at %s is of another build of SE", path)
	}
	return fmt.Sprintf("/proc/%d/fd/%d", os.Getpid(), x.file.Fd()), nil
}

// WithDoor is WithDoor that starts the held programs in place of the files that took their names.
func (h *Held) WithDoor(door *os.File) sio.Procs { return heldProcs{h, WithDoor(door)} }

type heldProcs struct {
	held *Held
	sio.Procs
}

func (p heldProcs) Start(program string, args []string, env map[string]string, exited func(code int, text string)) (sio.Proc, error) {
	path, err := p.held.Path(program)
	if err != nil {
		return nil, err
	}
	return p.Procs.Start(path, args, env, exited)
}

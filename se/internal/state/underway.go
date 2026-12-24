package state

import (
	"errors"
	"fmt"
	"sync"

	"go.yaml.in/yaml/v3"

	sio "se/internal/io"
)

// UnderWayPath is the record of the se push or se release that has the working tree: it checks out commits of its own and
// may put uncommitted changes aside. The command writes the record first and removes it last, so the record of a command
// that was ended half way stays, and the next one finishes it (package land).
const UnderWayPath = ".se/results/push.yaml"

// UnderWay is that record.
type UnderWay struct {
	Branch string   `yaml:"branch"` // the branch that was checked out
	At     string   `yaml:"at"`     // the commit that SE checks out in its place
	Making string   `yaml:"making"` // the message of the commit that SE makes on it
	Aside  []string `yaml:"aside"`  // the files whose uncommitted changes are put aside
}

// ReadUnderWay gives the record; ok is false when no command has the tree. With an error nobody knows: uncommitted
// changes may be put aside.
func ReadUnderWay(f sio.Files) (u UnderWay, ok bool, err error) {
	b, err := f.Read(UnderWayPath)
	if errors.Is(err, sio.ErrNotFound) {
		return u, false, nil
	}
	if err == nil {
		err = yaml.Unmarshal(b, &u)
	}
	if err != nil {
		return UnderWay{}, false, fmt.Errorf("cannot read %s, which says whether uncommitted changes are put aside: %w", UnderWayPath, err)
	}
	return u, u.Branch != "", nil
}

// Merges knows whether a se push or a se release has a commit of its own checked out. What SE would work out from that
// commit holds for nobody, so its parts wait until the command puts the branch back. After a command that was ended half
// way that is also when a person checks a branch out.
type Merges struct {
	Files sio.Files
	Git   interface{ Branch() (string, error) }

	mu    sync.Mutex
	quiet bool // no command has the tree, as long as the record did not change
}

// Heard takes in that the file p changed.
func (m *Merges) Heard(p string) {
	if p == UnderWayPath {
		m.HeardAny()
	}
}

// HeardAny takes in that something changed, and nobody says which file.
func (m *Merges) HeardAny() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.quiet = false
}

// Now starts no program, and reads the record only at first and after a change of it.
func (m *Merges) Now() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.quiet {
		return false
	}
	_, ok, err := ReadUnderWay(m.Files)
	if m.quiet = !ok && err == nil; !ok {
		return false
	}
	_, err = m.Git.Branch()
	return err != nil
}

// Said tells what the record means to a person, and the command that puts all back.
func (u UnderWay) Said() (cause, fix string) {
	cause = "a se push or se release works on " + u.Branch + ", or was ended half way"
	if len(u.Aside) > 0 {
		cause += "; the uncommitted changes of " + u.Branch + " are put aside"
	}
	return cause, "se push"
}

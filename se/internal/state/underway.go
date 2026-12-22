package state

import (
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

// ReadUnderWay gives the record; ok is false when no command has the tree.
func ReadUnderWay(f sio.Files) (u UnderWay, ok bool) {
	b, err := f.Read(UnderWayPath)
	return u, err == nil && yaml.Unmarshal(b, &u) == nil && u.Branch != ""
}

// Said tells what the record means to a person, and the command that puts all back.
func (u UnderWay) Said() (cause, fix string) {
	cause = "a se push or se release works on " + u.Branch + ", or was ended half way"
	if len(u.Aside) > 0 {
		cause += "; the uncommitted changes of " + u.Branch + " are put aside"
	}
	return cause, "se push"
}

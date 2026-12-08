package check

import (
	"os"
	x "os/exec"
	t "time"
)

func Vale(p string) ([]byte, error) { return x.Command("vale", p).Output() } // walks around io/programs
func Stamp() string                 { return t.Now().String() }                // walks around io/clock (aliased)
func Save(p string, b []byte) error { return os.WriteFile(p, b, 0o644) }     // walks around io/files

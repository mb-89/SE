package state

import (
	"fmt"
	"strconv"
	"strings"
)

// Newer is a stored file in a newer major format than this SE reads (C41).
type Newer struct{ Format string }

func (e Newer) Error() string { c, r := e.Refusal(); return c + "; " + r }

// Refusal gives the cause and the remedy of the refusal (C43).
func (e Newer) Refusal() (cause, remedy string) {
	return e.Format + " is newer than this SE reads", "run RUNME --upgrade"
}

// CheckFormat checks the format a reader met (got, "findings/2") against the one it reads (want, "findings/1")
// (C41): a newer major is refused with Newer; an older major is read as it is; another name is an error.
func CheckFormat(got, want string) error {
	gn, gv, _ := strings.Cut(got, "/")
	wn, wv, _ := strings.Cut(want, "/")
	g, err := strconv.Atoi(gv)
	w, _ := strconv.Atoi(wv)
	switch {
	case gn != wn || err != nil:
		return fmt.Errorf("format %q is not %s", got, want)
	case g > w:
		return Newer{got}
	}
	return nil
}

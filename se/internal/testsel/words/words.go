// Package words is what the run of the tests, a push and a release share: a command as a person types it, and a list in one line.
package words

import (
	"fmt"
	"strings"

	sio "se/internal/io"
)

// InShell runs a command that the project declares, as a person types it. why says why it cannot run at all, "" when it ran. It
// gets no hub of the person, as with every other runner.
func InShell(x sio.IO, command string) (r sio.Result, why string) {
	r, err := x.Programs.Run("sh", []string{"-c", "unset SE_WORKSPACE SE_WORKSPACE_TOKEN\n" + command}, "")
	switch {
	case err != nil:
		return r, err.Error()
	case r.Exit == 126 || r.Exit == 127:
		return r, LastLine(r.Stdout + "\n" + r.Stderr)
	}
	return r, ""
}

// LastLine is the last line of s that is not blank.
func LastLine(s string) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	return strings.TrimSpace(ls[len(ls)-1])
}

// Brief names the first three and counts the rest, for one line.
func Brief(ids []string) string {
	if len(ids) <= 3 {
		return strings.Join(ids, ", ")
	}
	return fmt.Sprintf("%s and %d more", strings.Join(ids[:3], ", "), len(ids)-3)
}

// Plural gives the word for n things.
func Plural(n int, word string) string {
	if n == 1 {
		return word
	}
	return word + "s"
}

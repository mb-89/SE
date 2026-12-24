package programs

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
	"time"
)

// Ends keeps why the programs of SE ended that nobody ended: the last words of the hub, whose error stream leads nowhere, and a short list
// of the ends, also after the hub that knew them is gone. A keeper that cannot write loses the word, and holds up nothing.
type Ends struct {
	Dir string // the folder of the two files; "": nothing is kept
}

// The most ends in the list, and the most bytes of the reason of one.
const (
	mostEnds   = 20
	longestEnd = 500
)

// List is the path of the list, one line for each end.
func (e Ends) List() string { return filepath.Join(e.Dir, "ends.txt") }

func (e Ends) crash() string { return filepath.Join(e.Dir, "crash.txt") }

// Crashed gives the last words of the program that had this keeper before, "" for none, and keeps those of this program from now on: Go writes
// a panic there, and Say the rest.
func (e Ends) Crashed() string {
	if e.Dir == "" || os.MkdirAll(e.Dir, 0o700) != nil {
		return ""
	}
	b, _ := os.ReadFile(e.crash())
	f, err := os.OpenFile(e.crash(), os.O_CREATE|os.O_TRUNC|os.O_WRONLY|os.O_APPEND, 0o600)
	if err == nil {
		_ = debug.SetCrashOutput(f, debug.CrashOptions{}) // it takes a handle of its own
		_ = f.Close()
	}
	return lastWords(b)
}

// Say keeps the line as the last word of this program, which ends with an error.
func (e Ends) Say(line string) {
	if f, err := os.OpenFile(e.crash(), os.O_WRONLY|os.O_APPEND, 0o600); err == nil && e.Dir != "" {
		_, _ = f.WriteString(line + "\n")
		_ = f.Close()
	}
}

// Note adds the end of who at now to the list.
func (e Ends) Note(now time.Time, who, why string) {
	if e.Dir == "" || os.MkdirAll(e.Dir, 0o700) != nil {
		return
	}
	why = strings.Join(strings.Fields(why), " ")
	if len(why) > longestEnd {
		why = strings.ToValidUTF8(why[:longestEnd], "")
	}
	b, _ := os.ReadFile(e.List())
	ls := strings.SplitAfter(string(b), "\n")
	ls = append(ls[:len(ls)-1], now.UTC().Format(time.RFC3339)+" "+who+": "+why+"\n")
	if os.WriteFile(e.List()+".new", []byte(strings.Join(ls[max(0, len(ls)-mostEnds):], "")), 0o600) == nil {
		_ = os.Rename(e.List()+".new", e.List()) // in one step: a reader sees no half of it
	}
}

// ownPlace is a place in the source of SE, in the trace of a crash.
var ownPlace = regexp.MustCompile(`(?m)^\t(?:\S*/)?(se/(?:internal|cmd|std|tools)/\S+\.go:\d+)`)

// headline says whether the line begins the word of Go on a crash.
func headline(l []byte) bool {
	return bytes.HasPrefix(l, []byte("panic: ")) || bytes.HasPrefix(l, []byte("fatal error: ")) || bytes.HasPrefix(l, []byte("SIG"))
}

// lastWords gives what a program said at its end: a crash of Go with the first place in SE's own source, else the last line that is not empty.
func lastWords(b []byte) string {
	lines := bytes.Split(bytes.TrimSpace(b), []byte("\n"))
	for i, l := range lines {
		words := strings.TrimSpace(string(l))
		if bytes.HasPrefix(l, []byte("goroutine ")) { // Go writes no headline of some fatal errors into the file
			words = "a fatal error of Go"
		} else if !headline(l) {
			continue
		}
		if at := ownPlace.FindSubmatch(bytes.Join(lines[i:], []byte("\n"))); at != nil {
			words += " at " + string(at[1])
		}
		return words
	}
	return strings.TrimSpace(string(lines[len(lines)-1]))
}

// se:template se/go-package 1.0.0

package delivery

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// Feedback within a second (docs/running.md "Feedback budgets"), as scripts/feedback.py gives the
// Python commands theirs: a long command announces each phase as it starts, a call to GitHub or
// to a remote prints what it reads before it is made, and a blocking call past its budget prints
// that it still runs. Progress goes to stderr, so what a command prints on stdout stays as it was.
type Feedback struct {
	mu sync.Mutex
	w  io.Writer
}

// NewFeedback writes progress to w.
func NewFeedback(w io.Writer) *Feedback { return &Feedback{w: w} }

// Progress prints one progress line at once.
func (f *Feedback) Progress(text string) {
	if f == nil || f.w == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	fmt.Fprintln(f.w, text)
}

// Phase announces a phase of a long command as it starts.
func (f *Feedback) Phase(text string) { f.Progress("Phase: " + text) }

// shownArguments is how many words of a call a door line names at most; valueOptions are the
// options that only shape a call's output or carry a body, which it does not show.
const shownArguments = 10

var valueOptions = map[string]bool{"--json": true, "--jq": true, "--body-file": true, "--limit": true, "--template": true, "-q": true}

// Reading announces a call to what (GitHub, a remote) before it is made: the call's words, without
// the options that only shape its output or carry a body.
func (f *Feedback) Reading(what string, args []string) {
	var shown []string
	hide := false
	for _, a := range args {
		if hide || valueOptions[a] {
			hide = !hide
			continue
		}
		shown = append(shown, a)
	}
	more := ""
	if len(shown) > shownArguments {
		shown, more = shown[:shownArguments], " ..."
	}
	f.Progress("Reading " + what + ": " + strings.Join(shown, " ") + more)
}

// Ticking runs call, a call that blocks (a fetch, a merge): once it runs past budget, it prints
// `<command>: <what>, still running after <seconds> s` once per budget until call returns.
func (f *Feedback) Ticking(command, what string, budget time.Duration, call func() error) error {
	done := make(chan struct{})
	started := time.Now()
	ticked := make(chan struct{})
	go func() {
		defer close(ticked)
		for {
			select {
			case <-done:
				return
			case <-time.After(budget):
				f.Progress(fmt.Sprintf("%s: %s, still running after %.0f s", command, what, time.Since(started).Seconds()))
			}
		}
	}()
	err := call()
	close(done)
	<-ticked
	return err
}

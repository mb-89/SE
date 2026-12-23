package route

import (
	"errors"
	"io"
	"sync"

	"se/internal/errid"
	"se/internal/msg"
)

// Lost says whether err is the end of a command that ran when SE ended.
func Lost(err error) bool {
	var r *msg.Refusal
	return errors.As(err, &r) && r.ID == errid.CliRunGone
}

// Gone is the end of a command that ran when SE ended.
func Gone(why string) error {
	return msg.Refuse(errid.CliRunGone, "SE ended while the command ran, and the command ended with it: "+why, "a command of SE runs until it ends",
		"look what the command did, then run it again")
}

// Caller is the program that a person or an agent started.
type Caller struct {
	// Ask sends one ask and gives the step that answers it.
	Ask      func(r *msg.Request) (*msg.Run, error)
	In       io.Reader
	Out, Err io.Writer
	// Program runs a program in the caller's terminal and gives its exit code (an agent session).
	Program func(name string, args []string, dir string) (int, error)
	// Cut closes when the person ends the command.
	Cut <-chan struct{}
}

// Run runs the command words in the folder dir and gives its exit code. terminal says that In is the terminal of a person.
func (c Caller) Run(words []string, dir string, env map[string]string, terminal bool) (int, error) {
	vars := map[string]any{}
	for k, v := range env {
		vars[k] = v
	}
	said := make([]any, len(words))
	for i, w := range words {
		said[i] = w
	}
	step, err := c.Ask(ask(map[string]any{"words": said, "dir": dir, "env": vars, "terminal": terminal}))
	if err != nil {
		return 0, err
	}
	id := step.Run
	tell := func(more map[string]any) { // a command that is gone says so at the next step
		more["run"] = id
		_, _ = c.Ask(ask(more))
	}
	ended := make(chan struct{})
	defer close(ended)
	go func() {
		select {
		case <-c.Cut:
			tell(map[string]any{"stop": true})
		case <-ended:
		}
	}()
	var reading sync.Mutex // one read of the input at a time
	for {
		if _, err := c.Out.Write(unpack(step.Out)); err != nil {
			tell(map[string]any{"stop": true}) // nobody reads any more, as after a pipe into head
			return Cut, nil
		}
		_, _ = c.Err.Write(unpack(step.Err))
		switch {
		case step.Done:
			return step.Exit, nil
		case step.Needs == needsInput: // beside the steps: the command may write while it waits
			go func() {
				reading.Lock()
				defer reading.Unlock()
				b := make([]byte, 64<<10)
				n, err := c.In.Read(b)
				more := map[string]any{"input": pack(b[:n])}
				if err != nil {
					more["end"] = true
				}
				tell(more)
			}()
		case step.Needs == needsProgram:
			go func(s msg.Run) {
				code, err := c.Program(s.Program, s.Words, s.Dir)
				more := map[string]any{"exit": code}
				if err != nil {
					more["fault"] = err.Error()
				}
				tell(more)
			}(*step)
		}
		if step, err = c.Ask(ask(map[string]any{"run": id})); err != nil {
			return 0, Gone(msg.First(err.Error()))
		}
	}
}

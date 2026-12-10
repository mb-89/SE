package cli

import (
	"fmt"
	"io"
	"time"
)

// Timer is the part of the clock module (C36) a progress line needs.
type Timer interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

// Slow runs op and prints "se: progress: <what>, <n> s" on w each whole minute since start until op ends (C43
// use 8, Q15). A nil w prints nothing.
func Slow(c Timer, w io.Writer, start time.Time, what string, op func() error) error {
	if w == nil {
		return op()
	}
	n := int(c.Now().Sub(start)/time.Minute) + 1
	done := make(chan error, 1)
	go func() { done <- op() }()
	report := func() {
		for ; c.Now().Sub(start) >= time.Duration(n)*time.Minute; n++ {
			fmt.Fprintf(w, "se: progress: %s, %d s\n", what, n*60)
		}
	}
	for {
		select {
		case err := <-done:
			report()
			return err
		case <-c.After(start.Add(time.Duration(n) * time.Minute).Sub(c.Now())):
			report()
		}
	}
}

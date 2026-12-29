package testsel

import (
	"runtime"
	"sync"

	"se/internal/module"
)

// Broke is the error of a choice of tests that broke: SE's own fault, and nobody knows which tests the change touches. It must never
// look like a change that touches none, so se test ends red with it, the check of an edit tells it, and it stops a push.
type Broke struct{ Err error }

func (b Broke) Error() string {
	return "SE's choice of the tests broke (" + b.Err.Error() + "), so nobody knows which tests the change touches"
}

func (b Broke) Unwrap() error { return b.Err }

// brokeRemedy is what helps then: a test that is named by its file needs no choice.
const brokeRemedy = "report this text as a fault of SE; until it is repaired, run the tests by their files: se test <test file>"

// unbroken runs fn, and gives a panic of it as Broke.
func unbroken(fn func() error) error {
	var err error
	if no := module.Caught(func() { err = fn() }); no != nil {
		return Broke{no}
	}
	return err
}

// atOnce runs fn for each item, some at a time, and gives the first panic as Broke: one in a goroutine would end the whole program, the
// daemon too.
func atOnce[T any](items []T, start func() func(T)) error {
	var mu sync.Mutex
	var wg sync.WaitGroup
	var first error
	next := make(chan T)
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			fn := start()
			for i := range next {
				if err := unbroken(func() error { fn(i); return nil }); err != nil {
					mu.Lock()
					if first == nil {
						first = err
					}
					mu.Unlock()
				}
			}
		})
	}
	for _, i := range items {
		next <- i
	}
	close(next)
	wg.Wait()
	return first
}

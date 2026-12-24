package harness

import (
	"sync"
	"testing"

	sio "se/internal/io/port"
)

// The hooks of two events come at the same time: the fake keeps what each gives. The race detector sees each call that
// does not (go test -race).
func TestFakeTakesCallsAtTheSameTime(t *testing.T) {
	f := NewFake(nil)
	env := map[string]string{envFileVar: "/env"}
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				if err := f.Path(env, "/bin"); err != nil {
					t.Error(err)
				}
				f.Answer(sio.Answer{})
			}
		}()
	}
	wg.Wait()
	if len(f.EnvFiles["/env"]) != 200 || len(f.Answers) != 200 {
		t.Errorf("%d lines and %d answers; want 200 of each", len(f.EnvFiles["/env"]), len(f.Answers))
	}
}

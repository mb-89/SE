package delegate

import (
	"errors"
	"testing"

	sio "se/internal/io"
	"se/internal/io/doorset"
	"se/internal/io/harness"
)

// Finding 16 of the wave 1 review (CR-5 D6): E5 asks the harness for the spawn depth; unset counts as 1.
func TestDepthFromTheHarness(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{}, "subagent depth is 1; SE needs 3 (CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH)"},
		{map[string]string{"CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH": "2"}, "subagent depth is 2; SE needs 3"},
		{map[string]string{"CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH": "3"}, ""},
	} {
		_, err := Delegate(doorset.IO{Harness: harness.NewFake(nil), Env: c.env}, Order{})
		switch {
		case c.want == "" && !errors.Is(err, sio.ErrNotImplemented):
			t.Errorf("%v: %v", c.env, err)
		case c.want != "" && (err == nil || len(err.Error()) < len(c.want) || err.Error()[:len(c.want)] != c.want):
			t.Errorf("%v: %v, want %q", c.env, err, c.want)
		}
	}
}

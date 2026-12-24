package sentinel

import (
	"errors"
	"strings"
	"testing"

	"se/internal/io/vcs/gitwords"
)

// The folders of a line are read at the same time, so ten of them take as long as one. A folder that is no repository sends nothing, and
// a push at which the sentinel breaks does not go out.
func TestTheFoldersOfALineAreReadTogether(t *testing.T) {
	a, b := make(chan bool), make(chan bool)
	meets := map[string][]func() error{ // each of the two ends only while the other one runs
		"a": {func() error { a <- true; <-b; return gitwords.ErrNoRepo }},
		"b": {func() error { <-a; b <- true; return nil }},
	}
	if err := together(meets); err != nil {
		t.Errorf("two folders that may send: %v", err)
	}
	private := errors.New("something private")
	if err := together(map[string][]func() error{"a": {func() error { return nil }}, "b": {func() error { return private }}}); !errors.Is(err, private) {
		t.Errorf("one with a private text: %v", err)
	}
	if err := together(map[string][]func() error{"a": {func() error { panic("planted") }}}); err == nil || !strings.Contains(err.Error(), "planted") {
		t.Errorf("one at which the sentinel breaks: %v", err)
	}
}

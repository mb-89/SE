//go:build !linux

package real

import "testing"

// Opens counts the opens of the files of a project: on this system SE has no way to.
type Opens struct{}

// NewOpens skips the test.
func NewOpens(t *testing.T, _ string) *Opens {
	t.Helper()
	t.Skip("this system does not tell the opens of files to a test")
	return nil
}

// Take gives nothing.
func (*Opens) Take() map[string]int { return nil }

// Hold skips the test.
func Hold(t *testing.T, _ string) (free func(b []byte)) {
	t.Helper()
	t.Skip("on this system no file waits at its open")
	return nil
}

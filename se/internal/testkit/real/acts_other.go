//go:build !linux

package real

import (
	"testing"
	"time"
)

// Acts counts what an act costs: on this system SE has no way to.
type Acts struct{}

// Cost is what an act did.
type Cost struct{}

// Row gives the numbers of the act.
func (Cost) Row() (n [4]int) { return n }

// String gives nothing.
func (Cost) String() string { return "" }

// NewActs skips the test.
func NewActs(t *testing.T, _ ...string) *Acts {
	t.Helper()
	t.Skip("this system does not tell the starts of programs and the opens of files to a test")
	return nil
}

// Run runs nothing.
func (*Acts) Run(string, []string, string, string, ...string) (string, bool) { return "", false }

// Quiet waits for nothing.
func (*Acts) Quiet(time.Duration) {}

// Take gives nothing.
func (*Acts) Take() Cost { return Cost{} }

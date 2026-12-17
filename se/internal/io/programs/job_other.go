//go:build !windows

package programs

import "os"

// jobObject is empty here: Windows only.
type jobObject struct{}

// contain does nothing here: a module ends when its connection to the hub closes (S15). Pdeathsig is tied to
// the starting thread, which Go does not fix, so it is not used.
func (*jobObject) contain(*os.Process) {}

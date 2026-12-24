//go:build !windows

package localdoor

import (
	"net"
	"os"
)

// Listener listens on the socket f, which another program or another part of this one held before.
func Listener(f *os.File) (net.Listener, error) { return net.FileListener(f) }

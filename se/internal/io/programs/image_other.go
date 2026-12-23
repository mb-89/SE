//go:build !windows

package programs

import (
	"io"
	"os"
)

// image gives the first n bytes of the file that this program runs from, where the system says which one it is (Linux).
func image(n int) []byte {
	f, err := os.Open(runningFile)
	if err != nil {
		return nil
	}
	defer f.Close()
	b := make([]byte, n)
	n, _ = io.ReadFull(f, b)
	return b[:n]
}

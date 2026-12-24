package filerules

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// TreeHash gives the SHA-256 of files as hex: over each of the paths in their order, as its path, its size and its bytes.
func TreeHash(read func(p string) ([]byte, error), paths []string) (string, error) {
	h := sha256.New()
	for _, p := range paths {
		b, err := read(p)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", p, len(b))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

package vcs

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/io/vcs/gitwords"
)

// mostRead is the size of the largest file that Object reads: the kept process gives a file whole.
const mostRead = 16 << 20

// Object: see vcport.VersionControl.
func (r *Real) Object(name string, most int) (int64, []byte, error) {
	_, typ, n, err := r.ask("info", name)
	switch {
	case errors.Is(err, errMissing):
		return 0, nil, sio.ErrNotFound
	case err != nil:
		return 0, nil, err
	case typ != "blob":
		return 0, nil, fmt.Errorf("%s is a %s, not a file: %w", name, typ, sio.ErrNotFound)
	}
	size, err := strconv.ParseInt(string(n), 10, 64)
	if err != nil || most == 0 || size > mostRead {
		return size, nil, err
	}
	_, _, b, err := r.ask("contents", name)
	return size, b[:min(most, len(b))], err
}

// Object: see vcport.VersionControl. A blob is found by its content in the commits and in the tree.
func (f *Fake) Object(name string, most int) (int64, []byte, error) {
	if !f.repo {
		return 0, nil, gitwords.ErrNoRepo
	}
	at := func(b []byte) (int64, []byte, error) { return int64(len(b)), b[:min(most, len(b))], nil }
	if ref, p, ok := strings.Cut(name, ":"); ok {
		b, err := f.Show(ref, p)
		if err != nil {
			return 0, nil, err
		}
		return at(b)
	}
	trees := []map[string][]byte{f.Tree.Snapshot()}
	for _, c := range f.graph.commits {
		trees = append(trees, c.tree)
	}
	for _, t := range trees {
		for _, b := range t {
			if BlobID(b) == name {
				return at(b)
			}
		}
	}
	return 0, nil, sio.ErrNotFound
}

// BlobID gives the id that Git gives the file content b in a repository of SHA-1.
func BlobID(b []byte) string {
	h := sha1.New() //nolint:gosec // the name of Git, no secret
	fmt.Fprintf(h, "blob %d\x00", len(b))
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil))
}

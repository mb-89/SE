package vcs

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	sio "se/internal/io"
	"se/internal/io/files"
)

// Carries: see sio.VersionControl. One git log names the files of all commits; the kept process gives the sizes.
func (r *Real) Carries(remote, id string, has []string, most int) ([]sio.Carried, bool, error) {
	_, known, err := r.pushAddresses(remote)
	if err != nil {
		return nil, false, err
	}
	args := []string{"log", "--format=%x1e%H", "-n", strconv.Itoa(most + 1), "--raw", "--no-abbrev", "-c", "--no-renames", "-z", "--not"}
	for _, n := range known {
		args = append(args, "--remotes="+n)
	}
	args = append(args, has...)
	log, err := r.git("", append(args, "--not", "--end-of-options", id, "--")...)
	if err != nil {
		return nil, false, err
	}
	var out []sio.Carried
	sizes := map[string]int64{}
	commits := strings.Split(log, "\x1e")[1:]
	for _, c := range commits[:min(most, len(commits))] {
		words := strings.Split(c, "\x00")
		for i := 1; i < len(words); i++ {
			w := strings.TrimSpace(words[i])
			parents := len(w) - len(strings.TrimLeft(w, ":"))
			if parents == 0 {
				continue
			}
			f := strings.Fields(w[parents:]) // the modes of the parents and of the commit, the blobs in the same order, and the letters
			if i++; len(f) != 2*parents+3 || i == len(words) {
				return nil, false, fmt.Errorf("git log --raw gave the line %q", w)
			}
			mode, blob := f[parents], f[2*parents+1]
			if mode == "000000" || mode == "160000" || files.IsLocal(r.Local, words[i]) { // it goes, or it is a submodule
				continue
			}
			size, ok := sizes[blob]
			if !ok {
				if size, _, err = r.Object(blob, 0); err != nil {
					return nil, false, err
				}
				sizes[blob] = size
			}
			out = append(out, sio.Carried{Commit: strings.TrimSpace(words[0]), Path: words[i], Size: size})
		}
	}
	return out, len(commits) <= most, nil
}

// Carries: see sio.VersionControl.
func (f *Fake) Carries(remote, id string, has []string, most int) ([]sio.Carried, bool, error) {
	_, sent, err := f.Outgoing(remote, id, 0, nil)
	if err != nil {
		return nil, false, err
	}
	held := map[string]bool{}
	for _, h := range has {
		at, err := f.resolve(h)
		if err != nil {
			return nil, false, err
		}
		maps.Copy(held, f.ancestors(at))
	}
	sent = slices.DeleteFunc(sent, func(s sio.Sent) bool { return held[s.ID] })
	var out []sio.Carried
	for _, s := range sent[:min(most, len(sent))] {
		now := f.treeOf(s.ID)
		var names []string
		for i, p := range slices.Concat(f.parents(s.ID), []string{""})[:max(1, len(f.parents(s.ID)))] {
			d := diff(f.treeOf(p), now)
			if i > 0 {
				d = slices.DeleteFunc(d, func(n string) bool { return !slices.Contains(names, n) })
			}
			names = d
		}
		for _, n := range names {
			if b, ok := now[n]; ok && !f.Tree.IsLocal(n) {
				out = append(out, sio.Carried{Commit: s.ID, Path: n, Size: int64(len(b))})
			}
		}
	}
	return out, len(sent) <= most, nil
}

// mostRead is the size of the largest file that Object reads: the kept process gives a file whole.
const mostRead = 16 << 20

// Object: see sio.VersionControl.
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

// Object: see sio.VersionControl. A blob is found by its content in the commits and in the tree.
func (f *Fake) Object(name string, most int) (int64, []byte, error) {
	if !f.repo {
		return 0, nil, ErrNoRepo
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

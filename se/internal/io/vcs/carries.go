package vcs

import (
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
				_, _, n, err := r.ask("info", blob)
				if err != nil {
					return nil, false, err
				}
				if size, err = strconv.ParseInt(string(n), 10, 64); err != nil {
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

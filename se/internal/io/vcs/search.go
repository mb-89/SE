package vcs

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"

	sio "se/internal/io"
	"se/internal/io/port"
)

// Search: see sio.VersionControl. One git log with --grep, which reads no tree.
func (r *Real) Search(ref, line string, most int) ([]sio.Commit, error) {
	args := []string{"log", "--extended-regexp", "--grep=" + line, "--format=%x1e" + format, "-z"}
	if most > 0 {
		args = append(args, "-"+strconv.Itoa(most))
	}
	cs, err := r.commits(ref, args...)
	if err != nil {
		return nil, noCommit(ref, err)
	}
	return cs, nil
}

// Search searches the commits of Log.
func (f *Fake) Search(ref, line string, most int) ([]sio.Commit, error) {
	is, err := regexp.Compile("(?m)" + line)
	if err != nil {
		return nil, err
	}
	cs, err := f.Log(ref)
	cs = slices.DeleteFunc(cs, func(c sio.Commit) bool { return !is.MatchString(c.Message) })
	if most > 0 && len(cs) > most {
		cs = cs[:most]
	}
	for i := range cs {
		cs[i].Files = nil
	}
	return cs, err
}

// Meet gives the newest commit that both have.
func (f *Fake) Meet(a, b string) (string, error) {
	defer f.lock()()
	x, err := f.resolve(a)
	if err != nil {
		return "", noCommit(a, err)
	}
	y, err := f.resolve(b)
	if err != nil {
		return "", noCommit(b, err)
	}
	in, all := f.ancestors(y), f.sorted(f.ancestors(x))
	for _, c := range slices.Backward(all) {
		if in[c] {
			return c, nil
		}
	}
	return "", fmt.Errorf("%s and %s: %w", a, b, port.ErrNotFound)
}

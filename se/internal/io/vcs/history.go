package vcs

import (
	"slices"
	"strings"
	"sync"
)

// This file keeps what git log says of commits that are named by their IDs: it never changes, but for a history that is
// cut at another place. The same few questions come at each prompt and after each edit.

// told are the last answers, the newest last.
type told struct {
	mu   sync.Mutex
	last []answer
}

type answer struct{ asked, said string }

const (
	toldMost = 8       // so many answers are kept
	toldSize = 1 << 20 // a longer one is not
)

// history gives the answer of the git log command args for ref, a commit or a range of two.
func (r *Real) history(ref string, args ...string) (string, error) {
	ids, err := r.fixed(ref)
	if err != nil {
		return r.git("", append(slices.Clone(args), ref, "--")...)
	}
	cut, err := r.Cut()
	asked := strings.Join(append(slices.Clone(args), ids, cut), "\x00")
	k := &r.told
	k.mu.Lock()
	i := slices.IndexFunc(k.last, func(a answer) bool { return a.asked == asked })
	if err == nil && i >= 0 {
		a := k.last[i]
		k.last = append(slices.Delete(k.last, i, i+1), a)
		k.mu.Unlock()
		return a.said, nil
	}
	k.mu.Unlock()
	said, fail := r.git("", append(slices.Clone(args), ids, "--")...)
	if fail == nil && err == nil && len(said) <= toldSize {
		k.mu.Lock()
		defer k.mu.Unlock()
		k.last = append(k.last[max(0, len(k.last)-toldMost+1):], answer{asked, said})
	}
	return said, fail
}

// fixed gives ref with the ID of each commit in place of its name; an error when Git's files do not tell one.
func (r *Real) fixed(ref string) (string, error) {
	parts := strings.Split(ref, "..")
	for i, p := range parts {
		if isID(p) {
			continue
		}
		id, err := r.tip(p)
		if err != nil {
			return "", err
		}
		parts[i] = id
	}
	return strings.Join(parts, ".."), nil
}

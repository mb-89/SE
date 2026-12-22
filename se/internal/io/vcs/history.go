package vcs

import (
	"slices"
	"strings"
)

// This file keeps what git log says of commits that are named by their IDs: it never changes, but for a history that is
// cut at another place. The same few questions come at each prompt and after each edit.

type answer struct{ asked, said string }

const (
	toldMost = 8       // so many answers are kept
	toldSize = 1 << 20 // a longer one is not
)

// history gives the answer of the git log command args for ref, a commit or a range of two.
func (r *Real) history(ref string, args ...string) (string, error) {
	return r.said(ref, args, []string{"--"})
}

// said gives the answer of git to args, ref and then more. No start of git tells that nothing is between a commit and
// itself.
func (r *Real) said(ref string, args, more []string) (string, error) {
	ids, err := r.fixed(ref)
	if err != nil {
		return r.git("", slices.Concat(args, []string{ref}, more)...)
	}
	if from, to, ok := strings.Cut(ids, ".."); ok && from == to {
		return "", nil
	}
	cut, err := r.Cut()
	if err != nil {
		return r.git("", slices.Concat(args, []string{ids}, more)...)
	}
	asked, k := asking(args, ids, cut, more), r.facts()
	if said, ok := k.answered(asked); ok {
		return said, nil
	}
	return shared(k, asked, func() (string, error) {
		said, err := r.git("", slices.Concat(args, []string{ids}, more)...)
		if err == nil && len(said) <= toldSize {
			k.mu.Lock()
			defer k.mu.Unlock()
			k.told = append(k.told[max(0, len(k.told)-toldMost+1):], answer{asked, said})
		}
		return said, err
	})
}

// asking is the key of an answer: the command, the commits, and where the history is cut.
func asking(args []string, ids, cut string, more []string) string {
	return strings.Join(slices.Concat(args, []string{ids, cut}, more), "\x00")
}

// answered gives the answer to asked that is kept, and makes it the newest.
func (f *facts) answered(asked string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	i := slices.IndexFunc(f.told, func(a answer) bool { return a.asked == asked })
	if i < 0 {
		return "", false
	}
	a := f.told[i]
	f.told = append(slices.Delete(f.told, i, i+1), a)
	return a.said, true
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

package vcs

import (
	"cmp"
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
	cut, err := r.seen()
	if err != nil {
		return r.git("", slices.Concat(args, []string{ids}, more)...)
	}
	return r.remembered(asking(args, ids, cut, more), func() (string, error) {
		return r.git("", slices.Concat(args, []string{ids}, more)...)
	})
}

// remembered gives the answer to asked (asking) that is kept, here or by another program, else the one of ask, which it keeps.
func (r *Real) remembered(asked string, ask func() (string, error)) (string, error) {
	k := r.facts()
	if said, ok := k.answered(asked); ok {
		return said, nil
	}
	return shared(r, asked, func() (string, error) {
		file := ""
		if !strings.Contains(asked, "\x00--since=") { // each such question is of another moment: nobody asks it again
			file = r.toldFile(asked)
		}
		said, ok, err := "", false, error(nil)
		if file != "" {
			said, ok = readTold(file, asked)
		}
		if !ok {
			said, err = ask()
			if err == nil && len(said) <= toldSize && file != "" {
				writeTold(file, asked, said)
			}
		}
		if err == nil && len(said) <= toldSize {
			k.mu.Lock()
			defer k.mu.Unlock()
			k.told = append(k.told[max(0, len(k.told)-toldMost+1):], answer{asked, said})
		}
		return said, err
	})
}

// asking is the key of an answer: the command, the commits, and what changes the history that Git shows (seen).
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

// fixed gives ref with the ID of each commit in place of its name; an error when neither Git's files nor the kept process
// tell one.
func (r *Real) fixed(ref string) (string, error) {
	parts := strings.Split(ref, "..")
	for i, p := range parts {
		if isID(p) {
			continue
		}
		id, err := r.id(p)
		if err != nil || !isID(id) {
			err = cmp.Or(err, errAsk)
			return "", err
		}
		parts[i] = id
	}
	return strings.Join(parts, ".."), nil
}

package port

import (
	"regexp"
	"slices"
	"strings"
)

// Searcher is the Git that WithTrailer asks.
type Searcher interface {
	Search(ref, line string, most int) ([]Commit, error)
}

// WithTrailer gives the commits of ref and its ancestors with a trailer whose key begins with key, newest first, with no files. most is
// how many are wanted, 0 for all. A message can have such a line that is no trailer: where it took the place of a commit that is
// wanted, Git searches once more, with no limit.
func WithTrailer(g Searcher, ref, key string, most int) ([]Commit, error) {
	line := "^" + regexp.QuoteMeta(key)
	found, err := g.Search(ref, line, most)
	out := trailing(found, key)
	if err == nil && most > 0 && len(found) == most && len(out) < most {
		if found, err = g.Search(ref, line, 0); err == nil {
			out = trailing(found, key)
			out = out[:min(most, len(out))]
		}
	}
	return out, err
}

func trailing(cs []Commit, key string) []Commit {
	return slices.DeleteFunc(slices.Clone(cs), func(c Commit) bool {
		return !slices.ContainsFunc(c.Trailers, func(t Trailer) bool { return strings.HasPrefix(t.Key, key) })
	})
}

package template

import "testing"

// The rule after-merge (templates.py `after_merge`): an acceptance item only the merge can check.
func TestAfterMergeNamesTheWordsOfAnItemOnlyTheMergeChecks(t *testing.T) {
	for _, item := range []string{"main's `check` is green after the merge.", "Once merged, the docs build passes.", "The release workflow tags it after the landing."} {
		if afterMerge(item) == "" {
			t.Errorf("afterMerge(%q) passes; it waits for the merge", item)
		}
	}
	for _, item := range []string{"A test files an issue and reads its title.", "The mainstream example is green."} {
		if got := afterMerge(item); got != "" {
			t.Errorf("afterMerge(%q) = %q; the worker checks it before delivery", item, got)
		}
	}
}

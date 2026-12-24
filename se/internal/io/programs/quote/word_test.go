package quote_test

import (
	"strings"
	"testing"

	"se/internal/io/programs/quote"
	"se/internal/sentinel/shell"
)

// A name that Git and the file system take is one word of a line, and a usual name looks as it is.
func TestANameIsOneWordOfALine(t *testing.T) {
	for _, n := range []string{"a;touch${IFS}pwned", "a b", "$(x)", "`x`", "a'b", `a"b`, "a|b", "a&b", "a*", "~x", "@x", "#x", "a\nb", "", "a>b", "{a,b}", "!x", "a\\b"} {
		for as, w := range map[string]string{"Word": quote.Word(n), "PathWord": quote.PathWord(n)} {
			runs, err := shell.Runs("se check "+w+" x", false, nil)
			if err != nil || len(runs) != 1 || len(runs[0].Words) != 4 || runs[0].Words[2] != n {
				t.Errorf("%s of %q: %s: %+v, %v; want one word", as, n, w, runs, err)
			}
		}
	}
	for _, n := range []string{"main", "work/CK6.1", "v1.2.0", "docs/a_b-c.md", "a/b_test.go::TestX/case-1", "-count=1", "über.md", "a@2.md", "g++.md"} {
		if got := quote.Word(n); got != n {
			t.Errorf("Word of %s: %s; want it as it is", n, got)
		}
	}
	for n, want := range map[string]string{"-x.md": "./-x.md", "-a b": "'./-a b'", "docs/-x.md": "docs/-x.md"} {
		if got := quote.PathWord(n); got != want {
			t.Errorf("PathWord of %s: %s; want %s", n, got, want)
		}
	}
	if got := quote.Words([]string{"a b", "c"}); got != "'a b' c" || strings.Contains(got, ",") {
		t.Errorf("Words: %s", got)
	}
}

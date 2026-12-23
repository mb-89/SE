package checks

import "testing"

// A text file has one form: UTF-8 without a mark, and one kind of line end. A file whose tool wants the mark, and one planted for a
// test, keep theirs.
func TestTheFormOfATextFile(t *testing.T) {
	x := ruleWorld(t, map[string]string{
		"a/right.md": "One\nTwo\n", "a/win.md": "One\r\nTwo\r\n", "a/mark.yaml": "\xef\xbb\xbfa: 1\n",
		"a/wide.txt": "\xff\xfeO\x00n\x00", "a/mixed.json": "{\n\r\n}\n", "a/tool.ps1": "\xef\xbb\xbfls\n",
		"a/testdata/mark.md": "\xef\xbb\xbfOne\n", "a/none.md": "",
	})
	for p, want := range map[string]string{
		"a/right.md": "", "a/win.md": "", "a/tool.ps1": "", "a/testdata/mark.md": "", "a/none.md": "",
		"a/mark.yaml":  "chk-106:a/mark.yaml starts with a byte order mark, which no reader sees",
		"a/wide.txt":   "chk-106:a/wide.txt is UTF-16, so most tools cannot read it",
		"a/mixed.json": "chk-106:a/mixed.json mixes two kinds of line ends, LF and CRLF",
	} {
		if got := rulesOf(t, x, p); got != want {
			t.Errorf("%s: %q; want %q", p, got, want)
		}
	}
}

package state

import "testing"

// serves: F37.e
// A change of the layout alone needs no review. A blank that carries meaning is no layout: each of these changes was once taken for one.
func TestOnlyProseHasALayout(t *testing.T) {
	const page = "---\nid: F1\ntitle: The door\n---\n\n# The door\n\nThe door opens when\nthe key `a  b` turns.\n\n- one\n- two words\n  that go on\n\n| a | b |\n|---|---|\n| 1 | 2 |\n\n```go\nif x {\n\ty()\n}\n```\n\nThe end.\n"
	for name, c := range map[string]struct {
		file, was, now string
		same           bool
	}{
		"other ends of the lines":      {"a.md", page, "---\r\nid: F1\r\ntitle: The door\r\n---\r\n" + "\r\n# The door\r\n\r\nThe door opens when\r\nthe key `a  b` turns.\r\n\r\n- one\r\n- two words\r\n  that go on\r\n\r\n| a | b |\r\n|---|---|\r\n| 1 | 2 |\r\n\r\n```go\r\nif x {\r\n\ty()\r\n}\r\n```\r\n\r\nThe end.\r\n", true},
		"a paragraph in other lines":   {"a.md", "It opens when the key turns, and stays open.\n", "It opens when\nthe key turns,   and\n  stays open.\n\n\n", true},
		"more empty lines":             {"a.md", "One.\n\nTwo.\n", "\nOne.\n\n\n\nTwo.\n", true},
		"an item in other lines":       {"a.md", "- one two\n- three\n", "- one\n  two\n-   three\n", true},
		"code of the ends of Windows":  {"a.go", "a\nb\n", "a\r\nb\r\n", true},
		"a YAML key out of a map":      {"a.yaml", "door:\n  open: true\n  alarm: true\n", "door:\n  open: true\nalarm: true\n", false},
		"a YAML key into a map":        {"a.yaml", "door:\n  open: true\nalarm: true\n", "door:\n  open: true\n  alarm: true\n", false},
		"a Python line into an if":     {"a.py", "if x:\n    a()\nb()\n", "if x:\n    a()\n    b()\n", false},
		"a Go call into a comment":     {"a.go", "// first\nstop()\n", "// first stop()\n", false},
		"a tab of a Makefile":          {"Makefile", "all:\n\tgo build\n", "all:\n    go build\n", false},
		"an item into code":            {"a.md", "One.\n\n- stop the car\n", "One.\n\n    - stop the car\n", false},
		"blanks in a span of code":     {"a.md", "Send `a b`.\n", "Send `a  b`.\n", false},
		"blanks in a longer span":      {"a.md", "Send ``a ` b``.\n", "Send ``a `  b``.\n", false},
		"a line of a block of code":    {"a.md", "```py\nif x:\n    a()\n```\n", "```py\nif x:\na()\n```\n", false},
		"a key of the front matter":    {"a.md", "---\na:\n  b: 1\n---\nx\n", "---\na:\nb: 1\n---\nx\n", false},
		"an item into the one above":   {"a.md", "- one\n- two\n", "- one\n  - two\n", false},
		"two items into one":           {"a.md", "- one\n- two\n", "- one - two\n", false},
		"a paragraph into the next":    {"a.md", "Stop.\n\nThen go.\n", "Stop.\nThen go.\n", false},
		"a heading into the text":      {"a.md", "# Stop\nNow.\n", "# Stop Now.\n", false},
		"a row into the one above":     {"a.md", "| a |\n| b |\n", "| a | | b |\n", false},
		"a line into a comment":        {"a.md", "<!-- old -->\nStop.\n", "<!-- old\nStop. -->\n", false},
		"a word away from its mark":    {"a.md", "**stop**\n", "** stop**\n", false},
		"a blank between two words":    {"a.md", "nowhere\n", "now here\n", false},
		"a word":                       {"a.md", "It must stop.\n", "It must not stop.\n", false},
		"a quote":                      {"a.md", "> He said\n> stop.\n", "> He said\nstop.\n", false},
		"a blank at the start of code": {"a.md", "One.\n\n    a  b\n", "One.\n\n    a b\n", false},
	} {
		if got := sameFile(c.file, c.was, c.now); got != c.same || sameFile(c.file, c.now, c.was) != c.same {
			t.Errorf("%s: the same: %v; want %v", name, got, c.same)
		}
		if !sameFile(c.file, c.now, c.now) {
			t.Errorf("%s: a text is not itself", name)
		}
	}
}

package keep

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"se/internal/io/files"
)

// tree gives the values of a YAML text, with no form of it.
func tree(t *testing.T, s string) *yaml.Node {
	t.Helper()
	var v, n yaml.Node
	if err := yaml.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	if v.Kind == 0 {
		return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	}
	n = *v.Content[0]
	var plain func(n *yaml.Node)
	plain = func(n *yaml.Node) {
		n.Line, n.Column, n.Style, n.HeadComment, n.LineComment, n.FootComment = 0, 0, 0, "", "", ""
		for _, c := range n.Content {
			plain(c)
		}
	}
	plain(&n)
	return &n
}

const file = `# about this file
title: "A # b"   # the title

list:
  # the first
  - id: a
    text: |
      one
        # no comment

      two
    # behind a
  - id: b # the b
    n: 1

  - id: c
flow: [a, b] # a flow
old: x # why old
# about the last
last: 2026-01-01
# the end
`

// One change of the fields changes only its lines: the comments, the empty lines, the quotes and the order stay.
func TestAChangeKeepsTheRest(t *testing.T) {
	for _, c := range []struct{ name, from, to, old, now string }{
		{"nothing", "", "", "", ""},
		{"a text in quotes with a comment", `title: "A # b"`, `title: new`, `title: "A # b"`, `title: "new"`},
		{"a line of a long text", "      two\n", "      three\n", "      two\n", "      three\n"},
		{"a value in an item", "    n: 1", "    n: 2", "    n: 1", "    n: 2"},
		{"the first key of an item", "- id: b", "- id: bb", "- id: b", "- id: bb"},
		{"a new key in an item", "    n: 1", "    n: 1\n    m: [x]", "    n: 1", "    n: 1\n    m:\n      - x"},
		{"a new item", "  - id: c\n", "  - id: c\n  - id: d\n", "  - id: c\n", "  - id: c\n  - id: d\n"},
		{"an item gone", "  - id: c\n", "", "  - id: c\n", ""},
		{"a list on one line", "[a, b]", "[a, c, d]", "[a, b]", "[a, c, d]"},
		{"a key with a comment gone", "old: x", "", "old: x # why old", "# why old"},
		{"a new last key", "last: 2026-01-01", "last: 2026-01-01\nnew: 1", "last: 2026-01-01", "last: 2026-01-01\nnew: 1"},
		{"the first key of an item gone", "- id: b # the b\n    n: 1", "- n: 1", "- id: b # the b\n    n: 1", "-\n    # the b\n    n: 1"},
	} {
		for _, form := range []string{"LF", "CRLF", "no end"} {
			from, want := file, strings.Replace(file, c.old, c.now, 1)
			to := strings.Replace(file, c.from, c.to, 1)
			switch form {
			case "CRLF":
				from, want = strings.ReplaceAll(from, "\n", "\r\n"), strings.ReplaceAll(want, "\n", "\r\n")
			case "no end":
				from, want = strings.TrimSuffix(from, "\n"), strings.TrimSuffix(want, "\n")
			}
			got, err := YAML([]byte(from), tree(t, to))
			if err != nil || string(got) != want {
				t.Errorf("%s, %s: %v\n%q\nwant\n%q", c.name, form, err, got, want)
			}
		}
	}
}

// Files at the edges: empty, comments only, a change behind a last line without its end.
func TestTheEdges(t *testing.T) {
	for _, c := range []struct{ from, to, want string }{
		{"", "a: 1", "a: 1\n"},
		{"# only this\n", "a: 1", "# only this\na: 1\n"},
		{"{}\n", "a: 1", "a: 1\n"},
		{"# c\n{} # d\n", "a: 1", "# c\n# d\na: 1\n"},
		{"a: 1\n", "", ""},
		{"a: 1", "a: 1\nb: 2", "a: 1\nb: 2"},
		{"a:\n- x\n- y # c\n", "a: [x, z]", "a:\n- x\n- z # c\n"},
		{"a: # c\n  b: 1\n  # d\n  c: 2\n", "a: 1", "a: 1 # c\n# d\n"},
		{"a: 1 # c\n", "a: \"x\\ny\\n\"", "a: | # c\n  x\n  y\n"},
		{"\ufeffa: 1 # c\nb: 2\n", "a: 3\nb: 2", "\ufeffa: 3 # c\nb: 2\n"},
		{"é: {ü: 1} # ö\nb: 2\n", "é: {ü: 2}\nb: 2", "é: {ü: 2} # ö\nb: 2\n"},
	} {
		if got, err := YAML([]byte(c.from), tree(t, c.to)); err != nil || string(got) != c.want {
			t.Errorf("%q to %q: %q, %v; want %q", c.from, c.to, got, err, c.want)
		}
	}
}

// The tree of the text itself, changed: a key with another name keeps its place, its comments and its value.
func TestAKeyWithAnotherName(t *testing.T) {
	const from = "# one\na: 1 # one\n\n# two\nb:\n  # in\n  x: 1\n\nc: 3\n"
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(from), &doc); err != nil {
		t.Fatal(err)
	}
	m := doc.Content[0].Content
	m[0].Value = "a1"
	if _, err := YAML([]byte(strings.Replace(from, "a: 1", "'a': 1", 1)), &doc); err == nil || !strings.Contains(err.Error(), "line 2: 'a': 1") {
		t.Errorf("a name in quotes: %v", err)
	}
	m[0].Value, m[2].Value, m[3].Content[1].Value, m[4].Value = "a1", "true", "2", "c1"
	const want = "# one\na1: 1 # one\n\n# two\n\"true\":\n  # in\n  x: 2\n\nc1: 3\n"
	if got, err := YAML([]byte(from), &doc); err != nil || string(got) != want {
		t.Errorf("%v\n%s\nwant\n%s", err, got, want)
	}
}

// What cannot be written around the text there is refused, with its lines.
func TestWhatCannotStayIsRefused(t *testing.T) {
	for _, c := range []struct{ from, to, line string }{
		{"a: &x 1\nb: *x\n", "a: 2\nb: 1", "line 1: a: &x 1"},
		{"a: 1\n---\nb: 2\n", "a: 2", "more than one document"},
		{"{a: 1}\n", "a: 2", "no YAML map with a line for each key"},
		{"a: 1\rb: 2\r", "a: 2", "an end of line that is neither"},
		{"? a\n: 1\n", "a: 2", "line 1: ? a"},
		{"a: {b: 1, # c\n  d: 2}\nz: 1\n", "a: \"x\\n\"\nz: 1", ""},
	} {
		got, err := YAML([]byte(c.from), tree(t, c.to))
		if c.line == "" {
			if err != nil || !strings.Contains(string(got), "# c") {
				t.Errorf("%q: %q, %v; want the comment kept", c.from, got, err)
			}
		} else if err == nil || got != nil || !strings.Contains(err.Error(), c.line) {
			t.Errorf("%q: %q, %v; want a refusal that names %q", c.from, got, err, c.line)
		}
	}
}

// Any change of any file: the new text reads as the values asked for, and every comment is there, in its order.
func TestAnyChange(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	comment := 0
	var value func(depth int) any
	value = func(depth int) any {
		switch k := r.IntN(9); {
		case k < 2 && depth < 3:
			m := map[string]any{}
			for range r.IntN(4) {
				m[string(rune('a'+r.IntN(5)))] = value(depth + 1)
			}
			return m
		case k < 4 && depth < 3:
			l := []any{}
			for range r.IntN(4) {
				l = append(l, value(depth+1))
			}
			return l
		case k == 4:
			return []string{"two\nlines", "two\nlines\n", "  in\nout\n\n", "a # b\n# c\n", "```\ncode\n```\n"}[r.IntN(5)]
		case k == 5:
			return []any{nil, true, "", "true", "# x", "a: b", "- a", "é\u2028b", "a\tb", "x\r\ny"}[r.IntN(10)]
		}
		return r.IntN(20)
	}
	text := func(m map[string]any) string {
		b, _ := json.Marshal(m)
		n := tree(t, string(b))
		var walk func(n *yaml.Node)
		walk = func(n *yaml.Node) {
			for i, c := range n.Content {
				if r.IntN(3) == 0 && (n.Kind == yaml.SequenceNode || i%2 == 0) && n.Style == 0 {
					comment++
					c.HeadComment = fmt.Sprintf("# head %d", comment)
				}
				if r.IntN(6) == 0 && c.Kind == yaml.ScalarNode && (n.Kind == yaml.SequenceNode || i%2 == 1) {
					comment++
					c.LineComment = fmt.Sprintf("# line %d", comment)
				}
				walk(c)
			}
		}
		walk(n)
		ls, _ := lines(n, 0, "\n")
		return strings.Join(ls, "")
	}
	comments := func(s string) (out []string) {
		for _, f := range strings.Split(s, "# ")[1:] {
			if strings.HasPrefix(f, "head ") || strings.HasPrefix(f, "line ") {
				out = append(out, strings.TrimSpace(strings.SplitN(f, "\n", 2)[0]))
			}
		}
		return out
	}
	refused := 0
	const runs = 4000
	for range runs {
		from := map[string]any{}
		for range 1 + r.IntN(4) {
			from[string(rune('a'+r.IntN(5)))] = value(0)
		}
		old := text(from)
		if n := tree(t, old); n.Kind == yaml.MappingNode {
			var is map[string]any
			_ = n.Decode(&is)
			for range 1 + r.IntN(2) { // change some of it
				is[string(rune('a'+r.IntN(5)))] = value(0)
			}
			b, _ := json.Marshal(is)
			to := tree(t, string(b))
			got, err := YAML([]byte(old), to)
			if err != nil {
				refused++
				var l Lost
				if !errors.As(err, &l) {
					t.Fatalf("%s\n%v", old, err)
				}
				continue
			}
			want, _ := canon(to)
			if has, _ := canon(tree(t, string(got))); has != want {
				t.Fatalf("%s\nto\n%s\nreads as %s; want %s", old, got, has, want)
			}
			if a, b := comments(old), comments(string(got)); fmt.Sprint(a) != fmt.Sprint(b) {
				t.Fatalf("%s\nto\n%s\nthe comments were %v, are %v", old, got, a, b)
			}
		}
	}
	if refused > 0 {
		t.Errorf("%d of %d changes are refused", refused, runs)
	}
}

func TestCut(t *testing.T) {
	for _, s := range []string{"", "x", "---\na: 1\n---\nbody", "---\r\na: 1\r\n---\r\n\r\nbody\r\n", "---\na: 1\n---", "---\na: 1\n", "---\n---\n"} {
		f, ok := Cut([]byte(s))
		if string(f.Bytes()) != s || ok != (strings.Count(s, "---") == 2) {
			t.Errorf("%q: %+v, %v", s, f, ok)
		}
	}
}

// A map that takes values of another by << is refused when it changes; the rest of the file changes as ever.
func TestAMergeKeyIsRefused(t *testing.T) {
	const from = "base: &b {x: 1}\nm:\n  <<: *b # shared\n  y: 1\nz: 1\n"
	if got, err := YAML([]byte(from), tree(t, strings.Replace(from, "z: 1", "z: 2", 1))); err != nil || string(got) != strings.Replace(from, "z: 1", "z: 2", 1) {
		t.Errorf("%v\n%s", err, got)
	}
	if got, err := YAML([]byte(from), tree(t, strings.Replace(from, "y: 1", "y: 2", 1))); err == nil || !strings.Contains(err.Error(), "line 3: <<: *b") {
		t.Errorf("%v\n%s", err, got)
	}
}

// Replace writes only over the bytes that were read.
func TestReplace(t *testing.T) {
	fs := files.NewFake(files.Rules{Owners: files.Owners{files.Root: "x"}})
	if err := Replace(fs, "a.md", "x", nil, []byte("one")); err != nil {
		t.Fatal(err)
	}
	for _, was := range [][]byte{nil, []byte("other")} {
		if err := Replace(fs, "a.md", "x", was, []byte("two")); !errors.Is(err, ErrChanged) {
			t.Errorf("over %q: %v", was, err)
		}
	}
	if err := Replace(fs, "a.md", "x", []byte("one"), nil); err != nil {
		t.Fatal(err)
	}
	if b, err := fs.Read("a.md"); err != nil || len(b) != 0 {
		t.Errorf("%q, %v; want an empty file", b, err)
	}
}

// Every reader of a front matter goes through Cut, which takes the line ends of each system: a reader that looks for the
// fence itself misses it in a checkout of Windows.
func TestNoReaderCutsAFrontMatterItself(t *testing.T) {
	fence := regexp.MustCompile("(Cut|Prefix|Index|Split|SplitN)\\(.*\"(\\\\n---|---\\\\n)")
	err := filepath.WalkDir("..", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") || filepath.Dir(p) == "." {
			return err
		}
		b, err := os.ReadFile(p)
		for i, l := range strings.Split(string(b), "\n") {
			if fence.MatchString(l) && !strings.Contains(l, "keep.LF(") {
				t.Errorf("%s:%d looks for the fence itself: %s; remedy: take keep.Cut", filepath.ToSlash(p), i+1, strings.TrimSpace(l))
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

// The tree of the text itself brings its comments along: none of them is written twice, and one of a key that moves stays where it was.
func TestNoCommentComesTwice(t *testing.T) {
	const from = "a: {x: 1} # one\nb: [1, 2] # two\n# three\nc: 3 # four\nm:\n  d: 4\n"
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(from), &doc); err != nil {
		t.Fatal(err)
	}
	m := doc.Content[0]
	m.Content[1].Content[1].Value = "2"
	m.Content[3].Content[1].Value = "5"
	k, v := m.Content[4], m.Content[5]
	m.Content = append(m.Content[:4:4], m.Content[6:]...)
	in := m.Content[5]
	in.Content = append(in.Content, k, v)
	const want = "a: {x: 2} # one\nb: [1, 5] # two\n# three\n# four\nm:\n  d: 4\n  c: 3\n"
	if got, err := YAML([]byte(from), &doc); err != nil || string(got) != want {
		t.Errorf("%v\n%s\nwant\n%s", err, got, want)
	}
}

// A block of code by the rule of Markdown: its first line holds no more of its marks, and as many of them, alone on a line, end it.
func TestFence(t *testing.T) {
	for name, c := range map[string]string{
		"a block":                     "0 a\n1 ```go\n1 # x\n1 ```\n0 b",
		"a code span at the start":    "0 ```se state``` prints it.\n0 # x",
		"tildes":                      "1 ~~~\n1 ```\n1 ~~~\n0 b",
		"tildes with a mark behind":   "1 ~~~ a ` b\n1 x\n1 ~~~\n0 b",
		"a longer one with one in it": "1 ````md\n1 ```\n1 x\n1 ```\n1 `````\n0 b",
		"an end with words is none":   "1 ```\n1 ``` go\n1 ```  \n0 b",
		"nobody closed it":            "1 ```\n1 a\n1 b",
		"on the line of a bullet":     "1 - ```sh\n1   run\n1   ```\n0 b",
		"a bullet never ended":        "1 - ```sh\n1   run\n1 \n0 ## Part\n1 ```\n1 x\n1 ```",
		"in a deeper item":            "0 - a\n1   - ```\n1     run\n0   more",
		"at a number":                 "1 1. ~~~\n1    run\n1    ~~~\n0 b",
		"two marks":                   "0 ``\n0 a",
		"in a list, on Windows":       "0 - a\r\n1   ```\r\n1   x\r\n1   ```\r\n0 b\r\n",
	} {
		var f Fence
		for i, l := range strings.SplitAfter(c, "\n") {
			if l != "" && f.In(l[2:]) != (l[0] == '1') {
				t.Errorf("%s, line %d: %q", name, i+1, l)
			}
		}
	}
}

// Which items of a list are the same ones: those of the longest common row stay with their comments, as many new as old between two of
// them are the same items changed, and any other new item comes behind the one before it. A comment above an item stays where it is.
func TestTheItemsOfAListThatStay(t *testing.T) {
	const from = "l:\n  # A\n  - a # 1\n  # B\n  - b # 2\n  - a # 3\n  # C\n  - c # 4\n"
	for _, c := range []struct{ name, to, want string }{
		{"added on top", "[z, a, b, a, c]", "l:\n  # A\n  - z\n  - a # 1\n  # B\n  - b # 2\n  - a # 3\n  # C\n  - c # 4\n"},
		{"added between two", "[a, b, z, a, c]", "l:\n  # A\n  - a # 1\n  # B\n  - b # 2\n  - z\n  - a # 3\n  # C\n  - c # 4\n"},
		{"added at the end, twice the same", "[a, b, a, c, c]", "l:\n  # A\n  - a # 1\n  # B\n  - b # 2\n  - a # 3\n  # C\n  - c # 4\n  - c\n"},
		{"the first of two gone", "[b, a, c]", "l:\n  # A\n  # 1\n  # B\n  - b # 2\n  - a # 3\n  # C\n  - c # 4\n"},
		{"the second of two gone", "[a, b, c]", "l:\n  # A\n  - a # 1\n  # B\n  - b # 2\n  # 3\n  # C\n  - c # 4\n"},
		{"both of two gone", "[b, c]", "l:\n  # A\n  # 1\n  # B\n  - b # 2\n  # 3\n  # C\n  - c # 4\n"},
		{"the last moved to the top", "[c, a, b, a]", "l:\n  # A\n  - c\n  - a # 1\n  # B\n  - b # 2\n  - a # 3\n  # C\n  # 4\n"},
		{"the first moved to the end", "[b, a, c, a]", "l:\n  # A\n  # 1\n  # B\n  - b # 2\n  - a # 3\n  # C\n  - c # 4\n  - a\n"},
		{"two changed places", "[b, a, a, c]", "l:\n  # A\n  # 1\n  # B\n  - b # 2\n  - a # 3\n  - a\n  # C\n  - c # 4\n"},
		{"one changed", "[a, z, a, c]", "l:\n  # A\n  - a # 1\n  # B\n  - z # 2\n  - a # 3\n  # C\n  - c # 4\n"},
		{"one changed, one added", "[a, y, z, a, c]", "l:\n  # A\n  - a # 1\n  # B\n  # 2\n  - y\n  - z\n  - a # 3\n  # C\n  - c # 4\n"},
		{"all others", "[x, y]", "l:\n  # A\n  # 1\n  # B\n  # 2\n  # 3\n  # C\n  # 4\n  - x\n  - y\n"},
	} {
		got, err := YAML([]byte(from), tree(t, "l: "+c.to))
		if err != nil || string(got) != c.want {
			t.Errorf("%s: %v\n%q\nwant\n%q", c.name, err, got, c.want)
		}
	}
}

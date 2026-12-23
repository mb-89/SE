// Package wild writes the texts that a person may have in a file of SE, from pieces that made trouble: blocks of code at a bullet, quoted
// marks, anchors, comments, line ends of Windows. The same seed gives the same texts. A test then checks what must always hold:
// nothing that the person wrote is gone or stands elsewhere, and what SE wrote is read back.
package wild

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
)

// Maker writes texts. Said holds the lines of the person in the text begun last (Begin), in their order.
type Maker struct {
	*rand.Rand
	Said    []string
	n       int
	anchors []string
}

// New gives the maker of a seed.
func New(seed uint64) *Maker { return &Maker{Rand: rand.New(rand.NewPCG(seed, 1))} }

// Begin begins a new text.
func (m *Maker) Begin() { m.Said, m.anchors = nil, nil }

// Say notes the lines of s as the person's and gives s.
func (m *Maker) Say(s string) string {
	m.Said = append(m.Said, strings.Split(strings.TrimSuffix(s, "\n"), "\n")...)
	return s
}

// Name gives a word that no other place of the texts has.
func (m *Maker) Name() string { m.n++; return fmt.Sprintf("w%d", m.n) }

func (m *Maker) of(pieces []string) string {
	s := pieces[m.IntN(len(pieces))]
	for strings.Contains(s, "@") {
		s = strings.Replace(s, "@", m.Name(), 1)
	}
	return m.Say(s)
}

// markdown gives the pieces of Markdown; each @ becomes a name.
func markdown() []string {
	return []string{
		"Words @.\n", "Words @.  \nMore @.\n", "\n", "\n\n", "## Part @\n", "### Part @\n", "## Twice\n", "# Top @\n",
		"- a @\n  - b @\n", "- ```sh\n  run @\n  ```\n", "- ```sh\n  no end @\n", "- a @\n\n  ```\n  code @\n  ```\n", "1. ~~~\n   run @\n   ~~~\n",
		"```go\n## no part @\n```\n", "````md\n```\n## quoted @\n```\n````\n", "~~~\n```\n@\n~~~\n", "```go test``` runs @\n",
		"| a | b |\n|---|---|\n| @ | |\n", "> ## quote @\n", "    ## code @\n", "\ttab @\n", "---\n", "<!-- @ -->\n", "@: a word: another\n", "* * *\n",
	}
}

// Markdown gives up to six pieces of Markdown; own are the lines of SE's own form that a person may write there too.
func (m *Maker) Markdown(own ...string) string {
	out := ""
	for range m.IntN(7) {
		if len(own) > 0 && m.IntN(5) == 0 {
			out += m.of(own)
			continue
		}
		out += m.of(markdown())
	}
	return out
}

// yamls gives the pieces of a YAML map.
func yamls() []string {
	return []string{
		"# note @\n", "\n", "  # deeper @\n", "@: word\n", "@: 'a: b'\n", "@: \"two\n  lines @\"\n", "@: |\n  text @\n\n  # no note @\n", "@: >-\n  text @\n  more\n",
		"@:\n- a @\n# between @\n- b @\n", "@:\n    x: 1\n\n    # deep @\n    y: [a,\n      b]\n", "@: {a: 1, b: [x]}\n", "\"@\": 2026-12-23\n", "@:\n", "@: ~\n", "@: [ ]\n",
		"@:\n  - x: 1 \n    y: 2\n\n  - x: @\n",
	}
}

// YAML gives up to five entries and notes of a map, at the first column.
func (m *Maker) YAML() string {
	out := ""
	for range m.IntN(6) {
		switch k := m.IntN(40); {
		case k < 3:
			a := m.Name()
			m.anchors = append(m.anchors, a)
			out += m.Say(fmt.Sprintf("%s: &%s [F1, F2] \n", m.Name(), a))
		case k < 6 && len(m.anchors) > 0:
			out += m.Say(fmt.Sprintf("%s: *%s\n", m.Name(), m.anchors[m.IntN(len(m.anchors))]))
		default:
			out += m.of(yamls())
		}
	}
	return out
}

// Broken gives an entry that SE need not understand: it may refuse the file, and must not end or lose a word.
func (m *Maker) Broken() string {
	return m.of([]string{"@: &x [F1, *x]\n", "@: *nowhere\n", "? @\n: x\n", "<<: {@: 1}\n", "@: 'open\n", "\t@: x\n", "...\n", "word @\n", "@: !!binary x\n", "- @\n"})
}

// Form gives the text with the line ends of Windows or with those of both systems, with a mark of the byte order, or with no end of line
// at its end.
func (m *Maker) Form(s string) string {
	ends := m.IntN(4) // 0: Windows, 1: both, else: Linux
	var out strings.Builder
	for _, l := range strings.SplitAfter(s, "\n") {
		if strings.HasSuffix(l, "\n") && (ends == 0 || ends == 1 && m.IntN(2) == 0) {
			l = l[:len(l)-1] + "\r\n"
		}
		out.WriteString(l)
	}
	s = out.String()
	if m.IntN(4) == 0 {
		s = strings.TrimSuffix(strings.TrimSuffix(s, "\n"), "\r")
	}
	if m.IntN(4) == 0 {
		s = "\ufeff" + s
	}
	return s
}

// Lost gives the first line of said that does not stand in the text, at its place among the others; "" when all are there.
func Lost(said []string, text string) (string, bool) {
	at := 0
	lines := strings.Split(strings.TrimPrefix(text, "\ufeff"), "\n")
	for _, s := range said {
		for at < len(lines) && strings.TrimSuffix(lines[at], "\r") != s {
			at++
		}
		if at == len(lines) {
			return s, true
		}
		at++
	}
	return "", false
}

// Changed says what a writer did to the lines said when it made now from old: one is gone, stands elsewhere or has another line end, or
// a file with the line ends of one system has those of both. "" for nothing.
func Changed(said []string, old, now string) string {
	if l, lost := Lost(said, now); lost {
		return fmt.Sprintf("the line %q is gone", l)
	}
	if mixed(now) && !mixed(old) {
		return "the file has line ends of both kinds"
	}
	was := strings.SplitAfter(strings.TrimPrefix(old, "\ufeff"), "\n")
	at, next, name := 0, 0, regexp.MustCompile(`w[0-9]`) // see Name
	is := strings.SplitAfter(strings.TrimPrefix(now, "\ufeff"), "\n")
	for _, s := range said {
		if !name.MatchString(s) { // it may stand in the text of SE too
			continue
		}
		for at < len(was) && strings.TrimRight(was[at], "\r\n") != s {
			at++
		}
		for next < len(is) && strings.TrimRight(is[next], "\r\n") != s {
			next++
		}
		if at == len(was) || next == len(is) {
			return fmt.Sprintf("the line %q is not found", s)
		}
		if strings.HasSuffix(was[at], "\n") && was[at] != is[next] {
			return fmt.Sprintf("the line %q is now %q", was[at], is[next])
		}
	}
	return ""
}

// mixed says whether a text has line ends of both kinds.
func mixed(s string) bool {
	n := strings.Count(s, "\r\n")
	return n > 0 && n < strings.Count(s, "\n")
}

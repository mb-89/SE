// Package keep writes a changed file so that only the change is written: what a person wrote around the fields stays, byte
// for byte and at its place. Every writer of SE that reads a file into fields and writes it again goes through it. Where
// a change cannot be written so, nothing is written and the error names the lines.
package keep

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ErrChanged says that the file is no longer the one the change was made from.
var ErrChanged = errors.New("the file changed since SE read it; nothing is written")

// Lost says which lines a change cannot keep.
type Lost struct {
	Lines []Line
	Cause string
}

// Line is one line of a text, by its number from 1.
type Line struct {
	N    int
	Text string
}

// Below gives l for a text that stands n lines deeper in its file.
func (l Lost) Below(n int) Lost {
	l.Lines = slices.Clone(l.Lines)
	for i := range l.Lines {
		l.Lines[i].N += n
	}
	return l
}

func (l Lost) Error() string {
	at := ""
	for i, x := range l.Lines {
		at += fmt.Sprintf("%sline %d: %s", []string{"; ", " ("}[max(0, 1-i)], x.N, x.Text)
	}
	if at != "" {
		at += ")"
	}
	return l.Cause + at + "; nothing is written: change these lines by hand"
}

// updater is the part of the files port that changes a file under its lock.
type updater interface {
	Update(path, by string, change func(old []byte) ([]byte, error)) error
}

// Replace writes now at p while the file there is still was, the bytes that the change was made from; nil: no file is
// there, or an empty one.
// Else it gives ErrChanged and writes nothing.
func Replace(f updater, p, by string, was, now []byte) error {
	return f.Update(p, by, func(is []byte) ([]byte, error) {
		if !bytes.Equal(is, was) {
			return nil, ErrChanged
		}
		if now == nil {
			now = []byte{} // an empty file, not "no change"
		}
		return now, nil
	})
}

// Front is a Markdown file cut at its front matter. The parts together are the file.
type Front struct {
	Open  string // the line ---, with a mark of the byte order before it
	Head  string // the YAML, with its last line end
	Close string // the line that ends the front matter, with all that stands on it
	Body  string
}

// Cut cuts a Markdown file at its front matter; ok says whether it has one. Without one, Body is the whole file.
func Cut(b []byte) (f Front, ok bool) {
	lines := split(string(b))
	if len(lines) < 2 || strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(lines[0], BOM), "\n"), "\r") != "---" {
		return Front{Body: string(b)}, false
	}
	for i := 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "---") {
			return Front{lines[0], strings.Join(lines[1:i], ""), lines[i], strings.Join(lines[i+1:], "")}, true
		}
	}
	return Front{Body: string(b)}, false
}

// BOM is the mark of the byte order, which some editors on Windows put before a text.
const BOM = "\ufeff"

// Bytes gives the file of the parts.
func (f Front) Bytes() []byte { return []byte(f.Open + f.Head + f.Close + f.Body) }

// LF gives a text with the line ends of a YAML value.
func LF(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

// Plain gives a text for a reader: with those line ends, and without a mark of the byte order.
func Plain(s string) string { return LF(strings.TrimPrefix(s, BOM)) }

// EOL gives the line end of a text: that of its first line, "\n" for a text without one.
func EOL(s string) string {
	if i := strings.IndexByte(s, '\n'); i > 0 && s[i-1] == '\r' {
		return "\r\n"
	}
	return "\n"
}

// Like gives a text of SE with the line ends of the file it goes into.
func Like(file, s string) string {
	if EOL(file) == "\n" {
		return s
	}
	return strings.ReplaceAll(LF(s), "\n", "\r\n")
}

// split cuts a text into its lines, each with its line end; the last one may have none.
func split(s string) []string { return slices.Collect(strings.Lines(s)) }

func numbered(i int, line string) Line { return Line{i + 1, strings.TrimSpace(line)} }

// Set gives the YAML map old with the texts set, each a key and its value. A key that is new comes behind the one set before it, the
// first at the end.
func Set(old []byte, texts ...[2]string) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(old, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, Lost{Cause: "the text is no YAML map"}
	}
	m := doc.Content[0]
	at := len(m.Content)
	for _, kv := range texts {
		v := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: kv[1]}
		i := 0
		for i < len(m.Content) && m.Content[i].Value != kv[0] {
			i += 2
		}
		if i < len(m.Content) {
			m.Content[i+1], at = v, i+2
			continue
		}
		m.Content = slices.Insert(m.Content, at, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: kv[0]}, v)
		at += 2
	}
	return YAML(old, &doc)
}

// Fence follows the blocks of code of a Markdown text, line by line. The zero value stands outside one.
type Fence struct {
	mark string
	in   int // where the text of the item begins on whose line the block opened: a text left of it ends the item, and the block with it
	n    int // the lines taken
	at   int // the line that opened the block
}

// Open gives the line, from 1, of the block that is open; 0 for none.
func (f *Fence) Open() int {
	if f.mark == "" {
		return 0
	}
	return f.at
}

// bullets are the marks of a list before a text: a block of code can begin on their line.
var bullets = regexp.MustCompile(`^(?:(?:[-*+]|\d+[.)])[ \t]+)+`)

// In takes the next line and says whether it belongs to a block of code, as its first and last line do. A line such as "```go test```
// runs it" opens none: a block of ` has no more of them on its first line.
func (f *Fence) In(line string) bool {
	f.n++
	line = strings.TrimRight(strings.TrimPrefix(line, BOM), " \t\r\n")
	l := strings.TrimLeft(line, " \t")
	in := len(line) - len(l) + 3*strings.Count(line[:len(line)-len(l)], "\t")
	if f.mark != "" && l != "" && in < f.in {
		f.mark = ""
	}
	bullet := len(bullets.FindString(l))
	if f.mark == "" {
		l = l[bullet:]
	}
	c := byte('`')
	if strings.HasPrefix(l, "~") {
		c = '~'
	}
	n := 0
	for n < len(l) && l[n] == c {
		n++
	}
	if f.mark != "" {
		if n == len(l) && strings.HasPrefix(l, f.mark) {
			f.mark = ""
		}
		return true
	}
	if n >= 3 && (c == '~' || !strings.Contains(l[n:], "`")) {
		f.mark, f.in, f.at = l[:n], 0, f.n
		if bullet > 0 {
			f.in = in + bullet
		}
		return true
	}
	return false
}

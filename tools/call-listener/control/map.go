// serves: F60

// Package control ties the call listener to the work: the tasks that start and stop it from the editor (F60.e), and the
// mapping of what was said in the call to the open items (F60.f). It is plain text work, the same on every system.
package control

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
)

// Tasks are the tasks for VS Code, to put into the user tasks of the editor.
//
//go:embed tasks.json
var Tasks string

// Fault is an error of the mapping: its ID, what is wrong, and what helps.
type Fault struct{ ID, What, Remedy string }

func (f Fault) Error() string { return f.What }

// The errors of the mapping (DEC-U81).
const (
	errUsage      = "call-listener.map-usage"
	errUnreadable = "call-listener.input-unreadable"
	errItems      = "call-listener.items-bad"
	errNone       = "call-listener.items-empty"
)

// Item is an open review comment or an open item of the work.
type Item struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

// Passage is a sentence, or a part of one, of what was said. N counts from 1. Why says how it came to its item: the person
// named the item, its words are those of the item, or it follows a passage of the item.
type Passage struct {
	N    int    `json:"n"`
	Text string `json:"text"`
	Why  string `json:"why,omitempty"`
}

// The ways a passage comes to an item.
const (
	named   = "named"
	byWords = "words"
	follows = "follows"
)

// Said is what was said of one item. The draft begins the answer (draft).
type Said struct {
	ID       string    `json:"id"`
	Passages []Passage `json:"passages"`
	Draft    string    `json:"draft"`
}

// Mapping is what the call says of the items. An item in Silent has no passage, and a passage in Unmapped has no item.
type Mapping struct {
	Items    []Said    `json:"items"`
	Silent   []string  `json:"silent"`
	Unmapped []Passage `json:"unmapped"`
}

// Run is the word map: it reads the items and the transcript, each a path or - for the input, and writes the mapping as
// JSON. silent says whether an item has no passage.
func Run(args []string, stdin io.Reader, stdout io.Writer) (silent bool, err error) {
	if len(args) != 2 || args[0] == "-" && args[1] == "-" {
		return false, Fault{errUsage, "map takes the items and the transcript, each a file, or - for one of them from the input",
			"se tool call-listener map <items.json> <transcript.txt>"}
	}
	var in [2][]byte
	for i, p := range args {
		if p == "-" {
			in[i], err = io.ReadAll(stdin)
		} else {
			in[i], err = os.ReadFile(p)
		}
		if err != nil {
			return false, Fault{errUnreadable, p + " cannot be read: " + err.Error(), "check the path"}
		}
	}
	const form = `give a list such as [{"id":"RC1","text":"..."}]`
	var items []Item
	switch err := json.Unmarshal([]byte(strings.TrimPrefix(string(in[0]), "\ufeff")), &items); {
	case err != nil:
		return false, Fault{errItems, "the items are no JSON list of id and text: " + err.Error(), form}
	case len(items) == 0:
		return false, Fault{errNone, "the list of items is empty", form}
	}
	for i, it := range items {
		if strings.TrimSpace(it.ID) == "" || strings.TrimSpace(it.Text) == "" {
			return false, Fault{errItems, fmt.Sprintf("the items are no JSON list of id and text: item %d lacks one of them", i+1), form}
		}
	}
	m := Map(items, string(in[1]))
	e := json.NewEncoder(stdout)
	e.SetIndent("", "  ")
	e.SetEscapeHTML(false)
	return len(m.Silent) > 0, e.Encode(m)
}

// Map gives each passage of the transcript to one item: the one it names, else the one with which it shares the most words,
// two at least, else the one of the passage before it.
func Map(items []Item, transcript string) Mapping {
	m := Mapping{Items: []Said{}, Silent: []string{}, Unmapped: []Passage{}}
	of := make([][]Passage, len(items))
	content := make([]map[string]bool, len(items))
	for i, it := range items {
		content[i] = contentWords(it.Text)
	}
	now := -1 // the item that the talk is about
	for n, text := range split(transcript) {
		p := Passage{N: n + 1, Text: text}
		if i := namedItem(items, text); i >= 0 {
			now, p.Why = i, named
		} else if i := likest(content, contentWords(text), now); i >= 0 {
			now, p.Why = i, byWords
		} else if now >= 0 {
			p.Why = follows
		}
		if now < 0 {
			m.Unmapped = append(m.Unmapped, p)
			continue
		}
		of[now] = append(of[now], p)
	}
	for i, it := range items {
		if len(of[i]) == 0 {
			m.Silent = append(m.Silent, it.ID)
			continue
		}
		m.Items = append(m.Items, Said{ID: it.ID, Passages: of[i], Draft: draft(of[i])})
	}
	return m
}

// draft gives the passage that begins the answer: in a talk the result comes at the end. A question, and a word or two such
// as "good", is no result while there is another.
func draft(ps []Passage) string {
	for _, p := range slices.Backward(ps) {
		if !strings.HasSuffix(p.Text, "?") && len(strings.Fields(p.Text)) > 2 {
			return p.Text
		}
	}
	return ps[len(ps)-1].Text
}

// likest gives the item that shares the most words with a passage, -1 when none shares two. Of several it is the one that
// the talk is about now, then the first.
func likest(content []map[string]bool, said map[string]bool, now int) int {
	best, most := -1, 1
	for i, c := range content {
		n := 0
		for w := range said {
			if c[w] {
				n++
			}
		}
		if n > most || n == most && best >= 0 && i == now {
			best, most = i, n
		}
	}
	return best
}

// longest is the most words of a passage: some dictation apps write no full stop.
const longest = 40

// split cuts a transcript into passages: at a line break, and at a full stop, a question mark or an exclamation mark before
// a space or the end.
func split(text string) []string {
	text = strings.ReplaceAll(strings.TrimPrefix(text, "\ufeff"), "\r\n", "\n")
	var out []string
	add := func(s string) {
		for part := range slices.Chunk(strings.Fields(s), longest) {
			out = append(out, strings.Join(part, " "))
		}
	}
	for _, line := range strings.Split(text, "\n") {
		from := 0
		for i, r := range line {
			if strings.ContainsRune(".?!", r) && (i+1 == len(line) || line[i+1] == ' ' || line[i+1] == '\t') {
				add(line[from : i+1])
				from = i + 1
			}
		}
		add(line[from:])
	}
	return out
}

// fold gives the words of a text for a comparison: small letters, ä as ae, and nothing but letters and digits.
func fold(text string) []string {
	text = strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss").Replace(strings.ToLower(text))
	return strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// contentWords gives the words of a text that say what it is about.
func contentWords(text string) map[string]bool {
	out := map[string]bool{}
	for _, w := range fold(text) {
		if len([]rune(w)) >= 3 && !slices.Contains(stopWords(), w) {
			out[w] = true
		}
	}
	return out
}

// namedItem gives the item that a passage names by its ID, however it is spoken ("RC 1", "R C 1"), or by its place in the
// list ("comment two", "Punkt 2"); -1 for none.
func namedItem(items []Item, text string) int {
	words := fold(text)
	for i, it := range items {
		id := strings.Join(fold(it.ID), "")
		if !strings.ContainsFunc(id, unicode.IsLetter) || !strings.ContainsFunc(id, unicode.IsDigit) && len(id) < 4 {
			continue // a bare number, or a short word such as A, is in many sentences
		}
		for from := range words {
			joined := ""
			for _, w := range words[from:] {
				if joined += w; joined == id {
					return i
				}
				if !strings.HasPrefix(id, joined) {
					break
				}
			}
		}
	}
	for i := 0; i+1 < len(words); i++ {
		if slices.Contains(referenceWords(), words[i]) {
			if n := number(words[i+1]); n >= 1 && n <= len(items) {
				return n - 1
			}
		}
	}
	return -1
}

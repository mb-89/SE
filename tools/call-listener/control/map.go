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
	"regexp"
	"slices"
	"strconv"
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
// named the item, its words are those of the item, or it follows a passage of the item. Also has the other items that it names: a
// passage goes to the one named last.
type Passage struct {
	N    int      `json:"n"`
	Text string   `json:"text"`
	Why  string   `json:"why,omitempty"`
	Also []string `json:"also,omitempty"`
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

// Map gives each passage of the transcript to one item: the one it names last, else the one with which it shares the most words,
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
		if i, also := namedItem(items, text); i >= 0 {
			now, p.Why, p.Also = i, named, also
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
	return strings.FieldsFunc(folded(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func folded(text string) string {
	return strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss").Replace(strings.ToLower(text))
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

// word is a word of a passage as fold gives it.
type word struct {
	text string
	mark string // the mark of a number, which stands between this word and the one before it: the point in 3.1 and in 1.500
	cut  bool   // a comma or a semicolon stands before it: no name goes on there
}

var wordForm = regexp.MustCompile(`[\p{L}\p{Nd}]+`)

// spoken gives the words of a passage. A point between two digits is a mark. A comma is one only in a number such as 10,500 or
// 500,50, with three digits behind it or fewer: "2626,2627" are two numbers. An apostrophe is one as in 10'500.
func spoken(text string) (out []word) {
	text = folded(text)
	end := 0
	for _, at := range wordForm.FindAllStringIndex(text, -1) {
		w, between := word{text: text[at[0]:at[1]]}, text[end:at[0]]
		switch {
		case between == "." && end > 0 && digit(text[end-1]) && digit(w.text[0]),
			slices.Contains([]string{",", "'", "’"}, between) && end > 0 && isNumber(out[len(out)-1].text) && len(out[len(out)-1].text) <= 3 && isNumber(w.text) && len(w.text) == 3:
			w.mark = between
		case between == "," && end > 0 && isNumber(out[len(out)-1].text) && isNumber(w.text) && len(w.text) <= 2:
			w.mark = between
		default:
			w.cut = strings.ContainsAny(between, ",;")
		}
		out, end = append(out, w), at[1]
	}
	return out
}

func digit(c byte) bool { return '0' <= c && c <= '9' }

func isNumber(s string) bool {
	return s != "" && !strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' })
}

// keyOf gives an ID as its words with nothing between them but the points in its numbers: req3.1 for REQ-3.1. An ID that is a
// number, such as #2626 or owner/name#2626, is the number.
func keyOf(id string) string {
	if n := strings.TrimSpace(id[strings.LastIndex(id, "#")+1:]); isNumber(n) {
		return n
	}
	key := ""
	for _, w := range spoken(id) {
		key += w.mark + w.text
	}
	return key
}

func hasLetter(key string) bool { return strings.ContainsFunc(key, unicode.IsLetter) }

// countsAlone says whether the key of an ID names its item with no word such as "comment" before it: it has a letter and a digit,
// or four letters, or it is a number with three digits or two points. Any other one is in many sentences.
func countsAlone(key string) bool {
	if hasLetter(key) {
		return strings.ContainsFunc(key, unicode.IsDigit) || len(key) >= 4
	}
	return len(key) >= 3 && isNumber(key) || strings.Count(key, ".") >= 2
}

// inLargerNumber says whether the word at is a part of a larger number that is written with spaces, as 500 in "1 500" and in
// "500 000". named says that the word before it belongs to the name of an item.
func inLargerNumber(items []Item, words []word, at int, named bool) bool {
	digits := func(i, least int) bool {
		return i >= 0 && i < len(words) && len(words[i].text) >= least && len(words[i].text) <= 3 && isNumber(words[i].text)
	}
	if !digits(at, 3) {
		return false
	}
	before := !named && !words[at].cut && digits(at-1, 1)
	after := digits(at+1, 3) && !words[at+1].cut && !slices.ContainsFunc(items, func(it Item) bool { return keyOf(it.ID) == words[at+1].text })
	return before || after
}

// namedItem gives the item that a passage names, -1 for none; of several the last one, and in also the IDs of the others, each
// once. A passage names an item by its ID, however it is spoken ("RC 1", "R C 1", "#2626"), or by its place in the list
// ("comment two", "Punkt 2"). After a word such as "comment" an ID comes before a place, and a list whose IDs are all numbers
// has no places.
func namedItem(items []Item, text string) (last int, also []string) {
	words := spoken(text)
	isID := func(w word) bool {
		return slices.ContainsFunc(items, func(it Item) bool { return keyOf(it.ID) == w.text })
	}
	for i := 1; i < len(words); i++ { // "500,501" is one number, but for a list that has both
		if w := &words[i]; w.mark == "," && isID(words[i-1]) && isID(*w) {
			w.mark, w.cut = "", true
		}
	}
	var met []int
	to := 0 // the end of the name before
	for from := 0; from < len(words); {
		i, n := idAt(items, words[from:])
		called := from > 0 && !words[from].cut && refers(words[from-1].text) && !(from > 1 && pointed(words[from-2].text, words[from-1].text))
		if n == 1 && !called && inLargerNumber(items, words, from, from == to) { // "issue 500 100 users" is issue 500
			n = 0
		}
		if n == 0 && from+1 < len(words) && !words[from+1].cut && !(from > 0 && pointed(words[from-1].text, words[from].text)) {
			if _, id := idAt(items, words[from+1:]); id == 0 {
				if i, n = afterReference(items, words[from].text, words[from+1:]); n > 0 {
					n++
				}
			}
		}
		if n == 0 {
			from++
			continue
		}
		met, from, to = append(met, i), from+n, from+n
	}
	if len(met) == 0 {
		return -1, nil
	}
	last = met[len(met)-1]
	for _, i := range met {
		if i != last && !slices.Contains(also, items[i].ID) {
			also = append(also, items[i].ID)
		}
	}
	return last, also
}

// idAt gives the item whose ID the words begin with, and how many words the ID takes, 0 for none; of two the longer one, so
// "RC 1 2" is RC12, and then the one with the same points. A name ends where a number ends: "REQ 3.2" is not REQ-3.
func idAt(items []Item, words []word) (item, taken int) {
	exact := false
	if words[0].mark != "" {
		return 0, 0
	}
	for i, it := range items {
		key := keyOf(it.ID)
		if !countsAlone(key) {
			continue
		}
		joined := ""
		for n := 0; n < len(words) && len(joined) < len(key) && !(n > 0 && words[n].cut); n++ {
			w := words[n]
			if n > 0 && n+1 < len(words) && isPoint(w.text) && digit(joined[len(joined)-1]) && digit(words[n+1].text[0]) { // "REQ 3 point 1"
				n++
				w = word{text: words[n].text, mark: "."}
			}
			joined += w.mark + w.text
			if n+1 < len(words) && words[n+1].mark != "" {
				continue
			}
			same := joined == key
			if (same || hasLetter(key) && joined == strings.ReplaceAll(key, ".", "")) && (n+1 > taken || n+1 == taken && same && !exact) {
				item, taken, exact = i, n+1, same
			}
		}
	}
	return item, taken
}

// afterReference gives the item that the words name after the word ref: by its ID, else by its place in the list. taken is how
// many words the name takes, 0 for none.
func afterReference(items []Item, ref string, words []word) (item, taken int) {
	place := slices.Contains(referenceWords(), ref)
	if !place && !slices.Contains(issueWords(), ref) {
		return 0, 0
	}
	said, taken := words[0].text, 1
	for ; taken < len(words) && words[taken].mark != ""; taken++ {
		said += words[taken].mark + words[taken].text
	}
	n := number(said) // 0 for a number with a mark in it
	for i, it := range items {
		if key := keyOf(it.ID); key == said || n > 0 && key == strconv.Itoa(n) {
			return i, taken
		}
	}
	// "comment 3" in a list with the numbers 1, 2 and 5 means one that is not in the list
	if place && n >= 1 && n <= len(items) && slices.ContainsFunc(items, func(it Item) bool { return hasLetter(keyOf(it.ID)) }) {
		return n - 1, taken
	}
	return 0, 0
}

package retro

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The prose of the repository (F22.g, F32.b): what a program can find of a fact with two homes. The review agent reads the texts
// themselves and judges; this gives it the places where it starts. Everything here is a pure function of the files.

// Twice is a sentence that stands in more than one file, with each place.
type Twice struct {
	Text   string
	Places []string
}

// Told is a sentence that gives the number of what stands right below it. Says and Has differ once the two are out of step.
type Told struct {
	Place, Text string
	Says, Has   int
}

// Prose is what the measure found.
type Prose struct {
	Twice []Twice
	Told  []Told
}

// twiceWords is the length from which a sentence says a fact: a shorter one is a form, such as "None found".
const twiceWords = 8

// Texts gives the prose of the files: the sentences of each Markdown file, and those of the comments and the messages of the
// product's Go code. First the counts that are wrong today, and the sentences with the most homes.
func Texts(files map[string][]byte, ignore []string) Prose {
	var out Prose
	in, order := map[string]*Twice{}, []string{}
	for _, p := range slices.Sorted(maps.Keys(files)) {
		b := files[p]
		if skipped(p, ignore) || Generated(b) || len(b) > 1<<20 {
			continue
		}
		var ps []passage
		switch {
		case path.Ext(p) == ".md":
			var told []Told
			ps, told = passages(string(b))
			for _, t := range told {
				t.Place = p + t.Place
				out.Told = append(out.Told, t)
			}
		case path.Ext(p) == ".go" && !strings.HasSuffix(p, "_test.go"):
			ps = spoken(p, b)
		}
		here := map[string]bool{}
		for _, x := range ps {
			for _, s := range sentences(x.text) {
				key := strings.ToLower(strings.Join(proseWord.FindAllString(s, -1), " "))
				if min(strings.Count(key, " ")+1, len(strings.Fields(s))) < twiceWords || here[key] { // the parts of a path are no words
					continue
				}
				here[key] = true
				if in[key] == nil {
					in[key], order = &Twice{Text: s}, append(order, key)
				}
				in[key].Places = append(in[key].Places, p+":"+strconv.Itoa(x.line))
			}
		}
	}
	for _, k := range order {
		if len(in[k].Places) > 1 {
			out.Twice = append(out.Twice, *in[k])
		}
	}
	slices.SortStableFunc(out.Twice, func(a, b Twice) int { return cmp.Compare(len(b.Places), len(a.Places)) })
	slices.SortStableFunc(out.Told, func(a, b Told) int { return cmp.Compare(b.wrong(), a.wrong()) })
	return out
}

// wrong is 1 when the number is not the one below it.
func (t Told) wrong() int {
	if t.Says != t.Has {
		return 1
	}
	return 0
}

// passage is a stretch of text with the line where it starts.
type passage struct {
	line int
	text string
}

var (
	proseWord   = regexp.MustCompile(`[\p{L}\p{N}]+`)
	sentenceEnd = regexp.MustCompile(`[.!?]["')*_]*(\s+|$)`)
	itemStart   = regexp.MustCompile(`^( {0,3})([-*+]|\d+[.)])\s+`)
	countOf     = regexp.MustCompile(`(?i)(?:^|[\s(*])(\d{1,3}|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve)( [a-z-]+)? (?:[a-z]{2,}s|criteria|people)\b`)
	announces   = regexp.MustCompile(`(?i)\b(table|list|below|following|these)\b`)
	delimiter   = regexp.MustCompile(`^\s*\|?\s*:?-+:?\s*(\|\s*:?-+:?\s*)*\|?\s*$`)
)

// sentences parts a text into its sentences.
func sentences(text string) []string {
	text = strings.Join(strings.Fields(text), " ")
	var out []string
	for from := 0; from < len(text); {
		end := len(text)
		if m := sentenceEnd.FindStringIndex(text[from:]); m != nil {
			end = from + m[1]
		}
		out = append(out, strings.TrimSpace(text[from:end]))
		from = end
	}
	return out
}

// passages gives the paragraphs, the list items and the table cells of a Markdown text, without its front matter and its code, and each
// sentence that counts the list or the table below it. The place of such a one is only its line.
func passages(text string) (out []passage, told []Told) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	i := 0
	if len(lines) > 0 && lines[0] == "---" { // a field of an item repeats its form by intent
		if end := slices.Index(lines[1:], "---"); end >= 0 {
			i = end + 2
		}
	}
	var last passage // the paragraph above, when nothing else came in between
	below := 0       // the items or the rows of the list or the table that runs
	listed := false
	ends := func() {
		if below > 0 {
			if t, ok := counts(last, below); ok {
				told = append(told, t)
			}
			last = passage{}
		}
		below, listed = 0, false
	}
	var open *passage
	closes := func() {
		if open != nil {
			out = append(out, *open)
			if !listed {
				last = *open
			}
			open = nil
		}
	}
	for ; i < len(lines); i++ {
		l := lines[i]
		plain := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(plain, "```"), strings.HasPrefix(plain, "~~~"):
			closes()
			ends()
			last = passage{}
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), plain[:3]); i++ {
			}
		case plain == "":
			closes()
		case strings.HasPrefix(plain, "#"):
			closes()
			ends()
			last = passage{}
		case strings.HasPrefix(plain, "|"):
			closes()
			if !listed {
				below = 0
			}
			listed = true
			if delimiter.MatchString(l) {
				below = 0 // what stood above it is the header
				continue
			}
			below++
			for _, c := range strings.Split(strings.Trim(plain, "|"), "|") {
				out = append(out, passage{i + 1, c})
			}
		case itemStart.MatchString(l):
			closes()
			listed = true
			if itemStart.FindStringSubmatch(l)[1] == "" { // an item below an item is no item of the list
				below++
			}
			open = &passage{i + 1, itemStart.ReplaceAllString(l, "")}
		case open != nil:
			open.text += " " + plain
		default:
			if !strings.HasPrefix(l, "  ") { // a paragraph of its own, no more of the item
				ends()
			}
			open = &passage{i + 1, plain}
		}
	}
	closes()
	ends()
	return out, told
}

// counts gives the sentence of the paragraph p that says how many things stand below it: its last one.
func counts(p passage, below int) (Told, bool) {
	ss := sentences(p.text)
	if len(ss) == 0 {
		return Told{}, false
	}
	s := ss[len(ss)-1]
	m := countOf.FindStringSubmatch(s)
	if m == nil || !strings.HasSuffix(strings.TrimRight(s, "*_ "), ":") && !announces.MatchString(s) { // it counts something else
		return Told{}, false
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		n = slices.Index(strings.Fields("two three four five six seven eight nine ten eleven twelve"), strings.ToLower(m[1])) + 2
	}
	return Told{Place: ":" + strconv.Itoa(p.line), Text: s, Says: n, Has: below}, true
}

// spoken gives the comments and the text messages of a Go file.
func spoken(p string, b []byte) []passage {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, p, b, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	var out []passage
	for _, c := range f.Comments {
		out = append(out, passage{set.Position(c.Pos()).Line, c.Text()})
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if l, ok := n.(*ast.BasicLit); ok && l.Kind == token.STRING {
			if s, err := strconv.Unquote(l.Value); err == nil {
				out = append(out, passage{set.Position(l.Pos()).Line, s})
			}
		}
		return true
	})
	return out
}

// prose is the chapter of the overhaul for the review agent and for the person.
func (b *book) prose(p Prose) note {
	n := note{slug: "facts-in-two-places", title: "Facts in two places"}
	wrong := 0
	for _, t := range p.Told {
		wrong += t.wrong()
	}
	n.body = bluf(fmt.Sprintf("%s in more than one file, and %s from what stands below.", sentenceStart(count(len(p.Twice), "sentence stands", "sentences stand")),
		count(wrong, "count differs", "counts differ"))) +
		"A fact has one home, where it fits best. Every other place refers to it, or loses it. The review agent judges each row, and finds what other words hide.\n\n## The same sentence\n\n"
	var rows [][]string
	for _, t := range p.Twice {
		places := t.Places
		more := ""
		if len(places) > 4 {
			places, more = places[:4], fmt.Sprintf(" and %d more", len(places)-4)
		}
		var at []string
		for _, x := range places {
			at = append(at, code(x))
		}
		rows = append(rows, []string{cell(t.Text), strings.Join(at, ", ") + more})
	}
	if len(rows) == 0 {
		n.body += "No sentence stands in two files.\n"
	} else {
		n.body += b.table("same-sentence", []string{"Sentence", "Places"}, rows)
	}
	rows = nil
	for _, t := range p.Told {
		rows = append(rows, []string{code(t.Place), cell(t.Text), fmt.Sprint(t.Says), fmt.Sprint(t.Has)})
	}
	n.body += "\n## Counts of what stands below them\n\n"
	if len(rows) == 0 {
		n.body += "No text counts what it shows.\n"
	} else {
		n.body += b.table("counts", []string{"Place", "Sentence", "Says", "Below it"}, rows)
	}
	return n
}

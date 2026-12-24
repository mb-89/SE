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
	Twice  []Twice
	Told   []Told
	Unread []string // the files that are too large, or that do not parse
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
		if skipped(p, ignore) || Generated(b) {
			continue
		}
		if len(b) > 1<<20 {
			out.Unread = append(out.Unread, p)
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
			var ok bool
			if ps, ok = spoken(p, b); !ok {
				out.Unread = append(out.Unread, p)
			}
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
	kind := ""       // what runs: a table, or a list by its sign; "" for none
	head := false    // the table has its header already
	ends := func() {
		if below > 0 {
			if t, ok := counts(last, below); ok {
				told = append(told, t)
			}
			last = passage{}
		}
		below, kind, head = 0, "", false
	}
	starts := func(k string) {
		if kind != "" && kind != k { // another table or list stands right behind this one
			ends()
		}
		kind = k
	}
	from, open := 0, []string(nil) // the passage that runs: its line and its texts
	closes := func() {
		if open != nil {
			p := passage{from, strings.Join(open, " ")}
			out = append(out, p)
			if kind == "" {
				last = p
			}
			open = nil
		}
	}
	for ; i < len(lines); i++ {
		l := lines[i]
		plain := strings.TrimSpace(l)
		switch {
		case strings.HasPrefix(plain, "```") && !strings.Contains(plain[3:], "`"), strings.HasPrefix(plain, "~~~"):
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
			starts("table")
			if delimiter.MatchString(l) { // what stood above it is the header
				if head {
					below--
					ends()
					kind = "table"
				}
				below, head = 0, true
				continue
			}
			below++
			for _, c := range strings.Split(strings.Trim(plain, "|"), "|") {
				out = append(out, passage{i + 1, c})
			}
		case itemStart.MatchString(l):
			closes()
			if m := itemStart.FindStringSubmatch(l); m[1] == "" { // an item below an item is no item of the list
				starts("list " + strings.TrimLeft(m[2], "0123456789"))
				below++
			}
			from, open = i+1, []string{itemStart.ReplaceAllString(l, "")}
		case open != nil:
			open = append(open, plain)
		case kind == "" && strings.HasPrefix(l, "    "): // code
		default:
			if !strings.HasPrefix(l, "  ") { // a paragraph of its own, no more of the item
				ends()
			}
			from, open = i+1, []string{plain}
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

// spoken gives the comments and the text messages of a Go file; false when it does not parse.
func spoken(p string, b []byte) ([]passage, bool) {
	set := token.NewFileSet()
	f, err := parser.ParseFile(set, p, b, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, false
	}
	var out []passage
	for _, c := range f.Comments {
		out = append(out, passage{set.Position(c.Pos()).Line, c.Text()})
	}
	ast.Inspect(f, func(n ast.Node) bool {
		e, ok := n.(ast.Expr)
		if !ok {
			return true
		}
		s, whole := message(e)
		if s != "" {
			out = append(out, passage{set.Position(e.Pos()).Line, s})
		}
		return !whole
	})
	return out, true
}

// message gives the text of a string, also of one that + joins from parts, with <value> for each part that the program fills in.
// whole says that it has read all below e.
func message(e ast.Expr) (text string, whole bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			text, _ = strconv.Unquote(e.Value)
		}
		return text, true
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		a, _ := message(e.X)
		b, _ := message(e.Y)
		if a == "" && b == "" {
			return "", false
		}
		return cmp.Or(a, "<value>") + cmp.Or(b, "<value>"), true
	}
	return "", false
}

// prose is the chapter of the overhaul for the review agent and for the person.
func (b *book) prose(p Prose) note {
	n := note{slug: "facts-in-two-places", title: "Facts in two places"}
	wrong := 0
	for _, t := range p.Told {
		wrong += t.wrong()
	}
	n.body = bluf(fmt.Sprintf("%s in more than one file, and %s from what stands below.", sentenceStart(count(len(p.Twice), "sentence stands", "sentences stand")),
		count(wrong, "count may differ", "counts may differ"))) +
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
	if len(p.Unread) > 0 {
		n.body += "\nNot read, for they are too large or do not parse: " + strings.Join(p.Unread, ", ") + ".\n"
	}
	return n
}

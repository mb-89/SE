package shell

import (
	"errors"
	"slices"
	"strings"
)

// word is one word of a shell line: its text with the quotes removed, and what its quoted parts hold.
type word struct {
	text     string
	quoted   bool     // a part of the word is in single or double quotes
	dqDollar bool     // a `$` inside double quotes
	dqTick   bool     // a backtick inside double quotes
	newline  bool     // a quoted part holds a line break
	hereExp  bool     // an expanding here-string of PowerShell (`@"`)
	subs     []string // the lines of the substitutions in the word, which the shell runs
	slashDQ  bool     // a `\"` inside double quotes in PowerShell: a bash habit, the quote ends the string
}

// command is one simple command: its words in order.
type command []word

// line is a shell line split into simple commands, and what the split saw outside any command.
type line struct {
	commands []command
	maybe    []bool // of each command: Simple.Maybe
	simple   []Simple
	heredoc  bool // a `<<` here-document
}

// Simple is one simple command of a shell line: its raw words (quotes kept) and the raw targets of its redirects that
// write, with the operator of each (`>`, `>>`); Ends gives where each word ends in the line (in runes); Bodies are its
// here-documents; Piped says that the next command reads its output. Maybe: it stands in a branch of a case, or in a
// function that no other command of the line calls, so nobody knows whether it runs. A mark of a subshell has no words: Sub is 1 where a
// subshell starts, -1 where it ends.
type Simple struct {
	Words, Redirects []string
	Ops, Bodies      []string
	Ends             []int
	Sub              int
	Piped, Maybe     bool
}

// Split gives the simple commands of a line of bash as they are written.
func Split(s string) ([]Simple, error) {
	l, err := lex(s, false)
	return l.simple, err
}

// errUnparsed is the error of a line with an open quote, substitution or here-string.
var errUnparsed = errors.New("the command line cannot be parsed")

// errLong is the error of a line with more work than the guard does in the time that a call waits for it.
var errLong = errors.New("the command line has too much to read")

// The reader gives up at a line that nests deeper than maxNested, that has more than maxCommands, a command of more than maxWords, or that
// makes it read more than maxAgain runes again.
const (
	maxNested   = 100
	maxCommands = 1000
	maxWords    = 2000
	maxAgain    = 500_000
)

// lex splits a shell line into simple commands at `;`, `&`, `&&`, `|`, `||`, line breaks, parentheses and (in
// PowerShell) braces. Quotes, escapes and `$( )` stay inside a word, and so does `<( )`, whose commands come before the
// command that reads them. In bash the body of a here-document is skipped.
// It is ported from split of se/internal/checks/shell.go, with a PowerShell mode: the backtick escapes, `”` is a
// quote inside single quotes, `""` one inside double quotes, and `@"`/`@'` start a here-string.
func lex(s string, ps bool) (line, error) {
	var (
		out     line
		cur     command
		w       word
		b       strings.Builder
		raw     Simple
		op      string // the redirect that the next word belongs to
		start   int    // where the word starts
		i       int
		inWord  bool
		pending []delimiter
		readers []int // per pending here-document: the place in simple of the command that reads it
		in      blocks
		again   int // the runes that were read more than once
	)
	rs := []rune(s)
	end := func() {
		if !inWord {
			return
		}
		w.text = b.String()
		number := strings.Trim(w.text, "0123456789-") == ""
		switch text := string(rs[start:i]); {
		case strings.HasSuffix(op, "&") && len(op) > 1 && number: // `>&1`: the number of a stream is no word
		case op == "":
			raw.Words, raw.Ends = append(raw.Words, text), append(raw.Ends, i)
			cur = append(cur, w)
		default:
			if op[0] != '<' || op == "<>" {
				raw.Redirects, raw.Ops = append(raw.Redirects, text), append(raw.Ops, op)
			}
			cur = append(cur, w)
		}
		w, op, inWord = word{}, "", false
		b.Reset()
	}
	flush := func() {
		end()
		if len(cur) > 0 {
			out.commands = append(out.commands, cur)
			if !ps {
				in.read(cur, len(out.commands)-1, len(out.simple))
			}
		}
		if len(raw.Words)+len(raw.Redirects) > 0 {
			out.simple = append(out.simple, raw)
		}
		cur, raw, op = nil, Simple{}, ""
	}
	for ; i < len(rs); i++ {
		if again > maxAgain || len(out.simple) > maxCommands || len(cur) > maxWords {
			return out, errLong
		}
		if !inWord {
			start = i
		}
		r := rs[i]
		switch {
		case continued(rs, i, ps): // the shell takes it away
			i++
		case !ps && r == '\\' || ps && r == '`':
			if i+1 < len(rs) {
				i++
				b.WriteRune(rs[i])
			}
			inWord = true
		case r == '\'':
			j, ok := single(rs, i, ps, &b)
			if !ok {
				return out, errUnparsed
			}
			if strings.ContainsRune(string(rs[i:j]), '\n') {
				w.newline = true
			}
			w.quoted, inWord, i = true, true, j
		case r == '"':
			j, ok := double(rs, i, ps, &b, &w)
			if !ok {
				return out, errUnparsed
			}
			inWord, i = true, j
		case ps && r == '@' && !inWord && i+1 < len(rs) && (rs[i+1] == '"' || rs[i+1] == '\''):
			j, ok := hereString(rs, i, &b)
			if !ok {
				return out, errUnparsed
			}
			w.hereExp = w.hereExp || rs[i+1] == '"'
			inWord, i = true, j
		case Substituted(rs, i, ps):
			if r != '$' && r != '`' {
				end() // a process substitution: a word of its own
				start = i
			}
			j, ok := End(rs, i, ps)
			if !ok {
				return out, errUnparsed
			}
			if r != '$' && r != '`' {
				inner, _ := lex(string(rs[i+2:j]), ps)
				out.commands = append(out.commands, inner.commands...)
			}
			if _, in, ok := substitution(rs, i, ps); ok && (r == '$' || r == '`') && in != "" {
				w.subs = append(w.subs, in)
			}
			b.WriteString(string(rs[i : j+1]))
			inWord, i = true, j
		case !ps && r == '(' && inWord && strings.HasSuffix(b.String(), "="): // an array: a=(b c)
			j, ok := closing(rs, i, ps)
			if !ok {
				return out, errUnparsed
			}
			w.subs = append(w.subs, Substitutions(string(rs[i:j+1]))...)
			b.WriteString(string(rs[i : j+1]))
			i = j
		case !ps && r == '(' && !inWord && arithmetic(rs, i, &again):
			j, _ := closing(rs, i, ps)
			if text := string(rs[i : j+1]); len(Substitutions(text)) > 0 { // it runs them, and nothing else: as the command : does
				cur = append(cur, word{text: ":"}, word{text: text, subs: Substitutions(text)})
				raw.Words, raw.Ends = append(raw.Words, ":", text), append(raw.Ends, i, j+1)
			}
			i = j
			flush() // for ((...)) do x, for ((...)) { x; }: a command can follow with no sign between
		case !ps && strings.ContainsRune("()<>|&", r) && inTest(cur, &again) && (!inWord || b.String() != "]]"): // [[ a < b && (c || d) ]]
			b.WriteRune(r)
			inWord = true
		case ps && r == '<' && i+1 < len(rs) && rs[i+1] == '#': // a comment of PowerShell: <# ... #>
			end()
			for i += 3; i < len(rs) && !(rs[i-1] == '#' && rs[i] == '>'); i++ {
			}
		case r == '#' && !inWord:
			for i+1 < len(rs) && rs[i+1] != '\n' {
				i++
			}
		case r == ' ' || r == '\t' || r == '\r':
			end()
		case startsHeredoc(rs, i):
			end()
			out.heredoc = true
			var d delimiter
			d, i = heredoc(rs, i)
			pending, readers = append(pending, d), append(readers, len(out.simple))
		case r == '<' || r == '>' || !ps && r == '&' && i+1 < len(rs) && rs[i+1] == '>':
			if text := b.String(); inWord && strings.Trim(text, "0123456789") == "" || ps && text == "*" {
				b.Reset() // the stream number of `2>`
				inWord = false
			}
			end()
			op = string(r)
			for i+1 < len(rs) && strings.ContainsRune("<>&|", rs[i+1]) { // `>>`, `>|`, `&>`, `>&`, `<<<`, `<>`
				i++
				op += string(rs[i])
			}
		case ps && r == '&' && !(i+1 < len(rs) && rs[i+1] == '&'):
			flush()                            // after a command: it runs in the background
			cur = append(cur, word{text: "&"}) // before one: the call operator
		case r == ';' || r == '&' || r == '|' || r == '\n' || r == '(' || r == ')' || ps && (r == '{' || r == '}'):
			flush()
			switch r {
			case '\n':
				var bodies [][2]int
				bodies, i = skipBodies(rs, i, pending)
				for n, at := range readers {
					if at < len(out.simple) {
						out.simple[at].Bodies = append(out.simple[at].Bodies, string(rs[bodies[n][0]:bodies[n][1]]))
					}
				}
				pending, readers = nil, nil
			case '|':
				if n := len(out.simple); n > 0 && !(i+1 < len(rs) && rs[i+1] == '|') && rs[i-1] != '|' {
					out.simple[n-1].Piped = true
				}
			case '(':
				switch {
				case ps:
				case i+1 < len(rs) && rs[i+1] == ')' && len(out.commands) > 0:
					in.defines(out.commands)
				default:
					in.enter(&block{kind: "("})
				}
				out.simple = append(out.simple, Simple{Sub: 1})
			case ')':
				if !ps && in.in != nil && in.in.kind == "(" { // else it ends a pattern of a case, or the () of a function
					in.leave("(")
				}
				out.simple = append(out.simple, Simple{Sub: -1})
			}
		default:
			b.WriteRune(r)
			inWord = true
		}
	}
	flush()
	in.mark(&out)
	return out, nil
}

// blocks reads the blocks of a line of bash that may not run: the branches of each case, and the functions. It looks at
// each command and each block once or twice, whatever they hold: the guard has little time.
type blocks struct {
	top, in *block // the line itself, and the block that is open
	name    string // the function whose body comes next
	last    *found // the last command that read kept, with its block
	defs    map[string][]*block
	open    map[string]int // the open blocks of each kind
}

// block is a branch of a case, a group, a subshell, or a function with one of the last two as its body.
type block struct {
	kind  string // the word that opens it: case, { or (
	fn    string // the function whose body it is, "" for none
	up    *block
	inner []*block
	held  []*found
	runs  bool
}

// found is a command in a block: its places in commands and in simple, and the programs that it starts.
type found struct {
	command, simple int
	calls           []string
}

// enter opens a block in the open one: the body of the function whose name came before.
func (b *blocks) enter(n *block) {
	b.start()
	n.fn, b.name = b.name, ""
	b.open[n.kind]++
	n.up, b.in.inner = b.in, append(b.in.inner, n)
	if n.fn != "" {
		b.defs[n.fn] = append(b.defs[n.fn], n)
	}
	b.in = n
}

// leave closes the open block of the kind, and what is open in it. With none open it does nothing.
func (b *blocks) leave(kind string) {
	b.start()
	for at := b.in; b.open[kind] > 0; at = at.up {
		b.open[at.kind]--
		if b.in = at.up; at.kind == kind {
			return
		}
	}
}

// start makes the block of the line itself.
func (b *blocks) start() {
	if b.top == nil {
		b.top, b.defs, b.open = &block{}, map[string][]*block{}, map[string]int{}
		b.in = b.top
	}
}

// keep keeps the command f in the open block.
func (b *blocks) keep(f found) {
	b.start()
	b.last, b.in.held = &f, append(b.in.held, &f)
}

// defines takes the last command as the name of a function: name (). That command starts no program.
func (b *blocks) defines(cs []command) {
	n := len(cs)
	if n == 0 {
		return
	}
	b.name = cs[n-1][len(cs[n-1])-1].text
	if b.last != nil && b.last.command == n-1 {
		b.last.calls = nil
	}
}

// read reads the command c, whose places in commands and in simple are given.
func (b *blocks) read(c command, at, simple int) {
	for i := 0; i < len(c); i++ {
		switch w := c[i].text; {
		case c[i].quoted:
		case w == "function" && i+1 < len(c):
			i++
			b.name = c[i].text
			continue
		case w == "{":
			b.enter(&block{kind: w})
			continue
		case w == "}":
			b.leave("{")
			continue
		case w == "esac":
			b.leave("case")
			continue
		case Opening([]string{w}) > 0:
			continue
		case w == "case":
			b.keep(found{command: at, simple: simple})
			b.enter(&block{kind: w})
			return
		}
		f := found{command: at, simple: simple}
		for n := i; n < len(c); n++ {
			for _, in := range c[n].subs { // x=$(check) starts check
				if ws := strings.Fields(in); len(ws) > 0 {
					f.calls = append(f.calls, ws[0])
				}
			}
		}
		for n := i; n < len(c); n++ {
			if !assignment(c[n]) {
				f.calls = append(f.calls, c[n].text)
				break
			}
		}
		b.keep(f)
		return
	}
}

// mark marks the commands of the line that may not run. A function runs when a command that runs calls it.
func (b *blocks) mark(l *line) {
	l.maybe = make([]bool, len(l.commands))
	b.start()
	called := map[string]bool{}
	for next := []*block{b.top}; len(next) > 0; {
		n := next[len(next)-1]
		next = next[:len(next)-1]
		if n.runs {
			continue
		}
		n.runs = true
		for _, in := range n.inner {
			if in.kind != "case" && (in.fn == "" || called[in.fn]) {
				next = append(next, in)
			}
		}
		for _, f := range n.held {
			for _, c := range f.calls {
				if called[c] {
					continue
				}
				called[c] = true
				for _, d := range b.defs[c] {
					if d.up.runs {
						next = append(next, d)
					}
				}
			}
		}
	}
	for next := []*block{b.top}; len(next) > 0; {
		n := next[len(next)-1]
		next = append(next[:len(next)-1], n.inner...)
		for _, f := range n.held {
			if !n.runs {
				l.maybe[f.command] = true
				if f.simple < len(l.simple) {
					l.simple[f.simple].Maybe = true
				}
			}
		}
	}
}

// single reads a single-quoted part that starts at i into b and gives the index of its closing quote. In PowerShell
// `”` is a quote inside it.
func single(rs []rune, i int, ps bool, b *strings.Builder) (int, bool) {
	for j := i + 1; j < len(rs); j++ {
		if rs[j] != '\'' {
			b.WriteRune(rs[j])
			continue
		}
		if ps && j+1 < len(rs) && rs[j+1] == '\'' {
			b.WriteRune('\'')
			j++
			continue
		}
		return j, true
	}
	return 0, false
}

// double reads a double-quoted part that starts at i into b, marks in w what it holds, and gives the index of its
// closing quote.
func double(rs []rune, i int, ps bool, b *strings.Builder, w *word) (int, bool) {
	w.quoted = true
	for j := i + 1; j < len(rs); j++ {
		r := rs[j]
		switch {
		case r == '\n':
			w.newline = true
		case r == '$':
			w.dqDollar = true
			if _, in, ok := substitution(rs, j, ps); ok && in != "" {
				w.subs = append(w.subs, in)
			}
			if j+1 < len(rs) && rs[j+1] == '(' {
				k, ok := closing(rs, j+1, ps)
				if !ok {
					return 0, false
				}
				b.WriteString(string(rs[j : k+1]))
				j = k
				continue
			}
		case r == '`':
			w.dqTick = true
			if k, in, ok := substitution(rs, j, ps); ok && !ps {
				w.subs = append(w.subs, in)
				b.WriteString(string(rs[j : k+1]))
				j = k
				continue
			}
			if ps && j+1 < len(rs) {
				j++
				b.WriteRune(rs[j])
				continue
			}
		case continued(rs, j, ps):
			j++
			continue
		case !ps && r == '\\' && j+1 < len(rs) && strings.ContainsRune("\"\\$`", rs[j+1]):
			j++
			b.WriteRune(rs[j])
			continue
		case ps && r == '\\' && j+1 < len(rs) && rs[j+1] == '"':
			w.slashDQ = true // PowerShell ends the string at this quote
		case ps && r == '"' && j+1 < len(rs) && rs[j+1] == '"':
			b.WriteRune('"')
			j++
			continue
		case r == '"':
			return j, true
		}
		b.WriteRune(r)
	}
	return 0, false
}

// hereString reads a PowerShell here-string that starts at i (`@"` or `@'`, then a line break) into b and gives the
// index of its end (`"@` or `'@` at the start of a line).
func hereString(rs []rune, i int, b *strings.Builder) (int, bool) {
	q := rs[i+1]
	j := i + 2
	for j < len(rs) && (rs[j] == ' ' || rs[j] == '\t') {
		j++
	}
	if j >= len(rs) || rs[j] != '\n' {
		return 0, false
	}
	for k := j + 1; k+1 < len(rs); k++ {
		if rs[k] == q && rs[k+1] == '@' && rs[k-1] == '\n' {
			b.WriteString(string(rs[j+1 : k]))
			return k + 1, true
		}
	}
	return 0, false
}

// Substituted says whether a command substitution starts at i, or a process substitution outside double quotes.
func Substituted(rs []rune, i int, double bool) bool {
	return rs[i] == '`' || i+1 < len(rs) && rs[i+1] == '(' && (rs[i] == '$' || !double && (rs[i] == '<' || rs[i] == '>'))
}

// End gives the index of the end of the substitution at i.
func End(rs []rune, i int, ps bool) (int, bool) {
	if rs[i] == '`' {
		return backtick(rs, i)
	}
	return closing(rs, i+1, ps)
}

// continued says whether a line of bash goes on after the line break: a backslash stands before it at i.
func continued(rs []rune, i int, ps bool) bool {
	return !ps && rs[i] == '\\' && i+1 < len(rs) && rs[i+1] == '\n'
}

// closing gives the index of the parenthesis that closes the one at i. It reads past what the shell reads past: quotes,
// escapes, comments, substitutions inside it and the bodies of here-documents.
func closing(rs []rune, i int, ps bool) (int, bool) { return closes(rs, i, ps, twice(rs, i), 0) }

// twice says whether two parentheses open at i, as those of a calculation do.
func twice(rs []rune, i int) bool { return i+1 < len(rs) && rs[i+1] == '(' }

// closes is closing inside so many substitutions, for a parenthesis that may stand in a calculation, which has no comment and
// no here-document.
func closes(rs []rune, i int, ps, arithmetic bool, nested int) (int, bool) {
	if nested > maxNested {
		return 0, false
	}
	depth := 0
	var pending []delimiter
	for j := i; j < len(rs); j++ {
		ok := true
		switch r := rs[j]; {
		case !ps && r == '\\' || ps && r == '`':
			j++
		case r == '\'':
			j, ok = next(rs, j, '\'')
		case r == '`':
			j, ok = backtick(rs, j)
		case r == '"':
			j, ok = endOfDouble(rs, j, ps, nested)
		case r == '$' && j+1 < len(rs) && rs[j+1] == '(':
			j, ok = closes(rs, j+1, ps, twice(rs, j+1), nested+1)
		case r == '#' && !arithmetic && strings.ContainsRune(" \t\n(;", rs[j-1]):
			for j+1 < len(rs) && rs[j+1] != '\n' {
				j++
			}
		case !ps && !arithmetic && startsHeredoc(rs, j):
			var d delimiter
			d, j = heredoc(rs, j)
			pending = append(pending, d)
		case r == '\n':
			_, j = skipBodies(rs, j, pending)
			pending = nil
		case r == '(':
			depth++
		case r == ')':
			if depth--; depth == 0 {
				return j, true
			}
		}
		if !ok {
			return 0, false
		}
	}
	return 0, false
}

// next gives the index of the first r after i.
func next(rs []rune, i int, r rune) (int, bool) {
	n := slices.Index(rs[i+1:], r)
	return i + 1 + n, n >= 0
}

// backtick gives the index of the backtick that closes the one at i.
func backtick(rs []rune, i int) (int, bool) {
	for j := i + 1; j < len(rs); j++ {
		switch rs[j] {
		case '\\':
			j++
		case '`':
			return j, true
		}
	}
	return 0, false
}

// endOfDouble gives the index of the quote that closes the double quote at i.
func endOfDouble(rs []rune, i int, ps bool, nested int) (int, bool) {
	for j := i + 1; j < len(rs); j++ {
		ok := true
		switch r := rs[j]; {
		case !ps && r == '\\' || ps && r == '`':
			j++
		case r == '`':
			j, ok = backtick(rs, j)
		case r == '$' && j+1 < len(rs) && rs[j+1] == '(':
			j, ok = closes(rs, j+1, ps, twice(rs, j+1), nested+1)
		case r == '"':
			return j, true
		}
		if !ok {
			return 0, false
		}
	}
	return 0, false
}

// startsHeredoc says whether the `<<` of a here-document is at i; `<<<` is a string.
func startsHeredoc(rs []rune, i int) bool {
	return rs[i] == '<' && i+1 < len(rs) && rs[i+1] == '<' && (i+2 >= len(rs) || rs[i+2] != '<') && (i == 0 || rs[i-1] != '<')
}

// heredoc reads the delimiter of the here-document whose `<<` is at i, and gives the index of its last rune.
func heredoc(rs []rune, i int) (delimiter, int) {
	i++
	tabs := i+1 < len(rs) && rs[i+1] == '-'
	if tabs {
		i++
	}
	for i+1 < len(rs) && (rs[i+1] == ' ' || rs[i+1] == '\t') {
		i++
	}
	j := i + 1
	for j < len(rs) && !strings.ContainsRune(" \t\n;&|<>()", rs[j]) {
		j++
	}
	return delimiter{strings.NewReplacer(`'`, "", `"`, "", `\`, "").Replace(string(rs[i+1 : j])), tabs}, j - 1
}

// delimiter is the word that ends a here-document; tabs: its lines may start with tabs (`<<-`).
type delimiter struct {
	word string
	tabs bool
}

// skipBodies skips the bodies of the here-documents ds that start after the line break at i, and gives where each body
// starts and ends, and the index of the line break that ends the last one (or the end of the line). Ported from
// se/internal/checks/shell.go.
func skipBodies(rs []rune, i int, ds []delimiter) ([][2]int, int) {
	bodies := make([][2]int, len(ds))
	for n, d := range ds {
		from := min(i+1, len(rs))
		bodies[n] = [2]int{from, from}
		for i < len(rs) {
			j := i + 1
			for j < len(rs) && rs[j] != '\n' {
				j++
			}
			l := string(rs[min(i+1, len(rs)):j])
			i = j
			if d.tabs {
				l = strings.TrimLeft(l, "\t")
			}
			if l == d.word {
				break
			}
			bodies[n][1] = min(j+1, len(rs))
		}
	}
	return bodies, i
}

// arithmetic says whether the (( )) of a calculation or of a for loop starts at i: it runs only its substitutions. The two last
// parentheses close the two first ones; else they are subshells: ((a); (b)). It adds to again what is read once more.
func arithmetic(rs []rune, i int, again *int) bool {
	if !twice(rs, i) {
		return false
	}
	j, ok := closes(rs, i+1, false, true, 0)
	if !ok {
		j = len(rs)
	}
	*again += j - i
	return ok && j+1 < len(rs) && rs[j+1] == ')'
}

// inTest says whether the command is a test that is still open: [[ a.
func inTest(c command, again *int) bool {
	*again += len(c)
	ws := wordsOf(c)
	n := Opening(ws)
	return n < len(ws) && ws[n] == "[[" && !slices.Contains(ws, "]]")
}

// substitution gives the index of the end of the substitution at i, and the line that the shell runs for it: of an
// arithmetic one the lines of the substitutions in it, or "".
func substitution(rs []rune, i int, ps bool) (end int, line string, ok bool) {
	if !Substituted(rs, i, false) {
		return 0, "", false
	}
	end, ok = End(rs, i, ps)
	again := 0
	switch {
	case !ok:
	case rs[i] == '`':
		line = strings.NewReplacer("\\`", "`", `\\`, `\`, `\$`, "$").Replace(string(rs[i+1 : end]))
	case rs[i] == '$' && arithmetic(rs, i+1, &again):
		line = strings.Join(Substitutions(string(rs[i+3:end-1])), "\n")
	default:
		line = string(rs[i+2 : end])
	}
	return end, line, ok
}

// Substitutions gives the lines of the substitutions in a raw word: the shell runs them before the command of the word.
func Substitutions(w string) []string {
	var out []string
	rs := []rune(w)
	var quote rune
	for i := 0; i < len(rs); i++ {
		switch r := rs[i]; {
		case quote == '\'':
			if r == quote {
				quote = 0
			}
		case r == '\\':
			i++
		case Substituted(rs, i, quote != 0):
			end, line, ok := substitution(rs, i, false)
			if !ok {
				return out
			}
			out, i = append(out, line), end
		case r == quote:
			quote = 0
		case quote == 0 && (r == '\'' || r == '"'):
			quote = r
		}
	}
	return out
}

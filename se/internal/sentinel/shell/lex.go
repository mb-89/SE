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
	simple   []Simple
	heredoc  bool // a `<<` here-document
}

// Simple is one simple command of a shell line: its raw words (quotes kept) and the raw targets of its redirects that
// write; Ends gives where each word ends in the line (in runes). A mark of a subshell has no words: Sub is 1 where a
// subshell starts, -1 where it ends. In is what the redirects give it on its standard input, the last one at the end, and Piped says
// that it reads the output of the command before it. Again is for a reader that takes one command several times.
type Simple struct {
	Words, Redirects []string
	Ends             []int
	Sub              int
	In               []Input
	Piped, Again     bool
}

// Input is a redirect that a command reads: the raw word of a file (<) or of a text (<<<), or the body of a here-document. Plain says of
// a body that the shell takes it as it is.
type Input struct {
	File, Text, Body string
	Doc, Plain       bool
}

// Split gives the simple commands of a line as they are written; pwsh: it is one of PowerShell.
func Split(s string, pwsh bool) ([]Simple, error) {
	l, err := lex(s, pwsh)
	return l.simple, err
}

// errUnparsed is the error of a line with an open quote, substitution or here-string.
var errUnparsed = errors.New("the command line cannot be parsed")

// errLong is the error of a line with more work than the sentinel does in the time that a call waits for it.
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
		piped   bool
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
			switch op {
			case "<":
				raw.In = append(raw.In, Input{File: text})
			case "<<<":
				raw.In = append(raw.In, Input{Text: text})
			default:
				if op[0] != '<' || op == "<>" {
					raw.Redirects = append(raw.Redirects, text)
				}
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
		}
		if len(raw.Words)+len(raw.Redirects)+len(raw.In) > 0 {
			raw.Piped, piped = piped, false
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
				in, _ := lex(string(rs[i+2:j]), ps)
				out.commands = append(out.commands, in.commands...)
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
			i, _ = closing(rs, i, ps)
		case !ps && strings.ContainsRune("()<>|&", r) && inTest(cur, &again): // [[ a < b && (c || d) ]]
			b.WriteRune(r)
			inWord = true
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
			d.of, d.in = len(out.simple), len(raw.In)
			raw.In = append(raw.In, Input{Doc: true, Plain: d.plain})
			pending = append(pending, d)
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
			case '|':
				piped = rs[i-min(i, 1)] != '|' && (i+1 >= len(rs) || rs[i+1] != '|')
			case ';':
				piped = false
			case '\n':
				for _, d := range pending {
					at := i
					i = skipBodies(rs, i, []delimiter{d})
					if d.of < len(out.simple) && d.in < len(out.simple[d.of].In) { // else no command reads it, such as a subshell
						out.simple[d.of].In[d.in].Body = d.body(string(rs[min(at+1, i):i]))
					}
				}
				pending = nil
			case '(':
				piped, out.simple = false, append(out.simple, Simple{Sub: 1})
			case ')':
				piped, out.simple = false, append(out.simple, Simple{Sub: -1})
			}
		default:
			b.WriteRune(r)
			inWord = true
		}
	}
	flush()
	return out, nil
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
		case !ps && r == '\\' && j+1 < len(rs) && strings.ContainsRune("\"\\$`\n", rs[j+1]):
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

// closing gives the index of the parenthesis that closes the one at i. It reads past what the shell reads past: quotes,
// escapes, comments, substitutions inside it and the bodies of here-documents.
func closing(rs []rune, i int, ps bool) (int, bool) { return closes(rs, i, ps, 0) }

// closes is closing inside so many substitutions.
func closes(rs []rune, i int, ps bool, nested int) (int, bool) {
	if nested > maxNested {
		return 0, false
	}
	arithmetic := i+1 < len(rs) && rs[i+1] == '('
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
			j, ok = closes(rs, j+1, ps, nested+1)
		case r == '#' && !arithmetic && strings.ContainsRune(" \t\n(;", rs[j-1]):
			for j+1 < len(rs) && rs[j+1] != '\n' {
				j++
			}
		case !ps && !arithmetic && startsHeredoc(rs, j):
			var d delimiter
			d, j = heredoc(rs, j)
			pending = append(pending, d)
		case r == '\n':
			j = skipBodies(rs, j, pending)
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
			j, ok = closes(rs, j+1, ps, nested+1)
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
	word := string(rs[i+1 : j])
	return delimiter{word: strings.NewReplacer(`'`, "", `"`, "", `\`, "").Replace(word), tabs: tabs, plain: strings.ContainsAny(word, `'"\`)}, j - 1
}

// delimiter is the word that ends a here-document; tabs: its lines may start with tabs (`<<-`); plain: its word is quoted, so the shell
// puts nothing into the body. of and in are the places of its command in the line, and of the redirect in that.
type delimiter struct {
	word        string
	tabs, plain bool
	of, in      int
}

// body gives what the command reads of the lines s, which end with the delimiter.
func (d delimiter) body(s string) string {
	if cut, ok := strings.CutSuffix(s, d.word); ok {
		s = strings.TrimRight(cut, "\t")
	}
	return s
}

// skipBodies skips the bodies of the here-documents ds that start after the line break at i, and gives the index
// of the line break that ends the last one (or the end of the line). Ported from se/internal/checks/shell.go.
func skipBodies(rs []rune, i int, ds []delimiter) int {
	for _, d := range ds {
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
		}
	}
	return i
}

// arithmetic says whether the (( )) of a calculation or of a for loop starts at i: it runs no command. A "no" adds to again what is read
// once more.
func arithmetic(rs []rune, i int, again *int) bool {
	if i+1 >= len(rs) || rs[i+1] != '(' {
		return false
	}
	j, ok := closing(rs, i, false)
	if !ok {
		j = len(rs)
	}
	*again += j - i
	return ok && rs[j-1] == ')'
}

// inTest says whether the command is a test that is still open: [[ a.
func inTest(c command, again *int) bool {
	*again += len(c)
	ws := wordsOf(c)
	n := Opening(ws)
	return n < len(ws) && ws[n] == "[[" && !slices.Contains(ws, "]]")
}

// substitution gives the index of the end of the substitution at i, and the line that the shell runs for it: "" for an
// arithmetic one.
func substitution(rs []rune, i int, ps bool) (end int, line string, ok bool) {
	if !Substituted(rs, i, true) {
		return 0, "", false
	}
	end, ok = End(rs, i, ps)
	switch {
	case !ok:
	case rs[i] == '`':
		line = strings.NewReplacer("\\`", "`", `\\`, `\`, `\$`, "$").Replace(string(rs[i+1 : end]))
	case rs[i+2] != '(':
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

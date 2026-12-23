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
	redirect bool     // the target of a redirect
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
// subshell starts, -1 where it ends; Block and -Block are the braces of PowerShell. Op is the operator after it, such as && or ;, and "" at the end of the line.
type Simple struct {
	Words, Redirects []string
	Ends             []int
	Sub              int
	Op               string
}

// Block marks the start of a block of PowerShell in Simple.Sub.
const Block = 2

// errUnparsed is the error of a line with an open quote, substitution or here-string.
var errUnparsed = errors.New("the command line cannot be parsed")

// errLong is the error of a line with more work than the guard does in the time that a call waits for it.
var errLong = errors.New("the command line has too much to read")

// The reader gives up at a line of more than maxText bytes, that nests deeper than maxNested, that has more than maxCommands, a command of
// more than maxWords, or that makes it read more than maxAgain runes again.
const (
	maxText     = 1 << 18 // seven times the longest of 23,000 lines of agents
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
	if len(s) > maxText {
		return line{}, errLong
	}
	again := 0
	return split(s, ps, &again)
}

// split is lex; again counts the runes that were read more than once.
func split(s string, ps bool, again *int) (line, error) {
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
	)
	rs := []rune(s)
	end := func() {
		if !inWord {
			return
		}
		w.text = b.String()
		number := strings.Trim(w.text, "0123456789-") == ""
		text := string(rs[start:i])
		if !strings.Contains(text, "'") {
			text = strings.ReplaceAll(text, map[bool]string{true: "`\n", false: "\\\n"}[ps], "")
		}
		switch {
		case strings.HasSuffix(op, "&") && len(op) > 1 && number: // `>&1`: the number of a stream is no word
		case op == "":
			raw.Words, raw.Ends = append(raw.Words, text), append(raw.Ends, i)
			cur = append(cur, w)
		default:
			w.redirect = true
			if op[0] != '<' || op == "<>" {
				raw.Redirects = append(raw.Redirects, text)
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
		if len(raw.Words)+len(raw.Redirects) > 0 {
			out.simple = append(out.simple, raw)
		}
		cur, raw, op = nil, Simple{}, ""
	}
	for ; i < len(rs); i++ {
		if *again > maxAgain || len(out.simple) > maxCommands || len(cur) > maxWords {
			return out, errLong
		}
		if !inWord {
			start = i
		}
		r := rs[i]
		switch {
		case (!ps && r == '\\' || ps && r == '`') && i+1 < len(rs) && rs[i+1] == '\n': // the line goes on
			i++
		case !ps && r == '\\' || ps && r == '`':
			if i+1 < len(rs) {
				i++
				c := rs[i]
				if ps {
					c = pwshEscape(c)
				}
				b.WriteRune(c)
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
		case ps && r == '$' && i+1 < len(rs) && rs[i+1] == '{': // ${env:X}
			n := slices.Index(rs[i:], '}')
			if n < 0 {
				return out, errUnparsed
			}
			b.WriteString(string(rs[i : i+n+1]))
			inWord, i = true, i+n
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
				*again += 4 * (j - i) // its end is looked for, and it is read here
				in, err := split(string(rs[i+2:j]), ps, again)
				if err == errLong {
					return out, err
				}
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
		case !ps && r == '(' && !inWord && arithmetic(rs, i, again):
			i, _ = closing(rs, i, ps)
			raw.Words, raw.Ends = append(raw.Words, string(rs[start:i+1])), append(raw.Ends, i+1) // no program, but && and || may stand behind it
		case !ps && strings.ContainsRune("()<>|&", r) && !(inWord && !w.quoted && b.String() == "]]") && inTest(cur, again): // [[ a < b && (c || d) ]]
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
			pending = append(pending, d)
		case r == '<' || r == '>' || !ps && r == '&' && i+1 < len(rs) && rs[i+1] == '>':
			if text := b.String(); inWord && strings.Trim(text, "0123456789") == "" || ps && text == "*" {
				b.Reset() // the stream number of `2>`
				inWord = false
			}
			end()
			from := i
			for i+1 < len(rs) && strings.ContainsRune("<>&|", rs[i+1]) { // `>>`, `>|`, `&>`, `>&`, `<<<`, `<>`
				i++
			}
			op = string(rs[from : i+1])
		case ps && r == '&' && !(i+1 < len(rs) && rs[i+1] == '&'):
			flush()                            // after a command: it runs in the background
			cur = append(cur, word{text: "&"}) // before one: the call operator
		case r == ';' || r == '&' || r == '|' || r == '\n' || r == '(' || r == ')' || ps && (r == '{' || r == '}'):
			flush()
			by := string(r)
			if strings.ContainsRune("&|;", r) && i+1 < len(rs) && rs[i+1] == r {
				by += by
				i++
			}
			if n := len(out.simple); n > 0 && (out.simple[n-1].Op == "" || by == ";;") { // not at the start of the line
				out.simple[n-1].Op = by
			}
			switch r {
			case '\n':
				i = skipBodies(rs, i, pending)
				pending = nil
			case '(':
				out.simple = append(out.simple, Simple{Sub: 1})
			case ')':
				out.simple = append(out.simple, Simple{Sub: -1})
			case '{':
				out.simple = append(out.simple, Simple{Sub: Block})
			case '}':
				out.simple = append(out.simple, Simple{Sub: -Block})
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
				b.WriteRune(pwshEscape(rs[j]))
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
	return delimiter{strings.NewReplacer(`'`, "", `"`, "", `\`, "").Replace(string(rs[i+1 : j])), tabs}, j - 1
}

// delimiter is the word that ends a here-document; tabs: its lines may start with tabs (`<<-`).
type delimiter struct {
	word string
	tabs bool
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
	if !Substituted(rs, i, false) {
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

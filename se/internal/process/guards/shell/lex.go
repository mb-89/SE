package shell

import (
	"errors"
	"maps"
	"slices"
	"strings"
)

// word is one word of a shell line: its text with the quotes removed, and what its quoted parts hold.
type word struct {
	text     string
	quoted   bool // a part of the word is in single or double quotes
	dqDollar bool // a `$` inside double quotes
	dqTick   bool // a backtick inside double quotes
	newline  bool // a quoted part holds a line break
	hereExp  bool // an expanding here-string of PowerShell (`@"`)
	slashDQ  bool // a `\"` inside double quotes in PowerShell: a bash habit, the quote ends the string
}

// command is one simple command: its words in order.
type command []word

// line is a shell line split into simple commands, and what the split saw outside any command.
type line struct {
	commands []command
	heredoc  bool // a `<<` here-document
}

// errUnparsed is the error of a line with an open quote, substitution or here-string.
var errUnparsed = errors.New("the command line cannot be parsed")

// lex splits a shell line into simple commands at `;`, `&`, `&&`, `|`, `||`, line breaks, parentheses and (in
// PowerShell) braces. Quotes, escapes and `$( )` stay inside a word. In bash the body of a here-document is skipped.
// It is ported from split of se/internal/checks/shell.go, with a PowerShell mode: the backtick escapes, `”` is a
// quote inside single quotes, `""` one inside double quotes, and `@"`/`@'` start a here-string.
func lex(s string, ps bool) (line, error) {
	var (
		out     line
		cur     command
		w       word
		b       strings.Builder
		inWord  bool
		pending []Delimiter
	)
	end := func() {
		if inWord {
			w.text = b.String()
			cur = append(cur, w)
		}
		w, inWord = word{}, false
		b.Reset()
	}
	flush := func() {
		end()
		if len(cur) > 0 {
			out.commands = append(out.commands, cur)
		}
		cur = nil
	}
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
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
		case r == '$' && i+1 < len(rs) && rs[i+1] == '(':
			j, ok := Closing(rs, i+1, ps)
			if !ok {
				return out, errUnparsed
			}
			b.WriteString(string(rs[i : j+1]))
			inWord, i = true, j
		case !ps && r == '`':
			j := i + 1
			for j < len(rs) && rs[j] != '`' {
				j++
			}
			if j == len(rs) {
				return out, errUnparsed
			}
			b.WriteString(string(rs[i : j+1]))
			inWord, i = true, j
		case r == '#' && !inWord:
			for i+1 < len(rs) && rs[i+1] != '\n' {
				i++
			}
		case r == ' ' || r == '\t' || r == '\r':
			end()
		case startsHeredoc(rs, i):
			end()
			out.heredoc = true
			var d Delimiter
			d, i = heredoc(rs, i)
			pending = append(pending, d)
		case r == '<' || r == '>':
			if inWord && strings.Trim(b.String(), "0123456789*") == "" {
				b.Reset() // the stream number of `2>`
				inWord = false
			}
			end()
			for i+1 < len(rs) && strings.ContainsRune("<>&|", rs[i+1]) {
				i++
			}
			for dup := rs[i] == '&'; dup && i+1 < len(rs) && rs[i+1] >= '0' && rs[i+1] <= '9'; {
				i++ // the stream number of `>&1` is no word
			}
		case ps && r == '&' && !(i+1 < len(rs) && rs[i+1] == '&'):
			flush()                            // after a command: it runs in the background
			cur = append(cur, word{text: "&"}) // before one: the call operator
		case r == ';' || r == '&' || r == '|' || r == '\n' || r == '(' || r == ')' || ps && (r == '{' || r == '}'):
			flush()
			if r == '\n' && len(pending) > 0 {
				i = SkipBodies(rs, i, pending)
				pending = nil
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
			if j+1 < len(rs) && rs[j+1] == '(' {
				k, ok := Closing(rs, j+1, ps)
				if !ok {
					return 0, false
				}
				b.WriteString(string(rs[j : k+1]))
				j = k
				continue
			}
		case r == '`':
			w.dqTick = true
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

// Closing gives the index of the parenthesis that closes the one at i. It reads past what the shell reads past: quotes,
// escapes, comments, substitutions inside it and the bodies of here-documents.
func Closing(rs []rune, i int, ps bool) (int, bool) {
	arithmetic := i+1 < len(rs) && rs[i+1] == '('
	depth := 0
	var pending []Delimiter
	for j := i; j < len(rs); j++ {
		ok := true
		switch r := rs[j]; {
		case !ps && r == '\\' || ps && r == '`':
			j++
		case r == '\'':
			j, ok = next(rs, j, '\'')
		case r == '`':
			j, ok = Backtick(rs, j)
		case r == '"':
			j, ok = endOfDouble(rs, j, ps)
		case r == '$' && j+1 < len(rs) && rs[j+1] == '(':
			j, ok = Closing(rs, j+1, ps)
		case r == '#' && !arithmetic && strings.ContainsRune(" \t\n(;", rs[j-1]):
			for j+1 < len(rs) && rs[j+1] != '\n' {
				j++
			}
		case !ps && !arithmetic && startsHeredoc(rs, j):
			var d Delimiter
			d, j = heredoc(rs, j)
			pending = append(pending, d)
		case r == '\n':
			j = SkipBodies(rs, j, pending)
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

// Backtick gives the index of the backtick that closes the one at i.
func Backtick(rs []rune, i int) (int, bool) {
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
func endOfDouble(rs []rune, i int, ps bool) (int, bool) {
	for j := i + 1; j < len(rs); j++ {
		ok := true
		switch r := rs[j]; {
		case !ps && r == '\\' || ps && r == '`':
			j++
		case r == '`':
			j, ok = Backtick(rs, j)
		case r == '$' && j+1 < len(rs) && rs[j+1] == '(':
			j, ok = Closing(rs, j+1, ps)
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
func heredoc(rs []rune, i int) (Delimiter, int) {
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
	return Delimiter{strings.NewReplacer(`'`, "", `"`, "", `\`, "").Replace(string(rs[i+1 : j])), tabs}, j - 1
}

// Delimiter is the word that ends a here-document; tabs: its lines may start with tabs (`<<-`).
type Delimiter struct {
	Word string
	Tabs bool
}

// SkipBodies skips the bodies of the here-documents ds that start after the line break at i, and gives the index
// of the line break that ends the last one (or the end of the line). Ported from se/internal/checks/shell.go.
func SkipBodies(rs []rune, i int, ds []Delimiter) int {
	for _, d := range ds {
		for i < len(rs) {
			j := i + 1
			for j < len(rs) && rs[j] != '\n' {
				j++
			}
			l := string(rs[min(i+1, len(rs)):j])
			i = j
			if d.Tabs {
				l = strings.TrimLeft(l, "\t")
			}
			if l == d.Word {
				break
			}
		}
	}
	return i
}

// Commands gives the words of each simple command of a shell line, with the quotes removed and the prefixes
// stripped (assignments, env, sudo, timeout and the others of strip): the words of what runs. pwsh reads the line
// as PowerShell. A line the lexer cannot read gives an error. The block list of guard/check (PS3.1) uses it.
func Commands(line string, pwsh bool) ([][]string, error) {
	rs, err := Runs(line, pwsh)
	if err != nil {
		return nil, err
	}
	out := make([][]string, len(rs))
	for i, r := range rs {
		out[i] = r.Words
	}
	return out, nil
}

// Run is one simple command of a shell line: the words of what runs, and the variables in force for it.
type Run struct {
	Words []string
	Vars  map[string]string
}

// Runs gives each simple command of a shell line as Commands does, with the variables in force: those set by an
// earlier command of the line (G=git; export K=v) and those set before the command or through env. A word that is
// only a variable set so ($G, ${G}) is replaced by its value (ported from the old guard, PS3.7). Subshells do not
// end a variable here: the sentinel reads more, not less.
func Runs(line string, pwsh bool) ([]Run, error) {
	l, err := lex(line, pwsh)
	if err != nil {
		return nil, err
	}
	set := map[string]string{} // the variables of the line so far
	var out []Run
	for _, c := range l.commands {
		c, own := stripVars(c)
		vars := maps.Clone(set)
		maps.Copy(vars, own)
		if len(c) == 0 { // only assignments: they stay for the rest of the line
			maps.Copy(set, own)
			continue
		}
		ws := make([]string, len(c))
		for i, w := range c {
			ws[i] = w.text
			if !w.quoted || strings.HasPrefix(w.text, "$") {
				if v, ok := vars[varName(w.text)]; ok {
					ws[i] = v
				}
			}
		}
		if p := Program(ws[0]); p == "export" || p == "declare" || p == "typeset" || p == "readonly" || p == "local" {
			for _, a := range ws[1:] {
				if k, v, ok := strings.Cut(a, "="); ok && !strings.HasPrefix(k, "-") {
					set[k] = v
				}
			}
		}
		out = append(out, Run{Words: ws, Vars: vars})
	}
	return out, nil
}

// varName gives the name of a word that is only a variable ($G or ${G}), or "".
func varName(w string) string {
	if strings.HasPrefix(w, "${") && strings.HasSuffix(w, "}") {
		return w[2 : len(w)-1]
	}
	if strings.HasPrefix(w, "$") && len(w) > 1 && !strings.ContainsAny(w[1:], "${}()/ ") {
		return w[1:]
	}
	return ""
}

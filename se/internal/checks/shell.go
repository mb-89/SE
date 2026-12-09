package checks

import (
	"errors"
	"strings"
)

// simple is one simple command of a shell line: its raw words (quotes kept) and the raw targets of its redirects;
// ends gives where each word ends in the line (in runes). A mark of a subshell has no words: sub is 1 where a subshell
// starts, -1 where it ends.
type simple struct {
	words, redirects []string
	ends             []int
	sub              int
}

// split parses a shell line into simple commands at `;`, `&`, `&&`, `|`, `||`, line breaks and the parentheses of
// a subshell, which it marks. Quotes, escapes, `$( )` and the process substitutions `<( )` and `>( )` stay inside a word; expand
// reads them. A redirect that reads (`<`, `<&`, `<<<`) names no target; the body of a here-document is skipped.
func split(line string) ([]simple, error) {
	var (
		out         []simple
		cur         simple
		word        strings.Builder
		inWord      bool
		quote       rune
		escape      bool
		depth       int
		redirecting bool
		dup         bool // `>&`: the target is a file descriptor or a file
		reading     bool // the word after `<`, `<&` or `<<<`: what the command reads
		heredoc     bool // the word after `<<`: the delimiter of a here-document
		tabs        bool // `<<-`: the body's lines may start with tabs
		pending     []delimiter
		at          int // the rune the parser is at
	)
	end := func() {
		if !inWord {
			return
		}
		w := word.String()
		switch {
		case heredoc:
			pending = append(pending, delimiter{strings.NewReplacer(`'`, "", `"`, "", `\`, "").Replace(w), tabs})
			heredoc = false
		case reading:
			reading = false
		case redirecting:
			if !dup || strings.Trim(w, "0123456789-") != "" {
				cur.redirects = append(cur.redirects, w)
			}
			redirecting = false
		default:
			cur.words = append(cur.words, w)
			cur.ends = append(cur.ends, at)
		}
		word.Reset()
		inWord = false
	}
	rs := []rune(line)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		at = i
		switch {
		case escape:
			escape = false
		case r == '\\' && quote != '\'':
			escape = true
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case depth > 0:
			if r == '(' {
				depth++
			} else if r == ')' {
				depth--
			}
		case r == '\'' || r == '"' || r == '`':
			quote = r
		case r == '(' && i > 0 && inWord && strings.ContainsRune("$<>", rs[i-1]):
			depth++
		case r == ' ' || r == '\t':
			end()
			continue
		case (r == '<' || r == '>') && i+1 < len(rs) && rs[i+1] == '(':
			end() // a process substitution: a word of its own
		case r == '>' || r == '<' || r == '&' && i+1 < len(rs) && rs[i+1] == '>':
			if inWord && strings.Trim(word.String(), "0123456789") == "" {
				word.Reset() // the file descriptor of `2>`
				inWord = false
			}
			end()
			op := string(r)
			for i+1 < len(rs) && strings.ContainsRune("<>&|", rs[i+1]) { // `>>`, `>|`, `&>`, `>&`, `<<`, `<>`
				i++
				op += string(rs[i])
			}
			switch {
			case op == "<<":
				heredoc, tabs = true, i+1 < len(rs) && rs[i+1] == '-'
				if tabs {
					i++
				}
			case op[0] == '<' && op != "<>":
				reading = true
			default:
				redirecting, dup = true, len(op) > 1 && strings.HasSuffix(op, "&")
			}
			continue
		case r == ';' || r == '&' || r == '|' || r == '\n' || r == ')' || r == '(' && !inWord:
			end()
			redirecting = false
			if len(cur.words)+len(cur.redirects) > 0 {
				out = append(out, cur)
			}
			cur = simple{}
			switch r {
			case '\n':
				i = skipBodies(rs, i, pending)
				pending = nil
			case '(':
				out = append(out, simple{sub: 1})
			case ')':
				out = append(out, simple{sub: -1})
			}
			continue
		}
		word.WriteRune(r)
		inWord = true
	}
	if quote != 0 || escape || depth > 0 {
		return nil, errors.New("the command cannot be parsed")
	}
	at = len(rs)
	end()
	if len(cur.words)+len(cur.redirects) > 0 {
		out = append(out, cur)
	}
	return out, nil
}

// delimiter is the word that ends a here-document; tabs: its lines may start with tabs (`<<-`).
type delimiter struct {
	word string
	tabs bool
}

// skipBodies skips the bodies of the here-documents ds that start after the line break at i, and gives the index
// of the line break that ends the last one (or the end of the line).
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

// expand gives the value of a raw word: quotes removed, escapes and `$NAME`, `${NAME}` resolved through vars, and
// a `~` or `~<user>` (the user USER or LOGNAME names) resolved to HOME where the shell expands it: at the start of
// the word and, in a word `NAME=value`, after the first `=` and after each `:` (bash does so in the arguments of a
// command too: `dd of=~/x`). ok is false for an unknown variable, a command substitution, a special parameter or
// another user's home folder: the guard cannot read it.
func expand(w string, vars func(string) (string, bool)) (string, bool) {
	var b strings.Builder
	rs := []rune(w)
	_, _, assign := assignment(w)
	tilde := true // a `~` here starts a tilde prefix
	var quote rune
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		if tilde && r == '~' {
			name := ""
			for _, c := range rs[i+1:] {
				if c == '/' || assign && c == ':' {
					break
				}
				name += string(c)
			}
			home, ok := vars("HOME")
			if user, _ := vars("USER"); name != "" && name != user {
				user, _ = vars("LOGNAME")
				ok = ok && name == user
			}
			if !ok || strings.ContainsAny(name, `'"\$`+"`") {
				return "", false
			}
			b.WriteString(home)
			i += len([]rune(name))
			tilde = false
			continue
		}
		tilde = false
		switch {
		case quote == '\'':
			if r == '\'' {
				quote = 0
				continue
			}
		case quote == 0 && (r == '\'' || r == '"'):
			quote = r
			continue
		case quote == '"' && r == '"':
			quote = 0
			continue
		case r == '\\' && i+1 < len(rs) && (quote == 0 || strings.ContainsRune("\"\\$`", rs[i+1])):
			i++
			r = rs[i]
		case r == '`' || quote == 0 && (r == '<' || r == '>') && i+1 < len(rs) && rs[i+1] == '(':
			return "", false // a command or process substitution
		case r == '$' && i+1 < len(rs):
			name, n := varName(rs[i+1:])
			v, ok := vars(name)
			if name == "" || !ok {
				return "", false
			}
			b.WriteString(v)
			i += n
			continue
		case quote == 0 && assign && (r == ':' || r == '=' && !strings.Contains(b.String(), "=")):
			tilde = true
		}
		b.WriteRune(r)
	}
	return b.String(), true
}

// varName reads the name after `$`: NAME or {NAME}, and the runes it takes. "" for anything else.
func varName(rs []rune) (string, int) {
	braced := len(rs) > 0 && rs[0] == '{'
	start := 0
	if braced {
		start = 1
	}
	n := start
	for n < len(rs) && (rs[n] == '_' || rs[n] >= 'a' && rs[n] <= 'z' || rs[n] >= 'A' && rs[n] <= 'Z' ||
		n > start && rs[n] >= '0' && rs[n] <= '9') {
		n++
	}
	switch {
	case n == start:
		return "", 0
	case !braced:
		return string(rs[:n]), n
	case n < len(rs) && rs[n] == '}':
		return string(rs[start:n]), n + 1
	}
	return "", 0
}

// assignment splits a word `NAME=value` (raw value); ok is false for any other word.
func assignment(w string) (name, value string, ok bool) {
	name, value, ok = strings.Cut(w, "=")
	if !ok {
		return "", "", false
	}
	if n, _ := varName([]rune(name)); n != name {
		return "", "", false
	}
	return name, value, true
}

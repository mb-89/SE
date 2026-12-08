package checks

import (
	"errors"
	"strings"
)

// simple is one simple command of a shell line: its raw words (quotes kept) and the raw targets of its redirects.
type simple struct {
	words, redirects []string
}

// split parses a shell line into simple commands at `;`, `&`, `&&`, `|`, `||` and line breaks. Quotes, escapes and
// `$( )` stay inside a word; expand reads them.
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
		dup         bool // `>&`, `<&`: the target is a file descriptor or a file
	)
	end := func() {
		if !inWord {
			return
		}
		w := word.String()
		switch {
		case redirecting:
			if !dup || strings.Trim(w, "0123456789-") != "" {
				cur.redirects = append(cur.redirects, w)
			}
			redirecting = false
		default:
			cur.words = append(cur.words, w)
		}
		word.Reset()
		inWord = false
	}
	rs := []rune(line)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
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
		case r == '(' && i > 0 && rs[i-1] == '$':
			depth++
		case r == ' ' || r == '\t':
			end()
			continue
		case r == '>' || r == '<' || r == '&' && i+1 < len(rs) && rs[i+1] == '>':
			if inWord && strings.Trim(word.String(), "0123456789") == "" {
				word.Reset() // the file descriptor of `2>`
				inWord = false
			}
			end()
			op := string(r)
			for i+1 < len(rs) && strings.ContainsRune("<>&|", rs[i+1]) { // `>>`, `>|`, `&>`, `>&`
				i++
				op += string(rs[i])
			}
			redirecting, dup = true, len(op) > 1 && strings.HasSuffix(op, "&")
			continue
		case r == ';' || r == '&' || r == '|' || r == '\n':
			end()
			redirecting = false
			if len(cur.words)+len(cur.redirects) > 0 {
				out = append(out, cur)
			}
			cur = simple{}
			continue
		}
		word.WriteRune(r)
		inWord = true
	}
	if quote != 0 || escape || depth > 0 {
		return nil, errors.New("the command cannot be parsed")
	}
	end()
	if len(cur.words)+len(cur.redirects) > 0 {
		out = append(out, cur)
	}
	return out, nil
}

// expand gives the value of a raw word: quotes removed, escapes and `$NAME`, `${NAME}` resolved through vars.
// ok is false for an unknown variable, a command substitution or a special parameter: the guard cannot read it.
func expand(w string, vars func(string) (string, bool)) (string, bool) {
	var b strings.Builder
	rs := []rune(w)
	var quote rune
	for i := 0; i < len(rs); i++ {
		r := rs[i]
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
		case r == '`':
			return "", false
		case r == '$' && i+1 < len(rs):
			name, n := varName(rs[i+1:])
			v, ok := vars(name)
			if name == "" || !ok {
				return "", false
			}
			b.WriteString(v)
			i += n
			continue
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

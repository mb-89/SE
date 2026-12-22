package line

import (
	"errors"
	"slices"
	"strings"

	"se/internal/process/guards/shell"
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
		redirecting bool
		dup         bool // `>&`: the target is a file descriptor or a file
		reading     bool // the word after `<`, `<&` or `<<<`: what the command reads
		heredoc     bool // the word after `<<`: the delimiter of a here-document
		tabs        bool // `<<-`: the body's lines may start with tabs
		pending     []shell.Delimiter
		at          int // the rune the parser is at
	)
	end := func() {
		if !inWord {
			return
		}
		w := word.String()
		switch {
		case heredoc:
			pending = append(pending, shell.Delimiter{Word: strings.NewReplacer(`'`, "", `"`, "", `\`, "").Replace(w), Tabs: tabs})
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
		case quote != '\'' && substituted(rs, i, quote != 0):
			if quote == 0 && r != '$' && r != '`' {
				end() // a process substitution: a word of its own
			}
			j, _, ok := substitution(rs, i)
			if !ok {
				return nil, errUnparsed
			}
			word.WriteString(string(rs[i : j+1]))
			inWord, i = true, j
			continue
		case quote != 0:
			if r == quote {
				quote = 0
			}
		case r == '\'' || r == '"':
			quote = r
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
				i = shell.SkipBodies(rs, i, pending)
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
	if quote != 0 || escape {
		return nil, errUnparsed
	}
	at = len(rs)
	end()
	if len(cur.words)+len(cur.redirects) > 0 {
		out = append(out, cur)
	}
	return out, nil
}

var errUnparsed = errors.New("the command cannot be parsed")

// substituted says whether a command substitution starts at i, or a process substitution outside double quotes.
func substituted(rs []rune, i int, double bool) bool {
	return rs[i] == '`' || i+1 < len(rs) && rs[i+1] == '(' && (rs[i] == '$' || !double && (rs[i] == '<' || rs[i] == '>'))
}

// substitution gives the index of the end of the substitution at i, and the line that the shell runs for it: "" for an
// arithmetic one.
func substitution(rs []rune, i int) (end int, line string, ok bool) {
	if rs[i] == '`' {
		if end, ok = shell.Backtick(rs, i); ok {
			line = strings.NewReplacer("\\`", "`", `\\`, `\`, `\$`, "$").Replace(string(rs[i+1 : end]))
		}
		return end, line, ok
	}
	if end, ok = shell.Closing(rs, i+1, false); ok && rs[i+2] != '(' {
		line = string(rs[i+2 : end])
	}
	return end, line, ok
}

// inner gives the lines of the substitutions in a raw word: the shell runs them before the command of the word.
func inner(w string) []string {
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
		case substituted(rs, i, quote != 0):
			end, line, ok := substitution(rs, i)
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

// unknown stands in the value of a word for a part that the guard cannot read: an unknown variable, a substitution.
const unknown = "\x00"

// isKnown says whether the guard read each part of the value v.
func isKnown(v string) bool { return !strings.Contains(v, unknown) }

// expand gives the value of a raw word: quotes removed, escapes and `$NAME`, `${NAME}` resolved through vars, and
// a `~` or `~<user>` (the user USER or LOGNAME names) resolved to HOME where the shell expands it: at the start of
// the word and, in a word `NAME=value`, after the first `=` and after each `:` (bash does so in the arguments of a
// command too: `dd of=~/x`). An unknown variable, a substitution, a special parameter and another user's home folder give
// unknown in their place, and ok is false.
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
				return unknown, false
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
		case substituted(rs, i, quote != 0):
			end, _, ok := substitution(rs, i)
			if !ok {
				return unknown, false
			}
			b.WriteString(unknown)
			i = end
			continue
		case r == '$' && i+1 < len(rs):
			name, n := varName(rs[i+1:])
			if name == "" && n == 0 {
				break // a dollar sign
			}
			v, ok := vars(name)
			if !ok {
				v = unknown
			}
			b.WriteString(v)
			i += n
			continue
		case quote == 0 && assign && (r == ':' || r == '=' && !strings.Contains(b.String(), "=")):
			tilde = true
		}
		b.WriteRune(r)
	}
	return b.String(), isKnown(b.String())
}

// varName reads the name after `$`: NAME or {NAME}, and the runes it takes. The name is "" for another expansion, such as
// ${NAME:-x}, $1 or $?; nothing is taken where none starts.
func varName(rs []rune) (string, int) {
	if len(rs) == 0 {
		return "", 0
	}
	braced := rs[0] == '{'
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
	case braced && n < len(rs) && n > start && rs[n] == '}':
		return string(rs[start:n]), n + 1
	case braced:
		return "", max(slices.Index(rs, '}'), 0) + 1
	case n > start:
		return string(rs[:n]), n
	case strings.ContainsRune("0123456789?!@*#-$'", rs[0]):
		return "", 1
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

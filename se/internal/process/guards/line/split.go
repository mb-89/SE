package line

import (
	"slices"
	"strings"

	"se/internal/process/guards/shell"
)

// substitution gives the index of the end of the substitution at i, and the line that the shell runs for it: "" for an
// arithmetic one.
func substitution(rs []rune, i int) (end int, line string, ok bool) {
	end, ok = shell.End(rs, i, false)
	switch {
	case !ok:
	case rs[i] == '`':
		line = strings.NewReplacer("\\`", "`", `\\`, `\`, `\$`, "$").Replace(string(rs[i+1 : end]))
	case rs[i+2] != '(':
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
		case shell.Substituted(rs, i, quote != 0):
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
		case shell.Substituted(rs, i, quote != 0):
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

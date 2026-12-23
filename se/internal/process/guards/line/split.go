package line

import (
	"path"
	"slices"
	"strings"

	"se/internal/process/guards/shell"
)

// unknown stands in the value of a word for a part that the guard cannot read: an unknown variable, a substitution.
const unknown = "\x00"

// newDir stands for the name of a folder that mktemp -d makes, and tempDir for a folder in the temp folder of the system, which is no part
// of a project: the guard asks nothing of what the line does in it.
const (
	newDir   = "$(mktemp)" // no space: a word with one falls apart
	tempRoot = "/" + newDir
	tempDir  = tempRoot + "/1/2/3" // so that ../.. does not leave it: nobody knows what lies around the root
)

// callDir is the folder of the call in the value of a word ($PWD): the reader takes a path from there.
const callDir = "/\x02"

// made gives the folder that the substitution s makes with mktemp -d, or names with pwd; unknown for any other one.
func made(s string, vars func(string) (string, bool)) string {
	in := strings.Fields(strings.Trim(strings.TrimSuffix(strings.TrimPrefix(s, "$("), ")"), "`"))
	if len(in) > 0 && in[0] == "pwd" {
		if dir, ok := vars("PWD"); ok {
			return dir
		}
	}
	if len(in) == 0 || in[0] != "mktemp" || strings.ContainsAny(s, "|;&\n") {
		return unknown
	}
	c := grammar{short: "p", long: "tmpdir suffix"}.read(in[1:])
	folder, temp, at := false, false, ""
	for _, o := range c.opts {
		switch o.name {
		case "d", "directory":
			folder = true
		case "t":
			temp = true
		case "p", "tmpdir":
			at = o.value
		}
	}
	if at == "" && !temp && len(c.plain) > 0 && !strings.Contains(c.plain[0], ">") { // the template is a path
		at = path.Dir(strings.Trim(c.plain[0], `"'`))
	}
	dir, ok := expand(at, vars)
	if at == "" {
		dir, _ = vars("TMPDIR")
	}
	switch {
	case !folder || !ok || !isKnown(dir):
		return unknown
	case dir == "":
		return tempDir
	default:
		return dir + "/" + newDir
	}
}

// inTemp says whether the path p is in such a folder.
func inTemp(p string) bool { return under(p, tempRoot) }

// leaves says whether the path t, taken from the folder dir, goes out of such a folder.
func leaves(dir, t string) bool { return inTemp(dir) && !isAbs(t) && !inTemp(join(dir, t)) }

// isKnown says whether the guard read each part of the value v.
func isKnown(v string) bool { return !strings.Contains(v, unknown) }

// maxWord bounds the value of a word: no path is so long.
const maxWord = 1 << 16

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
		if b.Len() > maxWord {
			return unknown, false
		}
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
			end, ok := shell.End(rs, i, false)
			if !ok {
				return unknown, false
			}
			b.WriteString(made(string(rs[i:end+1]), vars))
			i = end
			continue
		case r == '$' && i+1 < len(rs):
			name, n := varName(rs[i+1:])
			if t, _, ok := strings.Cut(string(rs[i+1:i+1+n]), ":-"); ok && oneOf("{TMPDIR {TEMP {TMP", t) { // ${TMPDIR:-/tmp}
				name = t[1:]
			}
			if name == "" && n == 0 {
				break // a dollar sign
			}
			v, ok := vars(name)
			if !ok {
				v = unknown
				if oneOf("TMPDIR TEMP TMP", name) {
					v = tempDir
				}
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
		if end := slices.Index(rs, '}'); end >= 0 {
			return "", end + 1
		}
		return "", len(rs)
	case n > start:
		return string(rs[:n]), n
	case strings.ContainsRune("123456789", rs[0]): // an argument of a function
		return string(rs[:1]), 1
	case strings.ContainsRune("0?!@*#-$'", rs[0]):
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

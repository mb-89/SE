package shell

import (
	"encoding/base64"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf16"
)

// Kind is the language of a shell line.
type Kind string

// The languages that the sentinel reads.
const (
	Bash Kind = "bash"
	Pwsh Kind = "pwsh"
	Cmd  Kind = "cmd"
)

// KindOf gives the language of the lines that the shell tool runs; false: it is no shell.
func KindOf(tool string) (Kind, bool) {
	switch dialect(tool) {
	case "bash":
		return Bash, true
	case "ps":
		return Pwsh, true
	case "old":
		if Program(tool) == "cmd" {
			return Cmd, true
		}
		return Pwsh, true
	}
	return "", false
}

// Split gives the simple commands of a line as bash writes them, whatever shell runs it: so one reader reads the writes, the
// folders and the branches of all of them. A command of PowerShell or cmd that changes files or the folder stands as the
// program of Unix that does the same (Set-Content is tee, Set-Location is cd), and each backslash of a path is a slash.
func Split(s string, k Kind) ([]Simple, error) {
	if k == Cmd {
		s = fromCmd(s)
	}
	l, err := lex(s, k == Pwsh)
	if err != nil || k == Bash {
		return l.simple, err
	}
	var out []Simple
	named := map[string]string{}
	for i, c := range l.simple {
		l.simple[i] = blank(c, k)
	}
	for i, c := range l.simple {
		if k == Pwsh && i+2 < len(l.simple) && len(c.Words) > 0 && l.simple[i+1].Sub == 1 {
			if as, paths := netCall(c.Words[len(c.Words)-1]); as != "" { // [IO.File]::WriteAllText('a.md', 'x')
				args := l.simple[i+2]
				args.Words, args.Ends = append([]string{as}, args.Words...), append([]int{0}, args.Ends...)
				is := fromPwsh(args, named)
				last := &is[len(is)-1]
				if n := slices.IndexFunc(last.Words[1:], func(w string) bool { return !strings.HasPrefix(w, "-") }) + 1 + paths; n < len(last.Words) {
					last.Words, last.Ends = last.Words[:n], last.Ends[:n] // what stands behind the paths is text
				}
				out = append(out, is...)
			}
		}
		switch {
		case k == Cmd && len(c.Words) > 0:
			out = append(out, unix(c, slices.DeleteFunc(slices.Clone(c.Words), cmdSwitch), cmdNames(), named))
		case k == Cmd:
			out = append(out, c)
		case c.Sub == Block || c.Sub == -Block:
			out = append(out, c)
		case c.Sub == 0: // the parentheses of PowerShell start no shell of their own
			if c.Op == "(" && len(c.Words) > 0 && pwshNames()[strings.ToLower(c.Words[0])] != "" {
				c.Words, c.Ends = append(slices.Clone(c.Words), "$("), append(slices.Clone(c.Ends), c.Ends[len(c.Ends)-1]) // what they give is an argument
			}
			out = append(out, fromPwsh(c, named)...)
		}
	}
	return out, nil
}

// netFile is a method of .NET on a file or a folder.
var netFile = regexp.MustCompile(`(?i)\[(?:system\.)?io\.(?:file|directory|fileinfo|directoryinfo)\]::(\w+)$`)

// netCall gives the command of PowerShell that does what the method of .NET in the word w does to files, "" for none, and how many of its
// arguments are paths.
func netCall(w string) (as string, paths int) {
	m := netFile.FindStringSubmatch(w)
	if m == nil {
		return "", 0
	}
	name := strings.ToLower(m[1])
	for as, starts := range map[string]string{"set-content": "write append create open", "copy-item": "copy replace", "move-item": "move", "remove-item": "delete"} {
		for _, s := range strings.Fields(starts) {
			if strings.HasPrefix(name, s) && name != "openread" && name != "opentext" {
				if as == "copy-item" || as == "move-item" {
					return as, 2
				}
				return as, 1
			}
		}
	}
	return "", 0
}

// noBlank is a cd that has its path or its switch with no blank before it, which cmd takes.
var noBlank = regexp.MustCompile(`(?i)^(cd|chdir)([./\\].*)$`)

// blank gives c with the blank after a cd that has none. PowerShell knows two such words, the commands cd.. and cd\.
func blank(c Simple, k Kind) Simple {
	if len(c.Words) == 0 {
		return c
	}
	m := noBlank.FindStringSubmatch(c.Words[0])
	if m == nil || k == Pwsh && strings.Trim(m[2], `\/`) != "" && m[2] != ".." {
		return c
	}
	to := []string{m[2]}
	if len(m[2]) > 2 && cmdSwitch(m[2][:2]) && strings.EqualFold(m[2][:2], "/d") && k == Cmd { // cd/dC:/w
		to = []string{m[2][:2], m[2][2:]}
	}
	c.Words = slices.Concat([]string{m[1]}, to, c.Words[1:])
	c.Ends = slices.Concat(slices.Repeat(c.Ends[:1], 1+len(to)), c.Ends[1:])
	return c
}

// cmdSwitch says whether w is an option of cmd: /q, /d.
func cmdSwitch(w string) bool { return len(w) == 2 && w[0] == '/' && unicode.IsLetter(rune(w[1])) }

// fromCmd gives a line of cmd as bash writes it: ^ escapes, & ends a command, %X% is a variable, and a quote ' is a letter.
func fromCmd(s string) string {
	var b strings.Builder
	rs := []rune(s)
	quoted := false
	for i := 0; i < len(rs); i++ {
		switch r := rs[i]; {
		case r == '"':
			quoted = !quoted
			b.WriteRune(r)
		case r == '\\':
			b.WriteRune('/')
		case r == '^' && !quoted && i+1 < len(rs):
			i++
			b.WriteString(`\` + string(rs[i]))
		case r == '&' && !quoted && i+1 < len(rs) && rs[i+1] == '&':
			b.WriteString("&&")
			i++
		case r == '&' && !quoted:
			b.WriteRune(';')
		case r == '%' && slices.Index(rs[i+1:], '%') > 0:
			n := slices.Index(rs[i+1:], '%')
			b.WriteString("${" + string(rs[i+1:i+1+n]) + "}")
			i += n + 1
		case strings.ContainsRune("'$`;#", r):
			b.WriteString(`\` + string(r))
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// encoded gives the line of -EncodedCommand of PowerShell, "" when it is none.
func encoded(s string) string {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b)%2 != 0 {
		return ""
	}
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	return string(utf16.Decode(u))
}

// typed is a type before a variable: [string]$d.
var typed = regexp.MustCompile(`^\[[\w.\[\]]+\](\$)`)

// fromPwsh gives a simple command of PowerShell as bash writes it: an assignment, and the command whose result it takes.
func fromPwsh(c Simple, named map[string]string) []Simple {
	var out []Simple
	words, ends := c.Words, c.Ends
	if len(words) > 0 {
		words = append([]string{typed.ReplaceAllString(words[0], "$1")}, words[1:]...)
	}
	if len(words) > 0 && strings.HasPrefix(words[0], "$") {
		name, n := pwshVar([]rune(words[0]))
		rest := string([]rune(words[0])[n:])
		if rest == "" && len(words) > 1 && strings.HasPrefix(words[1], "=") {
			rest, words, ends = words[1], words[1:], ends[1:]
		}
		if name != "" && strings.HasPrefix(rest, "=") && !strings.HasPrefix(rest, "==") {
			if rest = rest[1:]; rest == "" {
				words, ends = words[1:], ends[1:]
			} else {
				words[0] = rest
			}
			value := "$(" // what the guard cannot read
			if len(words) == 1 && strings.ContainsAny(words[0][:1], `'"$0123456789`) {
				if vs := pwshWords(words[0]); len(vs) == 1 {
					value = vs[0]
				}
				words = nil
			}
			out = append(out, Simple{Words: []string{name + "=" + value}, Ends: []int{0}})
		}
	}
	is := Simple{Op: c.Op}
	for _, r := range c.Redirects {
		is.Redirects = append(is.Redirects, pwshWords(r)[0])
	}
	if len(words) == 0 {
		if len(is.Redirects) > 0 || len(out) == 0 {
			return append(out, is)
		}
		out[0].Op = c.Op
		return out
	}
	var raw []string
	more := false // the word before ended in the comma of a list
	for i, w := range words {
		vs := pwshWords(w)
		for j, v := range vs {
			if v == "" && len(vs) > 1 { // before or after a comma
				continue
			}
			if v == "" {
				v = `""`
			}
			if (j > 0 || more) && len(raw) > 0 {
				v = listed + v
			}
			raw, is.Ends = append(raw, v), append(is.Ends, ends[i])
			more = false
		}
		more = len(vs) > 1 && vs[len(vs)-1] == ""
	}
	is.Words = raw
	return append(out, unix(is, raw, pwshNames(), named))
}

// listed marks a word that belongs to the list of the word before it: a, b.
const listed = "\x01"

// pwshVar reads the variable at the start of rs: its name for bash, and the runes it takes; "" when none starts there. A
// variable of the environment keeps its name; one of PowerShell gets a name of its own, for its names ignore case.
func pwshVar(rs []rune) (string, int) {
	i, end := 1, 0
	if len(rs) > 1 && rs[1] == '{' {
		n := slices.Index(rs, '}')
		if n < 0 {
			return "", 0
		}
		i, end = 2, n+1
	}
	part := func(j int) bool {
		return j < len(rs) && (rs[j] == '_' || unicode.IsLetter(rs[j]) || unicode.IsDigit(rs[j]))
	}
	j := i
	for part(j) || j > i && j < len(rs) && rs[j] == ':' && part(j+1) {
		j++
	}
	if j == i {
		return "", 0
	}
	if end == 0 {
		end = j
	}
	scope, name, ok := strings.Cut(string(rs[i:j]), ":")
	switch {
	case ok && strings.EqualFold(scope, "env"):
		return name, end
	case !ok:
		name = scope
	}
	if name = strings.ToLower(name); name == "home" {
		return "HOME", end
	}
	return "ps_" + name, end
}

// pwshEscape gives the character that a backtick makes of the letter behind it: `n is a line break. Any other one stands
// for itself.
func pwshEscape(r rune) rune {
	switch r {
	case 'n':
		return '\n'
	case 'r':
		return '\r'
	case 't':
		return '\t'
	}
	return r
}

// pwshWords gives a word of PowerShell as words of bash, with no quotes: an escape stands before each letter that bash would read.
// A comma outside quotes parts a list.
func pwshWords(w string) []string {
	var out []string
	var b strings.Builder
	rs := []rune(w)
	var quote rune
	letter := func(r rune) {
		switch {
		case r == '\\':
			b.WriteRune('/')
		case r == '\n': // bash drops a line break behind an escape
			b.WriteString("'\n'")
		case r > 127 || unicode.IsLetter(r) || unicode.IsDigit(r) || strings.ContainsRune("_-./:+@%{}*?[]", r):
			b.WriteRune(r)
		default:
			b.WriteString(`\` + string(r))
		}
	}
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		next := rune(0)
		if i+1 < len(rs) {
			next = rs[i+1]
		}
		switch {
		case quote == '\'' && r == '\'' && next == '\'' || quote == '"' && r == '"' && next == '"':
			letter(r)
			i++
		case quote != 0 && r == quote:
			quote = 0
		case r == '~' && b.Len() == 0 && (next == 0 || next == '/' || next == '\\' || next == quote):
			b.WriteRune(r)
		case quote == '\'':
			letter(r)
		case r == '`' && next != 0:
			letter(pwshEscape(next))
			i++
		case r == '$' && next == '(':
			end, ok := closing(rs, i+1, true)
			if !ok {
				end = len(rs) - 1
			}
			b.WriteString(string(rs[i : end+1]))
			i = end
		case r == '$':
			name, n := pwshVar(rs[i:])
			switch name {
			case "":
				letter(r)
				continue
			case "ps_null":
				b.WriteString("/dev/null")
			case "ps_pwd":
				b.WriteString(".")
			default:
				if b.Len() == 0 {
					b.WriteString(`""`) // PowerShell does not part the value at its spaces
				}
				b.WriteString("${" + name + "}")
			}
			i += n - 1
		case quote == 0 && (r == '\'' || r == '"'):
			quote = r
		case quote == 0 && r == ',':
			out = append(out, b.String())
			b.Reset()
		default:
			letter(r)
		}
	}
	return append(out, b.String())
}

// pwshNames gives the program of Unix for each command of PowerShell that changes files or the folder, and for its aliases.
var pwshNames = sync.OnceValue(func() map[string]string {
	return names(map[string]string{
		"cd":       "set-location sl chdir cd",
		"pushd":    "push-location pushd",
		"popd":     "pop-location popd",
		"cp":       "copy-item copy cpi cp",
		"mv":       "move-item move mi mv",
		"ren":      "rename-item ren rni",
		"rm":       "remove-item rm del erase rd ri rmdir",
		"tee":      "set-content sc add-content ac out-file clear-content clc tee-object tee export-csv epcsv export-clixml",
		"touch":    "new-item ni",
		"mkdir":    "mkdir md",
		"eval":     "invoke-expression iex",
		"curl":     "invoke-webrequest iwr invoke-restmethod irm",
		"tar":      "expand-archive",
		"zip":      "compress-archive",
		"setalias": "set-alias sal new-alias nal",
	})
})

// cmdNames is the same for cmd.
var cmdNames = sync.OnceValue(func() map[string]string {
	return names(map[string]string{"cd": "cd chdir", "cp": "copy xcopy", "mv": "move", "ren": "ren rename", "rm": "del erase rd rmdir", "mkdir": "md mkdir"})
})

// names turns a table of programs with their names into one of names with their program.
func names(of map[string]string) map[string]string {
	out := map[string]string{}
	for as, ns := range of {
		for _, n := range strings.Fields(ns) {
			out[n] = as
		}
	}
	return out
}

// valued gives the full name of an option of PowerShell that takes a value: PowerShell takes the start of a name. "" for a switch.
func valued(name string) string {
	name = strings.ToLower(name)
	short := map[string]string{"lp": "path", "ea": "erroraction", "wa": "warningaction", "ov": "outvariable", "ev": "errorvariable", "pv": "pipelinevariable", "type": "itemtype"}
	if full, ok := short[name]; ok {
		return full
	}
	for _, full := range strings.Fields("path literalpath pspath filepath destinationpath destination newname name value itemtype target " +
		"outfile uri method body headers filter include exclude encoding erroraction warningaction informationaction progressaction outvariable " +
		"errorvariable warningvariable outbuffer pipelinevariable delimiter width stream credential inputobject variable scope stackname") {
		if len(name) > 1 && strings.HasPrefix(full, name) {
			switch full {
			case "literalpath", "pspath", "filepath":
				return "path"
			case "destinationpath":
				return "destination"
			}
			return full
		}
	}
	return ""
}

// params reads the words after a command of PowerShell: the values by the full name of their option. pos names the options that the
// words without one stand for, in their order; more words stand as rest.
func params(words []string, pos ...string) map[string][]string {
	out := map[string][]string{}
	to := ""
	for i := 0; i < len(words); i++ {
		w := words[i]
		if strings.HasPrefix(w, listed) {
			if to != "" {
				out[to] = append(out[to], w)
			}
			continue
		}
		if len(w) > 1 && w[0] == '-' && unicode.IsLetter(rune(w[1])) {
			name, v, inline := strings.Cut(w[1:], ":")
			switch to = valued(name); {
			case to == "":
			case inline:
				out[to] = append(out[to], v)
			case i+1 < len(words):
				i++
				out[to] = append(out[to], words[i])
			}
			continue
		}
		to = "rest"
		for len(pos) > 0 {
			p := pos[0]
			pos = pos[1:]
			if len(out[p]) == 0 {
				to = p
				break
			}
		}
		out[to] = append(out[to], w)
	}
	return out
}

// provider is a path that is no file: Env:X, Variable:x.
var provider = regexp.MustCompile(`^\w{2,}:`)

// unix gives the command c, whose words are raw, as the program of Unix that does the same, by the table of; named are the aliases that
// the line made. Any other command stays as it is.
func unix(c Simple, raw []string, of, named map[string]string) Simple {
	if len(raw) == 0 {
		return c
	}
	bare := func(w string) string { return Program(strings.NewReplacer(`\`, "", `"`, "").Replace(w)) }
	prog := bare(raw[0])
	if as, ok := named[prog]; ok {
		raw = append([]string{as}, raw[1:]...)
		prog = bare(as)
	}
	words, args := raw, raw[1:]
	switch as := of[prog]; as {
	case "":
		c.Ends = c.Ends[:len(raw)]
	case "popd":
		words = []string{"popd"}
	case "cd", "pushd":
		words = []string{as}
		if p := params(args, "path")["path"]; len(p) > 0 {
			words = append(words, p[0])
		} else if as == "pushd" { // PowerShell keeps the folder and stays
			words = append(words, ".")
		}
	case "cp", "mv", "ren":
		p := params(args, "path", "destination")
		from, to := slices.Concat(p["path"], p["rest"]), "."
		if d := slices.Concat(p["destination"], p["newname"]); len(d) > 0 {
			to = d[0]
		}
		if as == "ren" && len(from) > 0 {
			to = from[0][:strings.LastIndex(from[0], "/")+1] + to
		}
		as = map[string]string{"cp": "cp -r"}[as]
		words = slices.Concat(strings.Fields(as), from, []string{to})
		if as == "" {
			words = slices.Concat([]string{"mv"}, words)
		}
	case "rm":
		p := params(args, "path")
		words = slices.Concat([]string{"rm", "-r"}, p["path"], p["rest"])
	case "mkdir":
		p := params(args, "path")
		words = slices.Concat([]string{"mkdir", "-p"}, p["path"], p["rest"])
	case "tee":
		words = append([]string{"tee"}, params(args, "path", "value")["path"]...)
	case "curl":
		words = append([]string{"tee"}, params(args, "uri")["outfile"]...)
	case "zip":
		words = append([]string{"tee"}, params(args, "path", "destination")["destination"]...)
	case "tar":
		words = append([]string{"tar", "-x", "-C"}, append(params(args, "path", "destination")["destination"], ".")[0])
	case "touch":
		p := params(args, "path")
		at := append(p["path"], ".")[0]
		if n := p["name"]; len(n) > 0 {
			at += "/" + n[0]
		}
		words = []string{"touch", at}
		switch t := strings.ToLower(strings.Join(p["itemtype"], "")); {
		case strings.HasPrefix(t, "d"):
			words = []string{"mkdir", "-p", at}
		case strings.HasSuffix(t, "link") || t == "junction":
			if to := slices.Concat(p["target"], p["value"]); len(to) > 0 {
				words = []string{"ln", "-s", to[0], at}
			}
		}
	case "setalias":
		if p := params(args, "name", "value"); len(p["name"]) > 0 && len(p["value"]) > 0 {
			named[strings.ToLower(p["name"][0])] = p["value"][0]
		}
		words = []string{"alias"}
	default: // eval
		words = append([]string{as}, args...)
	}
	if of[prog] != "" {
		words = slices.DeleteFunc(words, func(w string) bool { return provider.MatchString(w) })
		c.Ends = slices.Repeat(c.Ends[:1], len(words))
	}
	c.Words = nil
	for _, w := range words {
		c.Words = append(c.Words, strings.TrimPrefix(w, listed))
	}
	return c
}

// Started gives the command that Start-Process runs, with env -C for its folder; any other command stays as it is.
func Started(args []string) []string {
	if len(args) < 2 || !slices.Contains([]string{"start-process", "saps", "start"}, Program(args[0])) {
		return args
	}
	prog, dir := "", ""
	var rest []string
	for i := 1; i < len(args); i++ {
		value := func() string {
			if i+1 < len(args) {
				i++
				return args[i]
			}
			return ""
		}
		switch a := strings.ToLower(args[i]); a {
		case "-filepath":
			prog = value()
		case "-argumentlist", "-args", "-wait", "-nonewwindow", "-passthru", "-loaduserprofile":
		case "-workingdirectory":
			dir = value()
		case "-windowstyle", "-verb", "-credential", "-redirectstandardoutput", "-redirectstandarderror", "-redirectstandardinput":
			value()
		default:
			if prog == "" {
				prog = args[i]
			} else {
				rest = append(rest, strings.Fields(strings.NewReplacer(",", " ", `"`, "", "'", "").Replace(args[i]))...)
			}
		}
	}
	if prog == "" {
		return args
	}
	if dir != "" {
		return append([]string{"env", "-C", dir, prog}, rest...)
	}
	return append([]string{prog}, rest...)
}

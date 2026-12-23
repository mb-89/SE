package shell

import (
	"maps"
	"regexp"
	"slices"
	"strings"
)

// Run is one simple command that a shell line runs, wherever the line holds it: its words with the variables of the
// line in place, the variables in force for it, and the line that holds it (that of a shell inside, or of a substitution).
type Run struct {
	Words []string
	Vars  map[string]string
	Line  string

	c      command
	called bool // PowerShell's call operator runs it
	ps     bool // a line of PowerShell holds it
}

const (
	maxDepth = 8       // the shells within shells that the guard reads (sh -c "sh -c '...'")
	maxTurns = 16      // the turns of a loop that the guard reads
	maxWork  = 2000    // about one for each command
	maxGrown = 1 << 18 // the text of all the values that the guard puts into a line: variables can hold variables
)

// Runs gives each simple command that the line runs, also in a loop, a condition, a function, a subshell, a substitution,
// a shell with -c, eval, xargs and find -exec. A word that is a variable of the line, or of env, is its value; with no
// quotes its parts are words of their own. What the guard cannot read stays as it is written ($X). Subshells do not end
// a variable here: the sentinel reads more, not less. An error: the line, or one inside it, cannot be read.
func Runs(line string, k Kind, env map[string]string) ([]Run, error) {
	rd := reader{left: maxWork, env: env, turns: map[string][]word{}, named: map[string][]string{}}
	rd.line(line, k, map[string]string{}, 0)
	return rd.out, rd.err
}

// reader reads a line into its runs.
type reader struct {
	left  int // the work that the guard still does for the line
	grown int // the text of the values so far (maxGrown)
	ps    bool
	env   map[string]string
	turns map[string][]word   // the values of the variable of each loop
	named map[string][]string // the aliases that the line made, in small letters
	out   []Run
	err   error
}

// line reads a line of the language k with the variables vars, which its assignments change.
func (rd *reader) line(s string, k Kind, vars map[string]string, depth int) {
	was := rd.ps
	defer func() { rd.ps = was }()
	rd.ps = k == Pwsh
	if k == Cmd {
		s = fromCmd(s)
	}
	if rd.left -= len(s) / 1000; depth > maxDepth || rd.left < 0 {
		rd.err = errLong
		return
	}
	l, err := lex(s, rd.ps)
	if err != nil {
		rd.err = err
		return
	}
	for _, c := range l.commands {
		for _, w := range c {
			for _, in := range w.subs { // the shell runs the substitutions first
				rd.line(in, k, maps.Clone(vars), depth+1)
			}
		}
		if len(c) > 3 && (c[0].text == "for" || c[0].text == "select") && c[2].text == "in" {
			rd.turns[c[1].text] = c[3:min(len(c), 3+maxTurns)]
			delete(vars, c[1].text)
			continue
		}
		turned := false
		for _, w := range c {
			n := varName(w.text)
			if vs := rd.turns[n]; n != "" && vs != nil && vars[n] == "" && !turned {
				turned = true
				for _, v := range vs {
					with := maps.Clone(vars)
					with[n] = v.text
					rd.command(c, with, s, depth)
				}
			}
		}
		if !turned {
			rd.command(c, vars, s, depth)
		}
	}
}

// command reads one simple command of the line s.
func (rd *reader) command(c command, vars map[string]string, s string, depth int) {
	if rd.left -= 1 + len(vars)/30 + len(c)/10; rd.left < 0 {
		rd.err = errLong
		return
	}
	if rd.ps && len(c) > 0 && !c[0].quoted && strings.HasPrefix(c[0].text, "$") { // $p = 'git', and $x = git push
		if n, v, ok := strings.Cut(c[0].text, "="); ok && varName(n) != "" {
			vars[strings.ToLower(varName(n))] = v
			return
		}
		if n := strings.ToLower(varName(c[0].text)); n != "" && len(c) > 1 && c[1].text == "=" {
			delete(vars, n)
			if len(c) == 3 {
				vars[n] = c[2].text
			}
			rd.out = append(rd.out, Run{Words: wordsOf(c), Vars: maps.Clone(vars), Line: s, c: c, ps: rd.ps})
			if c = c[2:]; len(c) < 2 {
				return
			}
		}
	}
	called := len(c) > 0 && c[0].text == "&"
	local := maps.Clone(vars)
	for range maxDepth { // a variable may hold what stands before the program: C="timeout 9 git push"
		var own map[string]string
		c, own = stripVars(c)
		for n, v := range own {
			local[n] = rd.value(v, local)
		}
		if len(c) == 0 { // only assignments: they stay for the rest of the line
			maps.Copy(vars, local)
			return
		}
		if as, ok := rd.named[strings.ToLower(c[0].text)]; ok {
			c = append(wordsAs(as), c[1:]...)
		}
		if as := Started(wordsOf(c)); rd.ps && as[0] != c[0].text {
			c = wordsAs(as)
			continue
		}
		was := c[0].text
		if c = rd.valued(c, local); len(c) > 0 && c[0].text == was {
			break
		}
	}
	if len(c) == 0 {
		return
	}
	switch Program(c[0].text) {
	case "export", "declare", "typeset", "readonly", "local":
		for _, w := range c[1:] {
			if n, v, ok := strings.Cut(w.text, "="); ok && varForm.MatchString(n) {
				vars[n] = rd.value(v, local)
			}
		}
	case "alias", "set-alias", "new-alias", "sal", "nal":
		rd.alias(wordsOf(c)[1:])
	case "read", "mapfile", "readarray": // their words name variables that get a value from outside the line
		for _, w := range c[1:] {
			delete(vars, w.text)
		}
	}
	r := Run{Words: wordsOf(c), Vars: local, Line: s, c: c, called: called, ps: rd.ps}
	rd.out = append(rd.out, r)
	if in, k, ok := Wrapped(r.Words); ok {
		if k == "" {
			k = map[bool]Kind{true: Pwsh, false: Bash}[rd.ps]
		}
		rd.line(in, k, maps.Clone(local), depth+1)
	}
}

// alias keeps the aliases that the arguments of alias or of Set-Alias make.
func (rd *reader) alias(args []string) {
	if rd.ps {
		if p := params(args, "name", "value"); len(p["name"]) > 0 && len(p["value"]) > 0 {
			rd.named[strings.ToLower(p["name"][0])] = p["value"][:1]
		}
		return
	}
	for _, a := range args {
		if n, v, ok := strings.Cut(a, "="); ok && len(strings.Fields(v)) > 0 {
			rd.named[strings.ToLower(n)] = strings.Fields(v)
		}
	}
}

// wordsAs gives the texts as words without quotes.
func wordsAs(ts []string) command {
	var c command
	for _, t := range ts {
		c = append(c, word{text: t})
	}
	return c
}

// valued gives the words of c with the value of each word that is only a variable. The parts of a value without quotes
// are words of their own. This is the one place where a line grows, so it counts
// here: a line that grows too far ends the reading.
func (rd *reader) valued(c command, vars map[string]string) command {
	var out command
	for _, w := range c {
		v, ok := rd.lookup(varName(w.text), vars)
		if ok {
			if rd.grown += len(v) + 1; rd.grown > maxGrown {
				rd.left, rd.err = -1, errLong
				return nil
			}
		}
		switch {
		case !ok:
			out = append(out, w)
		case w.quoted || rd.ps:
			w.text = v
			out = append(out, w)
		default:
			for _, f := range strings.Fields(v) {
				out = append(out, word{text: f})
			}
		}
	}
	return out
}

// value gives the value of an assignment whose text is v: that of a variable, or the text.
func (rd *reader) value(v string, vars map[string]string) string {
	if x, ok := rd.lookup(varName(v), vars); ok {
		return x
	}
	return v
}

// lookup gives the variable n of the line, else of the environment.
func (rd *reader) lookup(n string, vars map[string]string) (string, bool) {
	if n == "" {
		return "", false
	}
	if v, ok := vars[n]; ok {
		return v, true
	}
	if v, ok := vars[strings.ToLower(n)]; ok && rd.ps { // PowerShell ignores the case of a name
		return v, true
	}
	v, ok := rd.env[n]
	return v, ok
}

// wordsOf gives the texts of the words of c.
func wordsOf(c command) []string {
	ws := make([]string, len(c))
	for i, w := range c {
		ws[i] = w.text
	}
	return ws
}

// varName gives the name of a word that is only a variable ($G or ${G}), or "".
func varName(w string) string {
	if strings.HasPrefix(w, "${") && strings.HasSuffix(w, "}") {
		w = "$" + w[2:len(w)-1]
	}
	if strings.HasPrefix(w, "$") && varForm.MatchString(w[1:]) {
		return w[1:]
	}
	return ""
}

// Wrapped gives the line that the command args runs, and its language ("" for that of the line that holds the command): that of a
// shell with -c, of PowerShell with -Command or -EncodedCommand, of cmd with /c, of eval, of trap, or of find -exec.
func Wrapped(args []string) (line string, k Kind, ok bool) {
	switch prog := Program(args[0]); prog {
	case "pwsh", "powershell":
		line, ok = commandOf(prog, args[1:])
		return line, Pwsh, ok
	case "cmd":
		for i, a := range args[1:] {
			if a = strings.ToLower(strings.TrimLeft(a, "/")); a == "c" || a == "k" { // Git Bash needs //c
				return joined(args[i+2:]), Cmd, len(args) > i+2
			}
		}
		return "", "", false
	case "sh", "bash", "zsh", "dash", "ksh", "ash", "mksh":
		line, ok = script(args)
		return line, Bash, ok
	}
	line, ok = held(args)
	return line, "", ok
}

// joined gives the arguments as one line; one with spaces beside others stands in quotes.
func joined(args []string) string {
	if len(args) == 1 {
		return args[0]
	}
	var out []string
	for _, a := range args {
		if strings.ContainsAny(a, " \t") {
			a = `"` + a + `"`
		}
		out = append(out, a)
	}
	return strings.Join(out, " ")
}

// commandOf gives the command that PowerShell gets in its arguments; a file that it runs is none.
func commandOf(prog string, args []string) (string, bool) {
	for i := 0; i < len(args); i++ {
		switch t := strings.ToLower(args[i]); {
		case pwshValued(t):
			i++
		case t == "-e" || t == "-ec" || t == "-enc" || prefixOf(t, "-encodedcommand", 4):
			if i+1 < len(args) {
				s := encoded(args[i+1])
				return s, s != ""
			}
		case t == "-c" || t == "/c" || t == "/command" || prefixOf(t, "-command", 4):
			return strings.Join(args[i+1:], " "), i+1 < len(args)
		case t == "-f" || prefixOf(t, "-file", 3):
			return "", false
		case !strings.HasPrefix(t, "-") && !strings.HasPrefix(t, "/"):
			return strings.Join(args[i:], " "), prog == "powershell" // pwsh takes a bare argument as a file
		}
	}
	return "", false
}

// held gives the line that eval, trap or find -exec runs.
func held(args []string) (string, bool) {
	prog := Program(args[0])
	switch {
	case prog == "eval" || prog == "iex" || prog == "invoke-expression":
		if len(args) > 1 && prefixOf(strings.ToLower(args[1]), "-command", 2) {
			args = args[1:]
		}
		return strings.Join(args[1:], " "), len(args) > 1
	case prog == "trap":
		if len(args) > 2 && !strings.HasPrefix(args[1], "-") {
			return args[1], true
		}
		return "", false
	case prog == "find":
		return executed(args)
	}
	return "", false
}

// script gives the line that a shell of Unix gets with -c.
func script(args []string) (string, bool) {
	c := false
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-o" || a == "+o" || a == "-O" || a == "+O" || a == "--rcfile" || a == "--init-file":
			i++
		case strings.HasPrefix(a, "--"):
		case len(a) > 1 && (a[0] == '-' || a[0] == '+'):
			c = c || a[0] == '-' && strings.ContainsRune(a, 'c')
		default:
			return a, c // a script file without -c: the guard cannot read it
		}
	}
	return "", false
}

// executed gives the commands that find runs (-exec, -execdir, -ok, -okdir) as one line.
func executed(args []string) (string, bool) {
	var lines []string
	for i := 1; i < len(args); i++ {
		if !slices.Contains([]string{"-exec", "-execdir", "-ok", "-okdir"}, args[i]) {
			continue
		}
		var ws []string
		for i++; i < len(args) && args[i] != ";" && args[i] != "+"; i++ {
			ws = append(ws, Quote(args[i]))
		}
		if len(ws) > 0 {
			lines = append(lines, strings.Join(ws, " "))
		}
	}
	return strings.Join(lines, "; "), len(lines) > 0
}

// Quote gives s as one shell word: as it is when it has only safe characters, else in single quotes.
func Quote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_./{}") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// Opening gives how many words at the start of args run nothing: the words of the shell's grammar before a command
// (if, then, the braces of a group) and the name of a function.
func Opening(args []string) int {
	n := 0
	for n < len(args) {
		switch {
		case args[n] == "function" && len(args) > n+2:
			n += 2
		case slices.Contains(strings.Fields("! { } if then else elif fi do done while until coproc"), args[n]):
			n++
		default:
			return n
		}
	}
	return n
}

// Looked says whether command only looks for a program (command -v git), and runs none.
func Looked(args []string) bool {
	return len(args) > 1 && args[0] == "command" && (args[1] == "-v" || args[1] == "-V")
}

// element is the start of an assignment that a variable's form does not have: a[1]=x, a+=(x).
var element = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\[[^]]*\])?\+?=`)

// Unread says what of the command the guard cannot read, "" when it reads what runs: the program, the command of a
// program that the rules watch, or the script that a shell reads from its input. An argument that it cannot read, such
// as the branch in git push origin $B, hides no command.
func (r Run) Unread() string {
	hidden := func(w string) bool { return strings.ContainsAny(w, "$`\x00") || w == "{}" }
	prog := Program(r.Words[0])
	switch {
	case element.MatchString(r.Words[0]), r.ps && !r.called && strings.HasPrefix(r.Words[0], "$"): // an assignment, or a value
		return ""
	case hidden(prog):
		return r.Words[0]
	}
	switch prog {
	case "iex", "invoke-expression":
		if slices.ContainsFunc(r.Words[1:], hidden) {
			return strings.Join(r.Words, " ")
		}
	case "git", "gh", "go", "npx", "se":
		for i := 1; i < len(r.Words); i++ {
			w := r.Words[i]
			if slices.Contains([]string{"-C", "-c", "-R", "--repo", "--git-dir", "--work-tree", "--chat"}, w) {
				i++
				continue
			}
			if !strings.HasPrefix(w, "-") {
				if hidden(w) {
					return prog + " " + w
				}
				return ""
			}
		}
	case "sh", "bash", "zsh", "dash", "ksh", "ash", "mksh":
		if !slices.ContainsFunc(r.Words[1:], func(w string) bool {
			return strings.HasPrefix(w, "--") || !strings.HasPrefix(w, "-") && !strings.HasPrefix(w, "+")
		}) ||
			slices.Contains(r.Words[1:], "-s") {
			if !slices.ContainsFunc(r.Words[1:], func(w string) bool { return strings.HasPrefix(w, "-") && strings.Contains(w, "c") }) {
				return prog + " with a script on its standard input"
			}
		}
	}
	return ""
}

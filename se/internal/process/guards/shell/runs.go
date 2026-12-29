package shell

import (
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/msg"
)

// Run is one simple command that a shell line runs, wherever the line holds it: its words with the variables of the
// line in place, the variables in force for it, and the line that holds it (that of a shell inside, or of a substitution).
type Run struct {
	Words []string
	Vars  map[string]string
	Line  string

	c      command
	called bool // PowerShell's call operator runs it
}

const (
	maxDepth = 8            // the shells within shells that the guard reads (sh -c "sh -c '...'")
	maxTurns = 16           // the turns of a loop that the guard reads
	maxRuns  = 2000         // the commands that the guard reads of a line, each turn of a loop counted
	maxSure  = 10 * maxRuns // the same of a script, whose size is bounded already
	maxGrown = 1 << 18      // the text of all the values that the guard puts into a line: variables can hold variables
)

// Runs gives each simple command that the line runs, also in a loop, a condition, a function, a subshell, a substitution,
// a shell with -c, eval, xargs and find -exec. A word that is a variable of the line, or of env, is its value; with no
// quotes its parts are words of their own. What the guard cannot read stays as it is written ($X). Subshells do not end
// a variable here: the sentinel reads more, not less. An error: the line, or one inside it, cannot be read, or it has too
// much to read.
func Runs(line string, pwsh bool, env map[string]string) ([]Run, error) {
	rd := reader{ps: pwsh, env: env, turns: map[string][]word{}}
	rd.line(line, map[string]string{}, 0)
	return rd.out, rd.err
}

// TooLong says whether v refuses a line for it has more to read than the guard reads: then its commands are not all known.
func TooLong(v *msg.Verdict) bool { return strings.HasPrefix(v.Cause, errLong.Error()) }

// Sure is Runs without the commands that may not run (Simple.Maybe): for a script, whose arguments nobody knows.
func Sure(script string, pwsh bool, env map[string]string) ([]Run, error) {
	rd := reader{ps: pwsh, env: env, turns: map[string][]word{}, sure: true}
	rd.line(script, map[string]string{}, 0)
	return rd.out, rd.err
}

// reader reads a line into its runs.
type reader struct {
	ps    bool
	sure  bool // leave out what may not run
	env   map[string]string
	turns map[string][]word // the values of the variable of each loop
	grown int               // the text of the values so far (maxGrown)
	full  bool              // it is over a bound
	out   []Run
	err   error
}

// line reads a line with the variables vars, which its assignments change.
func (rd *reader) line(s string, vars map[string]string, depth int) {
	if depth > maxDepth {
		rd.err = errUnparsed
		return
	}
	if rd.over(len(s) * depth) {
		return
	}
	l, err := lex(s, rd.ps)
	if err != nil {
		rd.err = err
		return
	}
	for i, c := range l.commands {
		if rd.over(0) {
			return
		}
		if rd.sure && l.maybe[i] {
			continue
		}
		for _, w := range c {
			for _, in := range w.subs { // the shell runs the substitutions first
				rd.line(in, maps.Clone(vars), depth+1)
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

// over says whether the reading ends here: with grown more text the line has too much to read.
func (rd *reader) over(grown int) bool {
	most := maxRuns
	if rd.sure {
		most = maxSure
	}
	if rd.grown += grown; rd.grown > maxGrown || len(rd.out) > most {
		rd.full, rd.err = true, errLong
	}
	return rd.full
}

// command reads one simple command of the line s.
func (rd *reader) command(c command, vars map[string]string, s string, depth int) {
	if rd.ps && len(c) > 0 && !c[0].quoted && strings.HasPrefix(c[0].text, "$") { // $p = 'git', and $x = git push
		if n, v, ok := strings.Cut(c[0].text, "="); ok && varName(n) != "" {
			vars[varName(n)] = v
			return
		}
		if n := varName(c[0].text); n != "" && len(c) > 1 && c[1].text == "=" {
			delete(vars, n)
			if len(c) == 3 {
				vars[n] = strings.TrimPrefix(c[2].text, "$null")
			}
			rd.out = append(rd.out, Run{Words: wordsOf(c), Vars: maps.Clone(vars), Line: s, c: c})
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
		was := c[0].text
		if c = rd.valued(c, local); len(c) > 0 && c[0].text == was {
			if n, _ := Launched(wordsOf(c)); n == 0 { // a value may complete what starts the program: uv $R pytest
				break
			}
		}
	}
	if len(c) == 0 {
		return
	}
	switch Program(c[0].text) {
	case "export", "declare", "typeset", "readonly", "local":
		away := slices.ContainsFunc(c[1:], func(w word) bool {
			return w.text == "-n" || strings.HasPrefix(w.text, "+") && strings.Contains(w.text, "x")
		})
		for _, w := range c[1:] {
			if away && varForm.MatchString(w.text) { // the programs after it do not get the variable: export -n A, declare +x A
				vars[w.text] = ""
			}
			if n, v, ok := strings.Cut(w.text, "="); ok && varForm.MatchString(n) {
				vars[n] = rd.value(v, local)
			}
		}
	case "unset", "remove-item":
		for _, w := range c[1:] {
			if n := varName("$" + strings.Replace(w.text, `:\`, ":", 1)); n != "" {
				vars[n] = ""
			}
		}
	case "read", "mapfile", "readarray": // their words name variables that get a value from outside the line
		for _, w := range c[1:] {
			delete(vars, w.text)
		}
	}
	r := Run{Words: wordsOf(c), Vars: local, Line: s, c: c, called: called}
	rd.out = append(rd.out, r)
	if in, ok := Wrapped(r.Words); ok {
		rd.line(in, maps.Clone(local), depth+1)
	}
}

// valued gives the words of c with the value of each word that is only a variable. The parts of a value without quotes
// are words of their own.
func (rd *reader) valued(c command, vars map[string]string) command {
	var out command
	for _, w := range c {
		v, ok := rd.lookup(varName(w.text), vars)
		if rd.over(len(v)) {
			return nil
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

// varName gives the name of a word that is only a variable ($G, ${G}, or $env:G in PowerShell), or "".
func varName(w string) string {
	if len(w) > 5 && strings.EqualFold(w[:5], "$env:") {
		w = "$" + w[5:]
	}
	if strings.HasPrefix(w, "${") && strings.HasSuffix(w, "}") {
		w = "$" + w[2:len(w)-1]
	}
	if strings.HasPrefix(w, "$") && varForm.MatchString(w[1:]) {
		return w[1:]
	}
	return ""
}

// Wrapped gives the line that the command args runs: that of a shell with -c, of eval, of trap, or of find -exec.
func Wrapped(args []string) (string, bool) {
	prog := path.Base(args[0])
	switch {
	case prog == "eval" || strings.EqualFold(prog, "iex") || strings.EqualFold(prog, "Invoke-Expression"):
		return strings.Join(args[1:], " "), len(args) > 1
	case prog == "trap":
		if len(args) > 2 && !strings.HasPrefix(args[1], "-") {
			return args[1], true
		}
		return "", false
	case prog == "find":
		return executed(args)
	case !slices.Contains(shells(), prog):
		return "", false
	}
	a, c := operand(args)
	return a, c && a != ""
}

// shells are the shells whose script the guard reads.
func shells() []string { return []string{"sh", "bash", "zsh", "dash", "ksh", "ash", "mksh"} }

// Script gives the script file that the command args runs, "" for none: that of a shell without -c, of source, of pwsh,
// or a script that is the program itself. ps: it is PowerShell. An own script counts by its suffix only: a program can be
// large, and a script file with no suffix stays unread.
func Script(args []string) (file string, ps bool) {
	prog := Program(args[0])
	switch {
	case prog == "source" || prog == ".":
		if len(args) > 1 {
			return args[1], strings.HasSuffix(strings.ToLower(args[1]), ".ps1")
		}
	case slices.Contains(shells(), prog):
		a, c := operand(args)
		if n := slices.Index(args, a); c || n > 0 && slices.ContainsFunc(args[1:n], noRun) {
			return "", false
		}
		return a, false
	case prog == "pwsh":
		for i := 1; i < len(args); i++ {
			if t := strings.ToLower(args[i]); pwshValued(t) {
				i++
			} else if strings.HasSuffix(t, ".ps1") {
				return args[i], true
			}
		}
	case strings.Contains(args[0], "/"):
		switch strings.ToLower(path.Ext(args[0])) {
		case ".sh", ".bash", ".zsh", ".ksh":
			return args[0], false
		case ".ps1":
			return args[0], true
		}
	}
	return "", false
}

// noRun says whether the option of a shell makes it read a script and run nothing: -n, -xn, or noexec after -o.
func noRun(o string) bool {
	return o == "noexec" || strings.HasPrefix(o, "-") && !strings.HasPrefix(o, "--") && strings.Contains(o, "n")
}

// operand gives the first argument of a shell that is no option, "" for none: its script file, or with c its line (-c).
func operand(args []string) (a string, c bool) {
	for i := 1; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-o" || a == "+o" || a == "-O" || a == "+O" || a == "--rcfile" || a == "--init-file":
			i++
		case strings.HasPrefix(a, "--"):
		case len(a) > 1 && (a[0] == '-' || a[0] == '+'):
			c = c || a[0] == '-' && strings.ContainsRune(a, 'c')
			if strings.HasSuffix(a, "o") || strings.HasSuffix(a, "O") { // -euo pipefail
				i++
			}
		default:
			return a, c
		}
	}
	return "", c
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

// Launched gives how many words at the start of args only start the program after them: uv run with its options,
// go tool test2json, and python -m before pytest. 0: none do, or no program that the guard can read follows.
// dir is the folder that they move it to (uv --directory, go -C), "" for none.
func Launched(args []string) (n int, dir string) {
	folder := ""
	switch prog := Program(args[0]); {
	case prog == "uv":
		if n = pastOptions(args, 1, uvShort, uvLong); n >= len(args) || args[n] != "run" {
			return 0, ""
		}
		n, folder = pastOptions(args, n+1, uvShort, uvLong), "--directory"
	case prog == "go":
		if n = 1 + GoDir(args[1:]); len(args) < n+2 || args[n] != "tool" || args[n+1] != "test2json" {
			return 0, ""
		}
		n, folder = pastOptions(args, n+2, "p", "p"), "-C"
	case prog == "py" || strings.HasPrefix(prog, "python"):
		if n = pastOptions(args, 1, "XWcm", "check-hash-based-pycs"); n >= len(args) || args[n] != "pytest" ||
			!moduleOption.MatchString(args[n-1]) {
			return 0, ""
		}
	}
	if n >= len(args) || args[n] == "" || strings.ContainsAny(args[n], "$`\x00") {
		return 0, ""
	}
	for i := 1; i < n && folder != ""; i++ {
		if name, v, inline := strings.Cut(args[i], "="); name == folder || "-"+folder == name {
			if dir = v; !inline {
				dir = args[i+1]
			}
		}
	}
	return n, dir
}

// moduleOption is the option of python whose value is the module that runs, alone or after others (-m, -um).
var moduleOption = regexp.MustCompile(`^-[^-XWcm]*m$`)

// GoDir gives how many words go's own option before its command takes, the folder (-C dir, -C=dir): args are those after go.
func GoDir(args []string) int {
	switch {
	case len(args) == 0:
		return 0
	case args[0] == "-C" || args[0] == "--C":
		return min(2, len(args))
	case strings.HasPrefix(args[0], "-C=") || strings.HasPrefix(args[0], "--C="):
		return 1
	}
	return 0
}

// The options of uv, and of uv run, that take a value: the letters, and the long names.
const (
	uvShort = "wifPCp"
	uvLong  = " extra no-extra group no-group only-group no-editable-package env-file with with-editable with-requirements package " +
		"python-platform index default-index index-url extra-index-url find-links index-strategy keyring-provider upgrade-package " +
		"upgrade-group resolution prerelease fork-strategy exclude-newer exclude-newer-package no-sources-package reinstall-package " +
		"link-mode config-setting config-settings-package no-build-isolation-package no-build-package no-binary-package cache-dir " +
		"refresh-package python python-preference preview-features color allow-insecure-host directory project config-file "
)

// pastOptions gives the place of the first word of args from i on that is no option and no value of one: short are the
// letters of the options with a value, long the names. The m of python stops there: its value is the module that runs. After
// its c, whose value is code, no program follows: the place is the end.
func pastOptions(args []string, i int, short, long string) int {
	for ; i < len(args) && len(args[i]) > 1 && args[i][0] == '-'; i++ {
		w := args[i]
		if w == "--" {
			return i + 1
		}
		if strings.HasPrefix(w, "--") {
			if strings.Contains(long, w[2:]) && slices.Contains(strings.Fields(long), w[2:]) {
				i++
			}
			continue
		}
		k := strings.IndexAny(w[1:], short)
		if k >= 0 && w[k+1] == 'c' {
			return len(args)
		}
		if k >= 0 && k == len(w)-2 {
			if w[k+1] == 'm' {
				return i + 1
			}
			i++
		}
	}
	return min(i, len(args))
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
func (r Run) Unread(ps bool) string {
	hidden := func(w string) bool { return strings.ContainsAny(w, "$`\x00") || w == "{}" }
	prog := Program(r.Words[0])
	switch {
	case element.MatchString(r.Words[0]), ps && !r.called && strings.HasPrefix(r.Words[0], "$"): // an assignment, or a value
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

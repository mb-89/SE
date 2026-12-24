// Package shell holds the shell rules of DEC-U28 (SH1.1): the sentinel rules that refuse the risky forms of a shell call
// before it runs and name the file route as the remedy (ch6/i2/shell-research.md). The process element's sentinel/check
// calls them for an action whose tool is a shell.
package shell

import (
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// Rules are the shell rules with what the install record tells them.
type Rules struct {
	// Env is the known environment of the call: the variables that the line does not set.
	Env map[string]string
	// Pwsh is the installed PowerShell version of the install record; "" while unknown.
	Pwsh string
	// Read reads a body file that a gh write names, for the rule card.direct-write (TR1); nil leaves body files
	// unread. The sentinel gives it the files door of the workspace.
	Read func(path string) ([]byte, error)
}

// Prefix starts the name of each shell rule.
const Prefix = "shell."

// FileRoute is the remedy every refusal names (DEC-U28 rule 1).
const FileRoute = "write the script to a file in the scratch folder " + sio.ScratchDir + " and run it by its path " +
	"(python -I x.py, pwsh -NoProfile -File x.ps1, bash x.sh); put long text in a file or on standard input " +
	"(git commit -F msg.txt, gh issue create --body-file b.md)"

// dialect gives the dialect of a shell tool: "bash", "ps", "old" for a shell with the old argument passing, or ""
// for a tool that is no shell.
func dialect(tool string) string {
	switch Program(tool) {
	case "bash", "sh", "zsh", "dash", "ksh", "git-bash":
		return "bash"
	case "pwsh":
		return "ps"
	case "powershell", "cmd":
		return "old"
	}
	return ""
}

// Program gives the program name of a word: the base name, lower case, without `.exe`.
func Program(w string) string {
	w = strings.ToLower(path.Base(strings.ReplaceAll(w, `\`, "/")))
	return strings.TrimSuffix(w, ".exe")
}

// Shell says whether tool is a shell whose line the rules read (bash, sh, pwsh and the old shells).
func Shell(tool string) bool { return dialect(tool) != "" }

// CheckAll gives every refusal of the shell line of a, one per rule, in the order of the line (SH1.3): a rule
// that is off or at warn then hides no other rule. The old shell and a line that cannot be read stop the check
// alone, as nothing else can be read then. A call that is no shell, or a line with no risky form, gives none.
func (r Rules) CheckAll(a *msg.Action) []*msg.Verdict {
	d := dialect(a.Tool)
	switch {
	case d == "":
		return nil
	case d == "old":
		return []*msg.Verdict{refuse("old-shell", a.Tool+" is the shell of this call")}
	case d == "ps" && old(r.Pwsh):
		return []*msg.Verdict{refuse("old-shell", "the installed PowerShell is "+r.Pwsh)}
	}
	line := strings.Join(a.Args, " ")
	l, err := lex(line, d == "ps")
	if err != nil {
		return []*msg.Verdict{refuse("unparsed", err.Error())}
	}
	var out []*msg.Verdict
	seen := map[string]bool{}
	add := func(v *msg.Verdict) {
		if v != nil && !seen[v.Rule] {
			seen[v.Rule] = true
			out = append(out, v)
		}
	}
	if d == "ps" && l.heredoc {
		add(refuse("wrong-shell", "a bash here-document (<<) in PowerShell"))
	}
	runs, err := Runs(line, d == "ps", r.Env)
	for _, x := range runs {
		for _, v := range r.command(x.c, d == "ps") {
			add(v)
		}
		add(r.cardWrite(x.c, x.Line))
		if what := x.Unread(d == "ps"); what != "" {
			add(refuse("unparsed", "the sentinel cannot see what "+what+" runs"))
		}
	}
	if err != nil {
		add(refuse("unparsed", err.Error()+", or one inside it"))
	}
	return out
}

// command checks one simple command, its prefixes stripped, against every rule: one refusal per rule.
func (r Rules) command(c command, ps bool) []*msg.Verdict {
	if len(c) == 0 {
		return nil
	}
	var out []*msg.Verdict
	add := func(v *msg.Verdict) {
		if v != nil {
			out = append(out, v)
		}
	}
	prog := Program(c[0].text)
	add(nested(prog, c))
	if prog == "powershell" || prog == "cmd" {
		add(refuse("old-shell", prog+" is started as a program"))
	}
	add(inline(prog, c))
	for _, w := range c {
		if w.hereExp {
			add(refuse("here-string", "an expanding here-string (@\"...\"@) in "+prog))
			break
		}
	}
	add(wrongShell(c, ps))
	for _, w := range c {
		var v *msg.Verdict
		switch {
		case w.newline:
			v = refuse("long-text", "a quoted argument of "+prog+" holds a line break")
		case !ps && w.dqTick:
			v = refuse("long-text", "a backtick inside double quotes in an argument of "+prog+
				" (bash runs it as a command)")
		case ps && (w.dqDollar || w.dqTick):
			v = refuse("ps-expanding", "a $ or a backtick inside double quotes in an argument of "+prog+
				" (PowerShell expands it)")
		}
		if v != nil {
			add(v)
			break
		}
	}
	return out
}

// assignment says whether w is a variable assignment NAME=value.
func assignment(w word) bool {
	name, _, ok := strings.Cut(w.text, "=")
	return ok && varForm.MatchString(name)
}

// varForm is the name of a shell variable.
var varForm = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// stripVars removes what runs the rest of the command: the words of Opening, variable assignments, the call operator, and
// the programs that run a command (prefixed). It also
// gives the assignments: before the command and as arguments of env. A variable that env takes away is empty.
func stripVars(c command) (command, map[string]string) {
	vars := map[string]string{}
	for len(c) > 0 {
		ws := wordsOf(c)
		if Looked(ws) {
			return c, vars
		}
		k, v, _ := strings.Cut(ws[0], "=")
		switch n := Opening(ws); {
		case n > 0:
			c = c[n:]
		case ws[0] == "&" || ws[0] == "." && len(c) > 1:
			c = c[1:]
		case assignment(c[0]):
			vars[k], c = v, c[1:]
		default:
			ran, ok := prefixed(c, "doas builtin", func(prog string, o Opt) {
				switch {
				case o.Name == "=":
					k, v, _ := strings.Cut(o.Value, "=")
					vars[k] = v
				case prog == "env" && (o.Name == "u" || o.Name == "unset"):
					vars[o.Value] = ""
				case prog == "env" && (o.Name == "-" || o.Name == "i" || o.Name == "ignore-environment"):
					for _, m := range sio.Marks() {
						vars[m] = ""
					}
				}
			})
			if !ok {
				return c, vars
			}
			c = ran
		}
	}
	return c, vars
}

// Strip removes the programs that run the rest of a command (env, sudo, xargs) from the start of args, with their options.
// tell hears each option of the program prog, and each assignment as the value of an option "=".
func Strip(args []string, tell func(prog string, o Opt)) []string {
	c := asWords(args)
	for ran := true; ran && len(c) > 0 && !Looked(wordsOf(c)); {
		c, ran = prefixed(c, "wsl", tell)
	}
	return wordsOf(c)
}

// prefixed removes the program at the start of c when it runs the rest of the line, with its options, their values, its
// assignments and the duration of timeout; ok is false for any other program, and for those of but. The value of env -S holds the words
// of the command.
func prefixed(c command, but string, tell func(prog string, o Opt)) (rest command, ok bool) {
	prog := Program(c[0].text)
	g := Grammars()[prog]
	if !g.Prefix || OneOf(but, prog) {
		return c, false
	}
	timed := prog != "timeout"
	for c = c[1:]; len(c) > 0; {
		w := c[0].text
		opts, n := g.Option(wordsOf(c[:min(2, len(c))]))
		switch {
		case n > 0:
			c = c[n:]
		case w == "-" || w == "--":
			opts, c = []Opt{{Name: w}}, c[1:]
		case assignment(c[0]):
			opts, c = []Opt{{"=", w}}, c[1:]
		case !timed && (durationForm.MatchString(w) || strings.ContainsAny(w[:min(1, len(w))], "$\x00")):
			timed, c = true, c[1:]
		default:
			return c, true
		}
		for _, o := range opts {
			if o.Name == "S" || o.Name == "split-string" {
				c = append(asWords(strings.Fields(o.Value)), c...)
				continue
			}
			tell(prog, o)
		}
	}
	return c, true
}

// durationForm is a duration of timeout (60, 1.5m).
var durationForm = regexp.MustCompile(`^[0-9.]+[smhd]?$`)

// asWords gives texts as the words of a command.
func asWords(texts []string) command {
	c := make(command, len(texts))
	for i, t := range texts {
		c[i].text = t
	}
	return c
}

// nested refuses a shell that runs an inline script (DEC-U28 rule 2).
func nested(prog string, c command) *msg.Verdict {
	hit := func(opt string) *msg.Verdict {
		return refuse("nested", prog+" "+opt+" runs an inline script inside the shell")
	}
	switch prog {
	case "bash", "sh", "zsh", "dash", "ksh", "fish":
		for _, w := range c[1:] {
			t := w.text
			if !strings.HasPrefix(t, "-") || t == "-" || t == "--" {
				return nil // the script file: what follows are its arguments
			}
			if t == "--command" || !strings.HasPrefix(t, "--") && strings.ContainsRune(t[1:], 'c') {
				return hit(t)
			}
		}
	case "pwsh", "powershell":
		for i := 1; i < len(c); i++ {
			w := c[i]
			t := strings.ToLower(w.text)
			if pwshValued(t) {
				i++
				continue
			}
			if !strings.HasPrefix(t, "-") && !strings.HasPrefix(t, "/") {
				if prog == "powershell" { // Windows PowerShell takes a bare argument as a command, pwsh as a file
					return hit("(a command as a bare argument)")
				}
				return nil
			}
			if t == "-f" || prefixOf(t, "-file", 3) {
				return nil
			}
			if t == "-c" || t == "-e" || t == "-ec" || t == "-enc" || prefixOf(t, "-command", 4) ||
				prefixOf(t, "-encodedcommand", 4) || t == "/c" || t == "/command" {
				return hit(w.text)
			}
		}
	case "cmd":
		for _, w := range c[1:] {
			t := strings.ToLower(w.text)
			if strings.HasPrefix(t, "/c") || strings.HasPrefix(t, "/k") {
				return hit(w.text)
			}
		}
	}
	return nil
}

// pwshValued says whether the option t of PowerShell takes its value in the next word: that word is no script file.
func pwshValued(t string) bool {
	switch t {
	case "-ep", "-ex", "-wd", "-w", "-o", "-of", "-inp", "-if", "-config", "-settings", "-v":
		return true
	}
	return slices.ContainsFunc([]string{"-executionpolicy", "-workingdirectory", "-windowstyle", "-outputformat", "-inputformat",
		"-configurationname", "-configurationfile", "-custompipename", "-settingsfile", "-psconsolefile"},
		func(full string) bool { return prefixOf(t, full, 4) })
}

// prefixOf is whether t is a prefix of the option full, at least n runes long (PowerShell takes abbreviations).
func prefixOf(t, full string, n int) bool { return len(t) >= n && strings.HasPrefix(full, t) }

// inlineOptions are the options that take code as their argument, per interpreter.
func inlineOptions(prog string) []string {
	switch {
	case strings.HasPrefix(prog, "python") || prog == "py":
		return []string{"-c"}
	case prog == "node" || prog == "nodejs" || prog == "bun":
		return []string{"-e", "-p", "--eval", "--print"}
	case prog == "perl":
		return []string{"-e", "-E"}
	case prog == "ruby":
		return []string{"-e"}
	case prog == "php":
		return []string{"-r"}
	}
	return nil
}

// inline refuses an interpreter that gets quoted code as an argument (DEC-U28 rule 1).
func inline(prog string, c command) *msg.Verdict {
	opts := inlineOptions(prog)
	for i := 1; i+1 < len(c) && opts != nil; i++ {
		if slices.Contains(opts, c[i].text) && c[i+1].quoted {
			return refuse("inline-code", prog+" "+c[i].text+" gets its code in a quoted argument")
		}
	}
	return nil
}

// cmdlet is a PowerShell command name: Verb-Noun.
var cmdlet = regexp.MustCompile(`^[A-Z][a-z]+-[A-Z][A-Za-z]+$`)

// wrongShell refuses the syntax of the other shell.
func wrongShell(c command, ps bool) *msg.Verdict {
	if !ps {
		if cmdlet.MatchString(c[0].text) {
			return refuse("wrong-shell", c[0].text+" is a PowerShell command; the shell is bash")
		}
		for _, w := range c {
			if strings.Contains(w.text, "$env:") {
				return refuse("wrong-shell", "$env: is PowerShell syntax; the shell is bash")
			}
		}
		return nil
	}
	if p := Program(c[0].text); p == "export" || p == "source" {
		return refuse("wrong-shell", p+" is bash syntax; the shell is PowerShell")
	}
	for _, w := range c {
		switch {
		case w.slashDQ:
			return refuse("wrong-shell", `\" inside double quotes is a bash escape; PowerShell ends the string there`)
		case w.text == "/dev/null":
			return refuse("wrong-shell", "/dev/null does not exist in PowerShell")
		}
	}
	return nil
}

// old is whether a PowerShell version is before 7.3 (DEC-U28 rule 3). An unknown version is not old.
func old(v string) bool {
	parts := strings.SplitN(v, ".", 3)
	if len(parts) < 2 {
		return false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	return err1 == nil && err2 == nil && (major < 7 || major == 7 && minor < 3)
}

// texts are the cause, expectation and remedy of each rule.
func texts(rule string) (expectation, remedy, reason string) {
	switch rule {
	case "nested":
		return "one shell, never a shell inside another shell (DEC-U28 rule 2)",
			"run the command in this shell, or " + FileRoute,
			"the outer shell changes the quotes and the $ variables of the inner script"
	case "inline-code":
		return "no code through a quoted argument (DEC-U28 rule 1)", FileRoute,
			"the shell changes the quotes of code in an argument"
	case "ps-expanding":
		return "no $ or backtick inside double quotes in PowerShell (DEC-U28 rule 5)",
			"use single quotes for literal text, or " + FileRoute,
			"PowerShell expands $ and the backtick inside double quotes and changes the text"
	case "here-string":
		return "no expanding here-string in PowerShell (DEC-U28 rule 5)",
			"use a single-quoted here-string (@'...'@), or " + FileRoute,
			"an expanding here-string changes every $ and backtick of the text"
	case "long-text":
		return "long text goes in a file or on standard input, never in a quoted argument (DEC-U28 rule 1)",
			FileRoute, "the shell changes line breaks, code spans and quotes of long text"
	case "wrong-shell":
		return "the syntax of the shell the call runs in (DEC-U28 rule 6)",
			"use the syntax of this shell, or " + FileRoute,
			"the other shell's syntax does something else here"
	case "old-shell":
		return "PowerShell 7.3 or later, or bash; never Windows PowerShell 5.1 or cmd.exe (DEC-U28 rule 3)",
			"run the call in pwsh 7.3 or later (install it with the setup), or " + FileRoute,
			"the old shells pass arguments to programs as one string and break quotes and empty arguments"
	}
	return "a command line the sentinel can read (DEC-U28 rule 5)", FileRoute,
		"the sentinel cannot see what the line runs"
}

// refuse gives the refusal of a rule with its cause.
func refuse(rule, cause string) *msg.Verdict {
	expectation, remedy, reason := texts(rule)
	return &msg.Verdict{Allow: false, Cause: cause, Expectation: expectation, Remedy: remedy, Reason: reason,
		Rule: Prefix + rule}
}

// FromInstall reads the rules' inputs from a value of install/record: the installed pwsh version
// (fields.components.pwsh). The default and a record without pwsh leave it unknown. sentinel/check of PS3.1 calls it.
func FromInstall(v sio.Value) (Rules, error) {
	var r Rules
	for _, m := range v.Messages {
		it, ok := m.(*msg.Item)
		if !ok {
			return r, msg.Refuse(errid.MsgType, "install/record holds a "+msg.NameOf(m)+", not an item",
				"install/record holds items (contracts.json)", "fix the writer of install/record")
		}
		if cs, ok := it.Fields["components"].(map[string]any); ok {
			if p, ok := cs["pwsh"]; ok {
				r.Pwsh = strings.TrimSpace(strings.TrimPrefix(toText(p), "v"))
			}
		}
	}
	return r, nil
}

// toText gives a YAML or JSON scalar as text.
func toText(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	}
	return ""
}

// ReadInstallRaw reads one message of install/record from its bytes. A newer major version is refused with Q5.
func ReadInstallRaw(data []byte) (Rules, error) {
	m, err := msg.Decode(data)
	if err != nil {
		return Rules{}, err
	}
	return FromInstall(sio.Value{Name: "install/record", Messages: []msg.Message{m}, Provided: true})
}

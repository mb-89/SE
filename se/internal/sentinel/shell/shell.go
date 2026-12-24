// Package shell holds the shell rules of DEC-U28 (SH1.1): the sentinel rules that refuse the risky forms of a shell call
// before it runs and name the file route as the remedy (ch6/i2/shell-research.md). The process element's sentinel/check
// calls them for an action whose tool is a shell.
package shell

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
	"se/internal/resolve"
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

// FileRoute is the remedy every refusal names (DEC-U28 rule 1): each manifest writes it out, and it stands alone where none can be read.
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
	var out []*msg.Verdict
	refuse := func(rule, cause string) {
		if cause != "" && !slices.ContainsFunc(out, func(v *msg.Verdict) bool { return v.Rule == rule }) {
			g := registered()[rule]
			out = append(out, &msg.Verdict{Cause: cause, Expectation: g.Expects, Remedy: cmp.Or(g.Remedy, FileRoute), Reason: g.Description, Rule: rule})
		}
	}
	d, line := dialect(a.Tool), strings.Join(a.Args, " ")
	ps := d == "ps"
	switch {
	case d == "":
		return nil
	case d == "old":
		refuse(Prefix+"old-shell", a.Tool+" is the shell of this call")
		return out
	case ps && old(r.Pwsh):
		refuse(Prefix+"old-shell", "the installed PowerShell is "+r.Pwsh)
		return out
	}
	l, err := lex(line, ps)
	if err != nil {
		refuse(Prefix+"unparsed", err.Error())
		return out
	}
	if ps && l.heredoc {
		refuse(Prefix+"wrong-shell", "a bash here-document (<<) in PowerShell")
	}
	runs, err := Runs(line, ps, r.Env)
	for _, x := range runs {
		risks(x.c, ps, func(rule, cause string) { refuse(Prefix+rule, cause) })
		refuse(CardGuard, r.cardWrite(x.Words, x.Line))
		if what := x.Unread(ps); what != "" {
			refuse(Prefix+"unparsed", "the sentinel cannot see what "+what+" runs")
		}
	}
	if err != nil {
		refuse(Prefix+"unparsed", err.Error()+", or one inside it")
	}
	return out
}

// registered gives the rules of the manifests by name: they have the texts of each refusal.
var registered = sync.OnceValue(func() map[string]resolve.Rule {
	out := map[string]resolve.Rule{}
	ms, _ := resolve.Load(resolve.Builtin()) // none: the refusal stands, with the file route
	for _, m := range ms {
		for _, r := range m.Rules {
			out[r.Name] = r
		}
	}
	return out
})

// risks looks at one simple command, its prefixes stripped, against every rule. A cause that is "" is none.
func risks(c command, ps bool, refuse func(rule, cause string)) {
	prog := Program(c[0].text)
	refuse("nested", nested(prog, c))
	if prog == "powershell" || prog == "cmd" {
		refuse("old-shell", prog+" is started as a program")
	}
	refuse("inline-code", inline(prog, c))
	if slices.ContainsFunc(c, func(w word) bool { return w.hereExp }) {
		refuse("here-string", "an expanding here-string (@\"...\"@) in "+prog)
	}
	refuse("wrong-shell", wrongShell(c, ps))
	for _, w := range c {
		switch {
		case w.newline:
			refuse("long-text", "a quoted argument of "+prog+" holds a line break")
		case !ps && w.dqTick:
			refuse("long-text", "a backtick inside double quotes in an argument of "+prog+" (bash runs it as a command)")
		case ps && (w.dqDollar || w.dqTick):
			refuse("ps-expanding", "a $ or a backtick inside double quotes in an argument of "+prog+" (PowerShell expands it)")
		default:
			continue
		}
		return
	}
}

// prefixValues are the short options of each prefix program that take a value in the next word (ported from
// grammars of se/internal/sentinel/line).
func prefixValues() map[string]string {
	return map[string]string{"env": "uCS", "sudo": "ugCDhprtU", "timeout": "sk", "nohup": "", "nice": "n", "exec": "a",
		"command": "", "time": "fo", "setsid": "", "xargs": "IndLPsaE", "stdbuf": "ioe", "wsl": "deu"}
}

// longValue says whether the long option w of a prefix takes its value in the next word.
func longValue(w string) bool {
	return slices.Contains(strings.Fields("unset chdir split-string signal kill-after adjustment user group "+
		"max-args max-lines max-procs delimiter arg-file eof replace output distribution exec"), w)
}

// assignment says whether w is a variable assignment NAME=value.
func assignment(w word) bool {
	name, _, ok := strings.Cut(w.text, "=")
	return ok && varForm.MatchString(name)
}

// varForm is the name of a shell variable.
var varForm = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// stripVars removes what runs the rest of the command: the words of Opening, variable assignments, the call operator, and
// the programs env, sudo, timeout, nohup, nice, exec, command, time, xargs, stdbuf, setsid and wsl with their options. An
// option that takes a value (nice -n 5, sudo -u me) takes its value with it (ported from the old guard, PS3.7). It also
// gives the assignments: before the command and as arguments of env. A variable that env takes away is empty.
func stripVars(c command) (command, map[string]string) {
	vars := map[string]string{}
	for len(c) > 0 {
		if ws := wordsOf(c); Looked(ws) {
			return c, vars
		} else if n := Opening(ws); n > 0 {
			c = c[n:]
			continue
		}
		t := c[0].text
		if t == "&" || t == "." && len(c) > 1 {
			c = c[1:]
			continue
		}
		if assignment(c[0]) {
			k, v, _ := strings.Cut(t, "=")
			vars[k] = v
			c = c[1:]
			continue
		}
		p := Program(t)
		letters, ok := prefixValues()[p]
		if !ok {
			return c, vars
		}
		c = c[1:]
		for len(c) > 0 {
			w := c[0].text
			switch {
			case p == "timeout" && (duration(w) || strings.HasPrefix(w, "$")):
				c = c[1:]
				goto next
			case p == "env" && assignment(c[0]):
				k, v, _ := strings.Cut(w, "=")
				vars[k] = v
				c = c[1:]
			case p == "env" && (w == "-" || w == "-i" || w == "--ignore-environment"):
				for _, m := range sio.Marks() {
					vars[m] = ""
				}
				c = c[1:]
			case p == "env" && (w == "-S" || w == "--split-string") && len(c) > 1: // its value is the words of the command
				var in command
				for _, f := range strings.Fields(c[1].text) {
					in = append(in, word{text: f})
				}
				c = append(in, c[2:]...)
			case p == "env" && strings.HasPrefix(w, "-u"), p == "env" && strings.HasPrefix(w, "--unset"):
				c = c[1:]
				if n := strings.TrimLeft(strings.TrimPrefix(strings.TrimPrefix(w, "--unset"), "-u"), "="); n != "" {
					vars[n] = ""
				} else if len(c) > 0 {
					vars[c[0].text] = ""
					c = c[1:]
				}
			case strings.HasPrefix(w, "--"):
				name, _, eq := strings.Cut(w[2:], "=")
				c = c[1:]
				if !eq && longValue(name) && len(c) > 0 {
					c = c[1:]
				}
			case strings.HasPrefix(w, "-") && len(w) > 1:
				c = c[1:]
				if strings.ContainsRune(letters, rune(w[len(w)-1])) && len(c) > 0 {
					c = c[1:] // the value of the option's last letter
				}
			default:
				goto next
			}
		}
	next:
	}
	return c, vars
}

// durationForm is a duration of timeout (60, 1.5m).
var durationForm = regexp.MustCompile(`^[0-9.]+[smhd]?$`)

// duration is whether w is a duration of timeout.
func duration(w string) bool { return durationForm.MatchString(w) }

// nested gives the cause for a shell that runs an inline script (DEC-U28 rule 2), as inline and wrongShell do for their rules.
func nested(prog string, c command) string {
	hit := func(opt string) string { return prog + " " + opt + " runs an inline script inside the shell" }
	switch prog {
	case "bash", "sh", "zsh", "dash", "ksh", "fish":
		for _, w := range c[1:] {
			t := w.text
			if !strings.HasPrefix(t, "-") || t == "-" || t == "--" {
				return "" // the script file: what follows are its arguments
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
				return ""
			}
			if t == "-f" || prefixOf(t, "-file", 3) {
				return ""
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
	return ""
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

// inline finds an interpreter that gets quoted code as an argument (DEC-U28 rule 1).
func inline(prog string, c command) string {
	opts := inlineOptions(prog)
	for i := 1; i+1 < len(c) && opts != nil; i++ {
		if slices.Contains(opts, c[i].text) && c[i+1].quoted {
			return prog + " " + c[i].text + " gets its code in a quoted argument"
		}
	}
	return ""
}

// cmdlet is a PowerShell command name: Verb-Noun.
var cmdlet = regexp.MustCompile(`^[A-Z][a-z]+-[A-Z][A-Za-z]+$`)

// wrongShell finds the syntax of the other shell.
func wrongShell(c command, ps bool) string {
	switch p := Program(c[0].text); {
	case !ps && cmdlet.MatchString(c[0].text):
		return c[0].text + " is a PowerShell command; the shell is bash"
	case ps && (p == "export" || p == "source"):
		return p + " is bash syntax; the shell is PowerShell"
	}
	for _, w := range c {
		switch {
		case !ps && strings.Contains(w.text, "$env:"):
			return "$env: is PowerShell syntax; the shell is bash"
		case ps && w.slashDQ:
			return `\" inside double quotes is a bash escape; PowerShell ends the string there`
		case ps && w.text == "/dev/null":
			return "/dev/null does not exist in PowerShell"
		}
	}
	return ""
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

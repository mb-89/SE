package line

import (
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/sentinel/shell"
)

// Entry is one thing a sentinel rule watches for: a command (Match gives the form), or a path of the repository (a
// folder ends in "/"), with the rule and the cause and the remedy of its verdict.
type Entry struct {
	Rule, Match, Cause, Remedy string
	// Path is the file that a write names, relative to the repository. Line is the git command that writes the branch of the match. "" for
	// any other entry.
	Path, Line string
	Edits      bool // a path that is guarded against an edit alone (resolve.Pattern)
}

// At gives the entry of a guarded path for a write to the path p that it names.
func (e Entry) At(p string) Entry {
	e.Cause, e.Path = "a write to "+p+": "+e.Cause, p
	return e
}

// Hit is an entry a line meets; words are the command. An entry with a target, {dev} or {release}, stands only when the push
// names that branch.
type Hit struct {
	Entry
	words  []string
	target string
	Taken  string // the path that the command takes away, with the guarded path in it; "": it writes the guarded path
}

// ManyName is the rule for many small binary files in one commit (DEC-U60). The sentinel warns by it too where Git does not say what a commit takes.
const ManyName = "git.many-binaries"

// The placeholders of a match for the branch that a git push names as its target: the default branch and the release branch.
const (
	devBranch = "{dev}"
	relBranch = "{release}"
)

// Match says whether the simple command args, with the variables vars in force, is the command m names: the program,
// then the first word as the first argument that is no option (git's subcommand after git's own options), then each
// later word in order anywhere after it. A program * is git, and each one that has git among its words and does more than show them (shows). `-c <key>` after git is a
// setting git gets for the command, and `NAME=` after git a variable that the line empties for it; both do nothing to a command
// that runs no hook (hookless). target is the {dev} or {release} of m; whether the command writes that is for Standing to find. rest are the arguments
// after the last word of m: {args} in a cause or a remedy.
func Match(m string, args []string, vars map[string]string) (ok bool, target string, rest []string) {
	words := strings.Fields(m)
	if len(words) == 0 || len(args) == 0 || shell.Program(args[0]) != words[0] && (words[0] != "*" || shows(args) || !holdsGit(args)) {
		return false, "", nil
	}
	rest, words = args[1:], words[1:]
	if shell.Program(args[0]) == "se" { // without se's own options before the command
		_, rest = cli.Options(rest)
	}
	if shell.Program(args[0]) == "git" {
		sub, after, configs := gitSub(args)
		if len(words) > 0 && (words[0] == "-c" || strings.HasSuffix(words[0], "=")) && hookless(sub) {
			return false, "", nil
		}
		for len(words) > 1 && words[0] == "-c" {
			if !configured(words[1], configs, vars) {
				return false, "", nil
			}
			words = words[2:]
		}
		if len(words) == 0 {
			return true, "", rest
		}
		if n, ok := strings.CutSuffix(words[0], "="); ok { // a variable that the line takes away from git
			v, set := vars[n]
			return set && v == "", "", rest
		}
		rest = after
		if sub != "" {
			rest = append([]string{sub}, after...)
		}
	}
	if len(words) > 0 && !special(words[0]) {
		i := slices.IndexFunc(rest, func(a string) bool { return !strings.HasPrefix(a, "-") })
		if i < 0 || !strings.EqualFold(rest[i], words[0]) {
			return false, "", nil
		}
		rest, words = rest[i+1:], words[1:]
	}
	for _, w := range words {
		if w == devBranch || w == relBranch {
			target = w
			continue
		}
		i := slices.IndexFunc(rest, func(a string) bool { return wordIs(w, a) })
		if i < 0 {
			return false, "", nil
		}
		rest = rest[i+1:]
	}
	return true, target, rest
}

// Meets gives the entry for the simple command args that it matches, with the variables vars in force: {args} in its
// cause and remedy stands for the arguments after the match, as the person would type them. An entry of a branch meets
// no command by itself: Standing finds whether the push names it.
func (e Entry) Meets(args []string, vars map[string]string) (Entry, bool) {
	ok, target, rest := Match(e.Match, args, vars)
	if !ok || target != "" {
		return e, false
	}
	r := strings.NewReplacer("{args}", cli.Join(rest))
	e.Cause, e.Remedy = r.Replace(e.Cause), r.Replace(e.Remedy)
	return e, true
}

// hookless says whether the command sub of git runs none of SE's hooks. One that the sentinel does not know can be an alias of a push.
func hookless(sub string) bool {
	return gitReads(sub) || oneOf("add branch checkout fetch remote reset restore switch", sub)
}

// holdsGit says whether a word of args is the program git: --no-verify of another program, such as cargo publish, is none of ours.
func holdsGit(args []string) bool {
	return slices.ContainsFunc(args, func(a string) bool { return shell.Program(a) == "git" })
}

// shows says whether the program of args only shows or searches the words it gets, so that a word there does nothing.
func shows(args []string) bool {
	return oneOf("echo printf grep egrep fgrep rg ag ack sed awk cat head tail less gh", shell.Program(args[0])) ||
		shell.Program(args[0]) == "git" && len(args) > 1 && oneOf("grep log show diff", args[1])
}

// Harmless says whether the command args changes no file that it names: it shows or searches it, or is SE itself. What it writes
// all the same (sed -i) the reader of lines knows.
func Harmless(args []string) bool {
	return len(args) > 0 && (shows(args) && !oneOf("echo printf gh awk", shell.Program(args[0])) ||
		oneOf("ls stat wc diff cmp file test [ [[ cd md5sum sha256sum jq cut sort uniq nl bat se", shell.Program(args[0])))
}

// special says whether a word of a match is no plain word: an option, `*`, `+*` or a branch.
func special(w string) bool {
	return strings.HasPrefix(w, "-") || w == "*" || w == "+*" || w == devBranch || w == relBranch
}

// wordIs says whether the argument a is the word w of a match: `*` is any argument that is no option, `+*` one that
// starts with +, `*/x` one that ends in /x (the path of an API); a long option is also a start of it longer than half of it (git takes a unique start, --no-verif),
// with or without =value; a word is the same word, case aside (git's keys ignore case).
func wordIs(w, a string) bool {
	switch {
	case w == "*":
		return !strings.HasPrefix(a, "-")
	case w == "+*":
		return strings.HasPrefix(a, "+")
	case strings.HasPrefix(w, "*/"):
		return strings.HasSuffix(a, w[1:])
	case strings.HasPrefix(w, "--") && strings.HasPrefix(a, "--"):
		a, _, _ = strings.Cut(a, "=")
		return len(a) > len(w)/2 && strings.HasPrefix(w, a)
	}
	return strings.EqualFold(w, a)
}

// configured says whether git gets the setting key for the command: by -c or --config-env (configs, as gitSub gives
// them), or by the variables GIT_CONFIG_KEY_<n> and GIT_CONFIG_PARAMETERS. Keys ignore case. An alias, an included file and
// another file of settings can hold each key, and the sentinel opens none of them.
func configured(key string, configs []string, vars map[string]string) bool {
	for _, c := range configs {
		if k, _, _ := strings.Cut(c, "="); strings.EqualFold(k, key) || oneOf("alias include includeif", strings.ToLower(strings.Split(k, ".")[0])) {
			return true
		}
	}
	for n, v := range vars {
		if strings.HasPrefix(n, "GIT_CONFIG_KEY_") && strings.EqualFold(v, key) ||
			oneOf("GIT_CONFIG_GLOBAL GIT_CONFIG_SYSTEM", n) && v != "" && v != "/dev/null" ||
			n == "GIT_CONFIG_PARAMETERS" && strings.Contains(strings.ToLower(v), strings.ToLower(key)) {
			return true
		}
	}
	return false
}

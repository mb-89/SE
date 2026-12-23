package line

import (
	"slices"
	"strings"

	"se/internal/cli"
	"se/internal/process/guards/shell"
)

// Entry is one thing a sentinel rule watches for: a command (Match gives the form), or a path of the repository (a
// folder ends in "/"), with the rule and the cause and the remedy of its verdict.
type Entry struct {
	Rule, Match, Cause, Remedy string
	// Path is the file that a write names, relative to the repository. Line is the git command that writes the branch or
	// the tag of the match. "" for any other entry.
	Path, Line string
	Edits      bool   // a path that is guarded against an edit alone (resolve.Pattern)
	Hint       string // what the remedy says beside: how to write the line plainly
}

// At gives the entry of a guarded path for a write to the path p that it names.
func (e Entry) At(p string) Entry {
	e.Cause, e.Path = "a write to "+p+": "+e.Cause, p
	return e
}

// Hit is an entry a line meets; words are the command. An entry with {dev} or {release} (branch) stands only when
// the git command writes that branch: names are the branches it writes (as landed gives them), on the branch checked
// out before it when the line switched (moved). An entry with {tag} stands only when the command writes a tag of the
// remote: names are what it can write as one (as tagged gives them), and made the tags that the line made before it.
type Hit struct {
	Entry
	words  []string
	branch string
	names  []string
	made   []string
	on     string
	moved  bool
	Taken  string // the path that the command takes away, with the guarded path in it; "": it writes the guarded path
}

// The placeholders of a match for the branches a git command writes: the dev branch (the default branch) and the
// release branch (release.branch); and for any tag that a git push writes.
const (
	devBranch = "{dev}"
	relBranch = "{release}"
	anyTag    = "{tag}"
)

// Match says whether the simple command args, with the variables vars in force, is the command m names: the program,
// then the first word as the first argument that is no option (git's subcommand after git's own options), then each
// later word in order anywhere after it. `-c <key>` after git is a setting git gets for the command. branch is the
// {dev}, {release} or {tag} of m; whether the command writes that is for Standing to find. rest are the arguments
// after the last word of m: {args} in a cause or a remedy.
func Match(m string, args []string, vars map[string]string) (ok bool, branch string, rest []string) {
	words := strings.Fields(m)
	if len(words) == 0 || len(args) == 0 || shell.Program(args[0]) != words[0] {
		return false, "", nil
	}
	rest, words = args[1:], words[1:]
	if shell.Program(args[0]) == "se" && len(rest) > 1 && rest[0] == "--chat" { // se's own option before the command
		rest = rest[2:]
	}
	if shell.Program(args[0]) == "git" {
		sub, after, configs := gitSub(rest)
		for len(words) > 1 && words[0] == "-c" {
			if !configured(words[1], configs, vars) {
				return false, "", nil
			}
			words = words[2:]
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
		if w == devBranch || w == relBranch || w == anyTag {
			branch = w
			continue
		}
		i := slices.IndexFunc(rest, func(a string) bool { return wordIs(w, a) })
		if i < 0 {
			return false, "", nil
		}
		rest = rest[i+1:]
	}
	return true, branch, rest
}

// Meets gives the entry for the simple command args that it matches, with the variables vars in force: {args} in its
// cause and remedy stands for the arguments after the match, as the person would type them. An entry of a branch meets
// no command by itself: Standing finds whether the command writes the branch.
func (e Entry) Meets(args []string, vars map[string]string) (Entry, bool) {
	ok, branch, rest := Match(e.Match, args, vars)
	if !ok || branch != "" {
		return e, false
	}
	r := strings.NewReplacer("{args}", cli.Join(rest))
	e.Cause, e.Remedy = r.Replace(e.Cause), r.Replace(e.Remedy)
	return e, true
}

// special says whether a word of a match is no plain word: an option, `*`, `+*`, a branch or a tag.
func special(w string) bool {
	return strings.HasPrefix(w, "-") || w == "*" || w == "+*" || w == devBranch || w == relBranch || w == anyTag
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
// them), or by the variables GIT_CONFIG_KEY_<n> and GIT_CONFIG_PARAMETERS. Keys ignore case.
func configured(key string, configs []string, vars map[string]string) bool {
	for _, c := range configs {
		if k, _, _ := strings.Cut(c, "="); strings.EqualFold(k, key) {
			return true
		}
	}
	for n, v := range vars {
		if strings.HasPrefix(n, "GIT_CONFIG_KEY_") && strings.EqualFold(v, key) ||
			n == "GIT_CONFIG_PARAMETERS" && strings.Contains(strings.ToLower(v), strings.ToLower(key)) {
			return true
		}
	}
	return false
}

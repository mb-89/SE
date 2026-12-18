package checks

import (
	"path"
	"slices"
	"strings"

	"se/internal/api"
	"se/internal/cli"
	sio "se/internal/io"
	"se/internal/resolve"
)

// entry is an entry of a shell block list (C29 notes, blocklist/1): match (the command, or the path in the files
// list), do (refuse, warn, or the setting step.<id>.manual that decides), cause and remedy; module names its list.
type entry struct {
	Match  string `yaml:"match"`
	Do     string `yaml:"do"`
	Cause  string `yaml:"cause"`
	Remedy string `yaml:"remedy"`
	module string
}

// hit is an entry a command matched that does not refuse by itself: words are the command. An entry with {dev} or
// {release} (branch) stands only when the git command writes that branch: names are the branches it writes (as
// landed gives them), on the branch checked out before it when the line switched (moved).
type hit struct {
	entry
	words  []string
	branch string
	names  []string
	on     string
	moved  bool
}

// listFormat is the format line of a shell block list (C29, C41).
const listFormat = "blocklist/1"

// The placeholders of a match for the branches a git command writes: the dev branch (the default branch) and the
// release branch (release.branch).
const (
	devBranch = "{dev}"
	relBranch = "{release}"
)

// lists gives the shell block lists of the doors (C29), from their module.yaml built into se (MOD1.6): the
// entries of the files list (paths) and of the others (commands). A list built in cannot go missing, so it gives
// no finding.
func lists(_ sio.IO) (paths, commands []entry, found []api.Finding) {
	for _, l := range resolve.BuiltinTable().Blocklists {
		for _, b := range l.Entry {
			e := entry{Match: b.Match, Do: b.Do, Cause: b.Cause, Remedy: b.Remedy, module: l.Module}
			if l.Module == "files" {
				paths = append(paths, e)
			} else {
				commands = append(commands, e)
			}
		}
	}
	return paths, commands, nil
}

// match says whether the simple command args, with the variables vars in force, is the command m names (the form
// is in checks/git.yaml): the program, then the first word as the first argument that is no option (git's
// subcommand after git's own options), then each later word in order anywhere after it. `-c <key>` after git is a
// setting git gets for the command. branch is the {dev} or {release} of m; whether the command writes that branch
// is for the door to find. rest are the arguments after the last word of m: {args} in a cause or a remedy.
func match(m string, args []string, vars map[string]string) (ok bool, branch string, rest []string) {
	words := strings.Fields(m)
	if len(words) == 0 || len(args) == 0 || path.Base(args[0]) != words[0] {
		return false, "", nil
	}
	rest, words = args[1:], words[1:]
	if path.Base(args[0]) == "se" && len(rest) > 1 && rest[0] == "--chat" { // se's own option before the command
		rest = rest[2:]
	}
	if path.Base(args[0]) == "git" {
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
		if w == devBranch || w == relBranch {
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

// told gives the entry e for a command whose arguments after the match are rest: {args} in its cause and remedy
// stands for them, as the person would type them.
func told(e entry, rest []string) entry {
	r := strings.NewReplacer("{args}", cli.Join(rest))
	e.Cause, e.Remedy = r.Replace(e.Cause), r.Replace(e.Remedy)
	return e
}

// special says whether a word of a match is no plain word: an option, `*` or a branch.
func special(w string) bool {
	return strings.HasPrefix(w, "-") || w == "*" || w == devBranch || w == relBranch
}

// wordIs says whether the argument a is the word w of a match: `*` is any argument that is no option; a long option
// is also a start of it longer than half of it (git takes a unique start, --no-verif); a word is the same word, case
// aside (git's keys ignore case).
func wordIs(w, a string) bool {
	switch {
	case w == "*":
		return !strings.HasPrefix(a, "-")
	case strings.HasPrefix(w, "--") && strings.HasPrefix(a, "--") && len(a) > len(w)/2:
		return strings.HasPrefix(w, a)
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

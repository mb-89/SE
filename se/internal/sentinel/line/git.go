package line

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"se/internal/sentinel/shell"
)

// The git commands the sentinel reads (E6 principle: git subcommands, git -C): the subcommands it knows, the folder a
// git command works in, and whether it writes there.

// gitReads are the git subcommands that only read.
func gitReads(w string) bool {
	return oneOf("status log diff show rev-parse ls-files blame grep cat-file rev-list for-each-ref describe "+
		"shortlog ls-tree ls-remote merge-base show-ref name-rev count-objects check-ignore check-attr diff-tree "+
		"diff-files diff-index whatchanged cherry var version help", w)
}

// gitValued are git's options before the subcommand that take a value in the next word.
func gitValued(a string) bool {
	return oneOf("-C -c --git-dir --work-tree --namespace --super-prefix --attr-source", a)
}

// gitCall is a git command read past git's own options: its subcommand and the arguments after it, the settings
// -c and --config-env give, the folders of -C in their order, and the work tree and Git folder that --work-tree and
// --git-dir name.
type gitCall struct {
	sub                           string
	rest, configs, chdirs, places []string
}

// gitOf reads the arguments of git (git itself left out).
func gitOf(args []string) gitCall {
	var g gitCall
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, v, inline := strings.Cut(a, "=")
		switch {
		case gitValued(a) && i+1 < len(args):
			i++
			switch a {
			case "-c":
				g.configs = append(g.configs, args[i])
			case "-C":
				g.chdirs = append(g.chdirs, args[i])
			case "--git-dir", "--work-tree":
				g.places = append(g.places, args[i])
			}
		case inline && (name == "--git-dir" || name == "--work-tree"):
			g.places = append(g.places, v)
		case strings.HasPrefix(a, "-c"):
			g.configs = append(g.configs, a[2:])
		case inline && name == "--config-env":
			g.configs = append(g.configs, v)
		case !strings.HasPrefix(a, "-"):
			g.sub, g.rest = a, args[i+1:]
			return g
		}
	}
	return g
}

// gitVerb gives the subcommand of the git command args, the arguments after it, and the settings that -c and --config-env give. Any
// other program has none.
func gitVerb(args []string) (sub string, rest, configs []string) {
	if !isGit(args) {
		return "", nil, nil
	}
	g := gitOf(args[1:])
	return g.sub, g.rest, g.configs
}

// isGit says whether args is a command of git.
func isGit(args []string) bool { return len(args) > 0 && shell.Program(args[0]) == "git" }

// gitFolder gives the folder a git command works in: at, moved by each `git -C <dir>`; moved says it was.
func gitFolder(at string, args []string) (dir string, moved bool) {
	if !isGit(args) {
		return at, false
	}
	g := gitOf(args[1:])
	for _, d := range g.chdirs {
		at = cd(at, []string{d}, "")
	}
	return at, len(g.chdirs) > 0
}

// gitPlaces gives the work tree and the Git folder a git command names (--work-tree, --git-dir, GIT_WORK_TREE,
// GIT_DIR), as given: relative to the folder git works in.
func gitPlaces(args []string, vars map[string]string) []string {
	var out []string
	for _, n := range []string{"GIT_WORK_TREE", "GIT_DIR"} {
		if v := vars[n]; v != "" {
			out = append(out, v)
		}
	}
	return append(out, gitOf(args[1:]).places...)
}

// gitTargets gives the files and folders a git command writes through its arguments, as given (relative to the
// folder git works in): the folder of git init and its --separate-git-dir, the file git config changes
// (--global, --system, --file), the file of --output (diff, log, show).
func gitTargets(args []string, vars map[string]string) []string {
	sub, rest, _ := gitVerb(args)
	g := grammar{long: "output"}
	switch sub {
	case "init":
		g = grammar{short: "b", long: "output separate-git-dir template object-format ref-format initial-branch"}
	case "config":
		g = grammar{short: "f", long: "output file blob type default comment value"}
	}
	c := g.read(rest)
	targets := c.values("output")
	if sub == "config" {
		targets = append(targets, c.values("f", "file")...)
	}
	switch {
	case sub == "init":
		targets = append(targets, c.values("separate-git-dir")...)
		if len(c.plain) > 0 {
			targets = append(targets, c.plain[0])
		}
	case sub == "config" && !configWrites(rest):
		targets = nil
	case sub == "config" && c.has("global"):
		if f := cmp.Or(vars["GIT_CONFIG_GLOBAL"], path.Join(vars["HOME"], ".gitconfig")); isAbs(f) {
			targets = append(targets, f)
		}
	case sub == "config" && c.has("system"):
		targets = append(targets, cmp.Or(vars["GIT_CONFIG_SYSTEM"], "/etc/gitconfig"))
	}
	return targets
}

// gitWritesIn says whether a git command may write in the folder it works in: any subcommand but those that only
// read, and the forms of branch, tag, remote, config and stash that list or read.
func gitWritesIn(args []string) bool {
	sub, rest, _ := gitVerb(args)
	switch {
	case gitReads(sub):
		return false
	case sub == "branch":
		return listWrites(rest, "-d -D --delete -m -M --move -c -C --copy -u --set-upstream-to --unset-upstream "+
			"--edit-description -f --force -t --track --no-track", "-l --list -a --all -r --remotes -v -vv --verbose "+
			"--contains --no-contains --merged --no-merged --points-at --show-current",
			"--contains --no-contains --merged --no-merged --points-at --format --sort -u --set-upstream-to")
	case sub == "tag":
		return listWrites(rest, "-d --delete -a --annotate -s --sign -u --local-user -f --force -m --message -F "+
			"--file -e --edit", "-l --list -v --verify --contains --no-contains --merged --no-merged --points-at",
			"--contains --no-contains --merged --no-merged --points-at --format --sort -u -m -F")
	case sub == "remote":
		rest = slices.DeleteFunc(slices.Clone(rest), func(a string) bool { return a == "-v" || a == "--verbose" })
		return len(rest) > 0 && rest[0] != "show" && rest[0] != "get-url"
	case sub == "config":
		return configWrites(rest)
	case sub == "stash":
		return len(rest) == 0 || rest[0] != "list" && rest[0] != "show"
	}
	return true
}

// listWrites says whether a branch or tag command writes: an option of writes, or a name with no option of lists.
// valued are the options that take a value in the next word.
func listWrites(rest []string, writes, lists, valued string) bool {
	named, listed := false, false
	for i := 0; i < len(rest); i++ {
		a, _, _ := strings.Cut(rest[i], "=")
		switch {
		case oneOf(writes, a):
			return true
		case oneOf(lists, a) || strings.HasPrefix(a, "-n"):
			listed = true
		case a == "--":
			return i+1 < len(rest) && !listed
		case !strings.HasPrefix(a, "-"):
			named = true
		}
		if oneOf(valued, rest[i]) {
			i++
		}
	}
	return named && !listed
}

// configWrites says whether a git config command writes: a verb or an option that changes, or a key with a value;
// a key alone, --get and --list read.
func configWrites(rest []string) bool {
	var plain []string
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch {
		case oneOf("--add --unset --unset-all --replace-all --rename-section --remove-section -e --edit", a):
			return true
		case oneOf("--get --get-all --get-regexp --get-urlmatch --get-color --get-colorbool -l --list", a):
			return false
		case oneOf("-f --file --blob --type --default --comment --value", a):
			i++
		case !strings.HasPrefix(a, "-"):
			plain = append(plain, a)
		}
	}
	if len(plain) > 0 && oneOf("list get set unset rename-section remove-section edit", plain[0]) {
		return !oneOf("list get", plain[0])
	}
	return len(plain) > 1
}

// gitWrites gives the files a git command writes in the working tree from Git's store (C04 error 3): the paths of
// git checkout (a lone name too: a branch name is no settings file), git restore (not --staged alone), git rm (not
// --cached) and git mv. A ref's change of the whole tree (switch, merge, pull, reset) is not a write of SE's
// settings outside se config (C04: a pull of a committed se.yaml is not flagged).
func gitWrites(args []string) []string {
	sub, rest, _ := gitVerb(args)
	short, ok := map[string]string{"checkout": "bB", "restore": "s", "rm": "", "mv": ""}[sub]
	if !ok {
		return nil
	}
	c := grammar{short: short, long: "source orphan"}.read(rest)
	if sub == "restore" && c.has("S", "staged") && !c.has("W", "worktree") || sub == "rm" && c.has("cached") {
		return nil
	}
	return c.plain
}

// gitEmpties says whether a git command takes the untracked files of its folder: git stash --all, git clean -d
// with -x or -X (not --dry-run).
func gitEmpties(args []string) bool {
	sub, rest, _ := gitVerb(args)
	c := grammar{}.read(rest)
	stash := sub == "stash" && (len(rest) == 0 || oneOf("push save", rest[0]) || strings.HasPrefix(rest[0], "-"))
	return stash && c.has("a", "all") || sub == "clean" && c.has("d") && c.has("x", "X") && !c.has("n", "dry-run")
}

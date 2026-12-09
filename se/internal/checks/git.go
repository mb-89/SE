package checks

import (
	"cmp"
	"path"
	"slices"
	"strings"
)

// The git commands the guard reads (E6 principle: git subcommands, git -C): the subcommands it knows, the folder a
// git command works in, and whether it writes there.

// gitReads are the git subcommands that only read.
func gitReads(w string) bool {
	return oneOf("status log diff show rev-parse ls-files blame grep cat-file rev-list for-each-ref describe "+
		"shortlog ls-tree ls-remote merge-base show-ref name-rev count-objects check-ignore check-attr diff-tree "+
		"diff-files diff-index whatchanged cherry var version help", w)
}

// gitKnown are the git subcommands the guard reads.
func gitKnown(w string) bool {
	return gitReads(w) || oneOf("branch remote config add commit checkout switch restore merge stash reset rm mv "+
		"tag fetch pull init apply push clean", w)
}

// gitValued are git's options before the subcommand that take a value in the next word.
func gitValued(a string) bool {
	return oneOf("-C -c --git-dir --work-tree --namespace --super-prefix --attr-source", a)
}

// gitSub finds the subcommand of git after its global options, the arguments after it, and the settings that
// -c and --config-env give.
func gitSub(args []string) (sub string, rest, configs []string) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case gitValued(a) && i+1 < len(args):
			if a == "-c" {
				configs = append(configs, args[i+1])
			}
			i++
		case strings.HasPrefix(a, "-c"):
			configs = append(configs, a[2:])
		case strings.HasPrefix(a, "--config-env="):
			configs = append(configs, strings.TrimPrefix(a, "--config-env="))
		case !strings.HasPrefix(a, "-"):
			return a, args[i+1:], configs
		}
	}
	return "", nil, configs
}

// gitFolder gives the folder a git command works in: at, moved by each `git -C <dir>`; moved says it was.
func gitFolder(at string, args []string) (dir string, moved bool) {
	if len(args) == 0 || path.Base(args[0]) != "git" {
		return at, false
	}
	for i := 1; i+1 < len(args) && strings.HasPrefix(args[i], "-"); i++ {
		switch {
		case args[i] == "-C":
			at, moved = cd(at, args[i+1:i+2], ""), true
			i++
		case gitValued(args[i]):
			i++
		}
	}
	return at, moved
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
	for i := 1; i < len(args) && strings.HasPrefix(args[i], "-"); i++ {
		name, v, inline := strings.Cut(args[i], "=")
		place := name == "--work-tree" || name == "--git-dir"
		switch {
		case place && inline:
			out = append(out, v)
		case place && i+1 < len(args):
			out = append(out, args[i+1])
			i++
		case gitValued(args[i]):
			i++
		}
	}
	return out
}

// gitTargets gives the files and folders a git command writes through its arguments, as given (relative to the
// folder git works in): the folder of git init and its --separate-git-dir, the file git config changes
// (--global, --system, --file), the file of --output (diff, log, show). unread says why the guard cannot see what
// it writes ("" when it can): git apply writes the files its patch names, git grep -O runs a pager.
func gitTargets(args []string, vars map[string]string) (targets []string, unread string) {
	sub, rest, _ := gitSub(args[1:])
	var plain []string
	flags := map[string]bool{}
	for i := 0; i < len(rest); i++ {
		name, v, inline := strings.Cut(rest[i], "=")
		value := func() string {
			if inline || i+1 == len(rest) {
				return v
			}
			i++
			return rest[i]
		}
		switch {
		case name == "--output" || sub == "init" && name == "--separate-git-dir" || sub == "config" && (name == "-f" || name == "--file"):
			targets = append(targets, value())
		case sub == "init" && oneOf("--template --object-format --ref-format -b --initial-branch", name),
			sub == "config" && oneOf("--blob --type --default --comment --value", name):
			value()
		case strings.HasPrefix(name, "-"):
			flags[name] = true
		default:
			plain = append(plain, rest[i])
		}
	}
	switch {
	case sub == "init" && len(plain) > 0:
		targets = append(targets, plain[0])
	case sub == "config" && !configWrites(rest):
		targets = nil
	case sub == "config" && flags["--global"]:
		if f := cmp.Or(vars["GIT_CONFIG_GLOBAL"], path.Join(vars["HOME"], ".gitconfig")); path.IsAbs(f) {
			targets = append(targets, f)
		} else {
			unread = "git config --global, the guard does not know HOME"
		}
	case sub == "config" && flags["--system"]:
		targets = append(targets, cmp.Or(vars["GIT_CONFIG_SYSTEM"], "/etc/gitconfig"))
	case sub == "apply" && !flags["--cached"] && !(flags["--check"] || flags["--stat"] || flags["--numstat"] || flags["--summary"]) || flags["--apply"]:
		unread = "git apply, the guard cannot see which files the patch writes"
	case sub == "grep" && slices.ContainsFunc(rest, func(a string) bool {
		return strings.HasPrefix(a, "-O") || strings.HasPrefix(a, "--open-files-in-pager")
	}):
		unread = "git grep -O, the guard cannot see what the pager does"
	}
	return targets, unread
}

// gitWritesIn says whether a git command may write in the folder it works in: any subcommand but those that only
// read, and the forms of branch, tag, remote, config and stash that list or read.
func gitWritesIn(args []string) bool {
	sub, rest, _ := gitSub(args[1:])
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
// settings outside se config (C04: a pull of a committed se.toml is not flagged).
func gitWrites(args []string) []string {
	if len(args) == 0 || path.Base(args[0]) != "git" {
		return nil
	}
	sub, rest, _ := gitSub(args[1:])
	values := map[string]string{"checkout": "bB", "restore": "s", "rm": "", "mv": ""}
	takes, ok := values[sub]
	if !ok {
		return nil
	}
	var out []string
	staged, worktree, cached := false, false, false
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		switch {
		case a == "--":
			out = append(out, rest[i+1:]...)
			i = len(rest)
		case a == "--staged" || a == "-S":
			staged = true
		case a == "--worktree" || a == "-W":
			worktree = true
		case a == "--cached":
			cached = true
		case a == "--source" || a == "--orphan":
			i++
		case len(a) == 2 && a[0] == '-' && strings.ContainsRune(takes, rune(a[1])):
			i++
		case strings.HasPrefix(a, "-"):
		default:
			out = append(out, a)
		}
	}
	if sub == "restore" && staged && !worktree || sub == "rm" && cached {
		return nil
	}
	return out
}

// gitArgs splits the arguments of a git subcommand into its plain words and its options with their values
// (a short cluster gives each letter); valued are the options that take a value, in the next word or, for a long
// option, after "=" (a short one: the rest of its word). After "--" every word is plain; dashed says "--" was there.
func gitArgs(rest []string, valued string) (plain []string, opts map[string]string, dashed bool) {
	opts = map[string]string{}
	for i := 0; i < len(rest); i++ {
		a := rest[i]
		next := func() string {
			if i+1 < len(rest) {
				i++
				return rest[i]
			}
			return ""
		}
		switch {
		case a == "--":
			return append(plain, rest[i+1:]...), opts, true
		case strings.HasPrefix(a, "--"):
			name, v, inline := strings.Cut(a, "=")
			if !inline && oneOf(valued, name) {
				v = next()
			}
			opts[name] = v
		case len(a) > 1 && a[0] == '-':
			for j := 1; j < len(a); j++ {
				n := "-" + a[j:j+1]
				if oneOf(valued, n) {
					opts[n] = cmp.Or(a[j+1:], next())
					break
				}
				opts[n] = ""
			}
		default:
			plain = append(plain, a)
		}
	}
	return plain, opts, false
}

// landValued are the options that take a value of the git subcommands that may write the default branch.
func landValued(sub string) string {
	return map[string]string{
		"push":       "-o --push-option --repo --receive-pack --exec",
		"fetch":      "-o --server-option --depth --deepen --shallow-since --shallow-exclude -j --jobs --upload-pack --refmap --negotiation-tip --filter",
		"commit":     "-m -F -C -c -t --message --file --reuse-message --reedit-message --template --author --date --fixup --squash --cleanup",
		"merge":      "-m -F -s -X --message --file --strategy --strategy-option --cleanup",
		"pull":       "-s -X --strategy --strategy-option --depth --upload-pack",
		"rebase":     "-s -X -x --onto --strategy --strategy-option --exec",
		"branch":     "-u --set-upstream-to",
		"checkout":   "-b -B --orphan",
		"switch":     "-c -C --create --force-create --orphan",
		"update-ref": "-m",
	}[sub]
}

// landed gives the branches a git command writes by hand (C29 use 10), as named: "HEAD" for the branch checked
// out, "*" for every branch. A push writes the branches it names on the remote (each destination of a refspec;
// --all and --mirror every branch; no refspec the branch checked out); a commit, merge, pull, rebase, cherry-pick,
// revert, am and a reset to a commit write the branch checked out (a rebase with a branch, that branch); git branch
// -f, -m, -c, update-ref, checkout -B, switch -C and a fetch into a local branch move the branch they name.
func landed(sub string, rest []string) []string {
	plain, opts, dashed := gitArgs(rest, landValued(sub))
	has := func(names ...string) bool {
		return slices.ContainsFunc(names, func(n string) bool { _, ok := opts[n]; return ok })
	}
	switch sub {
	case "push", "fetch":
		if sub == "push" && has("--all", "--branches", "--mirror") {
			return []string{"*"}
		}
		if _, ok := opts["--repo"]; !ok && len(plain) > 0 {
			plain = plain[1:] // the remote
		}
		if sub == "push" && len(plain) == 0 && !has("--tags") {
			return []string{"HEAD"}
		}
		var out []string
		for _, r := range plain {
			src, dst, refspec := strings.Cut(strings.TrimPrefix(r, "+"), ":")
			switch {
			case refspec:
				out = append(out, cmp.Or(dst, "*")) // ":" alone pushes the matching branches
			case sub == "push":
				out = append(out, src)
			}
		}
		return out
	case "commit", "merge", "pull", "cherry-pick", "revert", "am":
		return []string{"HEAD"}
	case "rebase":
		if len(plain) > 1 {
			return plain[1:2] // git checks out the branch first
		}
		return []string{"HEAD"}
	case "reset":
		if dashed || len(plain) != 1 || plain[0] == "HEAD" || has("-p", "--patch") {
			return nil // a reset of the index or of paths, or to HEAD itself: the branch stays
		}
		return []string{"HEAD"}
	case "branch":
		switch {
		case len(plain) > 0 && has("-m", "-M", "-c", "-C", "--move", "--copy"):
			return plain[len(plain)-1:]
		case len(plain) > 0 && has("-f", "--force"):
			return plain[:1]
		}
	case "update-ref":
		if len(plain) > 0 {
			return plain[:1]
		}
	case "checkout", "switch":
		for _, o := range []string{"-B", "-C", "--force-create"} {
			if b, ok := opts[o]; ok {
				return []string{b}
			}
		}
	}
	return nil
}

// switched gives the branch a git checkout or switch leaves checked out ("" for none: --detach, or "-", which the
// guard cannot follow), and false when the command switches no branch (it restores paths).
func switched(sub string, rest []string) (string, bool) {
	if sub != "checkout" && sub != "switch" {
		return "", false
	}
	plain, opts, dashed := gitArgs(rest, landValued(sub))
	for _, o := range []string{"-b", "-B", "-c", "-C", "--create", "--force-create", "--orphan"} {
		if b, ok := opts[o]; ok {
			return b, true
		}
	}
	switch _, detach := opts["--detach"]; {
	case detach:
		return "", true
	case dashed || len(plain) != 1 || plain[0] == "HEAD":
		return "", false
	case plain[0] == "-":
		return "", true
	}
	return plain[0], true
}

// writesBranch says whether the name a git command writes (as landed gives it) is the branch def, with cur the
// branch checked out: a full ref under refs/heads/ is its branch, another full ref no branch; a name may hold the
// patterns of a refspec.
func writesBranch(name, def, cur string) bool {
	if name == "HEAD" || name == "@" {
		name = cur
	}
	if b, ok := strings.CutPrefix(name, "refs/heads/"); ok {
		name = b
	} else if strings.HasPrefix(name, "refs/") {
		return false
	}
	ok, _ := path.Match(name, def)
	return name != "" && (name == def || ok)
}

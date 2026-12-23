package line

import (
	"cmp"
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/process/guards/shell"
)

// The git commands the guard reads (E6 principle: git subcommands, git -C): the subcommands it knows, the folder a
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
			for _, c := range g.configs { // -c alias.p=push p
				if n, v, _ := strings.Cut(c, "="); strings.EqualFold(n, "alias."+a) && len(strings.Fields(v)) > 0 {
					g.sub, g.rest = strings.Fields(v)[0], append(strings.Fields(v)[1:], g.rest...)
				}
			}
			return g
		}
	}
	return g
}

// gitSub gives the subcommand of git, the arguments after it, and the settings that -c and --config-env give.
func gitSub(args []string) (sub string, rest, configs []string) {
	g := gitOf(args)
	return g.sub, g.rest, g.configs
}

// gitFolder gives the folder a git command works in: at, moved by each `git -C <dir>`; moved says it was.
func gitFolder(at string, args []string) (dir string, moved bool) {
	if len(args) == 0 || shell.Program(args[0]) != "git" {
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
	sub, rest, _ := gitSub(args[1:])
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

// isPush says whether the command is git push.
func isPush(args []string) bool {
	if len(args) == 0 || shell.Program(args[0]) != "git" {
		return false
	}
	sub, _, _ := gitSub(args[1:])
	return sub == "push"
}

// gitMakes gives the folder that git clone, git init or git worktree add makes, taken from the folder git works in, or "", and whether it fills it.
func gitMakes(args []string) (dir string, full bool) {
	sub, rest, _ := gitSub(args[1:])
	g := grammar{short: "bcoju", long: "branch origin depth config jobs template reference upload-pack filter object-format initial-branch reason orphan"}
	plain := g.read(rest).plain
	switch {
	case sub == "init" && len(plain) > 0:
		return plain[0], false
	case (sub == "clone" || sub == "worktree" && len(plain) > 0 && plain[0] == "add") && len(plain) > 1:
		return plain[1], true
	case sub == "clone" && len(plain) == 1:
		return strings.TrimSuffix(path.Base(clean(plain[0])), ".git"), true
	}
	return "", false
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
// settings outside se config (C04: a pull of a committed se.yaml is not flagged).
func gitWrites(args []string) []string {
	if len(args) == 0 || shell.Program(args[0]) != "git" {
		return nil
	}
	sub, rest, _ := gitSub(args[1:])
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
	sub, rest, _ := gitSub(args[1:])
	c := grammar{}.read(rest)
	stash := sub == "stash" && (len(rest) == 0 || oneOf("push save", rest[0]) || strings.HasPrefix(rest[0], "-"))
	return stash && c.has("a", "all") || sub == "clean" && c.has("d") && c.has("x", "X") && !c.has("n", "dry-run")
}

// landGrammar is the grammar of the git subcommands that may write a branch or a tag: their options that take a
// value.
func landGrammar(sub string) grammar {
	return map[string]grammar{
		"push": {short: "o", long: "push-option repo receive-pack exec"},
		"fetch": {short: "oj", long: "server-option depth deepen shallow-since shallow-exclude jobs upload-pack " +
			"refmap negotiation-tip filter"},
		"commit": {short: "mFCct", long: "message file reuse-message reedit-message template author date fixup " +
			"squash cleanup"},
		"merge":      {short: "mFsX", long: "message file strategy strategy-option cleanup"},
		"pull":       {short: "sX", long: "strategy strategy-option depth upload-pack"},
		"rebase":     {short: "sXx", long: "onto strategy strategy-option exec"},
		"branch":     {short: "u", long: "set-upstream-to"},
		"checkout":   {short: "bB", long: "orphan"},
		"switch":     {short: "cC", long: "create force-create orphan"},
		"update-ref": {short: "m"},
		"tag":        {short: "mFu", long: "message file local-user cleanup"},
	}[sub]
}

// landed gives the branches a git command writes by hand (C29 use 10), as named: "HEAD" for the branch checked
// out, "*" for every branch, "<r b" for the branch checked out that takes in b of the remote r. A push writes the branches it names on the remote (each destination of a refspec;
// --all and --mirror every branch; no refspec the branch checked out); a commit, merge, rebase, cherry-pick,
// revert, am and a reset to a commit write the branch checked out (a rebase with a branch, that branch); git branch
// -f, -m, -c, update-ref, checkout -B, switch -C and a fetch into a local branch move the branch they name.
func landed(sub string, rest []string) []string {
	c := landGrammar(sub).read(rest)
	plain := c.plain
	switch sub {
	case "push", "fetch":
		if sub == "push" && c.has("all", "branches", "mirror") {
			return []string{"*"}
		}
		if !c.has("repo") && len(plain) > 0 {
			plain = plain[1:] // the remote
		}
		if sub == "push" && len(plain) == 0 && !c.has("tags") {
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
	case "commit", "merge", "cherry-pick", "revert", "am":
		return []string{"HEAD"}
	case "pull": // from its own branch of the remote it only catches up; from another one it takes in work by hand
		if len(plain) < 2 {
			return []string{taken + strings.Join(plain, "") + " "} // what the settings of git name (pulled)
		}
		var out []string
		for _, r := range plain[1:] {
			src, dst, _ := strings.Cut(strings.TrimPrefix(r, "+"), ":")
			out = append(out, taken+plain[0]+" "+src)
			if dst != "" {
				out = append(out, dst)
			}
		}
		return out
	case "rebase":
		if len(plain) > 1 {
			return plain[1:2] // git checks out the branch first
		}
		return []string{"HEAD"}
	case "reset":
		if c.dashed || len(plain) != 1 || plain[0] == "HEAD" || c.has("p", "patch") {
			return nil // a reset of the index or of paths, or to HEAD itself: the branch stays
		}
		return []string{"HEAD"}
	case "branch":
		switch {
		case len(plain) > 0 && c.has("m", "M", "c", "C", "move", "copy"):
			return plain[len(plain)-1:]
		case len(plain) > 0 && c.has("f", "force"):
			return plain[:1]
		}
	case "update-ref":
		if len(plain) > 0 {
			return plain[:1]
		}
	case "checkout", "switch":
		if b, ok := created(c, "B", "C", "force-create"); ok {
			return []string{b}
		}
	}
	return nil
}

// tagged gives the names that a git push may write as tags of the remote: "*" for the options that push tags with no
// name, the full ref for a tag named as one (refs/tags/v1, or tag v1), and each bare name of a refspec's destination,
// which is a tag or a branch. A delete writes too.
func tagged(sub string, rest []string) []string {
	if sub != "push" {
		return nil
	}
	c := landGrammar(sub).read(rest)
	if slices.ContainsFunc(c.opts, func(o opt) bool { return pushesTags(o.name) }) {
		return []string{"*"}
	}
	plain := c.plain
	if !c.has("repo") && len(plain) > 0 {
		plain = plain[1:] // the remote
	}
	var out []string
	for i := 0; i < len(plain); i++ {
		if plain[i] == "tag" && i+1 < len(plain) {
			i++
			out = append(out, tagRefs+strings.TrimPrefix(plain[i], tagRefs))
			continue
		}
		src, dst, refspec := strings.Cut(strings.TrimPrefix(plain[i], "+"), ":")
		if !refspec {
			dst = src
		}
		if dst != "" && !strings.HasPrefix(dst, "refs/heads/") {
			out = append(out, dst)
		}
	}
	return out
}

// tagRefs is where the tags of a repository are.
const tagRefs = "refs/tags/"

// pushesTags says whether the option o of git push pushes tags with no name. Git takes the start of a long option.
func pushesTags(o string) bool {
	return slices.ContainsFunc([][2]string{{"tags", "ta"}, {"follow-tags", "fol"}, {"mirror", "m"}}, func(l [2]string) bool {
		return strings.HasPrefix(l[0], o) && strings.HasPrefix(o, l[1])
	})
}

// created gives the branch the first of the options that create one names.
func created(c command, names ...string) (string, bool) {
	for _, n := range names {
		if c.has(n) {
			return c.last(n), true
		}
	}
	return "", false
}

// switched gives the branch a git checkout or switch leaves checked out ("" for none: --detach, or "-", which the
// guard cannot follow), and false when the command switches no branch (it restores paths).
func switched(sub string, rest []string) (string, bool) {
	if sub != "checkout" && sub != "switch" {
		return "", false
	}
	c := landGrammar(sub).read(rest)
	if b, ok := created(c, "b", "B", "c", "C", "create", "force-create", "orphan"); ok {
		return b, true
	}
	switch {
	case c.has("detach"):
		return "", true
	case c.dashed || len(c.plain) != 1 || c.plain[0] == "HEAD":
		return "", false
	case c.plain[0] == "-":
		return "", true
	case !isKnown(c.plain[0]): // it may be a path
		return "", false
	}
	return c.plain[0], true
}

// writesTag says whether the name a git push writes (as tagged gives it) is a tag: a ref below refs/tags/, a pattern that
// takes those in, or a bare name that is a tag here, or one that the line made, and no branch.
func writesTag(g sio.VersionControl, name string, made []string) bool {
	switch {
	case name == "*" || strings.HasPrefix(name, tagRefs):
		return true
	case strings.HasPrefix(name, "refs/"):
		ok, _ := path.Match(name, "refs/tags")
		return ok
	case name == "HEAD" || name == "@" || !isKnown(name) || hasBranch(g, name):
		return false
	}
	name = strings.TrimPrefix(name, "tags/") // git reads tags/v1 as refs/tags/v1
	if slices.Contains(made, name) {
		return true
	}
	_, err := g.Head(tagRefs + name)
	return err == nil
}

// tagText names what writesTag found, for a person.
func tagText(name string) string {
	if strings.ContainsAny(name, "*?[") {
		return "tags"
	}
	return "the tag " + strings.TrimPrefix(strings.TrimPrefix(name, tagRefs), "tags/")
}

// taken starts the name of a branch of a remote that the branch checked out takes in (landed): the remote, a space, the
// branch there. Where the command names none, pulled fills it in.
const taken = "<"

// pulled gives the name n with what git takes in where the command names no remote or no branch: the upstream of the branch
// on that is checked out. A branch with none takes in nothing.
func pulled(g sio.VersionControl, n, on string) string {
	remote, src, _ := strings.Cut(strings.TrimPrefix(n, taken), " ")
	if !strings.HasPrefix(n, taken) || src != "" {
		return n
	}
	r, b, err := g.Upstream(on)
	if err != nil || r == "" || b == "" {
		return taken + "origin " + on
	}
	if remote == "" {
		remote = r
	}
	return taken + remote + " " + b
}

// writesBranch says whether the name a git command writes (as landed gives it) is the branch def, with cur the
// branch checked out: a full ref under refs/heads/ is its branch, another full ref no branch; a name may hold the
// patterns of a refspec.
func writesBranch(name, def, cur string) bool {
	if src, ok := strings.CutPrefix(name, taken); ok {
		remote, b, _ := strings.Cut(src, " ") // the same branch of origin: the pull only catches up
		return cur == def && (remote != "origin" || strings.TrimPrefix(b, "refs/heads/") != def)
	}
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

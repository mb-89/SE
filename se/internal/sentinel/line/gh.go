package line

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"se/internal/sentinel/shell"
)

// This file reads the command line of gh in its forms: the repository stands before or after the command, and new is create.

// ghCommand gives the words of a gh command with its group and its verb first, whatever stands between them: the options of
// the repository go behind them, and new is create. Any other command stays as it is.
func ghCommand(args []string) []string {
	if len(args) == 0 || shell.Program(args[0]) != "gh" {
		return args
	}
	want := 2 // the group and the verb
	var named, rest []string
	for i := 1; i < len(args); i++ {
		w := args[i]
		switch {
		case len(named) == want:
			rest = append(rest, args[i:]...)
			i = len(args)
		case (w == "-R" || w == "--repo") && i+1 < len(args):
			rest, i = append(rest, w, args[i+1]), i+1
		case strings.HasPrefix(w, "-"):
			rest = append(rest, w)
		default:
			if named = append(named, w); named[0] == "api" {
				want = 1
			}
		}
	}
	if len(named) == 2 && named[1] == "new" && (named[0] == "issue" || named[0] == "pr") {
		named[1] = "create"
	}
	return slices.Concat(args[:1], named, rest)
}

// option gives the option of gh in the word w, and the value that stands in the word too: --name=value, -XPOST, -Ro/r. "": w is no option.
func option(w string) (name, value string, inline bool) {
	name, value, inline = strings.Cut(w, "=")
	switch {
	case !strings.HasPrefix(name, "-"):
		return "", "", false
	case len(name) > 2 && name[1] != '-':
		return name[:2], strings.TrimPrefix(w[2:], "="), true
	}
	return name, value, inline
}

var (
	// filedAt is the path of the API at which an issue or a pull request is filed. The braces, or a colon, stand for the
	// repository of the folder.
	filedAt = regexp.MustCompile(`^(?:https://[^/]+/(?:api/v3/)?)?/?repos/([^/]+/[^/]+)/(issues|pulls)/?$`)
	// filedBy is the mutation of GraphQL that does it.
	filedBy = regexp.MustCompile(`\bcreate(Issue|PullRequest)\b`)
)

// Filed says what the gh command args files on GitHub, with the variables vars in force: "issue" or "pull request", in the
// repository repo ("" for that of the folder). "" is any other command, one that reads, and one that shows its help.
func Filed(args []string, vars map[string]string) (what, repo string) {
	args = ghCommand(args)
	if len(args) < 3 || shell.Program(args[0]) != "gh" || slices.Contains(args, "--help") || slices.Contains(args, "-h") {
		return "", ""
	}
	kinds := map[string]string{"issues": "issue", "pulls": "pull request", "Issue": "issue", "PullRequest": "pull request", "issue": "issue", "pr": "pull request"}
	repo = vars["GH_REPO"]
	method, sends, at := "", false, ""
	for i := 2; i < len(args); i++ {
		name, v, eq := option(args[i])
		if name == "" {
			at = cmp.Or(at, args[i])
			continue
		}
		if !eq && slices.Contains([]string{"-R", "--repo", "-X", "--method", "-f", "--raw-field", "-F", "--field", "--input", "-H", "--header",
			"-q", "--jq", "-t", "--template", "-p", "--preview", "--hostname", "--cache"}, name) && i+1 < len(args) {
			i++
			v = args[i]
		}
		switch name {
		case "-R", "--repo":
			repo = v
		case "-X", "--method":
			method = strings.ToUpper(v)
		case "-f", "--raw-field", "-F", "--field", "--input":
			sends = true
		}
	}
	if args[1] != "api" {
		if args[2] != "create" {
			return "", ""
		}
		return kinds[args[1]], repo
	}
	if at == "graphql" {
		if m := filedBy.FindStringSubmatch(strings.Join(args, " ")); m != nil {
			return kinds[m[1]], ""
		}
		return "", ""
	}
	m := filedAt.FindStringSubmatch(at)
	if m == nil || method != "POST" && (method != "" || !sends) {
		return "", ""
	}
	if repo = m[1]; strings.ContainsAny(repo, "{:$") {
		repo = ""
	}
	return kinds[m[2]], repo
}

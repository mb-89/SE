package delegation

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// part add and part list: the parts of a repository, each a GitHub label `part:<name>` with a
// one-line description. The repository's label list is the list of parts; nothing else keeps one
// (the work model's "Atomic issues, batched boxes"). Every work issue carries exactly one part,
// which file sets, and a box owns the parts it holds the leases of (lease.go).

func init() {
	handlers["part add"] = runPartAdd
	handlers["part list"] = runPartList
}

// PartPrefix opens every part's label.
const PartPrefix = "part:"

// FixLabel marks a work issue that is a bug fix: it rides on a box that holds its part and starts
// a box of its own only where no other ready work exists.
const FixLabel = "fix"

// partName is a part's name: lowercase words of letters and digits joined by dashes.
var partName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// partDescriptionLimit is the longest description GitHub keeps on a label.
const partDescriptionLimit = 100

// PartLabel is the label of part name.
func PartLabel(name string) string { return PartPrefix + name }

// checkedPartName refuses a name outside the part name rule.
func checkedPartName(command, name string) (string, error) {
	if !partName.MatchString(name) {
		return "", refuse("%s: %s is no part name: give lowercase letters and digits, words joined by dashes, such as `queue` or `work-model`", command, pyRepr(name))
	}
	return name, nil
}

// partsOf are the part names among an issue's labels, in their order.
func partsOf(item *Obj) []string {
	var found []string
	for _, l := range labelNames(item) {
		if name, ok := strings.CutPrefix(l, PartPrefix); ok && name != "" {
			found = append(found, name)
		}
	}
	return found
}

// httpStatus is the HTTP status a refused REST call names, `(HTTP 404)` in gh's words; 0 for none.
func httpStatus(err error) int {
	if err == nil {
		return 0
	}
	m := regexp.MustCompile(`\(HTTP (\d{3})\)`).FindStringSubmatch(err.Error())
	if m == nil {
		return 0
	}
	return Int(m[1])
}

// partLabels are the parts of g's repository, name to description, as its label list holds them.
func partLabels(g gitHub) (map[string]string, error) {
	found, err := g.pages("labels", 1000, nil, "", false)
	if err != nil {
		return nil, err
	}
	parts := map[string]string{}
	for _, l := range found {
		if name, ok := strings.CutPrefix(Str(l.Get("name")), PartPrefix); ok && name != "" {
			parts[name] = Str(l.Get("description"))
		}
	}
	return parts, nil
}

// knownPart refuses part where g's repository has no such label, naming the parts it has.
func knownPart(g gitHub, command, part string) error {
	if _, err := checkedPartName(command, part); err != nil {
		return err
	}
	_, err := g.obj("labels/" + url.PathEscape(PartLabel(part)))
	if err == nil {
		return nil
	}
	if httpStatus(err) != 404 {
		return err
	}
	parts, err := partLabels(g)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(parts))
	for name := range parts {
		names = append(names, name)
	}
	sort.Strings(names)
	have := "none yet"
	if len(names) > 0 {
		have = strings.Join(names, ", ")
	}
	return refuse("%s: %s has no part %s (its parts: %s); add it with `work_tickets.py part add %s --says \"<what it is>\" --worktree <checkout> [--repo <repo>]`, or give one of its parts", command, g.repo.Slug(), part, have, part)
}

func runPartAdd(ctx context.Context, env Env, a Args) (int, error) {
	name, err := checkedPartName("part add", a.Pos("name"))
	if err != nil {
		return 0, err
	}
	says := strings.TrimSpace(a.Str("says"))
	if says == "" || strings.Contains(says, "\n") {
		return 0, refuse("part add: --says gives the part's one-line description, such as \"the work queue and its commands\"")
	}
	if len([]rune(says)) > partDescriptionLimit {
		return 0, refuse("part add: --says holds %d characters; GitHub keeps at most %d on a label", len([]rune(says)), partDescriptionLimit)
	}
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	if err := env.Door.Usable(); err != nil {
		return 0, err
	}
	g := gitHub{env.Door, repo, ctx}
	if _, err := g.write("POST", "labels", O("name", PartLabel(name), "description", says, "color", "c5def5")); err != nil {
		if httpStatus(err) == 422 {
			return 0, refuse("part add: %s has the part %s already; nothing was changed", repo.Slug(), name)
		}
		return 0, err
	}
	fmt.Fprintf(env.Stdout, "Added part %s to %s: %s\n", name, repo.Slug(), says)
	return 0, nil
}

func runPartList(ctx context.Context, env Env, a Args) (int, error) {
	repo, err := ResolveRepo(ctx, env.Root, a.Str("repo"))
	if err != nil {
		return 0, err
	}
	if err := env.Door.Usable(); err != nil {
		return 0, err
	}
	parts, err := partLabels(gitHub{env.Door, repo, ctx})
	if err != nil {
		return 0, err
	}
	if len(parts) == 0 {
		fmt.Fprintf(env.Stdout, "%s has no parts yet; add one with `work_tickets.py part add <name> --says \"<what it is>\"`\n", repo.Slug())
		return 0, nil
	}
	names := make([]string, 0, len(parts))
	for name := range parts {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		fmt.Fprintf(env.Stdout, "%s: %s\n", name, parts[name])
	}
	return 0, nil
}

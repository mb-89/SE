package template

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"kern/v4/git"
)

// The claimed files (docs/templating.md "Templates"): a file a `file.write` template claims by its
// paths is checked against that template, as given or as changed since a ref, the check SE's push,
// the Stop hook and CI's check job run (the verb files; `se templates check-files` is its command
// line, commandline_ci.go).

const (
	// CheckFiles names the check in its lines.
	CheckFiles = "se templates check-files"
	// CheckFilesLines is how many lines its refusal takes at most.
	CheckFilesLines = 10
	// LocalState is SE's local state, which no project commits: a claim under it is the template
	// gate's alone, as git never carries such a file to a check of the changed files.
	LocalState = ".se/"
)

// FilesRequest is what the verb files asks: the files Paths names, or with Changed every file
// that differs between that ref's merge base with HEAD and the working tree, untracked ones
// included (only those a template claims are read); against the templates of Templates, a folder,
// else the checkout's own, else SE's (SE, its checkout) where the checkout holds none.
type FilesRequest struct {
	Paths     []string `json:"paths,omitempty"`
	Changed   string   `json:"changed,omitempty"`
	Templates string   `json:"templates,omitempty"`
	SE        string   `json:"se"`
}

// FilesChecked is what the verb files answers: whether a template claims a path git may carry
// (one outside LocalState; with Changed, nothing else is answered where none does), Unbased the
// reason where Changed shares no merge base with HEAD (a checkout with nothing published to
// compare with), else the check's lines and its exit code: each refusing finding and the `draft`
// line (1), or the one line that says what passed (0).
type FilesChecked struct {
	Carried bool     `json:"carried"`
	Unbased string   `json:"unbased,omitempty"`
	Lines   []string `json:"lines"`
	Code    int      `json:"code"`
}

// claimCatalog is the templates the claimed files are checked against, and the folder the `draft`
// line names (empty: SE's own): the folder's, else the root's own, else SE's where the root holds
// no templates/.
func claimCatalog(root, folder, se string) (Catalog, string, error) {
	if folder != "" {
		templates, err := LoadFolder(folder, ProjectRepository)
		if err != nil {
			return nil, "", err
		}
		absolute, _ := filepath.Abs(folder)
		return templates, absolute, nil
	}
	if samePath(root, se) {
		templates, err := CatalogAt(se, SERepository, se)
		return templates, "", err
	}
	own := filepath.Join(root, TemplatesFolder)
	files, err := templateFiles(root)
	if err != nil {
		if info, statErr := os.Stat(own); statErr == nil && info.IsDir() {
			return nil, "", err
		}
		templates, err := CatalogAt(se, SERepository, se)
		return templates, "", err
	}
	templates, err := Load(Layer{ProjectRepository, files, func(name string) string { return TemplatesFolder + "/" + name }})
	if err != nil {
		return nil, "", err
	}
	if info, err := os.Stat(own); err == nil && info.IsDir() {
		return templates, own, nil
	}
	return templates, "", nil
}

func samePath(a, b string) bool {
	a, errA := filepath.Abs(a)
	b, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(a); err == nil {
		a = resolved
	}
	if resolved, err := filepath.EvalSymlinks(b); err == nil {
		b = resolved
	}
	return a == b
}

// carriedClaim reports whether a file template of templates claims a path outside LocalState.
func carriedClaim(templates Catalog) bool {
	for _, t := range templates {
		if !t.IsFile() {
			continue
		}
		for _, glob := range t.Paths {
			if !strings.HasPrefix(glob, LocalState) {
				return true
			}
		}
	}
	return false
}

// changedFiles is every file under root that differs between base and the working tree, untracked
// ones git does not ignore included; a deleted one is not among them. It reads only what kern's git
// door answers, its fake as real git: the commits since base, the tracked files the working tree
// changes against HEAD, and the untracked ones.
func changedFiles(ctx context.Context, root, base string) ([]string, error) {
	prefix, err := git.Run(ctx, "", "-C", root, "rev-parse", "--show-prefix")
	if err != nil {
		return nil, fail("%s: %s is no git checkout; give --root", CheckFiles, root)
	}
	committed, err := git.Run(ctx, "", "-C", root, "diff", "--name-status", "-z", base+"..HEAD")
	if err != nil {
		return nil, fail("%s: git diff failed in %s: %s", CheckFiles, root, gitReason(err))
	}
	edited, err := git.Run(ctx, "", "-C", root, "diff", "--name-only", "--no-renames", "HEAD")
	if err != nil {
		return nil, fail("%s: git diff failed in %s: %s", CheckFiles, root, gitReason(err))
	}
	untracked, err := git.Run(ctx, "", "-C", root, "ls-files", "--others", "--exclude-standard", "--full-name")
	if err != nil {
		return nil, fail("%s: git ls-files failed in %s: %s", CheckFiles, root, gitReason(err))
	}
	var names []string
	tokens := nonEmpty(strings.Split(committed, "\x00"))
	for len(tokens) > 0 {
		kind := tokens[0]
		tokens = tokens[1:]
		count := 1
		if strings.HasPrefix(kind, "R") || strings.HasPrefix(kind, "C") {
			count = 2
		}
		count = min(count, len(tokens))
		names = append(names, tokens[:count]...)
		tokens = tokens[count:]
	}
	for _, line := range nonEmpty(strings.Split(edited+untracked, "\n")) {
		names = append(names, unquotedPath(strings.TrimRight(line, "\r")))
	}
	folder := topOf(root, strip(prefix))
	seen := map[string]bool{}
	var found []string
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		path := filepath.Join(folder, filepath.FromSlash(name))
		if info, err := os.Stat(path); err == nil && !info.IsDir() && under(path, root) {
			found = append(found, path)
		}
	}
	return found, nil
}

// topOf is the top of the checkout root lies in, prefix being root's folder below that top as
// `rev-parse --show-prefix` answers it ("" at the top).
func topOf(root, prefix string) string {
	top := root
	for _, part := range strings.Split(prefix, "/") {
		if part != "" {
			top = filepath.Dir(top)
		}
	}
	return top
}

// unquotedPath is a path as git names it on a line of its own: as it stands, or, where it holds a
// character git quotes, in double quotes with C escapes, which Go's own escapes read alike.
func unquotedPath(name string) string {
	if strings.HasPrefix(name, `"`) {
		if plain, err := strconv.Unquote(name); err == nil {
			return plain
		}
	}
	return name
}

func nonEmpty(list []string) []string {
	var kept []string
	for _, item := range list {
		if item != "" {
			kept = append(kept, item)
		}
	}
	return kept
}

func gitReason(err error) string {
	var failed *git.Error
	if errors.As(err, &failed) {
		if lines := splitLines(strip(failed.Stderr), false); len(lines) > 0 {
			return lines[0]
		}
		return ""
	}
	return err.Error()
}

// under reports whether path lies under root, both resolved.
func under(path, root string) bool {
	_, ok := relativeTo(path, root)
	return ok
}

func relativeTo(path, root string) (string, bool) {
	resolve := func(p string) string {
		p, _ = filepath.Abs(p)
		if resolved, err := filepath.EvalSymlinks(p); err == nil {
			return resolved
		}
		return p
	}
	rel, err := filepath.Rel(resolve(root), resolve(path))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// claimedRefusals is whether a template claims the file at relative with text, and a line for each
// finding that refuses it, `<path> (<template>): <finding>`: the file read as its template reads it.
func claimedRefusals(templates Catalog, relative, text string, before Standing) (bool, []string, error) {
	chosen, err := Select(templates, FileAction, text, nil, Where{Path: &relative, Before: before})
	if err != nil {
		return false, nil, err
	}
	if chosen.Template == nil && len(chosen.Findings) == 0 {
		return false, nil, nil
	}
	found := append([]Finding{}, chosen.Findings...)
	if chosen.Template != nil {
		checked, err := CheckText(chosen.Template, Parse(chosen.Template, text, nil), nil)
		if err != nil {
			return true, nil, err
		}
		found = append(found, checked...)
	}
	var lines []string
	for _, f := range found {
		if f.Severity != Refuse {
			continue
		}
		if chosen.Template == nil {
			lines = append(lines, fmt.Sprintf("%s (no template): %s: %s", relative, f.Field, f.Fix))
		} else {
			lines = append(lines, fmt.Sprintf("%s (%s): %s", relative, chosen.Template.Name, findingLine(chosen.Template, f)))
		}
	}
	return true, lines, nil
}

// checkFileLines is the check's lines for paths and its exit code; claimedOnly skips, before reading
// them, the files no template claims.
func checkFileLines(templates Catalog, root string, paths []string, source, se string, claimedOnly bool, before Standing) ([]string, int, error) {
	var refusing []string
	checked := 0
	for _, path := range paths {
		relative, ok := relativeTo(path, root)
		if !ok {
			return nil, 0, fail("%s: --path %s is not under the project root %s; give --root, the folder the templates' paths are relative to", CheckFiles, path, root)
		}
		if claimedOnly && !claimedByAFile(templates, relative) {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, 0, fail("%s: cannot read --path %s (%v)", CheckFiles, path, err)
		}
		if !utf8.Valid(data) {
			return nil, 0, fail("%s: cannot read --path %s (not UTF-8)", CheckFiles, path)
		}
		claimed, lines, err := claimedRefusals(templates, relative, normalizeNewlines(string(data)), before)
		if err != nil {
			return nil, 0, err
		}
		if claimed {
			checked++
		}
		refusing = append(refusing, lines...)
	}
	if len(refusing) == 0 {
		switch checked {
		case 0:
			return []string{CheckFiles + ": no template claims a file checked"}, 0, nil
		case 1:
			return []string{CheckFiles + ": 1 claimed file passes its template"}, 0, nil
		}
		return []string{fmt.Sprintf("%s: %d claimed files pass their templates", CheckFiles, checked)}, 0, nil
	}
	room := CheckFilesLines - 1
	if len(refusing) > room {
		refusing = append(refusing[:room-1], fmt.Sprintf("... and %d more findings", len(refusing)-room+1))
	}
	draft := fmt.Sprintf("se templates draft --path <file> --root %s", root)
	if source != "" {
		draft += " --templates " + source
	}
	return append(refusing, "The empty template of each: "+draft), 1, nil
}

// atRef is a Standing read from git at ref in the checkout at root: what stood before the changes
// check-files checks (the merge base of --changed, else HEAD). Where git cannot answer, every path
// stands, so a template that claims new files only claims a marked file alone.
type atRef struct {
	ctx       context.Context
	root, ref string
}

func (a atRef) Text(relative string) (string, bool) {
	if _, err := git.Run(a.ctx, "", "-C", a.root, "rev-parse", "--verify", "--quiet", a.ref+"^{commit}"); err != nil {
		return "", true
	}
	text, err := git.Run(a.ctx, "", "-C", a.root, "show", a.ref+":"+relative)
	return text, err == nil
}

func (a atRef) Files(folder string) []string {
	out, err := git.Run(a.ctx, "", "-C", a.root, "ls-tree", "--name-only", a.ref, folder+"/")
	if err != nil {
		return nil
	}
	return splitLines(strings.TrimRight(out, "\n"), false)
}

func claimedByAFile(templates Catalog, relative string) bool {
	for _, t := range templates {
		if t.IsFile() && t.Claims(relative) {
			return true
		}
	}
	return false
}

// ChangedFiles is the verb files' answer for the files of the checkout root changed since ref, as
// `se template files --root <root>` answers {"changed": <ref>, "se": <se>}: the checkout's own
// templates as origin's integration branch holds them, else SE's (the Stop hook's check of the
// claimed files, components/delivery).
func ChangedFiles(ctx context.Context, root, ref, se string) (FilesChecked, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return FilesChecked{}, err
	}
	s.mu.Lock()
	s.root, s.repository, s.se, s.tree, s.at, s.templates = absolute, "", se, false, "", ""
	s.mu.Unlock()
	return filesVerb(ctx, FilesRequest{Changed: ref, SE: se})
}

func filesVerb(ctx context.Context, req FilesRequest) (FilesChecked, error) {
	s.mu.Lock()
	root := s.root
	s.mu.Unlock()
	if (len(req.Paths) > 0) == (req.Changed != "") {
		return FilesChecked{}, usageError(CheckFiles + ": give the files to check, or --changed REF, not both")
	}
	se := req.SE
	if se == "" {
		se = seCheckout()
	}
	templates, source, err := claimCatalog(root, req.Templates, se)
	if err != nil {
		return FilesChecked{}, err
	}
	answer := FilesChecked{Carried: carriedClaim(templates), Lines: []string{}}
	paths, ref := req.Paths, "HEAD"
	if req.Changed != "" {
		if !answer.Carried {
			return answer, nil
		}
		base, err := git.Run(ctx, "", "-C", root, "merge-base", req.Changed, "HEAD")
		if err != nil || strip(base) == "" {
			why := "no merge base"
			if err != nil {
				if reason := gitReason(err); reason != "" {
					why = reason
				}
			}
			answer.Unbased = fmt.Sprintf("%s: --changed %s: no merge base with HEAD in %s (%s); fetch %s, or name another ref", CheckFiles, req.Changed, root, why, req.Changed)
			return answer, nil
		}
		if paths, err = changedFiles(ctx, root, strip(base)); err != nil {
			return FilesChecked{}, err
		}
		ref = strip(base)
	}
	answer.Lines, answer.Code, err = checkFileLines(templates, root, paths, source, se, req.Changed != "", atRef{ctx, root, ref})
	return answer, err
}

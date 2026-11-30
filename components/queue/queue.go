// Package queue is the worker's local ticket queue under <worktree>/.se/work, ported from
// scripts/work_tickets.py (components/ports.toml names what it retires): its status, the report
// `se queue status` prints and kern's MCP door serves as the tool `queue`, and the guard on direct
// writes to the files a command manages (guard.go). The queue's format is the work model's
// "Local tickets and notes": a ticket is one Markdown file in todo, held or done whose first line is
// `# <id>: <title>`, a note one file in notes that is resolved once it holds a `Disposition:` line.
package queue

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"kern/v4/git"
)

// States are the ticket states, in order; Directories the queue's folders, the states and notes.
var (
	States      = []string{"todo", "held", "done"}
	Directories = []string{"todo", "held", "done", "notes"}
)

var (
	idPattern          = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9._-]*[A-Za-z0-9])?$`)
	headingPattern     = regexp.MustCompile(`^#\s+([^:\s]+):\s+(.+?)\s*$`)
	checkboxPattern    = regexp.MustCompile(`^\s*-\s+\[([ xX])\]\s+(.+?)\s*$`)
	sectionPattern     = regexp.MustCompile(`^##\s+(.+?)\s*$`)
	dispositionPattern = regexp.MustCompile(`(?i)^\s*Disposition:\s*(.*?)\s*$`)
	commentPattern     = regexp.MustCompile(`(?s)<!--.*?-->`)
)

// Report is the queue's status, its JSON keys as `work_tickets.py status --json` printed them.
type Report struct {
	CleanupEligible bool                `json:"cleanup_eligible"`
	CleanupReasons  []string            `json:"cleanup_reasons"`
	Complete        bool                `json:"complete"`
	Counts          map[string]int      `json:"counts"`
	Errors          []string            `json:"errors"`
	Initialized     bool                `json:"initialized"`
	NoteCounts      map[string]int      `json:"note_counts"`
	Notes           []string            `json:"notes"`
	Tickets         map[string][]string `json:"tickets"`
}

// Ticket is one ticket file: its id, state, path and content.
type Ticket struct {
	ID, State, Path, Content string
}

// ValidID reports whether id is a safe ticket id: letters, digits, dots, dashes and underscores,
// starting and ending with a letter or digit.
func ValidID(id string) bool { return idPattern.MatchString(id) }

// Root is the worktree a command names, absolute and with its links resolved; an error where it
// is no existing folder.
func Root(worktree string) (string, error) {
	if strings.HasPrefix(worktree, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			worktree = home + worktree[1:]
		}
	}
	abs, err := filepath.Abs(worktree)
	if err == nil {
		abs, err = filepath.EvalSymlinks(abs)
	}
	if info, statErr := os.Stat(abs); err != nil || statErr != nil || !info.IsDir() {
		return "", fmt.Errorf("Worktree is not an existing directory: %s", abs)
	}
	return abs, nil
}

// inside refuses a queue path that leaves root or is a symbolic link.
func inside(root, path string) error {
	resolved := path
	if r, err := filepath.EvalSymlinks(path); err == nil {
		resolved = r
	}
	if rel, err := filepath.Rel(root, resolved); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return fmt.Errorf("Path escapes the selected worktree: %s", path)
	}
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("Symbolic links are not allowed in the queue: %s", path)
	}
	return nil
}

// Paths are the queue's folders under root, each checked to stay inside it.
func Paths(root string) (map[string]string, error) {
	work := filepath.Join(root, ".se", "work")
	paths := map[string]string{}
	for _, name := range Directories {
		paths[name] = filepath.Join(work, name)
	}
	for _, p := range []string{filepath.Join(root, ".se"), work} {
		if err := inside(root, p); err != nil {
			return nil, err
		}
	}
	for _, name := range Directories {
		if err := inside(root, paths[name]); err != nil {
			return nil, err
		}
	}
	return paths, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// entries are a folder's names, sorted as the queue sorts them: case-folded, then as written.
func entries(dir string) []string {
	list, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(list))
	for _, e := range list {
		names = append(names, e.Name())
	}
	sort.Slice(names, func(i, j int) bool {
		a, b := strings.ToLower(names[i]), strings.ToLower(names[j])
		if a != b {
			return a < b
		}
		return names[i] < names[j]
	})
	return names
}

// readTicket reads one ticket file, refusing an entry that is no Markdown file or no ticket.
func readTicket(path, state string) (Ticket, error) {
	name := filepath.Base(path)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || strings.ToLower(filepath.Ext(name)) != ".md" {
		return Ticket{}, fmt.Errorf("Malformed ticket entry: %s", name)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Ticket{}, fmt.Errorf("Cannot read ticket %s: %v", name, err)
	}
	content := string(data)
	first, _, _ := strings.Cut(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	m := headingPattern.FindStringSubmatch(first)
	if m == nil || !ValidID(m[1]) {
		return Ticket{}, fmt.Errorf("Malformed ticket identity in %s", name)
	}
	return Ticket{ID: m[1], State: state, Path: path, Content: content}, nil
}

// Scan reads every ticket of the queue under root, with each problem it found.
func Scan(root string) (map[string]string, []Ticket, []string, error) {
	paths, err := Paths(root)
	if err != nil {
		return nil, nil, nil, err
	}
	var problems []string
	for _, name := range Directories {
		if !isDir(paths[name]) {
			problems = append(problems, "Missing or invalid queue directory: "+name)
		}
	}
	var tickets []Ticket
	for _, state := range States {
		if !isDir(paths[state]) {
			continue
		}
		for _, name := range entries(paths[state]) {
			t, err := readTicket(filepath.Join(paths[state], name), state)
			if err != nil {
				problems = append(problems, err.Error())
				continue
			}
			tickets = append(tickets, t)
		}
	}
	byID := map[string][]Ticket{}
	var ids []string
	for _, t := range tickets {
		if _, seen := byID[t.ID]; !seen {
			ids = append(ids, t.ID)
		}
		byID[t.ID] = append(byID[t.ID], t)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if matches := byID[id]; len(matches) > 1 {
			var at []string
			for _, t := range matches {
				at = append(at, t.State+"/"+filepath.Base(t.Path))
			}
			problems = append(problems, fmt.Sprintf("Duplicate ticket ID %s: %s", id, strings.Join(at, ", ")))
		}
	}
	return paths, tickets, problems, nil
}

// section is the lines under every `## ` heading that starts with name, case-folded.
func section(content, name string) []string {
	var picked []string
	active := false
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		if m := sectionPattern.FindStringSubmatch(line); m != nil {
			active = strings.HasPrefix(strings.ToLower(strings.TrimSpace(m[1])), strings.ToLower(name))
			continue
		}
		if active {
			picked = append(picked, line)
		}
	}
	return picked
}

// DoneProblems are what keeps a ticket's content from done: an unchecked acceptance item, an
// empty Evidence section.
func DoneProblems(content string) []string {
	var unchecked, problems []string
	for _, line := range section(content, "acceptance") {
		if m := checkboxPattern.FindStringSubmatch(line); m != nil && strings.ToLower(m[1]) != "x" {
			unchecked = append(unchecked, m[2])
		}
	}
	if len(unchecked) > 0 {
		problems = append(problems, "unchecked acceptance items: "+strings.Join(unchecked, "; "))
	}
	evidence := commentPattern.ReplaceAllString(strings.Join(section(content, "evidence"), "\n"), "")
	if strings.TrimSpace(evidence) == "" {
		problems = append(problems, "empty Evidence section")
	}
	return problems
}

// resolved reports whether the note at path holds a Disposition line with text.
func resolved(path string) bool {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		if m := dispositionPattern.FindStringSubmatch(line); m != nil && strings.TrimSpace(m[1]) != "" {
			return true
		}
	}
	return false
}

func emptyCounts() map[string]int {
	counts := map[string]int{}
	for _, s := range States {
		counts[s] = 0
	}
	return counts
}

func emptyTickets() map[string][]string {
	tickets := map[string][]string{}
	for _, s := range States {
		tickets[s] = []string{}
	}
	return tickets
}

// sortedSet is the strings once each, sorted, never nil.
func sortedSet(items []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, s := range items {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// Status is the queue's report for the worktree root, its git state judged against the
// integration target (empty: none named, which keeps it from cleanup).
func Status(ctx context.Context, root, target string) Report {
	paths, tickets, problems, err := Scan(root)
	if err != nil {
		return Report{Counts: emptyCounts(), Tickets: emptyTickets(), Notes: []string{},
			NoteCounts:     map[string]int{"resolved": 0, "unresolved": 0},
			CleanupReasons: []string{err.Error()}, Errors: []string{err.Error()}}
	}
	initialized := true
	for _, name := range Directories {
		initialized = initialized && isDir(paths[name])
	}
	if !initialized && len(problems) == 0 {
		problems = append(problems, "Queue is not initialized")
	}
	byState := emptyTickets()
	counts := emptyCounts()
	for _, t := range tickets {
		counts[t.State]++
	}
	for _, state := range States {
		var in []Ticket
		for _, t := range tickets {
			if t.State == state {
				in = append(in, t)
			}
		}
		sort.SliceStable(in, func(i, j int) bool { return in[i].ID < in[j].ID })
		for _, t := range in {
			byState[state] = append(byState[state], t.ID)
			if state == "done" {
				if p := DoneProblems(t.Content); len(p) > 0 {
					problems = append(problems, fmt.Sprintf("Invalid completed ticket %s: %s", t.ID, strings.Join(p, ", ")))
				}
			}
		}
	}
	notes, unresolved := []string{}, 0
	if isDir(paths["notes"]) {
		for _, name := range entries(paths["notes"]) {
			notes = append(notes, name)
			path := filepath.Join(paths["notes"], name)
			info, _ := os.Lstat(path)
			switch {
			case info != nil && info.Mode()&os.ModeSymlink != 0:
				problems = append(problems, "Symbolic link in notes directory: "+name)
				unresolved++
			case info != nil && info.Mode().IsRegular():
				if !resolved(path) {
					unresolved++
				}
			default:
				problems = append(problems, "Invalid note entry: "+name)
				unresolved++
			}
		}
	}
	reasons := append([]string(nil), problems...)
	if len(byState["todo"]) > 0 {
		reasons = append(reasons, "Tickets remain in todo")
	}
	if len(byState["held"]) > 0 {
		reasons = append(reasons, "Tickets remain in held")
	}
	if unresolved > 0 {
		reasons = append(reasons, fmt.Sprintf("%d unresolved note(s) remain", unresolved))
	}
	complete := initialized && len(reasons) == 0
	reasons = append(reasons, GitReasons(ctx, root, target)...)
	return Report{
		Initialized: initialized, Counts: counts, Tickets: byState, Notes: notes,
		NoteCounts: map[string]int{"resolved": len(notes) - unresolved, "unresolved": unresolved},
		Complete:   complete, CleanupEligible: len(reasons) == 0,
		CleanupReasons: sortedSet(reasons), Errors: sortedSet(problems),
	}
}

// GitReasons are what in the worktree's git keeps it from cleanup: it is no worktree root, it is
// the primary checkout, it is dirty, or its commits are not in the integration target.
func GitReasons(ctx context.Context, root, target string) []string {
	top, err := git.Run(ctx, root, "rev-parse", "--show-toplevel")
	if err != nil {
		return []string{"Worktree is not inside a Git repository"}
	}
	gitRoot := strings.TrimSpace(top)
	if r, err := filepath.EvalSymlinks(gitRoot); err == nil {
		gitRoot = r
	}
	gitRoot = filepath.Clean(gitRoot)
	var reasons []string
	if gitRoot != filepath.Clean(root) {
		reasons = append(reasons, "Selected path is not the Git worktree root")
	}
	if isDir(filepath.Join(gitRoot, ".git")) {
		reasons = append(reasons, "Cannot close the primary checkout")
	}
	if listed, err := git.Run(ctx, root, "worktree", "list", "--porcelain"); err != nil || PrimaryCheckout(listed) == "" {
		reasons = append(reasons, "Could not identify the primary checkout")
	}
	dirty, err := git.Run(ctx, gitRoot, "status", "--porcelain=v1", "--untracked-files=all")
	switch {
	case err != nil:
		reasons = append(reasons, "Could not inspect Git worktree status")
	case LocalWork(dirty):
		reasons = append(reasons, "Git worktree has dirty or untracked files")
	}
	if target == "" {
		return append(reasons, "An integration target is required")
	}
	head, errHead := git.Run(ctx, gitRoot, "rev-parse", "--verify", "HEAD^{commit}")
	tip, errTip := git.Run(ctx, gitRoot, "rev-parse", "--verify", target+"^{commit}")
	if errHead != nil || errTip != nil {
		return append(reasons, "Could not resolve the worktree or integration target commit")
	}
	if !integrated(ctx, gitRoot, strings.TrimSpace(head), strings.TrimSpace(tip)) {
		reasons = append(reasons, "Worker commits are not integrated into the target")
	}
	return reasons
}

// OwnFiles are the files se itself writes into a checkout, which it never counts as a worker's
// local work where they are untracked: the components' lock (se_modules.py LOCK).
var OwnFiles = []string{"se.lock"}

// OwnFolder is the folder se itself writes into a checkout, its private queue, field report and
// caches, which close removes before git's own removal: nothing untracked in it is a worker's
// local work, also in a project whose .gitignore does not name it (SE#2196).
const OwnFolder = ".se/"

// LocalWork is whether `git status --porcelain=v1` output names a change of the worker's: any
// changed path, and any untracked one but OwnFiles and what OwnFolder holds.
func LocalWork(status string) bool {
	for _, line := range strings.Split(status, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) == "" {
			continue
		}
		if path, untracked := strings.CutPrefix(line, "?? "); untracked {
			path = strings.Trim(path, `"`)
			if in(OwnFiles, path) || strings.HasPrefix(path, OwnFolder) {
				continue
			}
		}
		return true
	}
	return false
}

func in(list []string, value string) bool {
	for _, entry := range list {
		if entry == value {
			return true
		}
	}
	return false
}

// integrated is whether the worktree's HEAD is in the target: an ancestor of its tip, or, as a
// squash or a fast-forward landing writes new commits, its tree is that of a commit the target
// gained since the two parted.
func integrated(ctx context.Context, root, head, tip string) bool {
	if _, err := git.Run(ctx, root, "merge-base", "--is-ancestor", head, tip); err == nil {
		return true
	}
	tree, err := git.Run(ctx, root, "rev-parse", "--verify", head+"^{tree}")
	if err != nil {
		return false
	}
	base, err := git.Run(ctx, root, "merge-base", head, tip)
	if err != nil {
		return false
	}
	trees, err := git.Run(ctx, root, "log", "--format=%T", tip, "^"+strings.TrimSpace(base))
	if err != nil {
		return false
	}
	for _, landed := range strings.Fields(trees) {
		if landed == strings.TrimSpace(tree) {
			return true
		}
	}
	return false
}

// PrimaryCheckout is the folder of `git worktree list --porcelain` that holds a .git folder, ""
// for none.
func PrimaryCheckout(listing string) string {
	for _, line := range strings.Split(listing, "\n") {
		path, ok := strings.CutPrefix(strings.TrimRight(line, "\r"), "worktree ")
		if !ok {
			continue
		}
		if r, err := filepath.EvalSymlinks(path); err == nil {
			path = r
		}
		if isDir(filepath.Join(path, ".git")) {
			return path
		}
	}
	return ""
}

// Text is the report as `work_tickets.py status` printed it for a person.
func (r Report) Text() string {
	var b strings.Builder
	yes := func(v bool) string {
		if v {
			return "yes"
		}
		return "no"
	}
	none := func(items []string) string {
		if len(items) == 0 {
			return "(none)"
		}
		return strings.Join(items, ", ")
	}
	fmt.Fprintf(&b, "Initialized: %s\n", yes(r.Initialized))
	var counts []string
	for _, s := range States {
		counts = append(counts, fmt.Sprintf("%s=%d", s, r.Counts[s]))
	}
	fmt.Fprintf(&b, "Counts: %s\n", strings.Join(counts, ", "))
	for _, s := range States {
		fmt.Fprintf(&b, "%s: %s\n", s, none(r.Tickets[s]))
	}
	fmt.Fprintf(&b, "notes: %s\n", none(r.Notes))
	fmt.Fprintf(&b, "notes resolved/unresolved: %d/%d\n", r.NoteCounts["resolved"], r.NoteCounts["unresolved"])
	fmt.Fprintf(&b, "complete: %s\n", yes(r.Complete))
	fmt.Fprintf(&b, "cleanup eligible: %s\n", yes(r.CleanupEligible))
	for _, reason := range r.CleanupReasons {
		fmt.Fprintf(&b, "cleanup reason: %s\n", reason)
	}
	for _, e := range r.Errors {
		fmt.Fprintf(&b, "error: %s\n", e)
	}
	return b.String()
}

// OK reports whether the status command exits 0: the queue is initialized and has no error.
func (r Report) OK() bool { return r.Initialized && len(r.Errors) == 0 }

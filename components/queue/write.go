package queue

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"kern/v4/git"
)

// The queue's writes, ported from scripts/work_tickets.py (components/ports.toml `[ports.queue]`):
// init, create, move (with its evidence and checked items, the one way a ticket's evidence is
// written), review-note, probe and close. Each refusal is an error whose text names its remedy, as
// the Python commands printed it after `error: `.

// Placeholder is the acceptance item a ticket created without --acceptance holds, which done refuses.
const Placeholder = "Add a checkable acceptance criterion."

// The files intake keeps beside the queue's folders that a move reads.
const (
	issueSnapshot   = "issue.json"
	rereadRecord    = "reread-before-hold.json"
	discoveryConfig = "discovery.json"
	discoveryIndex  = "evidence.md"
)

// DiscoveryDirectory is the discovery evidence's default folder under the worktree.
var DiscoveryDirectory = filepath.Join(".se", "work", "probe")

var beatPattern = regexp.MustCompile(`(?m)^<!-- se:beat ([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}Z) -->[ \t]*(?:\r?\n|\z)`)

// Lines is a printed line a write answers beside its result, such as the move's note that the
// work issue changed after intake without changing its body.
type Lines []string

// Init creates the queue's folders under root, refusing a path that is no folder.
func Init(root string) error {
	work := filepath.Join(root, ".se", "work")
	dirs := []string{filepath.Join(root, ".se"), work}
	for _, name := range Directories {
		dirs = append(dirs, filepath.Join(work, name))
	}
	for _, dir := range dirs {
		if err := inside(root, dir); err != nil {
			return err
		}
		info, err := os.Stat(dir)
		switch {
		case err == nil && !info.IsDir():
			return fmt.Errorf("Expected a directory: %s", dir)
		case err == nil:
		default:
			if err := os.Mkdir(dir, 0o755); err != nil {
				return err
			}
		}
	}
	return nil
}

func oneLine(s string) bool { return !strings.ContainsAny(s, "\r\n") }

// Create writes the ticket id with its title and acceptance items into todo; without items it
// holds the placeholder, which done refuses.
func Create(root, id, title string, acceptance []string) error {
	if !ValidID(id) || id == "." || id == ".." {
		return fmt.Errorf("Unsafe ticket ID: %s", pyRepr(id))
	}
	title = strings.TrimSpace(title)
	if title == "" || !oneLine(title) {
		return errors.New("Ticket title must be nonempty and on one line")
	}
	if len(acceptance) == 0 {
		acceptance = []string{Placeholder}
	}
	items := make([]string, 0, len(acceptance))
	for _, item := range acceptance {
		item = strings.TrimSpace(item)
		if item == "" || !oneLine(item) {
			return errors.New("create: each --acceptance must be one nonempty line; pass one --acceptance per acceptance item")
		}
		items = append(items, item)
	}
	paths, tickets, problems, err := Scan(root)
	if err != nil {
		return err
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	for _, t := range tickets {
		if t.ID == id {
			return fmt.Errorf("Ticket ID already exists: %s", id)
		}
	}
	path := filepath.Join(paths["todo"], id+".md")
	if err := inside(root, path); err != nil {
		return err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s: %s\n\n## Design\n\nLink to the approved design owner.\n\n", id, title)
	b.WriteString("## Scope\n\nDescribe the bounded objective and behavior to preserve.\n\n")
	b.WriteString("## Dependencies\n\nList dependencies, or write `None`.\n\n## Acceptance\n\n")
	for _, item := range items {
		fmt.Fprintf(&b, "- [ ] %s\n", item)
	}
	b.WriteString("\n## Evidence\n")
	if err := writeNew(path, []byte(b.String())); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("Refusing to overwrite existing ticket: %s", filepath.Base(path))
		}
		return err
	}
	return nil
}

// writeNew writes data to a file that must not exist yet.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// WithEvidence is content with each acceptance item numbered in checked (1 for the first item of
// the Acceptance sections) checked, and each evidence line added to the end of its Evidence
// section as a list item; a ticket without one gets the section.
func WithEvidence(content string, evidence []string, checked []int) (string, error) {
	lines := strings.Split(strings.TrimSuffix(strings.ReplaceAll(content, "\r\n", "\n"), "\n"), "\n")
	if content == "" {
		lines = nil
	}
	var items []int
	current := ""
	for i, line := range lines {
		if m := sectionPattern.FindStringSubmatch(line); m != nil {
			current = strings.ToLower(strings.TrimSpace(m[1]))
		} else if strings.HasPrefix(current, "acceptance") && checkboxPattern.MatchString(line) {
			items = append(items, i)
		}
	}
	box := regexp.MustCompile(`\[[ xX]\]`)
	for _, n := range checked {
		if n < 1 || n > len(items) {
			return "", fmt.Errorf("--checked %d: the ticket has %d acceptance item(s), numbered from 1", n, len(items))
		}
		at := items[n-1]
		loc := box.FindStringIndex(lines[at])
		lines[at] = lines[at][:loc[0]] + "[x]" + lines[at][loc[1]:]
	}
	for _, line := range evidence {
		if strings.TrimSpace(line) == "" || !oneLine(line) {
			return "", errors.New("--evidence takes one nonempty line; pass one --evidence per line")
		}
	}
	if len(evidence) > 0 {
		start := -1
		for i, line := range lines {
			if m := sectionPattern.FindStringSubmatch(line); m != nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(m[1])), "evidence") {
				start = i
				break
			}
		}
		if start < 0 {
			lines = append(lines, "", "## Evidence")
			start = len(lines) - 1
		}
		end := len(lines)
		for i := start + 1; i < len(lines); i++ {
			if sectionPattern.MatchString(lines[i]) {
				end = i
				break
			}
		}
		for end > start+1 && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		added := []string{""}
		for _, line := range evidence {
			added = append(added, "- "+strings.TrimSpace(line))
		}
		lines = append(lines[:end], append(added, lines[end:]...)...)
	}
	return strings.Join(lines, "\n") + "\n", nil
}

// Move moves the ticket id to the state to, first checking the acceptance items checked names and
// adding each evidence line; the first move out of todo after an intake from files reads the work
// issue again from issueFile. It answers what it says beside the move.
func Move(root, id, to, issueFile string, evidence []string, checked []int) (Lines, error) {
	if !ValidID(id) || id == "." || id == ".." {
		return nil, fmt.Errorf("Unsafe ticket ID: %s", pyRepr(id))
	}
	if !contains(States, to) {
		return nil, fmt.Errorf("Invalid destination state: %s", to)
	}
	paths, tickets, problems, err := Scan(root)
	if err != nil {
		return nil, err
	}
	var matches []Ticket
	for _, t := range tickets {
		if t.ID == id {
			matches = append(matches, t)
		}
	}
	if len(matches) > 1 {
		return nil, fmt.Errorf("Ticket ID is ambiguous: %s", id)
	}
	if len(matches) == 0 {
		if len(problems) > 0 {
			return nil, errors.New(strings.Join(problems, "; "))
		}
		return nil, fmt.Errorf("Ticket not found: %s", id)
	}
	ticket := matches[0]
	allowed := map[string][]string{"todo": {"held", "done"}, "held": {"todo", "done"}, "done": {}}
	if !contains(allowed[ticket.State], to) {
		return nil, fmt.Errorf("Invalid transition: %s -> %s", ticket.State, to)
	}
	if len(problems) > 0 {
		return nil, errors.New(strings.Join(problems, "; "))
	}
	var said Lines
	if ticket.State == "todo" { // todo -> done is one move: the hold's re-read, then done's checks
		if said, err = rereadBeforeHold(root, issueFile); err != nil {
			return nil, err
		}
	}
	content := ticket.Content
	if len(evidence) > 0 || len(checked) > 0 {
		if content, err = WithEvidence(content, evidence, checked); err != nil {
			return said, err
		}
	}
	if to == "done" {
		found := DoneProblems(content)
		rel, _ := filepath.Rel(root, ticket.Path)
		location := filepath.ToSlash(rel)
		lines := strings.Split(content, "\n")
		placeholder := "- [ ] " + Placeholder
		for i, line := range lines {
			if strings.TrimRight(line, "\r") == placeholder {
				found = append(found, fmt.Sprintf("%s:%d still holds the placeholder acceptance item; remedy: create tickets with "+
					"`se queue create --acceptance <text>` (repeatable), or edit line %d into a real, checked criterion", location, i+1, i+1))
				break
			}
		}
		if len(found) > 0 {
			return said, fmt.Errorf("Cannot move %s (%s) to done: %s", id, location, strings.Join(found, "; "))
		}
	}
	target := filepath.Join(paths[to], filepath.Base(ticket.Path))
	if err := inside(root, target); err != nil {
		return said, err
	}
	data := []byte(content)
	if content == ticket.Content {
		if data, err = os.ReadFile(ticket.Path); err != nil {
			return said, fmt.Errorf("Could not move ticket %s: %v", id, err)
		}
	}
	if err := writeNew(target, data); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return said, fmt.Errorf("Refusing to overwrite existing ticket: %s", filepath.Base(target))
		}
		return said, fmt.Errorf("Could not move ticket %s: %v", id, err)
	}
	if err := os.Remove(ticket.Path); err != nil {
		return said, fmt.Errorf("Could not move ticket %s: %v", id, err)
	}
	return said, nil
}

func contains(list []string, s string) bool {
	for _, item := range list {
		if item == s {
			return true
		}
	}
	return false
}

// BodyHash is what a read of the work issue's body records: the hash of its text, line endings,
// surrounding whitespace and the beat line aside, as work_tickets.py body_hash computes it.
func BodyHash(body string) string {
	text := beatPattern.ReplaceAllString(strings.ReplaceAll(body, "\r\n", "\n"), "")
	sum := sha256.Sum256([]byte(strings.TrimSpace(text)))
	return hex.EncodeToString(sum[:])
}

// firstOf is the first of keys that item holds a value for: gh's camelCase name or the REST API's
// and the GitHub tools' snake_case one.
func firstOf(item map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := item[k]; ok && v != nil && v != "" {
			return v
		}
	}
	return ""
}

// text is a JSON value as Python's str() prints it for the values a GitHub answer holds.
func text(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case nil:
		return "None"
	default:
		data, _ := json.Marshal(x)
		return string(data)
	}
}

func number(v any) (int, bool) {
	switch x := v.(type) {
	case float64:
		return int(x), x == float64(int(x))
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(x))
		return n, err == nil
	}
	return 0, false
}

// rereadBeforeHold is, without gh, the first move out of todo after an intake from files: the issue
// in issueFile, as the session's GitHub tools read it now, is compared with intake's updated_at. A
// changed body refuses the move until intake has read it; any other update passes, named. The read
// is done once: the record intake wrote is removed.
func rereadBeforeHold(root, issueFile string) (Lines, error) {
	work := filepath.Join(root, ".se", "work")
	path := filepath.Join(work, rereadRecord)
	if err := inside(root, path); err != nil {
		return nil, err
	}
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return nil, nil
	}
	snapshotPath := filepath.Join(work, issueSnapshot)
	raw, err := os.ReadFile(snapshotPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, errors.New("No work issue recorded; run intake --issue N or refresh --issue N first")
		}
		return nil, fmt.Errorf("Cannot read the work issue snapshot %s: %v", snapshotPath, err)
	}
	var snapshot map[string]any
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil, fmt.Errorf("Cannot read the work issue snapshot %s: %v", snapshotPath, err)
	}
	issue := "#" + text(snapshot["number"])
	if issueFile == "" {
		return nil, fmt.Errorf("Before the first ticket leaves todo, read the work issue again with your GitHub tools "+
			"(issue_read, method get), save the answer to a file and pass it: move --issue-body "+
			"<file>; a body edited after intake read %s is caught there (work-model skill, \"Without gh\")", issue)
	}
	var record map[string]any
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, &record)
	}
	read, ok := record["updatedAt"]
	if err != nil || !ok {
		if err == nil {
			err = errors.New("KeyError: 'updatedAt'")
		}
		return nil, fmt.Errorf("Cannot read %s: %v; run intake again", path, err)
	}
	now, err := issueAnswer(issueFile)
	if err != nil {
		return nil, err
	}
	have, _ := number(now["number"])
	want, _ := number(snapshot["number"])
	if have != want {
		return nil, fmt.Errorf("%s holds issue #%s, not the work issue %s", issueFile, text(now["number"]), issue)
	}
	updated := text(firstOf(now, "updatedAt", "updated_at"))
	var said Lines
	if updated != text(read) {
		body, _ := now["body"].(string)
		was, _ := snapshot["body"].(string)
		if BodyHash(body) != BodyHash(was) {
			return nil, fmt.Errorf("The work issue %s was updated at %s, after intake read it (%s), and its body changed: "+
				"apply the change to the tickets, then run intake again with this answer and its comments "+
				"(intake --issue-body <file> --comments-file <file>) and move the ticket again", issue, updated, text(read))
		}
		said = append(said, fmt.Sprintf("The work issue %s was updated at %s, after intake read it; its body is unchanged: "+
			"read its comments and labels for what changed", issue, updated))
	}
	return said, os.Remove(path)
}

// issueAnswer is the issue a GitHub tool's or the REST API's answer saved to file holds.
func issueAnswer(file string) (map[string]any, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("Cannot read work issue %s: %v", file, err)
	}
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("The work issue %s is no JSON: %v; save the GitHub tool's answer to the file as it came (work-model skill, \"Without gh\")", file, err)
	}
	issue, ok := v.(map[string]any)
	_, hasNumber := issue["number"]
	_, hasTitle := issue["title"]
	if !ok || !hasNumber || !hasTitle {
		return nil, fmt.Errorf("The work issue file %s holds no issue: save the answer of your GitHub tools' issue read (number, title, body, html_url) to it", file)
	}
	return issue, nil
}

// ReviewNote appends the disposition, with its backlog reference where one is given, to the note
// of that name in notes.
func ReviewNote(root, note, disposition string, backlog *string) error {
	if note == "" || note == "." || note == ".." || filepath.Base(note) != note || strings.ContainsAny(note, `/\`) {
		return errors.New("Unsafe note filename")
	}
	if strings.TrimSpace(disposition) == "" || !oneLine(disposition) {
		return errors.New("Disposition must be nonempty and on one line")
	}
	if backlog != nil && (strings.TrimSpace(*backlog) == "" || !oneLine(*backlog)) {
		return errors.New("Backlog reference must be nonempty and on one line")
	}
	paths, err := Paths(root)
	if err != nil {
		return err
	}
	path := filepath.Join(paths["notes"], note)
	if err := inside(root, path); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("Note file not found or not a regular file")
	}
	entry := "Disposition: " + strings.TrimSpace(disposition)
	if backlog != nil {
		entry += " (backlog-ref: " + strings.TrimSpace(*backlog) + ")"
	}
	lead := "\n"
	if info.Size() == 0 {
		lead = ""
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err == nil {
		_, err = f.WriteString(lead + entry + "\n")
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		return fmt.Errorf("Could not append note disposition: %v", err)
	}
	return nil
}

// discoveryDirectory is the discovery folder configured (default DiscoveryDirectory), inside root.
func discoveryDirectory(root, configured string) (string, error) {
	dir := configured
	if dir == "" {
		dir = DiscoveryDirectory
	}
	if filepath.IsAbs(dir) || strings.HasPrefix(dir, "/") {
		return "", errors.New("Discovery output root must be relative to the selected worktree")
	}
	path := filepath.Join(root, filepath.FromSlash(dir))
	return path, inside(root, path)
}

// Probe appends the command and its output path to the discovery evidence index, which intake
// --discovery configures; where none did, the first probe creates the default index. It answers
// the index's path.
func Probe(root, command, output string) (string, error) {
	if strings.TrimSpace(command) == "" || strings.TrimSpace(output) == "" {
		return "", errors.New("Discovery evidence requires a command and output path")
	}
	if strings.ContainsAny(command+output, "\r\n|") {
		return "", errors.New("Discovery evidence command and output cannot contain newlines or pipes")
	}
	config := filepath.Join(root, ".se", "work", discoveryConfig)
	var index string
	if info, err := os.Stat(config); err == nil && info.Mode().IsRegular() {
		var read map[string]any
		data, err := os.ReadFile(config)
		if err == nil {
			err = json.Unmarshal(data, &read)
		}
		if err != nil {
			return "", fmt.Errorf("Cannot read discovery configuration %s: %v", config, err)
		}
		configured, ok := read["root"].(string)
		if !ok {
			return "", fmt.Errorf("Discovery configuration %s has an invalid root", config)
		}
		dir, err := discoveryDirectory(root, configured)
		if err != nil {
			return "", err
		}
		index = filepath.Join(dir, discoveryIndex)
	} else {
		if index, err = initDiscovery(root); err != nil {
			return "", err
		}
	}
	f, err := os.OpenFile(index, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return "", err
	}
	_, err = fmt.Fprintf(f, "| `%s` | `%s` |\n", command, output)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return index, err
}

// initDiscovery creates the default discovery folder, its index and its configuration.
func initDiscovery(root string) (string, error) {
	if err := Init(root); err != nil {
		return "", err
	}
	dir, err := discoveryDirectory(root, "")
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	index := filepath.Join(dir, discoveryIndex)
	if err := inside(root, index); err != nil {
		return "", err
	}
	if _, err := os.Stat(index); errors.Is(err, fs.ErrNotExist) {
		if err := os.WriteFile(index, []byte("# Discovery evidence\n\n| Command | Output |\n|---|---|\n"), 0o644); err != nil {
			return "", err
		}
	}
	rel, _ := filepath.Rel(root, dir)
	config, _ := json.MarshalIndent(map[string]string{"root": filepath.ToSlash(rel)}, "", "  ")
	return index, os.WriteFile(filepath.Join(root, ".se", "work", discoveryConfig), append(config, '\n'), 0o644)
}

// Closed is close's report: the status's, with whether the worktree was removed.
type Closed struct {
	Report
	Removed bool `json:"removed"`
}

// Close judges whether the worktree root may be removed against the integration target and, with
// remove, removes it from its primary checkout, recording the outcome in the report.
func Close(ctx context.Context, root, target string, remove bool) (Closed, error) {
	if remove && target == "" {
		return Closed{}, errors.New("--remove requires --integration-target")
	}
	closed := Closed{Report: Status(ctx, root, target)}
	if closed.CleanupEligible && remove {
		RemoveWorktree(ctx, root, &closed)
	}
	return closed, nil
}

// RemoveWorktree removes the worker's worktree root from its primary checkout, first its private
// queue under .se and every read-only mode; a failure makes the report not eligible, with git's
// reason.
func RemoveWorktree(ctx context.Context, root string, closed *Closed) {
	detail := "Normal Git worktree removal failed"
	listing, err := git.Run(ctx, root, "worktree", "list", "--porcelain")
	primary := PrimaryCheckout(listing)
	if err == nil && primary != "" {
		if err = removeAll(filepath.Join(root, ".se")); err == nil {
			err = writable(root)
		}
		if err == nil {
			if _, err = git.Run(ctx, primary, "worktree", "remove", root); err == nil {
				closed.Removed = true
				return
			}
			var refused *git.Error
			if errors.As(err, &refused) && strings.TrimSpace(refused.Stderr) != "" {
				detail = strings.TrimSpace(refused.Stderr)
			}
		}
	}
	closed.CleanupEligible = false
	closed.CleanupReasons = []string{detail}
}

// removeAll removes path, making each entry writable where the first try is refused; a link is
// removed, never followed.
func removeAll(path string) error {
	if err := os.RemoveAll(path); err == nil {
		return nil
	}
	if err := writable(path); err != nil {
		return err
	}
	return os.RemoveAll(path)
}

// writable gives the owner write access to every entry under root that lacks it, entering no link.
func writable(root string) error {
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if info.Mode().Perm()&0o200 == 0 || runtime.GOOS == "windows" {
			return os.Chmod(path, info.Mode().Perm()|0o200)
		}
		return nil
	})
}

// pyRepr is s as Python's repr prints a string, for the refusals that quote an id.
func pyRepr(s string) string {
	quote := "'"
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		quote = `"`
	}
	r := strings.NewReplacer(`\`, `\\`, "\n", `\n`, "\r", `\r`, "\t", `\t`)
	out := r.Replace(s)
	if quote == "'" {
		out = strings.ReplaceAll(out, "'", `\'`)
	}
	return quote + out + quote
}

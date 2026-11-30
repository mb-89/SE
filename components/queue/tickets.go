package queue

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"kern/v4/git"
	"kern/v4/host"
)

// The ticket commands, ported from scripts/work_tickets.py (components/ports.toml `[ports.queue]`):
// init, create, move, review-note, probe and close write the queue under <worktree>/.se/work, the
// one way its files are written (guard.go refuses a direct write). Each answers what it prints and
// refuses with a *Refusal, whose message the command line prints after `error: `.

// Refusal is a ticket command that refused: the queue is left as it was, and its message says why.
type Refusal struct{ Message string }

func (r *Refusal) Error() string { return r.Message }

func refuse(format string, args ...any) error { return &Refusal{fmt.Sprintf(format, args...)} }

// Placeholder is the acceptance item a ticket created without --acceptance holds, which keeps it
// from done.
const Placeholder = "Add a checkable acceptance criterion."

// The files intake writes beside the queue that move reads, and the discovery evidence's.
const (
	snapshotFile   = "issue.json"
	rereadFile     = "reread-before-hold.json"
	discoveryFile  = "discovery.json"
	discoveryIndex = "evidence.md"
)

// DiscoveryDefault is the discovery evidence's folder where intake names none.
var DiscoveryDefault = filepath.Join(".se", "work", "probe")

var beatPattern = regexp.MustCompile(`(?m)^<!-- se:beat ([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}Z) -->[ \t]*(?:\r?\n|\z)`)

// pyRepr quotes s as Python's repr does, the form the refusals name an id in.
func pyRepr(s string) string {
	quote := "'"
	if strings.Contains(s, "'") && !strings.Contains(s, `"`) {
		quote = `"`
	}
	var b strings.Builder
	b.WriteString(quote)
	for _, r := range s {
		switch {
		case r == '\\':
			b.WriteString(`\\`)
		case string(r) == quote:
			b.WriteString(`\` + quote)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteString(quote)
	return b.String()
}

func oneLine(s string) bool { return !strings.ContainsAny(s, "\r\n") }

// lines splits content as Python's splitlines does for the queue's text: at \n, \r\n and \r.
func lines(content string) []string {
	content = strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "\n")
	content = strings.TrimSuffix(content, "\n")
	if content == "" {
		return []string{}
	}
	return strings.Split(content, "\n")
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func isLink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&os.ModeSymlink != 0
}

// writeNew writes data to path, refusing where the file exists.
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

// Init makes the queue's folders under root, keeping those that stand.
func Init(root string) error {
	work := filepath.Join(root, ".se", "work")
	dirs := []string{filepath.Join(root, ".se"), work}
	for _, name := range Directories {
		dirs = append(dirs, filepath.Join(work, name))
	}
	for _, dir := range dirs {
		if err := inside(root, dir); err != nil {
			return &Refusal{err.Error()}
		}
		if info, err := os.Stat(dir); err == nil {
			if !info.IsDir() {
				return refuse("Expected a directory: %s", dir)
			}
			continue
		}
		if err := os.Mkdir(dir, 0o755); err != nil {
			return err
		}
	}
	return nil
}

// discoveryDir is the discovery evidence's folder under root: configured, relative to it, or the
// default.
func discoveryDir(root, configured string) (string, error) {
	dir := configured
	if dir == "" {
		dir = DiscoveryDefault
	}
	if filepath.IsAbs(dir) || strings.HasPrefix(filepath.ToSlash(dir), "/") {
		return "", refuse("Discovery output root must be relative to the selected worktree")
	}
	path := filepath.Join(root, dir)
	if err := inside(root, path); err != nil {
		return "", &Refusal{err.Error()}
	}
	return path, nil
}

// DiscoveryIndex is the discovery evidence's index intake configured for root, "" where it
// configured none.
func DiscoveryIndex(root string) (string, error) {
	config := filepath.Join(root, ".se", "work", discoveryFile)
	if !isFile(config) {
		return "", nil
	}
	data, err := os.ReadFile(config)
	var read map[string]any
	if err == nil {
		err = json.Unmarshal(data, &read)
	}
	if err != nil {
		return "", refuse("Cannot read discovery configuration %s: %v", config, err)
	}
	value, ok := read["root"]
	if !ok {
		return "", refuse("Cannot read discovery configuration %s: 'root'", config)
	}
	configured, ok := value.(string)
	if !ok {
		return "", refuse("Discovery configuration %s has an invalid root", config)
	}
	dir, err := discoveryDir(root, configured)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, discoveryIndex), nil
}

// InitDiscovery makes the queue and the discovery evidence's folder and index under root,
// configured (relative to root; "" for the default), and records it for probe and the field report.
func InitDiscovery(root, configured string) (string, error) {
	if err := Init(root); err != nil {
		return "", err
	}
	dir, err := discoveryDir(root, configured)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	index := filepath.Join(dir, discoveryIndex)
	if err := inside(root, index); err != nil {
		return "", &Refusal{err.Error()}
	}
	if !exists(index) {
		if err := os.WriteFile(index, []byte("# Discovery evidence\n\n| Command | Output |\n|---|---|\n"), 0o644); err != nil {
			return "", err
		}
	}
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return "", err
	}
	config, _ := json.MarshalIndent(map[string]string{"root": filepath.ToSlash(rel)}, "", "  ")
	if err := os.WriteFile(filepath.Join(root, ".se", "work", discoveryFile), append(config, '\n'), 0o644); err != nil {
		return "", err
	}
	return index, nil
}

// Probe adds command and its output's path to the discovery evidence's index; where intake made
// none (without gh it cannot run), the first probe makes the default one. It answers the index.
func Probe(root, command, output string) (string, error) {
	if strings.TrimSpace(command) == "" || strings.TrimSpace(output) == "" {
		return "", refuse("Discovery evidence requires a command and output path")
	}
	if strings.ContainsAny(command+output, "\r\n|") {
		return "", refuse("Discovery evidence command and output cannot contain newlines or pipes")
	}
	index, err := DiscoveryIndex(root)
	if err == nil && index == "" {
		index, err = InitDiscovery(root, "")
	}
	if err != nil {
		return "", err
	}
	f, err := os.OpenFile(index, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := fmt.Fprintf(f, "| `%s` | `%s` |\n", command, output); err != nil {
		return "", err
	}
	return index, nil
}

// ReviewNote adds the disposition, with its backlog reference where one is given (nil: none), to
// the note name in the queue's notes, which resolves it.
func ReviewNote(root, name, disposition string, backlogRef *string) error {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return refuse("Unsafe note filename")
	}
	if strings.TrimSpace(disposition) == "" || !oneLine(disposition) {
		return refuse("Disposition must be nonempty and on one line")
	}
	if backlogRef != nil && (strings.TrimSpace(*backlogRef) == "" || !oneLine(*backlogRef)) {
		return refuse("Backlog reference must be nonempty and on one line")
	}
	paths, err := Paths(root)
	if err != nil {
		return &Refusal{err.Error()}
	}
	path := filepath.Join(paths["notes"], name)
	if err := inside(root, path); err != nil {
		return &Refusal{err.Error()}
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return refuse("Note file not found or not a regular file")
	}
	entry := "Disposition: " + strings.TrimSpace(disposition)
	if backlogRef != nil {
		entry += " (backlog-ref: " + strings.TrimSpace(*backlogRef) + ")"
	}
	if info.Size() > 0 {
		entry = "\n" + entry
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err == nil {
		_, err = f.WriteString(entry + "\n")
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
	}
	if err != nil {
		return refuse("Could not append note disposition: %v", err)
	}
	return nil
}

// Create writes the ticket id with title into todo, with one acceptance item per entry of
// acceptance (none: the placeholder, which keeps it from done).
func Create(root, id, title string, acceptance []string) error {
	if !ValidID(id) {
		return refuse("Unsafe ticket ID: %s", pyRepr(id))
	}
	title = strings.TrimSpace(title)
	if title == "" || !oneLine(title) {
		return refuse("Ticket title must be nonempty and on one line")
	}
	if len(acceptance) == 0 {
		acceptance = []string{Placeholder}
	}
	var items strings.Builder
	for _, item := range acceptance {
		item = strings.TrimSpace(item)
		if item == "" || !oneLine(item) {
			return refuse("create: each --acceptance must be one nonempty line; pass one --acceptance per acceptance item")
		}
		items.WriteString("- [ ] " + item + "\n")
	}
	paths, tickets, problems, err := Scan(root)
	if err != nil {
		return &Refusal{err.Error()}
	}
	if len(problems) > 0 {
		return &Refusal{strings.Join(problems, "; ")}
	}
	for _, t := range tickets {
		if t.ID == id {
			return refuse("Ticket ID already exists: %s", id)
		}
	}
	path := filepath.Join(paths["todo"], id+".md")
	if err := inside(root, path); err != nil {
		return &Refusal{err.Error()}
	}
	text := "# " + id + ": " + title + "\n\n" +
		"## Design\n\nLink to the approved design owner.\n\n" +
		"## Scope\n\nDescribe the bounded objective and behavior to preserve.\n\n" +
		"## Dependencies\n\nList dependencies, or write `None`.\n\n" +
		"## Acceptance\n\n" + items.String() + "\n## Evidence\n"
	if err := writeNew(path, []byte(text)); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return refuse("Refusing to overwrite existing ticket: %s", filepath.Base(path))
		}
		return err
	}
	return nil
}

// WithEvidence is content with each acceptance item numbered in checked (the first of the
// Acceptance sections is 1) checked, and each line of evidence added to the end of its Evidence
// section as a list item; a ticket without one gets the section.
func WithEvidence(content string, evidence []string, checked []int) (string, error) {
	all := lines(content)
	section, items := "", []int{}
	for n, line := range all {
		if m := sectionPattern.FindStringSubmatch(line); m != nil {
			section = strings.ToLower(strings.TrimSpace(m[1]))
		} else if strings.HasPrefix(section, "acceptance") && checkboxPattern.MatchString(line) {
			items = append(items, n)
		}
	}
	box := regexp.MustCompile(`\[[ xX]\]`)
	for _, item := range checked {
		if item < 1 || item > len(items) {
			return "", refuse("--checked %d: the ticket has %d acceptance item(s), numbered from 1", item, len(items))
		}
		at := items[item-1]
		loc := box.FindStringIndex(all[at])
		all[at] = all[at][:loc[0]] + "[x]" + all[at][loc[1]:]
	}
	for _, line := range evidence {
		if strings.TrimSpace(line) == "" || !oneLine(line) {
			return "", refuse("--evidence takes one nonempty line; pass one --evidence per line")
		}
	}
	if len(evidence) > 0 {
		start := -1
		for n, line := range all {
			if m := sectionPattern.FindStringSubmatch(line); m != nil && strings.HasPrefix(strings.ToLower(strings.TrimSpace(m[1])), "evidence") {
				start = n
				break
			}
		}
		if start < 0 {
			all = append(all, "", "## Evidence")
			start = len(all) - 1
		}
		end := len(all)
		for n := start + 1; n < len(all); n++ {
			if sectionPattern.MatchString(all[n]) {
				end = n
				break
			}
		}
		for end > start+1 && strings.TrimSpace(all[end-1]) == "" {
			end--
		}
		added := []string{""}
		for _, line := range evidence {
			added = append(added, "- "+strings.TrimSpace(line))
		}
		all = append(all[:end], append(added, all[end:]...)...)
	}
	return strings.Join(all, "\n") + "\n", nil
}

// readJSON reads the JSON object in path, its numbers as written.
func readJSON(path string) (map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var read map[string]any
	if err := decoder.Decode(&read); err != nil {
		return nil, err
	}
	return read, nil
}

// text is a JSON value as Python's str prints it, "" for none.
func text(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case string:
		return v
	case json.Number:
		return v.String()
	case bool:
		if v {
			return "True"
		}
		return "False"
	}
	data, _ := json.Marshal(value)
	return string(data)
}

// firstOf is the first of keys that item holds a value for, gh's camelCase name or the REST API's
// snake_case one.
func firstOf(item map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := item[key]; ok && value != nil && value != "" {
			return text(value)
		}
	}
	return ""
}

func number(value any) (int64, bool) {
	n, err := strconv.ParseInt(strings.TrimSpace(text(value)), 10, 64)
	return n, err == nil
}

// sameBody reports whether two issue bodies are one text: line endings, surrounding whitespace and
// the beat line aside, so a beat is no change.
func sameBody(a, b string) bool {
	norm := func(s string) string {
		return strings.TrimSpace(beatPattern.ReplaceAllString(strings.ReplaceAll(s, "\r\n", "\n"), ""))
	}
	return norm(a) == norm(b)
}

// reread is the first move out of todo after an intake from files (without gh): issueFile, the
// work issue as the session's GitHub tools read it now, is compared with intake's updatedAt. A
// changed body refuses the move until intake has read it; any other update passes, said. The read
// is done once: intake's record goes.
func reread(root, issueFile string) (string, error) {
	work := filepath.Join(root, ".se", "work")
	record := filepath.Join(work, rereadFile)
	if err := inside(root, record); err != nil {
		return "", &Refusal{err.Error()}
	}
	if !isFile(record) {
		return "", nil
	}
	snapshotPath := filepath.Join(work, snapshotFile)
	if !isFile(snapshotPath) {
		return "", refuse("No work issue recorded; run intake --issue N or refresh --issue N first")
	}
	snapshot, err := readJSON(snapshotPath)
	if err != nil {
		return "", refuse("Cannot read the work issue snapshot %s: %v", snapshotPath, err)
	}
	issue := "#" + text(snapshot["number"])
	if issueFile == "" {
		return "", &Refusal{"Before the first ticket leaves todo, read the work issue again with your GitHub tools " +
			"(issue_read, method get), save the answer to a file and pass it: move --issue-body " +
			"<file>; a body edited after intake read " + issue + " is caught there (work-model skill, " +
			"\"Without gh\")"}
	}
	recorded, err := readJSON(record)
	read, ok := recorded["updatedAt"]
	if err == nil && !ok {
		err = errors.New("'updatedAt'")
	}
	if err != nil {
		return "", refuse("Cannot read %s: %v; run intake again", record, err)
	}
	data, err := os.ReadFile(issueFile)
	if err != nil {
		return "", refuse("Cannot read work issue %s: %v", issueFile, err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var answer any
	if err := decoder.Decode(&answer); err != nil {
		return "", refuse("The work issue %s is no JSON: %v; save the GitHub tool's answer to the file as it came (work-model skill, \"Without gh\")", issueFile, err)
	}
	now, isObject := answer.(map[string]any)
	_, hasNumber := now["number"]
	_, hasTitle := now["title"]
	if !isObject || !hasNumber || !hasTitle {
		return "", refuse("The work issue file %s holds no issue: save the answer of your GitHub tools' issue read (number, title, body, html_url) to it", issueFile)
	}
	nowNumber, okNow := number(now["number"])
	wasNumber, okWas := number(snapshot["number"])
	if !okNow || !okWas || nowNumber != wasNumber {
		return "", refuse("%s holds issue #%s, not the work issue %s", issueFile, text(now["number"]), issue)
	}
	said := ""
	if updated := firstOf(now, "updatedAt", "updated_at"); updated != text(read) {
		if !sameBody(text(now["body"]), text(snapshot["body"])) {
			return "", refuse("The work issue %s was updated at %s, after intake read it (%s), "+
				"and its body changed: apply the change to the tickets, then run intake again "+
				"with this answer and its comments (intake --issue-body <file> --comments-file "+
				"<file>) and move the ticket again", issue, updated, text(read))
		}
		said = fmt.Sprintf("The work issue %s was updated at %s, after intake read it; its body is unchanged: read its comments and labels for what changed\n", issue, updated)
	}
	if err := os.Remove(record); err != nil {
		return "", err
	}
	return said, nil
}

// transitions are the moves a ticket may make from each state.
var transitions = map[string][]string{"todo": {"held", "done"}, "held": {"todo", "done"}, "done": {}}

// Move moves the ticket id to the state to, first checking the acceptance items checked names and
// adding each line of evidence to it: the one way a ticket's evidence is written. issueFile is the
// work issue's answer the first move out of todo reads after an intake from files (reread). It
// answers what the move printed before its own line.
func Move(root, id, to, issueFile string, evidence []string, checked []int) (string, error) {
	if !ValidID(id) {
		return "", refuse("Unsafe ticket ID: %s", pyRepr(id))
	}
	valid := false
	for _, state := range States {
		valid = valid || state == to
	}
	if !valid {
		return "", refuse("Invalid destination state: %s", to)
	}
	paths, tickets, problems, err := Scan(root)
	if err != nil {
		return "", &Refusal{err.Error()}
	}
	var matches []Ticket
	for _, t := range tickets {
		if t.ID == id {
			matches = append(matches, t)
		}
	}
	switch {
	case len(matches) > 1:
		return "", refuse("Ticket ID is ambiguous: %s", id)
	case len(matches) == 0 && len(problems) > 0:
		return "", &Refusal{strings.Join(problems, "; ")}
	case len(matches) == 0:
		return "", refuse("Ticket not found: %s", id)
	}
	ticket := matches[0]
	allowed := false
	for _, state := range transitions[ticket.State] {
		allowed = allowed || state == to
	}
	if !allowed {
		return "", refuse("Invalid transition: %s -> %s", ticket.State, to)
	}
	if len(problems) > 0 {
		return "", &Refusal{strings.Join(problems, "; ")}
	}
	said := ""
	if ticket.State == "todo" { // todo -> done is one move: the hold's re-read, then done's checks
		if said, err = reread(root, issueFile); err != nil {
			return "", err
		}
	}
	content := ticket.Content
	if len(evidence) > 0 || len(checked) > 0 {
		if content, err = WithEvidence(content, evidence, checked); err != nil {
			return said, err
		}
	}
	if to == "done" {
		problems := DoneProblems(content)
		rel, _ := filepath.Rel(root, ticket.Path)
		location := filepath.ToSlash(rel)
		for n, line := range lines(content) {
			if line == "- [ ] "+Placeholder {
				problems = append(problems, fmt.Sprintf("%s:%d still holds the placeholder acceptance item; "+
					"remedy: create tickets with `work_tickets.py create --acceptance <text>` "+
					"(repeatable), or edit line %d into a real, checked criterion", location, n+1, n+1))
				break
			}
		}
		if len(problems) > 0 {
			return said, refuse("Cannot move %s (%s) to done: %s", id, location, strings.Join(problems, "; "))
		}
	}
	target := filepath.Join(paths[to], filepath.Base(ticket.Path))
	if err := inside(root, target); err != nil {
		return said, &Refusal{err.Error()}
	}
	if err := writeNew(target, []byte(content)); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return said, refuse("Refusing to overwrite existing ticket: %s", filepath.Base(target))
		}
		return said, refuse("Could not move ticket %s: %v", id, err)
	}
	if err := os.Remove(ticket.Path); err != nil {
		return said, refuse("Could not move ticket %s: %v", id, err)
	}
	return said, nil
}

// Closing is the close command's report: the queue's status with whether close removed the
// worktree, its JSON keys sorted as `work_tickets.py close --json` printed them.
type Closing struct {
	CleanupEligible bool                `json:"cleanup_eligible"`
	CleanupReasons  []string            `json:"cleanup_reasons"`
	Complete        bool                `json:"complete"`
	Counts          map[string]int      `json:"counts"`
	Errors          []string            `json:"errors"`
	Initialized     bool                `json:"initialized"`
	NoteCounts      map[string]int      `json:"note_counts"`
	Notes           []string            `json:"notes"`
	Removed         bool                `json:"removed"`
	Tickets         map[string][]string `json:"tickets"`
}

// Text is the report as a person reads it.
func (c Closing) Text() string {
	var b strings.Builder
	b.WriteString("Cleanup eligible: ")
	if c.CleanupEligible {
		b.WriteString("yes\n")
	} else {
		b.WriteString("no\n")
	}
	for _, reason := range c.CleanupReasons {
		b.WriteString("reason: " + reason + "\n")
	}
	if c.Removed {
		b.WriteString("removed: yes\n")
	}
	return b.String()
}

// Close judges the worktree root against the integration target and, with remove, removes it once
// it may be: its private queue first, then its folders made writable, then git's own removal from
// its primary checkout.
func Close(ctx context.Context, root, target string, remove bool) (Closing, error) {
	if remove && target == "" {
		return Closing{}, refuse("--remove requires --integration-target")
	}
	r := Status(ctx, root, target)
	// The queue's folders never decide it: a cloud worker's queue lives in its own container
	// (SE#1864), and a worktree made with plain `git worktree add` has none, or only the field
	// report SE wrote under .se/work (SE#2196). Tickets left in todo or held still keep it.
	r.CleanupReasons = withoutMissingQueue(r.CleanupReasons)
	r.CleanupEligible = len(r.CleanupReasons) == 0
	c := Closing{CleanupEligible: r.CleanupEligible, CleanupReasons: r.CleanupReasons, Complete: r.Complete,
		Counts: r.Counts, Errors: r.Errors, Initialized: r.Initialized, NoteCounts: r.NoteCounts,
		Notes: r.Notes, Tickets: r.Tickets}
	if c.CleanupEligible && remove {
		if why := RemoveWorktree(ctx, root); why != "" {
			c.CleanupEligible, c.CleanupReasons = false, []string{why}
		} else {
			c.Removed = true
		}
	}
	return c, nil
}

// missingQueue opens the reason a worktree without a ticket queue gives (Scan).
const missingQueue = "Missing or invalid queue directory"

// withoutMissingQueue is reasons without those of a missing queue.
func withoutMissingQueue(reasons []string) []string {
	kept := []string{}
	for _, reason := range reasons {
		if !strings.HasPrefix(reason, missingQueue) {
			kept = append(kept, reason)
		}
	}
	return kept
}

// StopCore stops the se core rooted in the worktree root before the worktree goes: its server
// and the MCP door it serves keep its log open there (SE#1869). kern's AskStop answers at once
// where none runs; tests replace it.
var StopCore = func(root string) error {
	_, err := host.AskStop(host.Wall{}, root)
	return err
}

// RemoveWorktree removes the linked worktree root from its primary checkout: the core rooted in
// it stopped (StopCore), its private queue (.se), then every folder and file made writable, then
// `git worktree remove`. It answers why it could not, "" once removed.
func RemoveWorktree(ctx context.Context, root string) string {
	const failed = "Normal Git worktree removal failed"
	listing, err := git.Run(ctx, root, "worktree", "list", "--porcelain")
	primary := PrimaryCheckout(listing)
	if err != nil || primary == "" {
		return failed
	}
	if err := StopCore(root); err != nil {
		return "The se core rooted in the worktree does not stop: " + err.Error()
	}
	if err := RemovePrivateQueue(filepath.Join(root, ".se")); err != nil {
		return failed
	}
	if err := MakeRemovable(root); err != nil {
		return failed
	}
	if _, err := git.Run(ctx, primary, "worktree", "remove", root); err != nil {
		var refused *git.Error
		if errors.As(err, &refused) && strings.TrimSpace(refused.Stderr) != "" {
			return strings.TrimSpace(refused.Stderr)
		}
		return failed
	}
	return ""
}

// MakeRemovable gives the user write access to root and every folder and file in it; a link is
// left alone and never entered, so no mode changes outside the worktree.
func MakeRemovable(root string) error {
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil // WalkDir enters no link
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if mode := info.Mode().Perm(); mode&0o200 == 0 {
			return os.Chmod(path, mode|0o200)
		}
		return nil
	})
	return err
}

// RemovePrivateQueue removes the folder path whole, making each folder writable that refuses a
// removal; a link is removed, never followed, and its target's mode is never changed.
func RemovePrivateQueue(path string) error {
	if err := os.RemoveAll(path); err == nil {
		return nil
	}
	_ = filepath.WalkDir(path, func(p string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Type()&os.ModeSymlink != 0 || !entry.IsDir() {
			return nil
		}
		if info, err := entry.Info(); err == nil {
			_ = os.Chmod(p, info.Mode().Perm()|0o700)
		}
		return nil
	})
	return os.RemoveAll(path)
}

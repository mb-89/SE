// se:template se/go-package 1.0.0

package workqueue

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"kern/v4/cli"
	"kern/v4/host"
	"kern/v4/mcp"
	"se/components/fleet"
	"se/components/snap"
)

// Request is what `se work-queue answer` reads on stdin: what a caller read, which the core does
// not hold, each issue and pull request as GitHub's REST, GraphQL or the session tool's JSON gives
// it with its "repo", <owner>/<repository>. The rest is State's (queue.go), by its JSON name.
type Request struct {
	Now            string               `json:"now"`
	Repositories   []string             `json:"repositories"`
	Home           string               `json:"home"`
	Base           string               `json:"base"`
	Complete       bool                 `json:"complete"`
	Since          string               `json:"since"`
	Issues         []map[string]any     `json:"issues"`
	Pulls          []map[string]any     `json:"pulls"`
	Branches       map[string]time.Time `json:"branches"`
	Unused         []string             `json:"unused"`
	Findings       []fleet.Finding      `json:"findings"`
	RetroDue       bool                 `json:"retro_due"`
	OverhaulDue    bool                 `json:"overhaul_due"`
	RetroReason    string               `json:"retro_reason"`
	OverhaulReason string               `json:"overhaul_reason"`
	// Capacity is how many more workers may start; absent, no limit.
	Capacity *int     `json:"capacity"`
	Reviewed []string `json:"reviewed"`
	// Delivered are the issues, <owner>/<repo>#<n>, a pull request the caller read delivers.
	Delivered []string   `json:"delivered"`
	Worktrees []Worktree `json:"worktrees"`
}

// Answer is Build over the Request read as JSON from in.
func Answer(in io.Reader) (Queue, error) {
	var req Request
	if err := json.NewDecoder(in).Decode(&req); err != nil {
		return Queue{}, fmt.Errorf("the request is no work-queue request: %v", err)
	}
	when := func(name, v string, fallback time.Time) (time.Time, error) {
		if v == "" {
			return fallback, nil
		}
		t, err := time.Parse(time.RFC3339Nano, v)
		if err != nil {
			return time.Time{}, fmt.Errorf("%s %q is no RFC 3339 time: %v", name, v, err)
		}
		return t.UTC(), nil
	}
	now, err := when("now", req.Now, Now().UTC())
	if err != nil {
		return Queue{}, err
	}
	since, err := when("since", req.Since, now)
	if err != nil {
		return Queue{}, err
	}
	if len(req.Repositories) == 0 {
		return Queue{}, fmt.Errorf("the request names no repositories: the work root is the repositories it reads")
	}
	s := State{Repositories: req.Repositories, Home: req.Home, Base: req.Base, Complete: req.Complete, Since: since,
		Branches: req.Branches, Unused: map[string]bool{}, Findings: req.Findings, RetroDue: req.RetroDue,
		OverhaulDue: req.OverhaulDue, RetroReason: req.RetroReason, OverhaulReason: req.OverhaulReason,
		Capacity: -1, Reviewed: map[string]bool{}, Worktrees: req.Worktrees, Now: now}
	if s.Branches == nil {
		s.Branches = map[string]time.Time{}
	}
	if req.Capacity != nil {
		s.Capacity = *req.Capacity
	}
	for _, b := range req.Unused {
		s.Unused[b] = true
	}
	s.Delivered = map[string]bool{}
	for _, d := range req.Delivered {
		s.Delivered[strings.ToLower(d)] = true
	}
	for _, r := range req.Reviewed {
		s.Reviewed[strings.ToLower(r)] = true
	}
	for _, d := range req.Issues {
		repo, _ := d["repo"].(string)
		if i, ok := snap.IssueOf(repo, d); ok {
			s.Issues = append(s.Issues, i)
		}
	}
	for _, d := range req.Pulls {
		repo, _ := d["repo"].(string)
		if p, ok := snap.PullOf(repo, d); ok {
			s.Pulls = append(s.Pulls, p)
		}
	}
	return Build(s), nil
}

// The flags' view of the queue.
type view struct {
	role     string
	head     int
	json     bool
	text     bool
	worktree string
}

// headFlag is --head: alone it keeps the one next item, --head=N the first N.
type headFlag struct{ n *int }

func (h headFlag) String() string {
	if h.n == nil {
		return "0"
	}
	return strconv.Itoa(*h.n)
}
func (h headFlag) IsBoolFlag() bool { return true }
func (h headFlag) Set(v string) error {
	switch v {
	case "true":
		*h.n = 1
	case "false":
		*h.n = 0
	default:
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return fmt.Errorf("--head takes no value, or --head=N for the first N items")
		}
		*h.n = n
	}
	return nil
}

// Page shows the queue as the one page a person reads, where it is set: the se binary sets it
// to fill the work-queue template and build it with obs-html (cmd/se). It answers the path it
// wrote and whether it opened it.
var Page func(q Queue, role string) (string, bool, error)

// Terminal says whether the command's output is a person's terminal; a test replaces it.
var Terminal = func() bool {
	st, err := os.Stdout.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// DefaultRole is the role an ask without --role is for: SE_ROLE where set, else the agent the
// session runs as (SE_DEFAULT_AGENT, or se inside Claude Code, where the session acts as SE),
// else the person at a terminal outside any agent.
func DefaultRole() string {
	if r := Env("SE_ROLE"); known(r) {
		return r
	}
	if r := Env("SE_DEFAULT_AGENT"); known(r) {
		return r
	}
	if Env("CLAUDECODE") != "" {
		return SE
	}
	return Person
}

// Verb is `se work-queue`: the queue the core in the checkout serves, for one role, as text, as
// the JSON the MCP door's tool work_queue answers, or at a person's terminal as one page; with
// --roots the work root; `se work-queue answer` builds the queue from what a caller read, the
// request's JSON on stdin (SE's Python, through scripts/go_door.py).
var Verb = cli.Verb{
	Name: Served,
	Args: "[answer < request.json] [--role ROLE] [--head[=N]] [--json] [--text] [--roots] [--root DIR] [--wait D]",
	Doc:  "what to do next: one role's ordered work queue, --head the one next step; --roots the work root",
	Flags: func(fs *flag.FlagSet) {
		fs.String("role", "", "the role: worker, integrator, reviewer, se or person; default: the caller's")
		fs.Var(headFlag{new(int)}, "head", "the one next item; --head=N the first N")
		fs.Bool("json", false, "the queue as JSON, as the MCP door's tool work_queue answers it")
		fs.Bool("text", false, "the queue as text, also at a terminal")
		fs.Bool("roots", false, "the work root: each repository with its source")
		fs.String("root", "", "the checkout whose core serves the queue; default: the current folder")
		fs.Duration("wait", 20*time.Second, "how long to wait for the core to run, a start included, and for its read of the open lists where the queue is partial")
	},
	Exit: "0 answered, 1 the queue could not be read or built (the reason on stderr), 2 a usage error",
	Run:  run,
}

func run(c *cli.Call) int {
	head := 0
	if f := c.Flags.Lookup("head"); f != nil {
		head, _ = strconv.Atoi(f.Value.String())
	}
	v := view{role: c.String("role"), head: head, json: c.Bool("json"), text: c.Bool("text")}
	if v.role == "" {
		v.role = DefaultRole()
	}
	if !known(v.role) {
		fmt.Fprintf(c.Stderr, "%s %s: --role %s is none of %s\n", c.Name, Served, v.role, strings.Join(Roles, ", "))
		return 2
	}
	if len(c.Args()) > 0 && c.Args()[0] == "answer" {
		q, err := Answer(c.Stdin)
		if err != nil {
			fmt.Fprintf(c.Stderr, "%s %s answer: %v\n", c.Name, Served, err)
			return 1
		}
		data, _ := json.Marshal(q)
		fmt.Fprintf(c.Stdout, "%s\n", data)
		return 0
	}
	if len(c.Args()) > 0 {
		fmt.Fprintf(c.Stderr, "%s %s: the one argument is answer, not %q\n", c.Name, Served, c.Args()[0])
		return 2
	}
	root := c.String("root")
	if root == "" {
		root, _ = os.Getwd()
	}
	if c.Bool("roots") {
		roots, err := Roots(root)
		if err != nil {
			fmt.Fprintf(c.Stderr, "%s %s --roots: %v\n", c.Name, Served, err)
			return 1
		}
		if v.json {
			fmt.Fprintln(c.Stdout, rootsJSON(roots))
		} else {
			fmt.Fprintln(c.Stdout, RootsText(roots))
		}
		return 0
	}
	q, err := FromCore(root, c.Duration("wait"))
	if err != nil {
		fmt.Fprintf(c.Stderr, "%s %s: %v\n", c.Name, Served, err)
		return 1
	}
	if q.Error != "" {
		fmt.Fprintf(c.Stderr, "%s %s: %s\n", c.Name, Served, q.Error)
		return 1
	}
	if v.json {
		out, err := JSON(q, v.role, v.head)
		if err != nil {
			fmt.Fprintf(c.Stderr, "%s %s: %v\n", c.Name, Served, err)
			return 1
		}
		fmt.Fprintln(c.Stdout, out)
		return 0
	}
	if !v.text && v.role == Person && Page != nil && Terminal() {
		path, opened, err := Page(q, v.role)
		if err != nil {
			fmt.Fprintf(c.Stderr, "%s %s: the page: %v\n", c.Name, Served, err)
			return 1
		}
		if opened {
			fmt.Fprintf(c.Stdout, "opened %s\n", path)
		} else {
			fmt.Fprintln(c.Stdout, path)
		}
		return 0
	}
	fmt.Fprintln(c.Stdout, Text(q, v.role, v.head))
	return 0
}

// served is the queue as the MCP door serves it.
var served = mcp.Served{Name: Served, Instance: QueueName, Port: "queue", Wired: Wired}

// JSON is the queue as `--json` prints it: what the MCP door's tool work_queue answers for the
// same role and head, byte for byte (kern's mcp.Render).
func JSON(q Queue, role string, head int) (string, error) {
	var value any
	if err := remarshal(q, &value); err != nil {
		return "", err
	}
	return mcp.Render(served, host.NameValue{Name: Wired, Value: value, Provided: true}, mcp.View{Head: head, Role: role, JSON: true})
}

func remarshal(from, to any) error {
	data, err := json.Marshal(from)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, to)
}

// Of is a role's items of the queue, in order.
func Of(q Queue, role string) []Item {
	var out []Item
	for _, e := range q.Entries {
		if e.Role == role {
			out = append(out, e)
		}
	}
	return out
}

// Text is the queue of one role as text: a partial read named first, then each item with its
// place, link, step and why; --head keeps the first.
func Text(q Queue, role string, head int) string {
	items := Of(q, role)
	total := len(items)
	if head > 0 && len(items) > head {
		items = items[:head]
	}
	var b strings.Builder
	if !q.Complete && !(len(items) == 1 && items[0].Place == Partial) {
		fmt.Fprintf(&b, "partial: %d issues read, since %s\n", q.Issues, q.Since.UTC().Format(time.RFC3339))
	}
	for _, e := range items {
		line := e.Place + ": " + e.Title
		if e.Repo != "" && e.Number > 0 {
			line = fmt.Sprintf("%s: %s#%d %s", e.Place, e.Repo, e.Number, e.Title)
		}
		if e.Link != "" {
			line += " " + e.Link
		}
		b.WriteString(line + "\n")
		if e.Place != Nothing && e.Place != Partial {
			b.WriteString("  step: " + e.Step + "\n")
			if len(e.Guidance) > 0 {
				b.WriteString("  guidance: " + strings.Join(e.Guidance, ", ") + "\n")
			}
			if len(e.Templates) > 0 {
				b.WriteString("  templates: " + strings.Join(e.Templates, ", ") + "\n")
			}
			b.WriteString("  why: " + e.Why + "\n")
		}
	}
	if len(items) < total {
		fmt.Fprintf(&b, "%d of %d shown (--head)\n", len(items), total)
	}
	return strings.TrimRight(b.String(), "\n")
}

// FromCore reads the queue from the core in the checkout at root, starting it where none runs; a
// partial queue says how much the core has read. A test replaces it.
var FromCore = fromCore

// Warn says what `se work-queue` could not do on its way to the queue, such as the read of the
// open lists, on stderr; a test replaces it.
var Warn = func(line string) { fmt.Fprintln(os.Stderr, line) }

func fromCore(root string, wait time.Duration) (Queue, error) {
	bin, err := os.Executable()
	if err != nil {
		return Queue{}, fmt.Errorf("no path to this binary: %w", err)
	}
	if _, err := host.Start(host.Wall{}, root, bin, "--grace", host.Grace.String(), "--idle", host.Idle.String()); err != nil {
		return Queue{}, err
	}
	st, err := host.WaitRunning(host.Wall{}, root, wait)
	switch {
	case err != nil:
		return Queue{}, err
	case st.State != host.StateRunning:
		return Queue{}, fmt.Errorf("the core is %s after %s", st.State, wait)
	}
	q, warning, err := ReadQueue(mcp.Host{Root: root}, wait)
	if warning != "" {
		Warn(Served + ": " + warning)
	}
	return q, err
}

// readPoll is how often ReadQueue reads the queue again while it waits for it to be complete.
const readPoll = 50 * time.Millisecond

// ReadQueue is the queue the core serves; where it is partial, it runs work-root's ReadCommand,
// which asks the open lists of each repository of the work root, and reads the queue again until
// it is complete or wait has passed. A read that fails or is still running then leaves the queue
// as it stands, partial, and the warning says why: on the relay the session answers the read's
// steps after this call, and the next ask finds the queue complete.
func ReadQueue(core mcp.Core, wait time.Duration) (Queue, string, error) {
	read := func(ctx context.Context) (Queue, error) {
		v, err := core.Get(ctx, Wired)
		if err != nil {
			return Queue{}, err
		}
		if v.Error != "" {
			return Queue{}, fmt.Errorf("%s: %s", Wired, v.Error)
		}
		var q Queue
		return q, remarshal(v.Value, &q)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	q, err := read(ctx)
	if err != nil || q.Complete || q.Error != "" {
		return q, "", err
	}
	asked, stop := context.WithTimeout(context.Background(), wait)
	defer stop()
	a, err := core.Call(asked, ReadCommand, nil)
	switch {
	case err != nil:
		return q, fmt.Sprintf("the queue is partial: %s did not answer within %s (%v)", ReadCommand, wait, err), nil
	case a.Error != "":
		return q, fmt.Sprintf("the queue is partial: %s: %s", ReadCommand, a.Error), nil
	}
	for {
		again, err := read(asked)
		if err != nil {
			return q, fmt.Sprintf("the queue is partial: reading it again after %s: %v", ReadCommand, err), nil
		}
		q = again
		if q.Complete || q.Error != "" {
			return q, "", nil
		}
		select {
		case <-asked.Done():
			return q, fmt.Sprintf("the queue is still partial %s after %s read the open lists", wait, ReadCommand), nil
		case <-time.After(readPoll):
		}
	}
}

// stamp is a time as GitHub and the queue write it, which a page shows as its day: obs refuses a
// time of day in a page (its provenance check).
var stamp = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})`)

// dated is text with each time in it written as its day, `29 Nov 2026`.
func dated(text string) string {
	return stamp.ReplaceAllStringFunc(text, func(s string) string {
		t, err := time.Parse(time.RFC3339Nano, s)
		if err != nil {
			return s
		}
		return t.UTC().Format("2 Jan 2006")
	})
}

func pageLine(e Item) string {
	parts := []string{e.Place + ":"}
	if e.Repo != "" && e.Number > 0 {
		parts = append(parts, fmt.Sprintf("%s#%d", e.Repo, e.Number))
	}
	return strings.Join(append(parts, e.Title), " ")
}

// PageFields are the fields of the template work-queue for role's items of q: the head with its
// step, link, guidance, templates and why; every later item one a line, or None; and the read.
func PageFields(q Queue, role string) (head string, queue []string, read string) {
	items := Of(q, role)
	if len(items) == 0 {
		items = []Item{{Place: Nothing, Title: "nothing to do", Step: "nothing to do", Why: "no item"}}
	}
	h := items[0]
	parts := []string{pageLine(h) + ".", "Step: " + h.Step + "."}
	if h.Link != "" {
		parts = append(parts, "Link: <"+h.Link+">.")
	}
	if len(h.Guidance) > 0 {
		parts = append(parts, "Guidance: "+strings.Join(h.Guidance, ", ")+".")
	}
	if len(h.Templates) > 0 {
		parts = append(parts, "Templates: "+strings.Join(h.Templates, ", ")+".")
	}
	parts = append(parts, "Why: "+h.Why+".")
	for _, e := range items[1:] {
		queue = append(queue, dated(pageLine(e)))
	}
	if len(queue) == 0 {
		queue = []string{"None"}
	}
	state := "Complete"
	if !q.Complete {
		state = "Partial"
	}
	where := strings.Join(q.Repositories, ", ")
	if where == "" {
		where = "no repository"
	}
	read = dated(fmt.Sprintf("%s: %d issues and %d pull requests open in %s, since %s.", state, q.Issues, q.Pulls,
		where, q.Since.UTC().Format(time.RFC3339)))
	return dated(strings.Join(parts, " ")), queue, read
}

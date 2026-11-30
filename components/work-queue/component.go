// se:template se/go-package 1.0.0

package workqueue

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"kern/v4/components/github"
	"kern/v4/index"
	"se/components/fleet"
	retrodue "se/components/retro-due"
	"se/components/snap"
)

// The components' names, which the wiring's instances name: work-root reads the work root and
// this machine's local work, work-queue derives the queue.
const (
	RootName  = "work-root"
	QueueName = "work-queue"
	// Served is the one name the queue is served under: `se work-queue` and the MCP door's tool
	// work_queue (kern's docs/mcp.md "Served outputs").
	Served = "work-queue"
	// Wired is the name the wiring binds the queue to.
	Wired = "work-queue/queue"
)

// Read is the work root as work-root writes it: its repositories, the repository of this
// checkout, the worker limit here and why the root could not be found, if it could not.
type Read struct {
	Roots []Root `json:"roots"`
	Home  string `json:"home"`
	Limit int    `json:"limit"`
	Error string `json:"error,omitempty"`
}

var (
	rootOut  = index.Output("roots", Read{Roots: []Root{}, Limit: -1}, "The work root: each repository the host opened, or se.toml [work] repositories where it opened none, with its source; the checkout's repository and the worker limit here.")
	localOut = index.Output("local", []Worktree{}, "This machine's worktrees of the checkout, each with its held and todo tickets and its notes, read from .se/work.")
)

// The host's events after which the local work may have changed and is read again.
var events = map[string]bool{"SessionStart": true, "UserPromptSubmit": true, "Stop": true, "SubagentStop": true}

type rootState struct {
	mu     sync.Mutex
	dir    string
	commit index.Commit
}

var rs rootState

// ReadRoot reads the work root and the worker limit of the checkout at dir.
func ReadRoot(dir string) Read {
	r := Read{Roots: []Root{}, Home: Origin(dir), Limit: -1}
	roots, err := Roots(dir)
	if err != nil {
		r.Error = err.Error()
	} else {
		r.Roots = roots
	}
	if limit, err := Limit(dir); err == nil {
		r.Limit = limit
	} else if r.Error == "" {
		r.Error = err.Error()
	}
	return r
}

func refreshRoot() error {
	rs.mu.Lock()
	dir, commit := rs.dir, rs.commit
	rs.mu.Unlock()
	if commit == nil {
		return nil
	}
	local, err := ReadLocal(dir)
	if err != nil {
		local = []Worktree{}
	}
	return commit(rootOut.Set(ReadRoot(dir)), localOut.Set(local))
}

// ReadCommand is work-root's command that reads the work root again and asks the open lists of
// each of its repositories, which `se work-queue` runs where the queue is partial.
const ReadCommand = "work-root read"

// openPort asks one repository's open issues and open pull requests, every page of each; the
// wiring binds it to the GitHub component's verb open-list, which lands them in open-lists.
var openPort = index.Request[github.OpenRef, github.Open]("open", "Lists a repository's open issues and open pull requests, through the GitHub component's verb open-list.")

// read is the command ReadCommand: the work root read again, committed, and one ask of the open
// lists for each of its repositories, in its order; its answer names what each list holds.
func read(_ struct{}, _ []string) (index.Result, error) {
	rs.mu.Lock()
	dir := rs.dir
	rs.mu.Unlock()
	r := ReadRoot(dir)
	if r.Error != "" {
		return index.Result{}, fmt.Errorf("%s: %s", ReadCommand, r.Error)
	}
	asks := make([]index.Ask, 0, len(r.Roots))
	for _, root := range r.Roots {
		owner, repo, ok := strings.Cut(root.Repo, "/")
		if !ok {
			return index.Result{}, fmt.Errorf("%s: the work root's repository %q is no <owner>/<repository>", ReadCommand, root.Repo)
		}
		asks = append(asks, openPort.Ask(github.OpenRef{Owner: owner, Repo: repo}))
	}
	return index.Result{Writes: []index.Write{rootOut.Set(r)}, Requests: asks, Then: func(answers []any) (index.Result, error) {
		lines := make([]string, 0, len(answers))
		for i, a := range answers {
			o := openPort.Answer(a)
			lines = append(lines, fmt.Sprintf("%s: %d open issues and %d open pull requests, read %s", r.Roots[i].Repo,
				len(o.Issues), len(o.Pulls), o.Read.UTC().Format(time.RFC3339)))
		}
		return index.Result{Text: strings.Join(lines, "\n")}, nil
	}}, nil
}

// RootComponent reads the work root and the local work: an I/O component whose outside things
// are the host's folders, the checkout's se.toml and this machine's worktrees, read at start and
// after the host's events; it writes nothing outside. Its command ReadCommand asks the GitHub component
// for each repository's open lists, from which the queue is complete (Derive).
var RootComponent = index.Declare(RootName, "The work root and this machine's local work, which the work queue reads.",
	index.IO(),
	index.Config("dir", ".", "The checkout whose work root and worktrees it reads; a detached core runs in its root."),
	rootOut, localOut, openPort,
	index.Command(index.CommandDecl{
		Name: ReadCommand, Usage: ReadCommand, Summary: "Read the open lists of the work root's repositories.", Group: "Work",
		Class: index.Batch,
		Help: "Reads the work root again and asks the GitHub component for the open issues and open pull requests of each of its " +
			"repositories, every page of each, so the work queue is complete; it prints how many of each it read. `se work-queue` runs it where the queue is partial.",
	}, read),
	index.Inlet(func(_ string, read index.Reader, commit index.Commit) error {
		dir, _ := read(index.ConfigPrefix + "dir").(string)
		rs.mu.Lock()
		rs.dir, rs.commit = dir, commit
		rs.mu.Unlock()
		return refreshRoot()
	}),
	index.Hears(func(_, event string, _ []byte) error {
		if !events[event] {
			return nil
		}
		return refreshRoot()
	}),
)

// In is what the queue's derivation reads.
type In struct {
	Open       map[string]github.Open     `index:"open-lists"`
	IssueLists map[string]github.List     `index:"issue-lists"`
	PullLists  map[string]github.List     `index:"pull-lists"`
	Issues     map[string]github.Snapshot `index:"issues"`
	Pulls      map[string]github.Snapshot `index:"pulls"`
	Comments   map[string]github.Snapshot `index:"comments"`
	Findings   fleet.Findings             `index:"findings"`
	Branches   map[string]time.Time       `index:"branches"`
	Due        retrodue.Due               `index:"due"`
	Root       Read                       `index:"roots"`
	Local      []Worktree                 `index:"local"`
	Base       string                     `index:"config/base"`
}

// Now is the clock the queue is built at; a test replaces it.
var Now = time.Now

var queueOut = index.Output("queue", Queue{Paused: []int{}, Entries: []Item{}, Lanes: map[string]string{}, Holds: map[string]string{}, LaneRules: LaneRules, Repositories: []string{}},
	"Each role's ordered items, each with its place, step, guidance, templates and why; since, complete and the work root.").Served(Served,
	"Use it to know what to do next: `role` is your role (worker, integrator, reviewer, se or person), `head` 1 for the one next step.")

type queueState struct {
	mu     sync.Mutex
	commit index.Commit
}

var qs queueState

// QueueComponent is the work queue: it builds the queue again whenever a name it reads changes
// and commits it to its one served output. Its only outside thing is the clock it builds at; it
// reaches nothing else.
var QueueComponent = index.Declare(QueueName, "The work queue: what each role does next, from what is open in the work root.",
	index.IO(),
	index.Config("base", "main", "The integration branch: the pull requests to it are the delivered work."),
	queueOut,
	index.Inlet(func(_ string, _ index.Reader, commit index.Commit) error {
		qs.mu.Lock()
		qs.commit = commit
		qs.mu.Unlock()
		return nil
	}),
	index.Reacts(func(_ string, in In) {
		qs.mu.Lock()
		commit := qs.commit
		qs.mu.Unlock()
		if commit != nil {
			_ = commit(queueOut.Set(Derive(in, Now().UTC())))
		}
	}),
)

func init() {
	index.Register(RootComponent)
	index.Register(QueueComponent)
}

// Derive is the queue over the names at now: the open lists of each repository of the work root,
// the other snapshots for what they add, and the rest of the names as they stand.
func Derive(in In, now time.Time) Queue {
	if in.Root.Error != "" {
		return Queue{Since: now, Paused: []int{}, Entries: []Item{}, Lanes: map[string]string{}, Holds: map[string]string{}, LaneRules: LaneRules, Repositories: []string{}, Error: in.Root.Error}
	}
	s := State{Home: in.Root.Home, Branches: in.Branches, Unused: map[string]bool{}, Base: in.Base,
		Findings: in.Findings.Findings, RetroDue: in.Due.Due, OverhaulDue: in.Due.OverhaulDue,
		RetroReason: in.Due.Reason, OverhaulReason: in.Due.OverhaulReason, Reviewed: map[string]bool{},
		Worktrees: in.Local, Now: now, Complete: len(in.Root.Roots) > 0}
	listed := map[string]bool{}
	seen := map[string]bool{}
	for _, r := range in.Root.Roots {
		s.Repositories = append(s.Repositories, r.Repo)
		owner, repo, _ := strings.Cut(r.Repo, "/")
		o, ok := in.Open[github.OpenKey(github.OpenRef{Owner: owner, Repo: repo})]
		if !ok {
			o, ok = wholeLists(in, r.Repo)
		}
		if !ok {
			s.Complete = false
			continue
		}
		listed[strings.ToLower(r.Repo)] = true
		if s.Since.IsZero() || o.Checked.Before(s.Since) {
			s.Since = o.Checked
		}
		for _, d := range o.Issues {
			if i, ok := snap.IssueOf(r.Repo, d); ok && !snap.IsPull(d) {
				seen[key(i.Repo, i.Number)] = true
				s.Issues = append(s.Issues, i)
			}
		}
		for _, d := range o.Pulls {
			if p, ok := snap.PullOf(r.Repo, d); ok {
				seen["pull "+key(p.Repo, p.Number)] = true
				s.Pulls = append(s.Pulls, p)
			}
		}
	}
	// A snapshot adds what the lists lack: a closed issue, or, for a repository not listed whole,
	// what was read of it.
	for _, i := range snap.Issues(in.Issues) {
		if seen[key(i.Repo, i.Number)] || (listed[strings.ToLower(i.Repo)] && i.State == "open") {
			continue
		}
		s.Issues = append(s.Issues, i)
		if s.Since.IsZero() {
			s.Since = now
		}
	}
	for _, p := range snap.Pulls(in.Pulls) {
		if seen["pull "+key(p.Repo, p.Number)] || (listed[strings.ToLower(p.Repo)] && p.State == "open") {
			continue
		}
		s.Pulls = append(s.Pulls, p)
	}
	for _, c := range in.Comments {
		data, _ := json.Marshal(c.Data)
		if strings.Contains(string(data), ReviewMarker) {
			s.Reviewed[key(c.Repo, c.Number)] = true
		}
	}
	if s.Since.IsZero() {
		s.Since = now
	}
	s.Capacity = capacityOf(in.Root.Limit, s.Issues)
	return Build(s)
}

// wholeLists is a repository's open issues and open pull requests from the core's list reads, where
// it holds both whole, as the fleet counts a complete read: an open issue list asking no label and
// an open pull list, the issue list's pull requests left out; checked at the older read.
func wholeLists(in In, repo string) (github.Open, bool) {
	newest := func(lists map[string]github.List) (github.List, bool) {
		var found github.List
		ok := false
		for _, l := range lists {
			if strings.EqualFold(l.Repo, repo) && strings.EqualFold(l.State, "open") && len(l.Labels) == 0 &&
				(!ok || l.Read.After(found.Read)) {
				found, ok = l, true
			}
		}
		return found, ok
	}
	issues, haveIssues := newest(in.IssueLists)
	pulls, havePulls := newest(in.PullLists)
	if !haveIssues || !havePulls {
		return github.Open{}, false
	}
	checked := issues.Read
	if pulls.Read.Before(checked) {
		checked = pulls.Read
	}
	var open []any
	for _, d := range issues.Data {
		if !snap.IsPull(d) {
			open = append(open, d)
		}
	}
	return github.Open{Repo: repo, Read: checked, Checked: checked, Via: issues.Via, Issues: open, Pulls: pulls.Data}, true
}

// capacityOf is how many more workers may start: the limit less the work in progress, below 0
// where nothing limits them.
func capacityOf(limit int, issues []snap.Issue) int {
	if limit < 0 {
		return -1
	}
	running := 0
	for _, i := range issues {
		if i.State == "open" && has(i.Labels, InProgress) {
			running++
		}
	}
	if running >= limit {
		return 0
	}
	return limit - running
}

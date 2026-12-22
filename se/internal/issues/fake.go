package issues

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

// Fake is an in-memory Host for the tests (IS1.1 D3). It logs each write with the time of its clock, can keep new
// issues out of the list for some lists (the host's lag), and can refuse writes for the rate limit.
type Fake struct {
	mu     sync.Mutex
	now    func() time.Time
	issues map[string][]*fakeIssue // repo -> issues by number
	labels map[string][]Label
	nextID int64
	// Log holds one line per write: "<time> <op> <repo>#<n> ...".
	Log []Entry
	// Lag keeps a new issue out of the next Lag lists of its repository.
	Lag int
	// Reads counts the calls that read.
	Reads    int
	refusals []time.Duration
	fs       *forgeState // pull requests, releases and pages (VC3.2)
}

// Entry is one write in the fake's log.
type Entry struct {
	At     time.Time
	Op     string // create, update, labels, comment, link, unlink, label
	Repo   string
	Number int
	What   string
}

func (w Entry) String() string {
	return fmt.Sprintf("%s %s %s#%d %s", w.At.Format("15:04:05"), w.Op, w.Repo, w.Number, w.What)
}

type fakeIssue struct {
	Issue
	hidden   int
	blockers []int64
}

// NewFake gives an empty host whose writes take the time of now.
func NewFake(now func() time.Time) *Fake {
	return &Fake{now: now, issues: map[string][]*fakeIssue{}, labels: map[string][]Label{}, nextID: 1000}
}

// Add puts an issue into the host as it is, with the next number of its repository, and gives it.
func (f *Fake) Add(i Issue) Issue {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.add(i, 0).Issue
}

func (f *Fake) add(i Issue, hidden int) *fakeIssue {
	if i.State == "" {
		i.State = "open"
	}
	f.nextID++
	i.ID = f.nextID
	i.Number = len(f.issues[i.Repo]) + 1
	i.Labels = slices.Clone(i.Labels)
	fi := &fakeIssue{Issue: i, hidden: hidden}
	f.issues[i.Repo] = append(f.issues[i.Repo], fi)
	return fi
}

// AddLabel puts a label into the host.
func (f *Fake) AddLabel(repo string, l Label) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.labels[repo] = append(f.labels[repo], l)
}

// SetLink sets a blocked-by link with no log line, as a person does by hand.
func (f *Fake) SetLink(repo string, number int, blocker int64) {
	_ = f.on(repo, number, func(fi *fakeIssue) error { fi.setBlockers(append(fi.blockers, blocker)); return nil })
}

// Edit changes an issue with no log line, as a person or a worker does.
func (f *Fake) Edit(repo string, number int, change func(*Issue)) {
	_ = f.on(repo, number, func(fi *fakeIssue) error { change(&fi.Issue); return nil })
}

// Refuse makes the next writes fail with RateLimited, one wait per write.
func (f *Fake) Refuse(waits ...time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refusals = append(f.refusals, waits...)
}

// Now gives the issue as it is now, with no read counted: for a test's own checks.
func (f *Fake) Now(repo string, number int) Issue {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.get(repo, number)
}

func (f *Fake) get(repo string, number int) Issue {
	fi := f.issues[repo][number-1]
	i := fi.Issue
	i.Labels = slices.Clone(i.Labels)
	for _, id := range fi.blockers {
		if b := f.byID(id); b != nil && b.State == "open" {
			i.OpenBlockers++
		}
	}
	return i
}

// All gives all issues of the repository by number.
func (f *Fake) All(repo string) []Issue {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []Issue
	for _, fi := range f.issues[repo] {
		out = append(out, f.get(repo, fi.Number))
	}
	return out
}

// BlockerIDs gives the ids of the blockers of the issue, sorted.
func (f *Fake) BlockerIDs(repo string, number int) []int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := slices.Clone(f.issues[repo][number-1].blockers)
	slices.Sort(out)
	return out
}

// Writes gives the log as lines.
func (f *Fake) Writes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, w := range f.Log {
		out = append(out, w.String())
	}
	return out
}

// write logs one write, or refuses it.
func (f *Fake) write(op, repo string, number int, what string) error {
	if len(f.refusals) > 0 {
		w := f.refusals[0]
		f.refusals = f.refusals[1:]
		return &RateLimited{Wait: w}
	}
	f.Log = append(f.Log, Entry{At: f.now(), Op: op, Repo: repo, Number: number, What: what})
	return nil
}

// on locks the fake and calls do with the issue; a missing issue is ErrNotFound.
func (f *Fake) on(repo string, number int, do func(*fakeIssue) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if number < 1 || number > len(f.issues[repo]) {
		return fmt.Errorf("%s#%d: %w", repo, number, ErrNotFound)
	}
	return do(f.issues[repo][number-1])
}

// change logs one write to the issue and then makes it, or refuses it and changes nothing.
func (f *Fake) change(op, repo string, number int, what string, do func(*fakeIssue)) error {
	return f.on(repo, number, func(fi *fakeIssue) error {
		if err := f.write(op, repo, number, what); err != nil {
			return err
		}
		do(fi)
		return nil
	})
}

func (fi *fakeIssue) setBlockers(ids []int64) {
	fi.blockers = ids
	fi.BlockedBy = len(ids)
}

func (f *Fake) byID(id int64) *fakeIssue {
	for _, is := range f.issues {
		for _, fi := range is {
			if fi.ID == id {
				return fi
			}
		}
	}
	return nil
}

func (f *Fake) List(repo string, labels []string) ([]Issue, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Reads++
	var out []Issue
	for _, fi := range f.issues[repo] {
		if fi.hidden > 0 {
			fi.hidden--
			continue
		}
		all := true
		for _, l := range labels {
			all = all && fi.Has(l)
		}
		if all {
			out = append(out, f.get(repo, fi.Number))
		}
	}
	return out, nil
}

func (f *Fake) Get(repo string, number int) (Issue, error) {
	var out Issue
	err := f.on(repo, number, func(fi *fakeIssue) error {
		f.Reads++
		out = f.get(repo, number)
		return nil
	})
	return out, err
}

func (f *Fake) Create(repo string, in NewIssue) (Issue, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.write("create", repo, len(f.issues[repo])+1, in.Title); err != nil {
		return Issue{}, err
	}
	fi := f.add(Issue{Repo: repo, Title: in.Title, Body: in.Body, Labels: in.Labels}, f.Lag)
	return f.get(repo, fi.Number), nil
}

func (f *Fake) Update(repo string, number int, c Change) (Issue, error) {
	var what []string
	for _, x := range [][2]string{{c.Title, "title"}, {c.Body, "body"}, {c.State, c.State + ":" + c.StateReason}} {
		if x[0] != "" {
			what = append(what, x[1])
		}
	}
	var out Issue
	err := f.change("update", repo, number, strings.Join(what, ","), func(fi *fakeIssue) {
		fi.Title = cmp.Or(c.Title, fi.Title)
		fi.Body = cmp.Or(c.Body, fi.Body)
		if c.State != "" {
			fi.State, fi.StateReason = c.State, c.StateReason
		}
		out = f.get(repo, number)
	})
	return out, err
}

func (f *Fake) AddLabels(repo string, number int, labels []string) error {
	return f.change("labels", repo, number, strings.Join(labels, ","), func(fi *fakeIssue) {
		for _, l := range labels {
			if !fi.Has(l) {
				fi.Labels = append(fi.Labels, l)
			}
		}
	})
}

// RemoveLabel removes the label; a label the issue does not have is ErrNotFound, as GitHub answers 404.
func (f *Fake) RemoveLabel(repo string, number int, label string) error {
	return f.on(repo, number, func(fi *fakeIssue) error {
		at := slices.Index(fi.Labels, label)
		if at < 0 {
			return fmt.Errorf("%s#%d has no label %s: %w", repo, number, label, ErrNotFound)
		}
		if err := f.write("unlabel", repo, number, label); err != nil {
			return err
		}
		fi.Labels = slices.Delete(fi.Labels, at, at+1)
		return nil
	})
}

func (f *Fake) Comment(repo string, number int, body string) error {
	return f.change("comment", repo, number, "", func(fi *fakeIssue) { fi.Comments++ })
}

func (f *Fake) Blockers(repo string, number int) ([]Issue, error) {
	var out []Issue
	err := f.on(repo, number, func(fi *fakeIssue) error {
		f.Reads++
		for _, id := range fi.blockers {
			if b := f.byID(id); b != nil {
				out = append(out, f.get(b.Repo, b.Number))
			}
		}
		return nil
	})
	return out, err
}

func (f *Fake) Link(repo string, number int, blocker int64) error {
	return f.on(repo, number, func(fi *fakeIssue) error {
		b := f.byID(blocker)
		if b == nil {
			return fmt.Errorf("no issue has the id %d", blocker)
		}
		if err := f.write("link", repo, number, b.Ref()); err != nil {
			return err
		}
		fi.setBlockers(append(fi.blockers, blocker))
		return nil
	})
}

func (f *Fake) Unlink(repo string, number int, blocker int64) error {
	return f.on(repo, number, func(fi *fakeIssue) error {
		what := fmt.Sprint(blocker)
		if b := f.byID(blocker); b != nil {
			what = b.Ref()
		}
		if err := f.write("unlink", repo, number, what); err != nil {
			return err
		}
		fi.setBlockers(slices.DeleteFunc(fi.blockers, func(id int64) bool { return id == blocker }))
		return nil
	})
}

func (f *Fake) Labels(repo string) ([]Label, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Reads++
	out := slices.Clone(f.labels[repo])
	sort.Slice(out, func(a, b int) bool { return out[a].Name < out[b].Name })
	return out, nil
}

func (f *Fake) NewLabel(repo string, l Label) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.write("label", repo, 0, l.Name); err != nil {
		return err
	}
	f.labels[repo] = append(f.labels[repo], l)
	return nil
}

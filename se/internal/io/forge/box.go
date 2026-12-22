package forge

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"

	"se/internal/issues"
)

// Box stands before the door for a program that writes and reads issues (VC3.5). Its outbox holds the writes of an issue
// for up to a minute and sends them as one, at a steady pace. Its inbox shares each read among the callers of a moment.
// Nothing is lost: what GitHub refuses for its rate limit stays held.
//
// No program opens a Box: SE asks GitHub nothing (asksGitHub in se/cmd/se), and se-flow has its own door.
type Box struct {
	Door  *Real
	Sleep func(time.Duration)
	// After calls f once the time passed, as time.AfterFunc does.
	After func(time.Duration, func())

	sending sync.Mutex // one sender at a time
	last    time.Time  // the time of the last write

	mu     sync.Mutex
	held   []*entry         // in the order of the first write of each issue
	out    *entry           // a copy of the one that is on its way: the callers see it still
	reads  map[string]*read // by address
	failed []error          // of the writes that the timer sent: the next Flush gives them
}

// The times of a Box.
const (
	Hold    = time.Minute      // how long a write waits for others of its issue
	Fresh   = 10 * time.Second // how long a read serves every caller; after it the read goes with the last ETag
	Pace    = time.Second      // between two writes: GitHub refuses a burst
	MaxWait = 15 * time.Minute // the longest wait of a Flush that GitHub asks for
)

var _ issues.Host = (*Box)(nil)

// entry is what the outbox holds of one issue.
type entry struct {
	repo      string
	number    int
	at        time.Time // of its first write
	change    issues.Change
	over      string // the body that the new one replaces
	add, drop []string
	comments  []string
}

// on gives the issue i with what the entry holds.
func (e *entry) on(i issues.Issue) issues.Issue {
	for _, f := range []struct {
		to   *string
		from string
	}{{&i.Title, e.change.Title}, {&i.Body, e.change.Body}, {&i.State, e.change.State}} {
		if f.from != "" {
			*f.to = f.from
		}
	}
	if e.change.State != "" {
		i.StateReason = e.change.StateReason
	}
	i.Labels = labelled(i.Labels, e.add, e.drop)
	i.Comments += len(e.comments)
	return i
}

// labelled gives the labels with those of add, and without those of drop.
func labelled(have, add, drop []string) []string {
	out := slices.DeleteFunc(slices.Clone(have), func(l string) bool { return slices.Contains(drop, l) })
	for _, l := range add {
		if !slices.Contains(out, l) {
			out = append(out, l)
		}
	}
	return out
}

// merge gives the one write that brings the issue, as GitHub has it now, to what the entry holds: the fields that differ.
// A body that somebody else changed meanwhile is not written over: changed says so.
func merge(now issues.Issue, e *entry) (fields map[string]any, changed bool) {
	fields = map[string]any{}
	want := e.on(now)
	if e.change.Body != "" && now.Body != e.over && now.Body != want.Body {
		want.Body, changed = now.Body, true
	}
	for k, v := range map[string][2]string{"title": {now.Title, want.Title}, "body": {now.Body, want.Body}, "state": {now.State, want.State}} {
		if v[0] != v[1] {
			fields[k] = v[1]
		}
	}
	if _, ok := fields["state"]; ok && want.StateReason != "" {
		fields["state_reason"] = want.StateReason
	}
	if !slices.Equal(now.Labels, want.Labels) {
		fields["labels"] = want.Labels
	}
	return fields, changed
}

// hold puts a write of the issue into the outbox.
func (b *Box) hold(repo string, number int, write func(*entry)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	i := slices.IndexFunc(b.held, func(e *entry) bool { return e.repo == repo && e.number == number })
	if i < 0 {
		i = len(b.held)
		b.held = append(b.held, &entry{repo: repo, number: number, at: b.Door.Now()})
		b.After(Hold, b.due)
	}
	write(b.held[i])
}

// due sends what is as old as Hold.
func (b *Box) due() {
	if err := b.send(b.Door.Now().Add(-Hold)); err != nil {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.failed = append(b.failed, err)
		if len(b.held) > 0 {
			b.After(Hold, b.due)
		}
	}
}

// Flush sends every held write now. The error names each write that GitHub refused. What waits for the rate limit longer
// than MaxWait stays held for the next Flush, with *issues.RateLimited.
func (b *Box) Flush() error {
	err := b.send(b.Door.Now())
	b.mu.Lock()
	defer b.mu.Unlock()
	err = errors.Join(append(b.failed, err)...)
	b.failed = nil
	return err
}

// send sends the entries whose first write is not after until, one by one.
func (b *Box) send(until time.Time) error {
	b.sending.Lock()
	defer b.sending.Unlock()
	var errs []error
	for {
		b.mu.Lock()
		if len(b.held) == 0 || b.held[0].at.After(until) {
			b.mu.Unlock()
			return errors.Join(errs...)
		}
		e := b.held[0]
		b.held = b.held[1:]
		onWay := *e
		b.out = &onWay
		b.mu.Unlock()
		err := b.entry(e)
		var wait *issues.RateLimited
		if errors.As(err, &wait) { // nothing is lost: what is left goes back to its place, under what came since
			b.back(e)
			return errors.Join(append(errs, err)...)
		}
		b.mu.Lock()
		b.out = nil
		b.mu.Unlock()
		if err != nil {
			errs = append(errs, fmt.Errorf("%s#%d: %w", e.repo, e.number, err))
		}
	}
}

// back holds the entry e again, before the others. A write of its issue that came meanwhile is newer.
func (b *Box) back(e *entry) {
	b.mu.Lock()
	defer b.mu.Unlock()
	i := slices.IndexFunc(b.held, func(n *entry) bool { return n.repo == e.repo && n.number == e.number })
	if i >= 0 {
		n := b.held[i]
		b.held = slices.Delete(b.held, i, i+1)
		if e.change.Body != "" {
			n.over = e.over
		}
		n.change = overlay(e.change, n.change)
		e.change, e.over = n.change, n.over
		e.label(n.add, n.drop)
		e.comments = append(e.comments, n.comments...)
	}
	b.held, b.out = append([]*entry{e}, b.held...), nil
}

// overlay gives the change old with the fields that new sets.
func overlay(old, new issues.Change) issues.Change {
	if new.Title != "" {
		old.Title = new.Title
	}
	if new.Body != "" {
		old.Body = new.Body
	}
	if new.State != "" {
		old.State, old.StateReason = new.State, new.StateReason
	}
	return old
}

// label holds the labels to add and to take off; the newest wins.
func (e *entry) label(add, drop []string) {
	e.add, e.drop = labelled(e.add, add, drop), labelled(e.drop, drop, add)
}

// entry sends one entry: a conditional read of the issue, one PATCH with all that differs, and each comment. It takes
// out of e what GitHub has.
func (b *Box) entry(e *entry) error {
	var changed error
	if e.change != (issues.Change{}) || len(e.add)+len(e.drop) > 0 {
		b.forget(e.repo, e.number) // the view of the callers may be older than what others wrote
		now, err := b.fetch(e.repo, e.number)
		if err != nil {
			return err
		}
		fields, lost := merge(now, e)
		if lost {
			changed = issues.ErrChanged
		}
		if len(fields) > 0 {
			sent, _ := fields["body"].(string)
			if err := b.write(func() error { return b.Door.patch(e.repo, e.number, fields, sent) }); err != nil {
				return err
			}
		}
		e.change, e.add, e.drop = issues.Change{}, nil, nil
	}
	for len(e.comments) > 0 {
		if err := b.write(func() error { return b.Door.Comment(e.repo, e.number, e.comments[0]) }); err != nil {
			return err
		}
		e.comments = e.comments[1:]
	}
	b.forget(e.repo, e.number)
	return changed
}

// write makes one write, Pace after the last one. When GitHub asks to wait, it waits and makes the same write again.
func (b *Box) write(do func() error) error {
	for {
		if d := Pace - b.Door.Now().Sub(b.last); d > 0 {
			b.Sleep(d)
		}
		err := do()
		b.last = b.Door.Now()
		var wait *issues.RateLimited
		if !errors.As(err, &wait) || wait.Wait > MaxWait {
			return err
		}
		b.Sleep(wait.Wait)
	}
}

// now makes a write that cannot be held, after the held ones: a caller needs its answer, or it names no issue.
func (b *Box) now(repo string, do func() error) error {
	if err := b.Flush(); err != nil {
		return err
	}
	b.sending.Lock()
	defer b.sending.Unlock()
	defer b.forget(repo, 0)
	return b.write(do)
}

// read is an answer that the inbox keeps; done closes when it is there.
type read struct {
	at    time.Time
	done  chan struct{}
	value any
	err   error
}

// get gives the answer of ask, shared by every caller within Fresh of it. The callers of one moment wait for one call.
func (b *Box) get(key string, ask func() (any, error)) (any, error) {
	b.mu.Lock()
	r := b.reads[key]
	if r == nil || b.Door.Now().Sub(r.at) >= Fresh {
		r = &read{at: b.Door.Now(), done: make(chan struct{})}
		if b.reads == nil {
			b.reads = map[string]*read{}
		}
		b.reads[key] = r
		b.mu.Unlock()
		r.value, r.err = ask()
		if r.err != nil { // the next caller asks again
			b.mu.Lock()
			if b.reads[key] == r {
				delete(b.reads, key)
			}
			b.mu.Unlock()
		}
		close(r.done)
		return r.value, r.err
	}
	b.mu.Unlock()
	<-r.done
	return r.value, r.err
}

// issueKey is the key of the read of an issue.
func issueKey(repo string, number int) string { return fmt.Sprintf("issue %s#%d", repo, number) }

// forget drops the reads that a write of the issue, or of the repository (0), changed.
func (b *Box) forget(repo string, number int) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, k := range []string{issueKey(repo, number), "labels " + repo, "blockers " + issueKey(repo, number)} {
		delete(b.reads, k)
	}
}

// fetch reads the issue as GitHub has it.
func (b *Box) fetch(repo string, number int) (issues.Issue, error) {
	v, err := b.get(issueKey(repo, number), func() (any, error) { return b.Door.issue(repo, number) })
	if err != nil {
		return issues.Issue{}, err
	}
	return v.(issues.Issue), nil
}

// Issue gives the issue with the writes that are held for it.
func (b *Box) Issue(repo string, number int) (issues.Issue, error) {
	i, err := b.fetch(repo, number)
	if err != nil {
		return i, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, e := range append([]*entry{b.out}, b.held...) {
		if e != nil && e.repo == repo && e.number == number {
			i = e.on(i)
		}
	}
	return i, nil
}

// Update holds the change and gives the issue with it.
func (b *Box) Update(repo string, number int, c issues.Change) (issues.Issue, error) {
	had, err := b.Issue(repo, number)
	if err != nil {
		return had, err
	}
	b.hold(repo, number, func(e *entry) {
		if c.Body != "" && e.change.Body == "" {
			e.over = had.Body
		}
		e.change = overlay(e.change, c)
	})
	return b.Issue(repo, number)
}

func (b *Box) AddLabels(repo string, number int, labels []string) error {
	b.hold(repo, number, func(e *entry) { e.label(labels, nil) })
	return nil
}

// RemoveLabels takes labels off the issue. A label that was held to be added is then not sent at all.
func (b *Box) RemoveLabels(repo string, number int, labels []string) error {
	b.hold(repo, number, func(e *entry) { e.label(nil, labels) })
	return nil
}

func (b *Box) Comment(repo string, number int, body string) error {
	b.hold(repo, number, func(e *entry) { e.comments = append(e.comments, body) })
	return nil
}

func (b *Box) Create(repo string, in issues.NewIssue) (out issues.Issue, err error) {
	err = b.now(repo, func() (err error) { out, err = b.Door.Create(repo, in); return err })
	return out, err
}

func (b *Box) Link(repo string, number int, blocker int64) error {
	defer b.forget(repo, number)
	return b.now(repo, func() error { return b.Door.Link(repo, number, blocker) })
}

func (b *Box) Unlink(repo string, number int, blocker int64) error {
	defer b.forget(repo, number)
	return b.now(repo, func() error { return b.Door.Unlink(repo, number, blocker) })
}

func (b *Box) NewLabel(repo string, l issues.Label) error {
	return b.now(repo, func() error { return b.Door.NewLabel(repo, l) })
}

func (b *Box) Blockers(repo string, number int) ([]issues.Issue, error) {
	v, err := b.get("blockers "+issueKey(repo, number), func() (any, error) { return b.Door.Blockers(repo, number) })
	out, _ := v.([]issues.Issue)
	return slices.Clone(out), err
}

func (b *Box) Labels(repo string) ([]issues.Label, error) {
	v, err := b.get("labels "+repo, func() (any, error) { return b.Door.Labels(repo) })
	out, _ := v.([]issues.Label)
	return slices.Clone(out), err
}

// issue reads one issue, with the ETag of its last answer.
func (d *Real) issue(repo string, number int) (issues.Issue, error) {
	pages, err := d.list(d.repoURL(repo, fmt.Sprintf("/issues/%d", number)))
	if err != nil {
		return issues.Issue{}, notFound(fmt.Sprintf("issue %d", number), err)
	}
	var g ghIssue
	if err := json.Unmarshal(pages[0], &g); err != nil {
		return issues.Issue{}, fmt.Errorf("GitHub's answer is no issue: %w", err)
	}
	return g.issue(repo), nil
}

// patch writes the fields of an issue; sent is the body among them.
func (d *Real) patch(repo string, number int, fields map[string]any, sent string) error {
	b, _, _, err := d.do(http.MethodPatch, d.repoURL(repo, fmt.Sprintf("/issues/%d", number)), fields, "")
	if err != nil {
		return err
	}
	_, err = written(repo, b, sent)
	return err
}

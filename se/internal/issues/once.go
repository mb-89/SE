package issues

import (
	"fmt"
	"slices"
	"sync"
)

// Changed is the refusal of a write to an issue whose body changed since it was read through the same Once (VC3.1
// D6). Nothing was written.
type Changed struct{ Ref string }

func (c *Changed) Error() string { return c.Ref + " changed since it was read" }

// TooLong is the refusal of a body above Limit characters (DEC-U43). Nothing was sent.
type TooLong struct{ Chars int }

func (e *TooLong) Error() string {
	return fmt.Sprintf("the body has %d characters; an issue body holds at most %d", e.Chars, Limit)
}

// Once reads an issue and writes its body once (VC3.1 D6). The host has no conditional write (SP4), so a write reads
// the issue again first and is refused when its body is not the body of the last read through this Once. The
// window that stays open is one round trip. Once keeps only the hash of each body it read; with none kept, the read
// just before the write is the first, and the write goes on.
type Once struct {
	Host Host

	mu   sync.Mutex
	seen map[string]string // owner/name#n -> the hash of the body last read or written
}

// Read gives the issue and keeps the hash of its body.
func (o *Once) Read(repo string, number int) (Issue, error) {
	i, err := o.Host.Get(repo, number)
	if err != nil {
		return Issue{}, err
	}
	o.keep(i)
	return i, nil
}

// Write replaces the body of the issue, once; see Once. A body above Limit characters is refused before any call.
// Only the body is compared: a label or a comment of another writer does not block the write. hash is the hash of
// the body the caller read (MSG1.6 D4); it holds across a restart, which empties Once. With hash "", the hash of
// the last read through this Once counts, if there is one.
func (o *Once) Write(repo string, number int, body, hash string) (Issue, error) {
	if n := chars(body); n > Limit {
		return Issue{}, &TooLong{Chars: n}
	}
	now, err := o.Host.Get(repo, number)
	if err != nil {
		return Issue{}, err
	}
	if hash == "" {
		o.mu.Lock()
		hash = o.seen[now.Ref()]
		o.mu.Unlock()
	}
	if hash != "" && hash != Hash(now.Body) {
		return Issue{}, &Changed{Ref: now.Ref()}
	}
	i, err := o.Host.Update(repo, number, Change{Body: body})
	if err != nil {
		return Issue{}, err
	}
	o.keep(i)
	return i, nil
}

// Label removes the labels remove the issue has and adds the labels add it lacks (MSG1.6 D3, D5). It gives the
// issue after the change. A body change does not block it.
func (o *Once) Label(repo string, number int, add, remove []string) (Issue, error) {
	i, err := o.Host.Get(repo, number)
	if err != nil {
		return Issue{}, err
	}
	var kept []string
	for _, l := range i.Labels {
		if !slices.Contains(remove, l) {
			kept = append(kept, l)
			continue
		}
		if err := o.Host.RemoveLabel(repo, number, l); err != nil {
			return Issue{}, err
		}
	}
	var added []string
	for _, l := range add {
		if !slices.Contains(kept, l) && !slices.Contains(added, l) {
			added = append(added, l)
		}
	}
	if len(added) > 0 {
		if err := o.Host.AddLabels(repo, number, added); err != nil {
			return Issue{}, err
		}
	}
	i.Labels = append(kept, added...)
	return i, nil
}

// Comment adds a comment to the issue and gives the issue after it (MSG1.6 D6). A comment above Limit characters
// is refused before any call. A body change does not block it.
func (o *Once) Comment(repo string, number int, body string) (Issue, error) {
	if n := chars(body); n > Limit {
		return Issue{}, &TooLong{Chars: n}
	}
	i, err := o.Host.Get(repo, number)
	if err != nil {
		return Issue{}, err
	}
	if err := o.Host.Comment(repo, number, body); err != nil {
		return Issue{}, err
	}
	i.Comments++
	return i, nil
}

func (o *Once) keep(i Issue) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.seen == nil {
		o.seen = map[string]string{}
	}
	o.seen[i.Ref()] = Hash(i.Body)
}

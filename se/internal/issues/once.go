package issues

import (
	"fmt"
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
// Only the body is compared: a label or a comment of another writer does not block the write.
func (o *Once) Write(repo string, number int, body string) (Issue, error) {
	if n := chars(body); n > Limit {
		return Issue{}, &TooLong{Chars: n}
	}
	now, err := o.Host.Get(repo, number)
	if err != nil {
		return Issue{}, err
	}
	o.mu.Lock()
	last, read := o.seen[now.Ref()]
	o.mu.Unlock()
	if read && last != Hash(now.Body) {
		return Issue{}, &Changed{Ref: now.Ref()}
	}
	i, err := o.Host.Update(repo, number, Change{Body: body})
	if err != nil {
		return Issue{}, err
	}
	o.keep(i)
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

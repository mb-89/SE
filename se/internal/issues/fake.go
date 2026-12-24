package issues

import (
	"fmt"
	"sync"
	"time"
)

// Fake is a repository host in memory, for the tests. It logs each write with the time of its clock.
type Fake struct {
	mu     sync.Mutex
	now    func() time.Time
	issues map[string][]string // repo -> the state of each issue by number: open or closed
	log    []string

	// pull requests, tags, releases and pages, by repository (VC3.2)
	pulls  map[string][]*fakePull
	tags   map[string][]string
	rels   map[string][]*ReleaseRef
	pages  map[string]Site
	lastID int64 // of a release and of a file
}

// NewFake gives an empty host whose writes take the time of now.
func NewFake(now func() time.Time) *Fake {
	return &Fake{now: now, issues: map[string][]string{}, pulls: map[string][]*fakePull{}, tags: map[string][]string{},
		rels: map[string][]*ReleaseRef{}, pages: map[string]Site{}, lastID: 5000}
}

// Add puts an open issue into the host, with the next number of its repository.
func (f *Fake) Add(repo string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.issues[repo] = append(f.issues[repo], "open")
}

// State gives the state of an issue as it is now: open or closed.
func (f *Fake) State(repo string, number int) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.issues[repo][number-1]
}

// Writes gives the log, one line per write: "<time> <op> <repo>#<n> ...".
func (f *Fake) Writes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.log...)
}

// write logs one write.
func (f *Fake) write(op, repo string, number int, what string) {
	f.log = append(f.log, fmt.Sprintf("%s %s %s#%d %s", f.now().Format("15:04:05"), op, repo, number, what))
}

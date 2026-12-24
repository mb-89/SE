package io

import (
	"slices"
	"strings"
	"sync"
)

// OneLook gives the repository v for one piece of work: it asks once which files differ from HEAD, however often the work
// needs it. Each ask makes Git look at every file of the working tree. A work that ran a program, which can write files,
// takes another OneLook after it: OneLook of a OneLook asks again. When HEAD moved it asks again by itself.
func OneLook(v VersionControl) VersionControl {
	if l, ok := v.(*oneLook); ok {
		v = l.VersionControl
	}
	return &oneLook{VersionControl: v}
}

type oneLook struct {
	VersionControl
	mu      sync.Mutex
	head    string // the commit of the look; "": there is none
	changed []string
}

// Changed: see VersionControl. An error is not kept, and neither is a look with no commit.
func (l *oneLook) Changed(base string) ([]string, error) {
	head, no := l.Tip("HEAD")
	if no != nil || strings.Contains(base, "..") || base != "HEAD" && base != head {
		return l.VersionControl.Changed(base)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.head != head {
		changed, err := l.VersionControl.Changed(base)
		if err != nil {
			return nil, err
		}
		l.head, l.changed = head, changed
	}
	return slices.Clone(l.changed), nil
}

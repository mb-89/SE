package port

import (
	"path"
	"slices"
	"strings"
	"sync"
)

// Still gives the files f as they are at one moment, for one piece of work: it asks for each file and each folder once,
// however often the work reads it. On a slow disk each ask costs, and an answer made of two states of one file is none. A
// work that waits for a program takes another Still after it: Still of a Still looks at the disk again. What the work
// writes through it is seen.
func Still(f Files) Files {
	if s, ok := f.(*still); ok {
		f = s.Files
	}
	return &still{Files: f, read: map[string]seen[byte]{}, list: map[string]seen[string]{}}
}

type still struct {
	Files
	mu   sync.Mutex
	read map[string]seen[byte]
	list map[string]seen[string]
}

// seen is an answer of the files, the refusal too.
type seen[T any] struct {
	all []T
	err error
}

// once gives a copy of the answer that known holds for p, and asks for it the first time: the caller may write into it.
func once[T any](s *still, known map[string]seen[T], p string, ask func(string) ([]T, error)) ([]T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := known[p]
	if !ok {
		a.all, a.err = ask(p)
		known[p] = a
	}
	return slices.Clone(a.all), a.err
}

func (s *still) Read(p string) ([]byte, error)   { return once(s, s.read, p, s.Files.Read) }
func (s *still) List(p string) ([]string, error) { return once(s, s.list, p, s.Files.List) }

// Forget forgets what the files f, a Still, saw of the paths ps, and each list of a folder.
func Forget(f Files, ps ...string) {
	if s, ok := f.(*still); ok {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.forget(ps...)
	}
}

// forget is Forget with the lock held. A path can have another spelling, such as an absolute one.
func (s *still) forget(ps ...string) {
	clear(s.list)
	for _, p := range ps {
		p = path.Clean(strings.ReplaceAll(p, "\\", "/"))
		for k := range s.read {
			q := path.Clean(strings.ReplaceAll(k, "\\", "/"))
			if q == p || strings.HasSuffix(q, "/"+p) || strings.HasSuffix(p, "/"+q) {
				delete(s.read, k)
			}
		}
	}
}

// wrote forgets the file p after a write.
func (s *still) wrote(p string, err error) error {
	Forget(s, p)
	return err
}

func (s *still) Write(p string, data []byte, by string) error {
	return s.wrote(p, s.Files.Write(p, data, by))
}

func (s *still) Update(p, by string, change func(old []byte) ([]byte, error)) error {
	return s.wrote(p, s.Files.Update(p, by, change))
}

func (s *still) Append(p, line, by string) error { return s.wrote(p, s.Files.Append(p, line, by)) }

func (s *still) Head(p, first, by string) (string, error) {
	l, err := s.Files.Head(p, first, by)
	return l, s.wrote(p, err)
}

func (s *still) Remove(p, by string) error { return s.wrote(p, s.Files.Remove(p, by)) }

func (s *still) RemoveAll(dir, by string) error {
	err := s.Files.RemoveAll(dir, by)
	s.mu.Lock()
	defer s.mu.Unlock()
	clear(s.read)
	clear(s.list)
	return err
}

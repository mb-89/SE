// Package files: sketch of the files I/O module (C36). The interface is the contract; Real and Fake implement it.
package files

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var ErrNotFound = errors.New("not found")

type Files interface {
	Read(path string) ([]byte, error)
	Write(path string, data []byte, by string) error
	List(dir string) ([]string, error)
}

// Owners maps a path prefix to the element that owns it (6.2 owned paths).
type Owners map[string]string

func (o Owners) check(path, by string) error {
	best := ""
	for p := range o {
		if strings.HasPrefix(path, p) && len(p) > len(best) {
			best = p
		}
	}
	if best == "" || o[best] != by {
		owner := o[best]
		if owner == "" {
			owner = "no element"
		}
		return fmt.Errorf("%s is owned by %s", path, owner)
	}
	return nil
}

type Real struct {
	Root   string
	Owners Owners
}

func (r Real) Read(p string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(r.Root, p))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	return b, err
}
func (r Real) Write(p string, d []byte, by string) error {
	if err := r.Owners.check(p, by); err != nil {
		return err
	}
	full := filepath.Join(r.Root, p)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		return err
	}
	return os.WriteFile(full, d, 0o644)
}
func (r Real) List(dir string) ([]string, error) {
	es, err := os.ReadDir(filepath.Join(r.Root, dir))
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotFound
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	sort.Strings(out)
	return out, err
}

// Fake behaves: a map; what a test writes, it reads back.
type Fake struct {
	M      map[string][]byte
	Owners Owners
}

func NewFake(o Owners) *Fake { return &Fake{M: map[string][]byte{}, Owners: o} }
func (f *Fake) Read(p string) ([]byte, error) {
	b, ok := f.M[p]
	if !ok {
		return nil, ErrNotFound
	}
	return append([]byte(nil), b...), nil
}
func (f *Fake) Write(p string, d []byte, by string) error {
	if err := f.Owners.check(p, by); err != nil {
		return err
	}
	f.M[p] = append([]byte(nil), d...)
	return nil
}
func (f *Fake) List(dir string) ([]string, error) {
	dir = strings.TrimSuffix(dir, "/") + "/"
	seen := map[string]bool{}
	for p := range f.M {
		if strings.HasPrefix(p, dir) {
			seen[strings.SplitN(strings.TrimPrefix(p, dir), "/", 2)[0]] = true
		}
	}
	if len(seen) == 0 {
		return nil, ErrNotFound
	}
	var out []string
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}

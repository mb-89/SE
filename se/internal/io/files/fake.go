package files

import (
	"sort"
	"strings"

	sio "se/internal/io"
)

// Fake is the files module as a map of path to bytes: what a test writes, it reads back. It checks the same rules
// as Real. Seed, Mkdir and Delete are for the test that builds the world; they check no owner.
type Fake struct {
	Rules
	m    map[string][]byte
	dirs map[string]bool
}

func NewFake(r Rules) *Fake { return &Fake{Rules: r, m: map[string][]byte{}, dirs: map[string]bool{}} }

func (f *Fake) Read(p string) ([]byte, error) {
	q, _, err := f.where(p)
	if err != nil {
		return nil, err
	}
	b, ok := f.m[q]
	if !ok {
		return nil, sio.ErrNotFound
	}
	return append([]byte(nil), b...), nil
}

func (f *Fake) Write(p string, data []byte, by string) error {
	q, err := f.canWrite(p, by)
	if err != nil {
		return err
	}
	return f.put(q, data)
}

func (f *Fake) Append(p, line, by string) error {
	q, err := f.canWrite(p, by)
	if err == nil {
		err = oneLine(p, line)
	}
	if err != nil {
		return err
	}
	return f.put(q, append(f.m[q], line+"\n"...))
}

func (f *Fake) put(q string, data []byte) error {
	if f.isDir(q) {
		return &sio.Refused{Msg: q + " is a directory"}
	}
	f.m[q] = append([]byte(nil), data...)
	return nil
}

func (f *Fake) isDir(q string) bool {
	if f.dirs[q] {
		return true
	}
	for p := range f.m {
		if strings.HasPrefix(p, q+"/") {
			return true
		}
	}
	return false
}

func (f *Fake) List(dir string) ([]string, error) {
	q, _, err := f.where(dir)
	if err != nil {
		return nil, err
	}
	prefix := q + "/"
	if q == "." {
		prefix = ""
	}
	seen := map[string]bool{}
	add := func(p string) {
		if strings.HasPrefix(p, prefix) {
			seen[strings.SplitN(strings.TrimPrefix(p, prefix), "/", 2)[0]] = true
		}
	}
	for p := range f.m {
		add(p)
	}
	for p := range f.dirs {
		add(p)
	}
	if len(seen) == 0 {
		return nil, sio.ErrNotFound
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out, nil
}

// Seed writes a file as the world does (no owner check).
func (f *Fake) Seed(p string, data []byte) error {
	q, _, err := f.where(p)
	if err != nil {
		return err
	}
	return f.put(q, data)
}

// Mkdir makes a folder, with its parents.
func (f *Fake) Mkdir(p string) error {
	q, _, err := f.where(p)
	if err != nil {
		return err
	}
	if _, ok := f.m[q]; ok {
		return &sio.Refused{Msg: q + " is a file"}
	}
	for d := q; d != "." && d != "/"; d = parent(d) {
		f.dirs[d] = true
	}
	return nil
}

// Delete removes a file.
func (f *Fake) Delete(p string) {
	if q, _, err := f.where(p); err == nil {
		delete(f.m, q)
	}
}

// Snapshot copies every file (path to bytes); folders are left out.
func (f *Fake) Snapshot() map[string][]byte {
	out := make(map[string][]byte, len(f.m))
	for k, v := range f.m {
		out[k] = append([]byte(nil), v...)
	}
	return out
}

func parent(p string) string {
	i := strings.LastIndex(p, "/")
	if i < 0 {
		return "."
	}
	if i == 0 {
		return "/"
	}
	return p[:i]
}

package files

import (
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
)

// Fake is the files module as a map of path to bytes: what a test writes, it reads back. It checks the same rules
// as Real. Seed, Mkdir and Delete are for the test that builds the world; they check no owner.
type Fake struct {
	Rules
	m     map[string][]byte
	dirs  map[string]bool
	links map[string]string // absolute link path to its absolute target: Link
	base  string            // the folder of the repository in the map ("" for the root): At
	mu    *sync.Mutex       // Update's lock
	// Repos are the other repositories on the disk, by their absolute top folder: true for an SE project (Holder).
	Repos map[string]bool
}

func NewFake(r Rules) *Fake {
	f := &Fake{Rules: r, m: map[string][]byte{}, dirs: map[string]bool{}, links: map[string]string{}, mu: &sync.Mutex{}}
	f.real = f.resolve
	return f
}

// Link makes the absolute path link a symbolic link to the absolute path target, as the world does.
func (f *Fake) Link(link, target string) { f.links[clean(link)] = clean(target) }

// resolve gives the absolute path p with the links resolved (a link to a link too, up to 40, as the disk does).
func (f *Fake) resolve(p string) string {
	for range 40 {
		next := p
		for l, target := range f.links {
			if rest, ok := strings.CutPrefix(p, l); ok && (rest == "" || rest[0] == '/') {
				next = target + rest
				break
			}
		}
		if next == p {
			return p
		}
		p = next
	}
	return p
}

// key gives the key in the map of a cleaned path q in the area a.
func (f *Fake) key(q string, a area) string {
	if a != repo || f.base == "" {
		return q
	}
	return path.Join(f.base, q)
}

// at cleans p and gives its key in the map.
func (f *Fake) at(p string) (string, error) {
	q, a, err := f.where(p)
	return f.key(q, a), err
}

// At is the fake of the folder dir of the repository, over the same map: In for the git fake.
func (f *Fake) At(dir string) (*Fake, error) {
	q, a, err := f.where(dir)
	if err == nil && (a != repo || q == ".") {
		err = &sio.Refused{Msg: dir + " is not a folder in the repository"}
	}
	if err != nil {
		return nil, err
	}
	r := f.Rules
	if r.Repo != "" {
		r.Repo = path.Join(r.Repo, q)
	}
	return &Fake{Rules: r, m: f.m, dirs: f.dirs, links: f.links, base: f.key(q, a), mu: f.mu, Repos: f.Repos}, nil
}

func (f *Fake) In(dir string) (sio.Files, error) { return f.At(dir) }

func (f *Fake) Rel(p string) (string, error) { return f.rel(p) }

// Owner gives the module that owns p by the rules, or "".
func (f *Fake) Owner(p string) string { return f.Owners.Owner(p) }

func (f *Fake) Within(p string, dirs []string) bool { return f.within(p, dirs) }

func (f *Fake) Holder(p string) (sio.Holder, bool) {
	return f.holder(p, func(dir string) (bool, bool) {
		se, ok := f.Repos[dir]
		return ok, se
	})
}

func (f *Fake) Read(p string) ([]byte, error) {
	q, err := f.at(p)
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
	q, _ = f.at(q)
	return f.put(q, data)
}

// Update changes the file under a lock that every Update of the fake shares.
func (f *Fake) Update(p, by string, change func(old []byte) ([]byte, error)) error {
	q, err := f.canWrite(p, by)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	q, _ = f.at(q)
	data, err := change(f.m[q])
	if err != nil || data == nil {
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
	f.mu.Lock()
	defer f.mu.Unlock()
	q, _ = f.at(q)
	return f.put(q, append(f.m[q], line+"\n"...))
}

func (f *Fake) Head(p, first, by string) (string, error) {
	q, err := f.canWrite(p, by)
	if err == nil {
		err = oneLine(p, first)
	}
	if err != nil {
		return "", err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	q, _ = f.at(q)
	if _, ok := f.m[q]; !ok {
		if err := f.put(q, []byte(first+"\n")); err != nil {
			return "", err
		}
	}
	l, _, _ := strings.Cut(string(f.m[q]), "\n")
	return l, nil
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
	q, err := f.at(dir)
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
	return slices.Sorted(maps.Keys(seen)), nil
}

// Seed writes a file as the world does (no owner check).
func (f *Fake) Seed(p string, data []byte) error {
	q, err := f.at(p)
	if err != nil {
		return err
	}
	return f.put(q, data)
}

// Mkdir makes a folder, with its parents.
func (f *Fake) Mkdir(p string) error {
	q, err := f.at(p)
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
// Remove removes the file or the empty folder, as Write checks the owner.
func (f *Fake) Remove(p, by string) error {
	if _, err := f.canWrite(p, by); err != nil {
		return err
	}
	k, _ := f.at(p)
	if _, file := f.m[k]; !file && f.isDir(k) {
		inside := func(q string) bool { return strings.HasPrefix(q, k+"/") }
		if slices.ContainsFunc(slices.Collect(maps.Keys(f.dirs)), inside) || slices.ContainsFunc(slices.Collect(maps.Keys(f.m)), inside) {
			return &sio.Refused{Msg: p + " is a folder with files in it"}
		}
		delete(f.dirs, k)
	}
	f.Delete(p)
	return nil
}

// RemoveAll removes the folder dir and all in it.
func (f *Fake) RemoveAll(dir, by string) error {
	k, err := f.whole(dir, by)
	if err != nil {
		return err
	}
	in := func(q string) bool { return q == k || strings.HasPrefix(q, k+"/") }
	maps.DeleteFunc(f.m, func(q string, _ []byte) bool { return in(q) })
	maps.DeleteFunc(f.dirs, func(q string, _ bool) bool { return in(q) })
	return nil
}

func (f *Fake) Delete(p string) {
	if q, err := f.at(p); err == nil {
		delete(f.m, q)
	}
}

// Snapshot copies every file of the repository (path to bytes); folders are left out.
func (f *Fake) Snapshot() map[string][]byte {
	out := make(map[string][]byte, len(f.m))
	for k, v := range f.m {
		if f.base != "" {
			var ok bool
			if k, ok = strings.CutPrefix(k, f.base+"/"); !ok {
				continue
			}
		}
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

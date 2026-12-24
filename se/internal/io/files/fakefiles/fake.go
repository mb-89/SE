// Package fakefiles is the fake of the files door (C36): a map of path to bytes, with the rules of se/internal/io/files.
package fakefiles

import (
	"bytes"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	sio "se/internal/io"
	"se/internal/io/files/filerules"
)

// Fake is the files module as a map of path to bytes: what a test writes, it reads back. It checks the same rules
// as Real. Seed, Mkdir and Delete are for the test that builds the world; they check no owner. It takes calls at the same
// time, as a disk does: SE writes in the background too.
type Fake struct {
	filerules.Rules
	m     map[string][]byte
	dirs  map[string]bool
	links map[string]string // absolute link path to its absolute target: Link
	base  string            // the folder of the repository in the map ("" for the root): At
	mu    *sync.Mutex       // Update's lock; its change may call the fake
	disk  *sync.RWMutex     // guards m, dirs and links for the time of one look or change; at and CanWrite take it
	// Repos are the other repositories on the disk, by their absolute top folder: true for an SE project (Holder). The test
	// sets them before the first call.
	Repos map[string]bool
	// Missing are absolute paths that are not on the disk (Folder), nor is what is below them: any other path is a folder. The test sets them before the first call.
	Missing []string
}

func NewFake(r filerules.Rules) *Fake {
	f := &Fake{Rules: r, m: map[string][]byte{}, dirs: map[string]bool{}, links: map[string]string{}, mu: &sync.Mutex{},
		disk: &sync.RWMutex{}}
	f.Links = f.resolve
	return f
}

// Link makes the absolute path link a symbolic link to the absolute path target, as the world does.
func (f *Fake) Link(link, target string) {
	f.disk.Lock()
	defer f.disk.Unlock()
	f.links[filerules.Clean(link)] = filerules.Clean(target)
}

// linked says whether p is a link that Link made.
func (f *Fake) linked(p string) bool {
	q := filerules.Clean(p)
	if !filerules.Abs(q) {
		q = path.Join(f.Repo, q)
	}
	f.disk.RLock()
	defer f.disk.RUnlock()
	return f.links[q] != ""
}

// resolve gives the absolute path p with the links resolved (a link to a link too, up to 40, as the disk does).
func (f *Fake) resolve(p string) string {
	f.disk.RLock()
	defer f.disk.RUnlock()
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

// key gives the key in the map of the path q that Rules.Find gave.
func (f *Fake) key(q string, project bool) string {
	if !project || f.base == "" {
		return q
	}
	return path.Join(f.base, q)
}

// at cleans p and gives its key in the map.
func (f *Fake) at(p string) (string, error) {
	q, project, err := f.Find(p)
	return f.key(q, project), err
}

// At is the fake of the folder dir of the repository, over the same map: In for the git fake.
func (f *Fake) At(dir string) (*Fake, error) {
	q, project, err := f.Find(dir)
	if err == nil && (!project || q == ".") {
		err = &sio.Refused{Msg: dir + " is not a folder in the repository"}
	}
	if err != nil {
		return nil, err
	}
	r := f.Rules
	if r.Repo != "" {
		r.Repo = path.Join(r.Repo, q)
	}
	return &Fake{Rules: r, m: f.m, dirs: f.dirs, links: f.links, base: f.key(q, project), mu: f.mu, disk: f.disk, Repos: f.Repos, Missing: f.Missing}, nil
}

func (f *Fake) In(dir string) (sio.Files, error) { return f.At(dir) }

func (f *Fake) Holder(p string) (sio.Holder, bool) {
	return f.HolderOf(p, func(dir string) (bool, bool) {
		se, ok := f.Repos[dir]
		return ok, se
	})
}

func (f *Fake) Folder(p string) bool {
	if q, err := f.at(p); err == nil {
		f.disk.RLock()
		defer f.disk.RUnlock()
		if _, file := f.m[q]; file {
			return false
		}
	}
	return !slices.ContainsFunc(f.Missing, func(m string) bool { return strings.HasPrefix(p+"/", m+"/") })
}

func (f *Fake) Read(p string) ([]byte, error) {
	q, err := f.at(p)
	if err != nil {
		return nil, err
	}
	f.disk.RLock()
	defer f.disk.RUnlock()
	b, ok := f.m[q]
	if !ok {
		return nil, sio.ErrNotFound
	}
	return append([]byte(nil), b...), nil
}

// Look: see sio.Files.
func (f *Fake) Look(p string, most int) (int64, []byte, error) {
	if f.linked(p) {
		return 0, nil, &sio.Refused{Msg: p + " is no regular file"}
	}
	b, err := f.Read(p)
	return int64(len(b)), b[:min(len(b), most)], err
}

func (f *Fake) Write(p string, data []byte, by string) error {
	q, err := f.CanWrite(p, by)
	if err != nil {
		return err
	}
	return f.Seed(q, data)
}

// Update changes the file under a lock that every Update of the fake shares.
func (f *Fake) Update(p, by string, change func(old []byte) ([]byte, error)) error {
	q, err := f.CanWrite(p, by)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	k, _ := f.at(q)
	f.disk.RLock()
	old := bytes.Clone(f.m[k])
	f.disk.RUnlock()
	data, err := change(old)
	if err != nil || data == nil {
		return err
	}
	return f.Seed(q, data)
}

func (f *Fake) Append(p, line, by string) error {
	return f.oneLine(p, line, by, func(q string) error { return f.put(q, append(f.m[q], line+"\n"...)) })
}

func (f *Fake) Head(p, first, by string) (l string, err error) {
	err = f.oneLine(p, first, by, func(q string) (err error) {
		if _, ok := f.m[q]; !ok {
			err = f.put(q, []byte(first+"\n"))
		}
		l, _, _ = strings.Cut(string(f.m[q]), "\n")
		return err
	})
	return l, err
}

// oneLine checks a write of line to p by the element by, and does it with the key of the file (f.disk held).
func (f *Fake) oneLine(p, line, by string, do func(q string) error) error {
	q, err := f.CanWrite(p, by)
	if err == nil {
		err = filerules.OneLine(p, line)
	}
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	q, _ = f.at(q)
	f.disk.Lock()
	defer f.disk.Unlock()
	return do(q)
}

// put writes the file with the key q (f.disk held).
func (f *Fake) put(q string, data []byte) error {
	if f.isDir(q) {
		return &sio.Refused{Msg: q + " is a directory"}
	}
	f.m[q] = append([]byte(nil), data...)
	return nil
}

// isDir says whether q is a folder (f.disk held).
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
	f.disk.RLock()
	defer f.disk.RUnlock()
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
	f.disk.Lock()
	defer f.disk.Unlock()
	return f.put(q, data)
}

// Mkdir makes a folder, with its parents.
func (f *Fake) Mkdir(p string) error {
	q, err := f.at(p)
	if err != nil {
		return err
	}
	f.disk.Lock()
	defer f.disk.Unlock()
	if _, ok := f.m[q]; ok {
		return &sio.Refused{Msg: q + " is a file"}
	}
	for d := q; d != "." && d != "/"; d = path.Dir(d) {
		f.dirs[d] = true
	}
	return nil
}

// Remove removes the file or the empty folder, as Write checks the owner.
func (f *Fake) Remove(p, by string) error {
	if _, err := f.CanWrite(p, by); err != nil {
		return err
	}
	k, _ := f.at(p)
	f.disk.Lock()
	defer f.disk.Unlock()
	if _, file := f.m[k]; !file && f.isDir(k) {
		inside := func(q string) bool { return strings.HasPrefix(q, k+"/") }
		if slices.ContainsFunc(slices.Collect(maps.Keys(f.dirs)), inside) || slices.ContainsFunc(slices.Collect(maps.Keys(f.m)), inside) {
			return &sio.Refused{Msg: p + " is a folder with files in it"}
		}
		delete(f.dirs, k)
	}
	delete(f.m, k)
	return nil
}

// RemoveAll removes the folder dir and all in it.
func (f *Fake) RemoveAll(dir, by string) error {
	k, err := f.Whole(dir, by)
	if err != nil {
		return err
	}
	in := func(q string) bool { return q == k || strings.HasPrefix(q, k+"/") }
	f.disk.Lock()
	defer f.disk.Unlock()
	maps.DeleteFunc(f.m, func(q string, _ []byte) bool { return in(q) })
	maps.DeleteFunc(f.dirs, func(q string, _ bool) bool { return in(q) })
	return nil
}

// Delete removes a file.
func (f *Fake) Delete(p string) {
	if q, err := f.at(p); err == nil {
		f.disk.Lock()
		defer f.disk.Unlock()
		delete(f.m, q)
	}
}

// Snapshot copies every file of the repository (path to bytes); folders are left out.
func (f *Fake) Snapshot() map[string][]byte {
	f.disk.RLock()
	defer f.disk.RUnlock()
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

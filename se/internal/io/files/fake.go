package files

import (
	"bytes"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

// Fake is the files module as a map of path to bytes: what a test writes, it reads back. It checks the same rules
// as Real. Seed, Mkdir and Delete are for the test that builds the world; they check no owner. It takes calls at the same
// time, as a disk does: SE writes in the background too.
type Fake struct {
	Rules
	m     map[string][]byte
	dirs  map[string]bool
	ticks map[string]int    // how often each file and folder changed: Stamp
	links map[string]string // absolute link path to its absolute target: Link
	base  string            // the folder of the repository in the map ("" for the root): At
	mu    *sync.Mutex       // Update's lock; its change may call the fake
	disk  *sync.RWMutex     // guards m, dirs and links for the time of one look or change; at and canWrite take it
	// Repos are the other repositories on the disk, by their absolute top folder: true for an SE project (Holder). The test
	// sets them before the first call.
	Repos map[string]bool
	// Missing are absolute paths that are not on the disk (Folder), nor is what is below them: any other path is a folder. The test sets them before the first call.
	Missing []string
	// Over names the files in the folders above the repository (Above).
	Over []string
}

func NewFake(r Rules) *Fake {
	f := &Fake{Rules: r, m: map[string][]byte{}, dirs: map[string]bool{}, ticks: map[string]int{}, links: map[string]string{}, mu: &sync.Mutex{},
		disk: &sync.RWMutex{}}
	f.real = f.resolve
	return f
}

// Link makes the absolute path link a symbolic link to the absolute path target, as the world does.
func (f *Fake) Link(link, target string) {
	f.disk.Lock()
	defer f.disk.Unlock()
	f.links[clean(link)] = clean(target)
}

// linked says whether p is a link that Link made.
func (f *Fake) linked(p string) bool {
	q := clean(p)
	if !abs(q) {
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
	return &Fake{Rules: r, m: f.m, dirs: f.dirs, ticks: f.ticks, links: f.links, base: f.key(q, a), mu: f.mu, disk: f.disk, Repos: f.Repos, Missing: f.Missing, Over: f.Over}, nil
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

// Above: see sio.Files. Over names the files that stand above the repository.
func (f *Fake) Above(name string) bool { return slices.Contains(f.Over, name) }

// Touch says that the file at the absolute path p outside the repository is another one from now on.
func (f *Fake) Touch(p string) {
	f.disk.Lock()
	defer f.disk.Unlock()
	f.ticks[p]++
}

// Outside: see sio.Files; a state changes with Touch.
func (f *Fake) Outside(ps []string, _ time.Time) (string, error) {
	f.disk.RLock()
	defer f.disk.RUnlock()
	var b strings.Builder
	for _, p := range ps {
		fmt.Fprintf(&b, "%s\x00%d\x00", p, f.ticks[p])
	}
	return b.String(), nil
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

// Stamp: see sio.Files.
func (f *Fake) Stamp(p string) (string, error) {
	q, err := f.at(p)
	if err != nil {
		return "", err
	}
	f.disk.RLock()
	defer f.disk.RUnlock()
	if _, file := f.m[q]; !file && q != "." && !f.isDir(q) {
		return "", fmt.Errorf("stamp %s: %w", p, sio.ErrNotFound)
	}
	return fmt.Sprint(f.ticks[q], " ", len(f.m[q])), nil
}

// changes counts a change of the file or the folder q, and one of each folder above it where the name came or went (f.disk held).
func (f *Fake) changes(q string, name bool) {
	for f.ticks[q]++; name && q != "." && q != "/"; {
		q = parent(q)
		f.ticks[q]++
	}
}

func (f *Fake) Write(p string, data []byte, by string) error {
	q, err := f.canWrite(p, by)
	if err != nil {
		return err
	}
	return f.Seed(q, data)
}

// Update changes the file under a lock that every Update of the fake shares.
func (f *Fake) Update(p, by string, change func(old []byte) ([]byte, error)) error {
	q, err := f.canWrite(p, by)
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
	f.disk.Lock()
	defer f.disk.Unlock()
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
	f.disk.Lock()
	defer f.disk.Unlock()
	if _, ok := f.m[q]; !ok {
		if err := f.put(q, []byte(first+"\n")); err != nil {
			return "", err
		}
	}
	l, _, _ := strings.Cut(string(f.m[q]), "\n")
	return l, nil
}

// put writes the file with the key q (f.disk held).
func (f *Fake) put(q string, data []byte) error {
	if f.isDir(q) {
		return &sio.Refused{Msg: q + " is a directory"}
	}
	_, was := f.m[q]
	f.changes(q, !was)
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
	f.changes(q, true)
	for d := q; d != "." && d != "/"; d = parent(d) {
		f.dirs[d] = true
	}
	return nil
}

// Remove removes the file or the empty folder, as Write checks the owner.
func (f *Fake) Remove(p, by string) error {
	if _, err := f.canWrite(p, by); err != nil {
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
	f.changes(k, true)
	delete(f.m, k)
	return nil
}

// RemoveAll removes the folder dir and all in it.
func (f *Fake) RemoveAll(dir, by string) error {
	k, err := f.whole(dir, by)
	if err != nil {
		return err
	}
	in := func(q string) bool { return q == k || strings.HasPrefix(q, k+"/") }
	f.disk.Lock()
	defer f.disk.Unlock()
	for q := range f.m {
		if in(q) {
			f.changes(q, true)
		}
	}
	f.changes(k, true)
	maps.DeleteFunc(f.m, func(q string, _ []byte) bool { return in(q) })
	maps.DeleteFunc(f.dirs, func(q string, _ bool) bool { return in(q) })
	return nil
}

// Delete removes a file.
func (f *Fake) Delete(p string) {
	if q, err := f.at(p); err == nil {
		f.disk.Lock()
		defer f.disk.Unlock()
		f.changes(q, true)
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

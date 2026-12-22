package files

// This file is the memory of the process: the bytes of the project files that it read, each with the stamp that the
// file had. A read of a file with the same stamp opens nothing. On a machine whose virus scanner looks at each open,
// this is what makes SE fast. The disk stays the truth: each read asks for the stamp of the file, and Keep keeps the
// memory over a restart.
//
// A stamp can miss a change: a file that is written twice between two ticks of the file system's clock has the same
// time twice. So the bytes of a file that was read within a tick of its last change count for that read only, as
// Git's index has it (racy git). A program that keeps the size and sets the old time back shows on Linux in the time of
// the change. On Windows it does not show; there Git does not see it either, so it is in no commit, push or release.

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

const (
	tick     = 50 * time.Millisecond // more than a tick of the clock that stamps files: 10 ms on Linux, 16 ms on Windows
	coarse   = 2 * time.Second       // the tick of a file system that keeps whole seconds
	biggest  = 8 << 20               // a larger file is not remembered
	keepPace = 5 * time.Second       // how often Keep looks whether the memory grew
	keepRest = 10 * time.Minute      // the least time between two writes of the kept memory
	version  = 1                     // of the kept memory
	few      = 10                    // the files that a command opens before it takes in the kept memory (Recall)
)

// Stamp is what tells one state of a file from another without an open.
type Stamp struct {
	Size    int64
	Time    int64 // of the last write, in nanoseconds
	Changed int64 // Linux: of the last change of the file's bytes, name or rights; Windows: when the file was made
	Node    uint64
}

// Known is a file that the process read.
type Known struct {
	Stamp
	At   int64 // when the read began, in nanoseconds
	Data []byte
}

// holds says whether the bytes stand for the stamp: the file was no longer changing when it was read.
func (k Known) holds() bool {
	t := tick
	if k.Time%int64(time.Second) == 0 {
		t = coarse
	}
	return k.At-max(k.Time, k.Changed) > int64(t)
}

// Memory is the memory of one process. It is safe at the same time. A Real with none opens the file at each read.
type Memory struct {
	mu    sync.Mutex
	files map[string]Known // by the path on the disk
	grew  int              // how many files entered since the start
	place *place           // where it is kept (Keep, Recall)
	left  int              // how many files a command opens before it takes in what is kept there; 0: it did
	took  bool             // a command found something there
}

// NewMemory gives an empty memory: main makes the one of its process, and gives it to each Real.
func NewMemory() *Memory { return &Memory{files: map[string]Known{}} }

// place is where the memory of one project is kept.
type place struct {
	box       sio.Files
	name, top string
	local     []string // the paths that SE keeps on this machine only: they are not kept
}

func placeOf(dir, name, top string, local []string) place {
	return place{box: Private(dir, map[string]string{name: keeper}), name: name, top: top, local: local}
}

func (m *Memory) get(full string) (Known, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	k, ok := m.files[full]
	return k, ok
}

// stamp gives the stamp of the file at full; ok is false for what is no file to remember.
func stamp(full string) (s Stamp, ok bool, err error) {
	fi, err := os.Stat(full)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > biggest || !filepath.IsAbs(full) {
		return Stamp{}, false, err
	}
	s = Stamp{Size: fi.Size(), Time: fi.ModTime().UnixNano()}
	s.Changed, s.Node = changed(fi)
	return s, true, nil
}

// read gives the bytes of the file at full: from the memory while its stamp is the same, else from the disk.
func (m *Memory) read(full string) ([]byte, error) {
	at := time.Now().UnixNano() // before the stamp and the bytes: a change after it gives a new stamp
	s, ok, err := stamp(full)
	if errors.Is(err, fs.ErrNotExist) {
		m.mu.Lock()
		delete(m.files, full)
		m.mu.Unlock()
		return nil, err
	}
	if !ok {
		return ReadWhole(full)
	}
	k, was := m.get(full)
	if !was && m.recall() {
		k, was = m.get(full)
	}
	if was && k.Stamp == s && k.holds() {
		return slices.Clone(k.Data), nil // the caller may write into its bytes
	}
	b, err := ReadWhole(full)
	if err == nil && int64(len(b)) == s.Size {
		m.mu.Lock()
		m.files[full] = Known{Stamp: s, At: at, Data: slices.Clone(b)}
		m.grew++
		m.mu.Unlock()
	}
	return b, err
}

// shareMost is the most bytes of one share: it goes in a message.
const shareMost = 1 << 20

// Share gives what this process remembers of the files ps of f, for another process that reads them now (Learn): a file
// that changed is opened once on the machine, and not once in each process. nil: nothing, or too much for a message.
func Share(f sio.Files, ps []string) []byte {
	r, ok := f.(Real)
	if !ok || r.Memory == nil {
		return nil
	}
	out, size := map[string]Known{}, 0
	for _, p := range ps {
		if k, ok := r.Memory.get(r.full(p, repo)); ok && k.holds() {
			if size += len(k.Data); size > shareMost {
				return nil
			}
			out[p] = k
		}
	}
	if len(out) == 0 {
		return nil
	}
	var b bytes.Buffer
	if gob.NewEncoder(&b).Encode(out) != nil {
		return nil
	}
	return b.Bytes()
}

// Learn takes in what another process shared of the files of f. A read still asks for the stamp of the file, so a share
// that comes late does no harm.
func Learn(f sio.Files, share []byte) {
	r, ok := f.(Real)
	in := map[string]Known{}
	if !ok || r.Memory == nil || len(share) == 0 || gob.NewDecoder(bytes.NewReader(share)).Decode(&in) != nil {
		return
	}
	r.Memory.mu.Lock()
	defer r.Memory.mu.Unlock()
	for p, k := range in {
		if full := r.full(p, repo); k.At > r.Memory.files[full].At {
			r.Memory.files[full] = k
			r.Memory.grew++
		}
	}
}

// kept is the memory of one project on the disk.
type kept struct {
	Version int
	Top     string
	Files   map[string]keptKnown // by the path in the project
}

type keptKnown struct {
	Known
	Sum [sha256.Size]byte // of Data
}

// load takes in what b holds of the project at top, where the process knows nothing yet. Bytes of another version or
// shape give nothing.
func (m *Memory) load(b []byte, top string) (old kept) {
	if gob.NewDecoder(bytes.NewReader(b)).Decode(&old) != nil || old.Version != version || old.Top != top {
		return kept{}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for p, k := range old.Files {
		full := filepath.Join(top, filepath.FromSlash(p))
		if _, ok := m.files[full]; !ok && sha256.Sum256(k.Data) == k.Sum {
			m.files[full] = k.Known
		}
	}
	return old
}

// of gives what the memory holds of the project of p and is still so on the disk.
func (m *Memory) of(p place) kept {
	now := kept{Version: version, Top: p.top, Files: map[string]keptKnown{}}
	m.mu.Lock()
	all := maps.Clone(m.files)
	m.mu.Unlock()
	for full, k := range all {
		rel, in := strings.CutPrefix(full, p.top+string(filepath.Separator))
		if rel = filepath.ToSlash(rel); !in || !k.holds() || IsLocal(p.local, rel) || IsTemp(rel) || strings.HasPrefix(rel, ".git/") {
			continue
		}
		if s, ok, _ := stamp(full); ok && s == k.Stamp {
			now.Files[rel] = keptKnown{Known: k, Sum: sha256.Sum256(k.Data)}
		}
	}
	return now
}

// save writes what the memory holds of the project of p to its place, with what another process kept there. It writes
// nothing when that is there already.
func (m *Memory) save(p place) error {
	return p.box.Update(p.name, keeper, func(b []byte) ([]byte, error) {
		old := m.load(b, p.top)
		now := m.of(p)
		if maps.EqualFunc(old.Files, now.Files, func(a, b keptKnown) bool { return a.Stamp == b.Stamp && a.Sum == b.Sum }) {
			return nil, nil
		}
		var out bytes.Buffer
		err := gob.NewEncoder(&out).Encode(now)
		return out.Bytes(), err
	})
}

// keeper is the owner of the kept memory in its folder.
const keeper = "files"

// Recall is Keep for a command, which lives for a moment: the memory takes in what is kept in the file name of dir once
// it opened a few files. A command that reads the project then opens that one file, and not each of the project. The
// first call counts, and End ends it.
func (m *Memory) Recall(dir, name, top string, local []string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.place == nil {
		p := placeOf(dir, name, top, local)
		m.place, m.left = &p, few
	}
}

// End adds what a command read to what a daemon keeps, when the command opened more than a few files.
func (m *Memory) End() {
	m.mu.Lock()
	p, adds := m.place, m.took && m.grew > few
	m.mu.Unlock()
	if adds {
		_ = m.save(*p) // after an error the next command opens the files again
	}
}

// recall counts an open, and takes in the kept memory when it is time.
func (m *Memory) recall() bool {
	m.mu.Lock()
	p := m.place
	if m.left > 0 {
		m.left--
	} else {
		p = nil
	}
	now := p != nil && m.left == 0
	m.mu.Unlock()
	if !now {
		return false
	}
	b, err := p.box.Read(p.name)
	took := err == nil && len(m.load(b, p.top).Files) > 0
	m.mu.Lock()
	m.took = took
	m.mu.Unlock()
	return took
}

// Keep keeps the memory of the project at top in the file name of the folder dir, for the next start: it takes in what
// is there, and writes the file whole once the reads of a start are over, then at most every ten minutes, and at its
// stop. local are the paths that SE keeps on this machine only; they are not kept. A failed write costs the next start
// its reads.
func (m *Memory) Keep(dir, name, top string, local []string, c sio.Clock) (stop func()) {
	p := placeOf(dir, name, top, local)
	m.mu.Lock()
	m.place = &p
	m.mu.Unlock()
	if b, err := p.box.Read(name); err == nil {
		m.load(b, top)
	}
	size := func() int {
		m.mu.Lock()
		defer m.mu.Unlock()
		return m.grew
	}
	saved := size()
	save := func() {
		if n := size(); n != saved && m.save(p) == nil {
			saved = n
		}
	}
	end, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		var last time.Time
		for was := saved; ; {
			select {
			case <-end:
				save()
				return
			case <-c.After(keepPace):
			}
			now := size()
			if now == was && now != saved && (last.IsZero() || c.Now().Sub(last) >= keepRest) {
				save()
				last = c.Now()
			}
			was = now
		}
	}()
	return func() { close(end); <-done }
}

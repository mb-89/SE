package files

// This file is the memory of the process: the bytes of the project files that it read, each with the stamp that the
// file had. A read of a file with the same stamp opens nothing. On a machine whose virus scanner looks at each open,
// this is what makes SE fast. The disk stays the truth: each read asks for the stamp of the file, and Keep keeps the
// memory over a restart.
//
// A stamp can miss a change: a file that is written twice between two ticks of the file system's clock has the same
// time twice. So the bytes of a file that was read within a tick of its last change count for that read only, as
// Git's index has it (racy git).
//
// Two kinds of change that keep the size stay hidden. The first is one by a program that sets the old time back: on Linux
// it shows in the time of the change, on Windows it does not. The second is one through a memory map that is open
// already, on each system: the system can stamp the first write of a page, and none after it. Git's index goes by the same stamps, so git diff and git add of a file
// that they know miss these changes too. But a file that git read later than SE can be in a commit with bytes that SE
// did not see; the checks of another machine, such as the CI, see them.

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"se/internal/io/atwork"
	"slices"
	"strings"
	"sync"
	"time"

	sio "se/internal/io"
)

const (
	tick     = 50 * time.Millisecond  // more than a tick of the clock that stamps files: 10 ms on Linux, 16 ms on Windows
	coarse   = 2 * time.Second        // the tick of a file system that keeps whole seconds
	biggest  = 8 << 20                // a larger file is not remembered
	keepPace = 5 * time.Second        // how long no file enters before Keep takes the reads for over
	keepRest = 10 * time.Minute       // the least time between two writes of the kept memory
	loadWait = 250 * time.Millisecond // how long a read waits at a start for the kept memory: the sentinel reads too
	loadLong = 10 * time.Second       // the same for a patient reader (Patient)
	version  = 1                      // of the kept memory
	many     = 100                    // so many opened files are worth a write of the kept memory before that time
	few      = 10                     // the files that a process opens before it takes in the kept memory (Recall, again)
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
func (k Known) holds() bool { return k.young(k.At) < 0 }

// young gives how long after the time at a read of the file still does not stand for its stamp; negative when it does.
func (s Stamp) young(at int64) time.Duration {
	t := tick
	if s.Time%int64(time.Second) == 0 {
		t = coarse
	}
	return t - time.Duration(at-max(s.Time, s.Changed))
}

// Memory is the memory of one process. It is safe at the same time. A Real with none opens the file at each read.
type Memory struct {
	mu    sync.Mutex
	files map[string]Known // by the path on the disk
	grew  int              // how many files entered since the start
	grown chan struct{}    // closes at the next file that enters; nil: nobody waits for one
	place *place           // where it is kept (Keep, Recall)
	left  int              // how many files a command opens before it takes in what is kept there; 0: it did
	took  bool             // a command found something there
	loads map[string]*load // by the top folder: the kept memory that comes in (Keep)
	born  int64            // when the process started, in nanoseconds
	other map[string]any   // what another door keeps in this process (Beside)
	work  atwork.Work      // what the process does now
}

// load is a kept memory that comes in. Each channel closes when it is there, or when a read waited long enough.
type load struct {
	brief, long <-chan struct{}
	at          Stamp // of the kept memory that came in last, or that this process wrote
	opened      int   // the files that the process opened since it looked at that stamp
	place       place
	take        func(at Stamp) (came <-chan struct{}) // takes the kept memory in; the caller holds the lock
}

// NewMemory gives an empty memory: main makes the one of its process, and gives it to each Real.
func NewMemory() *Memory {
	return &Memory{files: map[string]Known{}, loads: map[string]*load{}, born: time.Now().UnixNano()}
}

// AtWork gives the sign of life of the process; nil for no memory.
func (m *Memory) AtWork() *atwork.Work {
	if m == nil {
		return nil
	}
	return &m.work
}

// Beside gives what another door keeps in this process under name. make makes it the first time; nil: the answer is nil
// then.
func (m *Memory) Beside(name string, make func() any) any {
	m.mu.Lock()
	defer m.mu.Unlock()
	if v, ok := m.other[name]; ok || make == nil {
		return v
	}
	if m.other == nil {
		m.other = map[string]any{}
	}
	m.other[name] = make()
	return m.other[name]
}

// Forget drops what the process remembers of the project at top, whose folder is gone, and what other doors keep of it: beside says
// of a name that they gave (Beside) whether it is of the project.
func (m *Memory) Forget(top string, beside func(name string) bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.loads, top)
	maps.DeleteFunc(m.files, func(full string, _ Known) bool { return strings.HasPrefix(full, top+string(filepath.Separator)) })
	maps.DeleteFunc(m.other, func(name string, _ any) bool { return beside(name) })
}

// Patient gives the files f for a reader that has time: it rather waits a moment than opens a file for nothing. It waits
// for the kept memory at a start, and for a file that changed just now.
func Patient(f sio.Files) sio.Files {
	r, ok := f.(Real)
	if !ok {
		return f
	}
	r.patient = true
	return r
}

// Hurried gives the files f for a reader in whose place an agent or a person waits, as after an edit: it opens a file that
// changed just now, and the next reader opens it once more.
func Hurried(f sio.Files) sio.Files {
	r, ok := f.(Real)
	if !ok {
		return f
	}
	r.patient = false
	return r
}

// place is where the memory of one project is kept.
type place struct {
	box            sio.Files
	dir, name, top string
	local          []string // the paths that SE keeps on this machine only: they are not kept
}

func placeOf(dir, name, top string, local []string) place {
	return place{box: Private(dir, map[string]string{name: keeper}), dir: dir, name: name, top: top, local: local}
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

// errNoFile says that a pipe or a device stands there, or a link to one: a read of it can wait for ever.
var errNoFile = errors.New("no regular file")

// read is readFile, and reads a pipe or a device too.
func (m *Memory) read(full string, patient bool) ([]byte, error) {
	b, err := m.readFile(full, patient)
	if errors.Is(err, errNoFile) {
		return ReadWhole(full)
	}
	return b, err
}

// readFile gives the bytes of the file at full: from the memory while its stamp is the same, else from the disk. A pipe or a device is
// errNoFile.
func (m *Memory) readFile(full string, patient bool) ([]byte, error) {
	at := time.Now().UnixNano() // before the stamp and the bytes: a change after it gives a new stamp
	s, ok, err := stamp(full)
	if errors.Is(err, fs.ErrNotExist) {
		m.mu.Lock()
		delete(m.files, full)
		m.mu.Unlock()
		return nil, err
	}
	if !ok {
		if fi, err := os.Stat(full); err == nil && !fi.Mode().IsRegular() && !fi.IsDir() { // else it is too large to keep, or the open says what is wrong
			return nil, errNoFile
		}
		return ReadWhole(full)
	}
	k, was := m.get(full)
	if !was && (m.await(full, patient) || m.recall()) {
		k, was = m.get(full)
	}
	if !was && m.again(full) && m.await(full, patient) {
		k, was = m.get(full)
	}
	if was && k.Stamp == s && k.holds() {
		return slices.Clone(k.Data), nil // the caller may write into its bytes
	}
	if rest := s.young(at); patient && rest >= 0 && rest <= tick {
		time.Sleep(rest + time.Millisecond)
		return m.readFile(full, false)
	}
	b, err := ReadWhole(full)
	if err == nil && int64(len(b)) == s.Size {
		m.mu.Lock()
		m.files[full] = Known{Stamp: s, At: at, Data: slices.Clone(b)}
		m.grow()
		m.mu.Unlock()
	}
	return b, err
}

// await waits for the kept memory of the project that holds full, and says whether there was one to wait for.
func (m *Memory) await(full string, patient bool) bool {
	m.mu.Lock()
	var in []load
	for top, l := range m.loads {
		if strings.HasPrefix(full, top+string(filepath.Separator)) {
			in = append(in, *l)
		}
	}
	m.mu.Unlock()
	for _, l := range in {
		if patient {
			<-l.long
		} else {
			<-l.brief
		}
	}
	return len(in) > 0
}

// again counts an open of a file that this daemon does not know. After a few it looks whether another process wrote the
// kept memory, and then takes that in: the daemon and its module host read the same files, each at its time.
func (m *Memory) again(full string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for top, l := range m.loads {
		if !strings.HasPrefix(full, top+string(filepath.Separator)) {
			continue
		}
		if l.opened++; l.opened < few {
			return false
		}
		l.opened = 0
		at := l.place.stamp()
		if at == l.at || at == (Stamp{}) {
			return false
		}
		l.take(at)
		return true
	}
	return false
}

// stamp gives the stamp of the kept memory; the zero one when there is none.
func (p place) stamp() Stamp {
	fi, err := os.Stat(filepath.Join(p.dir, p.name))
	if err != nil {
		return Stamp{}
	}
	return Stamp{Size: fi.Size(), Time: fi.ModTime().UnixNano()}
}

// shareMost is the most bytes of one share: it goes in a message of the hub, which holds 8 MB, as text.
const shareMost = 4 << 20

// Opened gives the files of f that this process opened itself, for Share.
func Opened(f sio.Files) (ps []string) {
	r, ok := f.(Real)
	if !ok || r.Memory == nil {
		return nil
	}
	r.Memory.mu.Lock()
	defer r.Memory.mu.Unlock()
	for full, k := range r.Memory.files {
		if rel, in := strings.CutPrefix(full, r.Root+string(filepath.Separator)); in && k.At >= r.Memory.born {
			ps = append(ps, filepath.ToSlash(rel))
		}
	}
	return ps
}

// Share gives what this process remembers of the files ps of f, for another process that reads them now (Learn): a file
// that changed is opened once on the machine, and not once in each process. It leaves out what no longer fits in a
// message; nil: nothing.
func Share(f sio.Files, ps []string) []byte {
	r, ok := f.(Real)
	if !ok || r.Memory == nil {
		return nil
	}
	out, size := map[string]Known{}, 0
	for _, p := range ps {
		if k, ok := r.Memory.get(r.full(p, repo)); ok && k.holds() {
			if size+len(k.Data) <= shareMost {
				out[p] = k
				size += len(k.Data)
			}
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
			r.Memory.grow()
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

// of gives what the memory holds of the project of p and is still so on the disk; ok is false when end closed first.
func (m *Memory) of(p place, end <-chan struct{}) (now kept, ok bool) {
	now = kept{Version: version, Top: p.top, Files: map[string]keptKnown{}}
	m.mu.Lock()
	all := maps.Clone(m.files)
	m.mu.Unlock()
	for full, k := range all {
		select {
		case <-end:
			return now, false
		default:
		}
		rel, in := strings.CutPrefix(full, p.top+string(filepath.Separator))
		if rel = filepath.ToSlash(rel); !in || !k.holds() || IsLocal(p.local, rel) || IsTemp(rel) || strings.HasPrefix(rel, ".git/") {
			continue
		}
		if s, ok, _ := stamp(full); ok && s == k.Stamp {
			now.Files[rel] = keptKnown{Known: k, Sum: sha256.Sum256(k.Data)}
		}
	}
	return now, true
}

// save writes what the memory holds of the project of p to its place, with what another process kept there. It writes
// nothing when that is there already, or when end closed. It holds the lock of the file for the write only: the look at
// each file can take long. Where others write all the time it gives up after a few tries: the memory only spares reads.
func (m *Memory) save(p place, end <-chan struct{}) error {
	for again, tries := true, 3; again && tries > 0; tries-- {
		b, err := p.box.Read(p.name)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return err
		}
		old := m.load(b, p.top)
		now, ok := m.of(p, end)
		if !ok || maps.EqualFunc(old.Files, now.Files, func(a, b keptKnown) bool { return a.Stamp == b.Stamp && a.Sum == b.Sum }) {
			return nil
		}
		var out bytes.Buffer
		if err := gob.NewEncoder(&out).Encode(now); err != nil {
			return err
		}
		err = p.box.Update(p.name, keeper, func(is []byte) ([]byte, error) {
			if again = !bytes.Equal(is, b); again { // another process wrote it meanwhile
				return nil, nil
			}
			p.sweep()
			return out.Bytes(), nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// sweep removes the temp files of a process that was killed in its save. The caller holds the lock of the kept memory, so
// no other process writes one now.
func (p place) sweep() {
	es, _ := os.ReadDir(p.dir)
	for _, e := range es {
		if IsTemp(e.Name()) && strings.HasPrefix(e.Name(), "."+p.name+TempMark) {
			_ = os.Remove(filepath.Join(p.dir, e.Name()))
		}
	}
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
		_ = m.save(*p, nil) // after an error the next command opens the files again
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

// worth says whether the kept memory is written again when this many files were opened since the last write, that long ago.
func worth(opened int, ago time.Duration) bool {
	return opened >= many || opened > 0 && ago >= keepRest
}

// grow counts a file that entered (m.mu held).
func (m *Memory) grow() {
	if m.grew++; m.grown != nil {
		close(m.grown)
		m.grown = nil
	}
}

// size gives how many files entered since the start, and a channel that closes when the next one does.
func (m *Memory) size() (int, <-chan struct{}) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.grown == nil {
		m.grown = make(chan struct{})
	}
	return m.grew, m.grown
}

// Keep keeps the memory of the project at top in the file name of the folder dir, for the next start. It takes in what is
// there in the background: a read waits a moment for it, then opens its file, so a rule starts also while a virus scanner
// holds the kept memory. It writes the file whole once the reads of a start are over, then when it is worth it. The stop
// writes nothing and waits for nothing: the next start opens the files that changed since the last write. local are the
// paths that SE keeps on this machine only; they are not kept.
func (m *Memory) Keep(dir, name, top string, local []string, c sio.Clock) (stop func()) {
	p := placeOf(dir, name, top, local)
	end := make(chan struct{})
	within := func(in <-chan struct{}, d time.Duration) <-chan struct{} {
		over, late := make(chan struct{}), c.After(d)
		go func() {
			defer close(over)
			select {
			case <-in:
			case <-end:
			case <-late:
			}
		}()
		return over
	}
	l := &load{place: p}
	l.take = func(at Stamp) <-chan struct{} {
		came := make(chan struct{})
		l.at, l.brief, l.long = at, within(came, loadWait), within(came, loadLong)
		go func() {
			defer close(came)
			at := p.stamp() // again: another process can have written since
			m.mu.Lock()
			l.at = at
			m.mu.Unlock()
			if b, err := p.box.Read(name); err == nil {
				m.load(b, top)
			}
		}()
		return came
	}
	m.mu.Lock()
	m.place, m.loads[top] = &p, l
	first, saved := l.take(p.stamp()), m.grew
	m.mu.Unlock()
	go func() {
		select {
		case <-first:
		case <-end:
			return
		}
		var last time.Time
		for was := saved; ; {
			if now, grown := m.size(); now == was && !worth(now-saved, keepPace) { // nothing to do until a file enters
				var rest <-chan time.Time
				if now > saved {
					rest = c.After(keepRest - c.Now().Sub(last))
				}
				select {
				case <-end:
					return
				case <-grown:
				case <-rest:
				}
			}
			select {
			case <-end:
				return
			case <-c.After(keepPace):
			}
			now, _ := m.size()
			if now == was && worth(now-saved, c.Now().Sub(last)) {
				if m.save(p, end) == nil { // a failed write costs the next start its reads
					saved = now
					m.mu.Lock()
					l.at = p.stamp()
					m.mu.Unlock()
				}
				last = c.Now()
			}
			was = now
		}
	}()
	return func() { close(end) }
}

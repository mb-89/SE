package hub

// Values in KV (HUB1.5, DEC-U73): every value of a workspace lives in one key-value bucket in the hub's memory,
// seeded with the defaults of contracts.json. A value outlives its writer while the hub runs; a stopped hub starts
// at the defaults. A resident that hands over to a new build gives it every bucket (dump and load).

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
)

// Bucket is one key-value bucket of the hub. Each key holds its last entry only.
type Bucket interface {
	// Get gives the entry of key and its revision; ErrNoKey when the bucket holds no such key.
	Get(key string) (data []byte, revision uint64, err error)
	// Put writes the entry of key and gives its revision.
	Put(key string, data []byte) (revision uint64, err error)
	// Under gives the entries whose key is key, a dot and one more part.
	Under(key string) (map[string][]byte, error)
	// Changing is the lock of the bucket for a change of more than one entry: all buses of a workspace share it.
	Changing() sync.Locker
	// Delete removes key.
	Delete(key string) error
	// Keys gives the keys the bucket holds.
	Keys() ([]string, error)
	// Watch calls fn with each entry put on key after the call, once and in order. A delete is not delivered.
	Watch(key string, fn func(data []byte)) (stop func(), err error)
}

// ErrNoKey is the error of Bucket.Get for a key the bucket does not hold.
var ErrNoKey = errors.New("the bucket holds no such key")

// seedKey holds the hash of the defaults the bucket was seeded with. A standard name never starts with _.
const seedKey = "_seed"

// BucketName gives the name of the value bucket of workspace (V3): the name keeps the workspaces apart.
func BucketName(workspace string) string { return "values_" + workspace }

// seedHash gives the hash of the contracts and the defaults: changed contracts give another hash (V5, V6). So a
// written value in a bucket was checked by its writer with the contracts of each bus that reads it.
func seedHash(contracts string, defaults map[string]json.RawMessage) string {
	b, _ := json.Marshal(defaults) // map keys are sorted
	sum := sha256.Sum256(append([]byte(contracts+"\n"), b...))
	return hex.EncodeToString(sum[:])
}

// defaultEntry gives the seed entry of a value: {"default": <its default in contracts.json>}.
func defaultEntry(raw json.RawMessage) []byte {
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = json.RawMessage("{}")
	}
	b, _ := json.Marshal(map[string]json.RawMessage{"default": raw})
	return b
}

// written says whether an entry is a write (a JSON list of messages), not a seed entry.
func written(data []byte) bool {
	t := bytes.TrimSpace(data)
	return len(t) > 0 && t[0] == '['
}

// seed fills the bucket with the defaults (V5). When _seed holds the hash (seedHash), it does nothing. Else
// it puts every default, also over a written value (V6), deletes the keys that are no value, and writes _seed last.
func seed(bk Bucket, contracts string, defaults map[string]json.RawMessage) error {
	hash := seedHash(contracts, defaults)
	if got, _, err := bk.Get(seedKey); err == nil && string(got) == hash {
		return nil
	} else if err != nil && !errors.Is(err, ErrNoKey) {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(defaults)) {
		if _, err := bk.Put(name, defaultEntry(defaults[name])); err != nil {
			return err
		}
	}
	keys, err := bk.Keys()
	if err != nil {
		return err
	}
	for _, k := range keys {
		if _, ok := defaults[k]; !ok && k != seedKey {
			if err := bk.Delete(k); err != nil {
				return err
			}
		}
	}
	_, err = bk.Put(seedKey, []byte(hash))
	return err
}

// memBuckets are the buckets of a router.
type memBuckets struct {
	mu     sync.Mutex
	m      map[string]*memBucket
	queued bool // each watcher gets the writes in a goroutine of its own (newQueued)
}

// get gives the bucket name, made on first use.
func (b *memBuckets) get(name string) *memBucket {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m == nil {
		b.m = map[string]*memBucket{}
	}
	if b.m[name] == nil {
		b.m[name] = &memBucket{entries: map[string][]byte{}, watchers: map[string][]*memWatcher{}, queued: b.queued}
	}
	return b.m[name]
}

// dump gives the entries of every bucket.
func (b *memBuckets) dump() map[string]map[string][]byte {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := map[string]map[string][]byte{}
	for name, bk := range b.m {
		bk.mu.Lock()
		out[name] = maps.Clone(bk.entries)
		bk.mu.Unlock()
	}
	return out
}

// load fills the buckets with the entries of a dump, before any bus is open.
func (b *memBuckets) load(d map[string]map[string][]byte) {
	for name, entries := range d {
		maps.Copy(b.get(name).entries, entries)
	}
}

// memBucket is a bucket in memory. Watchers get the puts in their order.
type memBucket struct {
	mu       sync.Mutex
	rev      uint64
	revs     map[string]uint64
	entries  map[string][]byte
	watchers map[string][]*memWatcher
	queued   bool
	changing sync.Mutex
}

// memWatcher is one watch. With a queue, its puts wait there for the goroutine that hands them to fn.
type memWatcher struct {
	fn    func([]byte)
	queue [][]byte      // guarded by the bucket's mu
	wake  chan struct{} // nil: fn runs in the writer's goroutine
}

// memView is a bucket in memory as one connection sees it: open checks the connection before each use, and done is
// closed with it.
type memView struct {
	b    *memBucket
	open func() error
	done <-chan struct{}
}

func (v memView) Get(key string) ([]byte, uint64, error) {
	if err := v.open(); err != nil {
		return nil, 0, err
	}
	v.b.mu.Lock()
	defer v.b.mu.Unlock()
	e, ok := v.b.entries[key]
	if !ok {
		return nil, 0, ErrNoKey
	}
	return slices.Clone(e), v.b.revs[key], nil
}

func (v memView) Put(key string, data []byte) (uint64, error) {
	if err := v.open(); err != nil {
		return 0, err
	}
	v.b.mu.Lock()
	v.b.rev++
	rev := v.b.rev
	if v.b.revs == nil {
		v.b.revs = map[string]uint64{}
	}
	v.b.revs[key], v.b.entries[key] = rev, slices.Clone(data)
	var now []*memWatcher
	for _, w := range v.b.watchers[key] {
		if w.wake == nil {
			now = append(now, w)
			continue
		}
		w.queue = append(w.queue, slices.Clone(data))
		select {
		case w.wake <- struct{}{}:
		default: // it is awake already, and takes the whole queue
		}
	}
	v.b.mu.Unlock()
	for _, w := range now {
		w.fn(slices.Clone(data))
	}
	return rev, nil
}

func (v memView) Delete(key string) error {
	if err := v.open(); err != nil {
		return err
	}
	v.b.mu.Lock()
	defer v.b.mu.Unlock()
	delete(v.b.entries, key)
	return nil
}

func (v memView) Keys() ([]string, error) {
	if err := v.open(); err != nil {
		return nil, err
	}
	v.b.mu.Lock()
	defer v.b.mu.Unlock()
	return slices.Sorted(maps.Keys(v.b.entries)), nil
}

func (v memView) Changing() sync.Locker { return &v.b.changing }

func (v memView) Under(key string) (map[string][]byte, error) {
	if err := v.open(); err != nil {
		return nil, err
	}
	v.b.mu.Lock()
	defer v.b.mu.Unlock()
	out := map[string][]byte{}
	for k, e := range v.b.entries {
		if strings.HasPrefix(k, key+".") {
			out[k] = slices.Clone(e)
		}
	}
	return out, nil
}

func (v memView) Watch(key string, fn func([]byte)) (func(), error) {
	if err := v.open(); err != nil {
		return nil, err
	}
	w := &memWatcher{fn: func(data []byte) {
		if v.open() == nil { // a closed connection gets nothing more
			fn(data)
		}
	}}
	stopped := make(chan struct{})
	if v.b.queued {
		w.wake = make(chan struct{}, 1)
		go v.b.deliver(w, stopped, v.done)
	}
	v.b.mu.Lock()
	v.b.watchers[key] = append(v.b.watchers[key], w)
	v.b.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() { close(stopped) })
		v.b.unwatch(key, w)
	}, nil
}

// unwatch removes the watcher w of key.
func (b *memBucket) unwatch(key string, w *memWatcher) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.watchers[key] = slices.DeleteFunc(b.watchers[key], func(x *memWatcher) bool { return x == w })
}

// deliver hands the queue of w to its fn, in order, until the watch or its connection ends.
func (b *memBucket) deliver(w *memWatcher, stopped, closed <-chan struct{}) {
	for {
		select {
		case <-stopped:
			return
		case <-closed:
			return
		case <-w.wake:
		}
		b.mu.Lock()
		q := w.queue
		w.queue = nil
		b.mu.Unlock()
		for _, data := range q {
			w.fn(data)
		}
	}
}

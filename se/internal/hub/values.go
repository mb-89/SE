package hub

// Values in KV (HUB1.5, DEC-U73): every value of a workspace lives in one key-value bucket in the hub's memory,
// seeded with the defaults of contracts.json. A value outlives its writer while the hub runs; a stopped hub starts
// at the defaults. The real hub keeps the bucket in JetStream (real.go); the fake machine and the static router keep
// it in memory here.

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
	// Swap is Put while the entry of key still has the revision rev; ErrMoved when another write came first.
	Swap(key string, data []byte, rev uint64) (revision uint64, err error)
	// Under gives the entries whose key is key, a dot and one more part.
	Under(key string) (map[string][]byte, error)
	// All gives every entry of the bucket.
	All() (map[string][]byte, error)
	// Delete removes key.
	Delete(key string) error
	// Keys gives the keys the bucket holds.
	Keys() ([]string, error)
	// Watch calls fn with each entry put on key after the call, once and in order. A delete is not delivered.
	Watch(key string, fn func(data []byte)) (stop func(), err error)
}

// ErrNoKey is the error of Bucket.Get for a key the bucket does not hold.
var ErrNoKey = errors.New("the bucket holds no such key")

// ErrMoved is the error of Bucket.Swap when the entry has another revision.
var ErrMoved = errors.New("another writer wrote the key")

// seedKey holds the seed of the bucket: the hash of the defaults it was seeded with, then the hash of the contracts of
// each bus that opened it, or mixed for several builds. A standard name never starts with _.
const (
	seedKey = "_seed"
	mixed   = "mixed"
)

// BucketName gives the name of the value bucket of workspace (V3): the workspace keeps buckets apart also where
// there are no accounts (the static router).
func BucketName(workspace string) string { return "values_" + workspace }

// seedOf gives the seed of a bucket for the defaults: changed defaults give another hash (V5, V6).
func seedOf(defaults map[string]json.RawMessage, contracts string) string {
	b, _ := json.Marshal(defaults) // map keys are sorted
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]) + " " + contracts
}

// sameDefaults says whether two seeds are of the same defaults.
func sameDefaults(a, b string) bool {
	x, _, _ := strings.Cut(a, " ")
	y, _, _ := strings.Cut(b, " ")
	return x == y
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

// seed fills the bucket with the defaults (V5). When it was seeded with the same defaults, it keeps each value: another
// build may use the same bucket, and only the seed then says so. Else it puts every default, also over a written value
// (V6), deletes the keys that are no value, and writes the seed last.
func seed(bk Bucket, contracts string, defaults map[string]json.RawMessage) error {
	b, _, err := bk.Get(seedKey)
	if err != nil && !errors.Is(err, ErrNoKey) {
		return err
	}
	was, now := string(b), seedOf(defaults, contracts)
	if was == now {
		return nil
	}
	if was != "" {
		now = seedOf(defaults, mixed)
	}
	if sameDefaults(was, now) {
		if was != now {
			_, err = bk.Put(seedKey, []byte(now))
		}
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
	_, err = bk.Put(seedKey, []byte(now))
	return err
}

// memBuckets are the buckets of a hub in memory: the fake hub's and the static router's.
type memBuckets struct {
	mu sync.Mutex
	m  map[string]*memBucket
}

// get gives the bucket name, made on first use.
func (b *memBuckets) get(name string) *memBucket {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.m == nil {
		b.m = map[string]*memBucket{}
	}
	if b.m[name] == nil {
		b.m[name] = &memBucket{entries: map[string]memEntry{}, watchers: map[string][]*memWatcher{}}
	}
	return b.m[name]
}

// memBucket is a bucket in memory. Watchers are called at once, in the order of the puts.
type memBucket struct {
	mu       sync.Mutex
	rev      uint64
	entries  map[string]memEntry
	watchers map[string][]*memWatcher
}

type memEntry struct {
	data []byte
	rev  uint64
}

type memWatcher struct{ fn func([]byte) }

// memView is a bucket in memory as one connection sees it: open checks the connection before each use.
type memView struct {
	b    *memBucket
	open func() error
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
	return slices.Clone(e.data), e.rev, nil
}

func (v memView) Put(key string, data []byte) (uint64, error) { return v.put(key, data, nil) }

func (v memView) Swap(key string, data []byte, rev uint64) (uint64, error) {
	return v.put(key, data, &rev)
}

// put writes the entry of key; with was, only while the entry has that revision.
func (v memView) put(key string, data []byte, was *uint64) (uint64, error) {
	if err := v.open(); err != nil {
		return 0, err
	}
	v.b.mu.Lock()
	if was != nil && v.b.entries[key].rev != *was {
		v.b.mu.Unlock()
		return 0, ErrMoved
	}
	v.b.rev++
	rev := v.b.rev
	v.b.entries[key] = memEntry{data: slices.Clone(data), rev: rev}
	ws := slices.Clone(v.b.watchers[key])
	v.b.mu.Unlock()
	for _, w := range ws {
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
	keys := make([]string, 0, len(v.b.entries))
	for k := range v.b.entries {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys, nil
}

func (v memView) Under(key string) (map[string][]byte, error) {
	if err := v.open(); err != nil {
		return nil, err
	}
	v.b.mu.Lock()
	defer v.b.mu.Unlock()
	out := map[string][]byte{}
	for k, e := range v.b.entries {
		if strings.HasPrefix(k, key+".") {
			out[k] = slices.Clone(e.data)
		}
	}
	return out, nil
}

func (v memView) All() (map[string][]byte, error) {
	if err := v.open(); err != nil {
		return nil, err
	}
	v.b.mu.Lock()
	defer v.b.mu.Unlock()
	out := map[string][]byte{}
	for k, e := range v.b.entries {
		out[k] = slices.Clone(e.data)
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
	v.b.mu.Lock()
	v.b.watchers[key] = append(v.b.watchers[key], w)
	v.b.mu.Unlock()
	return func() {
		v.b.mu.Lock()
		defer v.b.mu.Unlock()
		v.b.watchers[key] = slices.DeleteFunc(v.b.watchers[key], func(x *memWatcher) bool { return x == w })
	}, nil
}

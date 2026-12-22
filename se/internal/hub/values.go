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

// seedKey holds the hash of the defaults the bucket was seeded with. A standard name never starts with _.
const seedKey = "_seed"

// BucketName gives the name of the value bucket of workspace (V3): the workspace keeps buckets apart also where
// there are no accounts (the static router).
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

func (v memView) Put(key string, data []byte) (uint64, error) {
	if err := v.open(); err != nil {
		return 0, err
	}
	v.b.mu.Lock()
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

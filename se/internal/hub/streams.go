package hub

// Streams in JetStream (LOG1.4, DEC-U73): the log of a workspace is one stream with a subject per session, kept on
// disk. A stream and a bucket choose their storage: values stay in memory, records (the log, the local notes) go to
// the disk. The real hub keeps them in JetStream (real.go); the fake machine and the static router keep them in
// memory here, and the fake machine keeps those of file storage across a stopped hub.

import (
	"errors"
	"slices"
	"sync"
)

// Storage says where a stream or a bucket keeps its entries.
type Storage int

const (
	// Memory entries are gone when the hub stops (the values, DEC-U73).
	Memory Storage = iota
	// File entries are kept on disk and outlive a stopped hub (the log and the local notes).
	File
)

// StreamLimits are the limits of a stream. MaxBytes above 0 limits the bytes of its entries: when they pass it, the
// oldest entries go. 0 means no limit. There is never an age limit.
type StreamLimits struct{ MaxBytes int64 }

// Stream is one stream of the hub: an ordered record of entries, each on a subject.
type Stream interface {
	// Append adds data on subject, waits until the hub keeps it, and gives its sequence number.
	Append(subject, data string) (seq uint64, err error)
	// Read calls fn with the data of each entry on subject, from the first to the last that the stream held when
	// Read was called, in order. fn gets no entry that came later. A stop of fn's error ends the read with it.
	Read(subject string, fn func(data string) error) error
}

// memStreams are the streams of one place in memory, by account and name.
type memStreams struct {
	mu sync.Mutex
	m  map[string]*memStream
}

// get gives the stream name, made on first use; a later call sets the limits again.
func (s *memStreams) get(name string, l StreamLimits) *memStream {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string]*memStream{}
	}
	if s.m[name] == nil {
		s.m[name] = &memStream{}
	}
	st := s.m[name]
	st.mu.Lock()
	st.limit = l.MaxBytes
	st.mu.Unlock()
	return st
}

// memDisk is what the fake machine keeps on its disk: the file storage of buckets and streams. A router made without
// one has its own, and loses it with the router.
type memDisk struct {
	buckets memBuckets
	streams memStreams
}

// memStream is a stream in memory.
type memStream struct {
	mu    sync.Mutex
	limit int64
	size  int64
	seq   uint64
	msgs  []memMsg
}

type memMsg struct {
	subject, data string
}

// memStreamView is a stream in memory as one connection sees it: open checks the connection before each use.
type memStreamView struct {
	s    *memStream
	open func() error
}

func (v memStreamView) Append(subject, data string) (uint64, error) {
	if err := v.open(); err != nil {
		return 0, err
	}
	if subject == "" {
		return 0, errors.New("a stream entry needs a subject")
	}
	v.s.mu.Lock()
	defer v.s.mu.Unlock()
	v.s.seq++
	v.s.msgs = append(v.s.msgs, memMsg{subject, data})
	v.s.size += int64(len(data))
	for v.s.limit > 0 && v.s.size > v.s.limit && len(v.s.msgs) > 1 {
		v.s.size -= int64(len(v.s.msgs[0].data))
		v.s.msgs = v.s.msgs[1:]
	}
	return v.s.seq, nil
}

func (v memStreamView) Read(subject string, fn func(string) error) error {
	if err := v.open(); err != nil {
		return err
	}
	v.s.mu.Lock()
	msgs := slices.Clone(v.s.msgs)
	v.s.mu.Unlock()
	for _, m := range msgs {
		if m.subject != subject {
			continue
		}
		if err := fn(m.data); err != nil {
			return err
		}
	}
	return nil
}

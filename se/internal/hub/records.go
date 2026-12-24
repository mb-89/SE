package hub

import (
	"errors"
	"maps"
	"strings"
	"sync"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/module"
)

// The hub's side of the records of a workspace (sio.Recorder, LOG1.4): only the daemon reaches the disk of JetStream, so a
// part of another program asks it for each operation (module.OpRecord).

// Bucket opens the bucket of n on the disk of the workspace.
func (k keptBus) Bucket(_ string, n sio.RecordNames) (sio.Bucket, error) {
	if strings.HasPrefix(n.Bucket, BucketName("")) {
		return nil, refused(errid.HubNameUnbound, "a module asked for the bucket "+n.Bucket+" of the values", "a module keeps its records in a bucket of its own",
			"write a value through its port")
	}
	return k.b.conn.Bucket(n.Bucket, File)
}

// Stream opens the stream of n on the disk of the workspace.
func (k keptBus) Stream(_ string, n sio.RecordNames) (sio.Stream, error) {
	return k.b.conn.Stream(n.Stream, n.Subjects, StreamLimits{MaxBytes: n.MaxBytes})
}

// openRecords are the buckets and streams that the programs of parts opened, by workspace and name.
type openRecords struct {
	mu      sync.Mutex
	buckets map[string]sio.Bucket
	streams map[string]sio.Stream
}

// drop forgets what is open in the workspace ws: its connection ends with it.
func (r *openRecords) drop(ws string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	of := func(key string) bool { return strings.HasPrefix(key, ws+" ") }
	maps.DeleteFunc(r.buckets, func(key string, _ sio.Bucket) bool { return of(key) })
	maps.DeleteFunc(r.streams, func(key string, _ sio.Stream) bool { return of(key) })
}

// linesSize is about how many bytes of lines one message of a read has.
const linesSize = 256 << 10

// record does the operation o on the records of the workspace ws of h.
func (f *forward) record(ws string, o module.Op, h sio.Hub) (module.OpReply, error) {
	rec, ok := h.(sio.Recorder)
	if !ok || o.Records == nil {
		return module.OpReply{}, errors.New("no records here")
	}
	if n := o.Records; n.Bucket != "" {
		b, err := once(&f.records.mu, &f.records.buckets, ws+" "+n.Bucket, func() (sio.Bucket, error) { return rec.Bucket(o.Instance, *n) })
		if err != nil {
			return module.OpReply{}, err
		}
		var r module.OpReply
		switch o.Name {
		case module.RecordGet:
			r.Data, r.Number, err = b.Get(o.Key)
		case module.RecordPut:
			r.Number, err = b.Put(o.Key, o.Data)
		case module.RecordDelete:
			err = b.Delete(o.Key)
		case module.RecordKeys:
			r.Keys, err = b.Keys()
		}
		if errors.Is(err, sio.ErrNoKey) {
			return module.OpReply{None: true}, nil
		}
		return r, err
	}
	s, err := once(&f.records.mu, &f.records.streams, ws+" "+o.Records.Stream, func() (sio.Stream, error) { return rec.Stream(o.Instance, *o.Records) })
	if err != nil {
		return module.OpReply{}, err
	}
	switch o.Name {
	case module.RecordAppend:
		n, err := s.Append(o.Key, string(o.Data))
		return module.OpReply{Number: n}, err
	case module.RecordRead:
		go f.lines(s, o.Key, o.ID)
	}
	return module.OpReply{}, nil
}

// lines sends the lines of the stream s on subject to the reader id.
func (f *forward) lines(s sio.Stream, subject, id string) {
	var out module.Lines
	size := 0
	send := func() {
		_ = f.conn.Publish(module.EventSubject(id), mustJSON(out))
		out, size = module.Lines{}, 0
	}
	err := s.Read(subject, func(line string) error {
		out.Lines, size = append(out.Lines, line), size+len(line)
		if size >= linesSize {
			send()
		}
		return nil
	})
	out.End = true
	if err != nil {
		out.Error = err.Error()
	}
	send()
}

// once gives the entry key of m, which open makes once.
func once[T any](mu *sync.Mutex, m *map[string]T, key string, open func() (T, error)) (T, error) {
	mu.Lock()
	defer mu.Unlock()
	if x, ok := (*m)[key]; ok {
		return x, nil
	}
	x, err := open()
	if err == nil {
		if *m == nil {
			*m = map[string]T{}
		}
		(*m)[key] = x
	}
	return x, err
}

package module

import (
	"encoding/json"
	"errors"
	"sync"

	"se/internal/io/clock"
	sio "se/internal/io/port"
)

// The records of a workspace (sio.Recorder) through the forwarded subjects: the module host reaches no workspace account,
// so the hub does each operation.

// Bucket opens the bucket of n.
func (h remoteHub) Bucket(instance string, n sio.RecordNames) (sio.Bucket, error) {
	r := remoteRecords{remotePort{r: h.r, ws: h.ws, instance: instance}, sio.RecordNames{Bucket: n.Bucket}}
	_, err := r.op(Op{Name: RecordOpen})
	return r, err
}

// Stream opens the stream of n.
func (h remoteHub) Stream(instance string, n sio.RecordNames) (sio.Stream, error) {
	n.Bucket = ""
	r := remoteRecords{remotePort{r: h.r, ws: h.ws, instance: instance}, n}
	_, err := r.op(Op{Name: RecordOpen})
	return r, err
}

// remoteRecords is a bucket or a stream of a workspace.
type remoteRecords struct {
	p remotePort
	n sio.RecordNames
}

func (r remoteRecords) op(o Op) (OpReply, error) {
	o.Records = &r.n
	return r.p.do(OpRecord, o)
}

func (r remoteRecords) Get(key string) ([]byte, uint64, error) {
	a, err := r.op(Op{Name: RecordGet, Key: key})
	return a.Data, a.Number, err
}

func (r remoteRecords) Put(key string, data []byte) (uint64, error) {
	a, err := r.op(Op{Name: RecordPut, Key: key, Data: data})
	return a.Number, err
}

func (r remoteRecords) Delete(key string) error {
	_, err := r.op(Op{Name: RecordDelete, Key: key})
	return err
}

func (r remoteRecords) Keys() ([]string, error) {
	a, err := r.op(Op{Name: RecordKeys})
	return a.Keys, err
}

func (r remoteRecords) Append(subject, data string) (uint64, error) {
	a, err := r.op(Op{Name: RecordAppend, Key: subject, Data: []byte(data)})
	return a.Number, err
}

// Read gets the lines in pieces, for all of them do not fit in one message.
func (r remoteRecords) Read(subject string, fn func(data string) error) error {
	id := r.p.r.newID()
	var mu sync.Mutex
	var got []Lines
	more := make(chan struct{}, 1)
	stop, err := r.p.r.l.Subscribe(EventSubject(id), func(b []byte) []byte {
		var l Lines
		if err := json.Unmarshal(b, &l); err != nil {
			l = Lines{End: true, Error: err.Error()}
		}
		mu.Lock()
		got = append(got, l)
		mu.Unlock()
		select {
		case more <- struct{}{}:
		default:
		}
		return nil
	})
	if err != nil {
		return err
	}
	defer stop()
	if _, err := r.op(Op{Name: RecordRead, Key: subject, ID: id}); err != nil {
		return err
	}
	for {
		mu.Lock()
		ls := got
		got = nil
		mu.Unlock()
		for _, l := range ls {
			for _, line := range l.Lines {
				if err := fn(line); err != nil {
					return err
				}
			}
			if l.Error != "" {
				return errors.New(l.Error)
			}
			if l.End {
				return nil
			}
		}
		if len(ls) == 0 && !waits(more) {
			return errors.New("the hub gives no more lines")
		}
	}
}

// waits waits for more as long as for an answer of the hub, and says whether it came.
func waits(more <-chan struct{}) bool {
	select {
	case <-more:
		return true
	case <-clock.Real{}.After(HostWait):
		return false
	}
}

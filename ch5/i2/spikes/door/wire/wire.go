// Package wire is the door's frame: a 4-byte big-endian length and one JSON envelope. The same envelope goes
// over the socket, as the body of an HTTP call, and as the data of a NATS message.
package wire

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"time"
)

// Envelope is what the door gives the host: one request, one answer, or one event.
type Envelope struct {
	ID    uint64          `json:"id,omitempty"`
	Kind  string          `json:"kind"` // request, answer, refused, sub, event
	Ws    string          `json:"ws,omitempty"`
	Name  string          `json:"name"`
	Token string          `json:"token,omitempty"`
	Sent  int64           `json:"sent,omitempty"` // UnixNano at the sender, for event latency
	Body  json.RawMessage `json:"body,omitempty"`
}

// MaxFrame bounds one frame, as the hub's MaxPayload (8 MiB).
const MaxFrame = 8 << 20

func Write(w io.Writer, e *Envelope) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	buf := make([]byte, 4+len(b))
	binary.BigEndian.PutUint32(buf, uint32(len(b)))
	copy(buf[4:], b)
	_, err = w.Write(buf)
	return err
}

func Read(r io.Reader, e *Envelope) error {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return err
	}
	n := binary.BigEndian.Uint32(h[:])
	if n > MaxFrame {
		return errors.New("frame too large")
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return err
	}
	return json.Unmarshal(b, e)
}

// Handle is the host's side: one request envelope in, one answer out. The spike's host decodes the body and
// encodes it again, as the hub's strict decode does, so each transport pays the same JSON work.
func Handle(in *Envelope) *Envelope {
	var v any
	if err := json.Unmarshal(in.Body, &v); err != nil {
		return &Envelope{ID: in.ID, Kind: "refused", Name: in.Name, Body: json.RawMessage(`"bad body"`)}
	}
	b, _ := json.Marshal(v)
	return &Envelope{ID: in.ID, Kind: "answer", Name: in.Name, Body: b}
}

// Now is the event stamp.
func Now() int64 { return time.Now().UnixNano() }

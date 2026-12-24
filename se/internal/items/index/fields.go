package index

// This file gives the findings on the fields of an item (PS2.2, F44.d) and holds the writer of findings/items. The gate of
// the documents finds what is wrong (sedoc.Service.CheckItem, SET1.5).

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"sync"

	"se/internal/api"
	sio "se/internal/io"
	"se/internal/items"
	"se/internal/msg"
	"se/internal/settings"
)

// union is the writer of findings/items. It holds the findings in parts and writes their union, sorted by
// id, when the union changed. It writes nothing before the first Set: until then the hub gives the default,
// unknown. Its calls are safe at the same time.
type union struct {
	port sio.HubPort

	mu    sync.Mutex
	parts map[string][]msg.Finding
	last  string // the union of the last write, as JSON; "" before the first write
	n     int    // the writes so far, for the tests
}

func newUnion(p sio.HubPort) *union {
	r := &union{port: p, parts: map[string][]msg.Finding{}}
	_, _ = p.Watch(settings.Name, func(sio.Value) { // the person sets a level: the findings follow
		r.mu.Lock()
		defer r.mu.Unlock()
		if len(r.parts) > 0 {
			_ = r.write()
		}
	})
	return r
}

// Set replaces a part and writes the value when the union changed. A failed write is written again at the next Set.
func (r *union) Set(part string, fs []msg.Finding) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.parts[part] = slices.Clone(fs)
	return r.write()
}

// mostFindings is how many bytes of findings a write takes: the hub carries 8 MB in one message, and it adds its stamps to each.
const mostFindings = 4 << 20

// bounded gives as many of ms as a write takes, and their JSON. Where some are left out, one finding more says so: the
// items must not go without an index because their findings are too many.
func bounded(ms []msg.Message) ([]msg.Message, []byte, error) {
	size, all := 0, len(ms)
	for i, m := range ms {
		b, err := json.Marshal(m)
		if err != nil {
			return nil, nil, err
		}
		if size += len(b) + 1; size > mostFindings {
			f := items.NewFinding(items.RuleTooMany, items.RuleTooMany+"@", "", fmt.Sprintf("the items have %d findings, and SE shows the first %d", all, i),
				"the findings of the items fit into one message", "repair those that are shown; the others come then")
			f.Severity = "warning"
			ms = append(ms[:i:i], &f)
			break
		}
	}
	b, err := json.Marshal(ms)
	return ms, b, err
}

// write writes the union, at the levels that the person set, when it changed.
func (r *union) write() error {
	levels, _ := r.port.Read(settings.Name) // not to be read: the levels as they were found
	byID := map[string]msg.Finding{}
	for _, p := range slices.Sorted(maps.Keys(r.parts)) {
		for _, f := range api.Leveled(r.parts[p], levels) {
			if _, ok := byID[f.ID]; !ok {
				byID[f.ID] = f
			}
		}
	}
	ms := make([]msg.Message, 0, len(byID))
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		f := byID[id]
		ms = append(ms, &f)
	}
	ms, b, err := bounded(ms)
	if err != nil {
		return err
	}
	if r.last == string(b) {
		return nil
	}
	if err := r.port.Write(FindingsName, ms...); err != nil {
		return err
	}
	r.last = string(b)
	r.n++
	return nil
}

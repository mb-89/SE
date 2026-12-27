package contracts

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"se/internal/msg"
)

// View gives the concrete view of the contracts as JSON: the names with their examples and error cases, as `cue export`
// writes them. A family stands as its members, each with the examples that its writer writes. The scripts of chapter 6
// read it; no copy of it is kept (MSG1.4).
func View(s Source) ([]byte, error) {
	var values map[string]json.RawMessage
	if err := json.Unmarshal(s.doc["values"], &values); err != nil {
		return nil, err
	}
	for n, raw := range values {
		if !msg.IsFamily(n) {
			continue
		}
		delete(values, n)
		for _, m := range s.Wiring.Members(n) {
			var v map[string]json.RawMessage
			if err := json.Unmarshal(raw, &v); err != nil {
				return nil, err
			}
			var ex keyed[json.RawMessage]
			if v["examples"] != nil {
				if err := json.Unmarshal(v["examples"], &ex); err != nil {
					return nil, err
				}
			}
			mine := keyed[json.RawMessage]{Vals: ex.Vals}
			for _, k := range ex.Keys {
				var e Example
				if err := json.Unmarshal(ex.Vals[k], &e); err != nil {
					return nil, err
				}
				if e.Member == m {
					mine.Keys = append(mine.Keys, k)
				}
			}
			var err error
			if v["examples"], err = mine.MarshalJSON(); err != nil {
				return nil, err
			}
			if values[m], err = json.Marshal(v); err != nil {
				return nil, err
			}
		}
	}
	doc := maps.Clone(s.doc)
	var err error
	if doc["values"], err = json.Marshal(values); err != nil {
		return nil, err
	}
	b, err := json.Marshal(doc)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := json.Indent(&out, b, "", "    "); err != nil {
		return nil, err
	}
	out.WriteByte('\n')
	return out.Bytes(), nil
}

// MarshalJSON writes the object with its keys in their order.
func (k keyed[V]) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, n := range k.Keys {
		if i > 0 {
			b.WriteByte(',')
		}
		key, err := json.Marshal(n)
		if err != nil {
			return nil, err
		}
		v, err := json.Marshal(k.Vals[n])
		if err != nil {
			return nil, err
		}
		b.Write(key)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// names gives the names of s with no family: a family stands as its members.
func (s Source) names() []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(s.Contracts)), msg.IsFamily)
}

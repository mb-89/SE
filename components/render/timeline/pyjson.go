package timeline

import "se/components/render/pyjson"

// The Timeline reads and writes JSON as Python's json module does (se/components/render/pyjson), so
// the Go build writes the bytes timeline.py wrote.

// Member is one key of an Object and its value.
type Member = pyjson.Pair

// Object is a JSON object with its keys in order.
type Object = pyjson.Object

// object builds an Object from its keys and values in turn.
func object(pairs ...any) Object {
	o := make(Object, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		o = append(o, Member{Key: pairs[i].(string), Value: pairs[i+1]})
	}
	return o
}

var (
	// compact is json.dumps(value, ensure_ascii=False), as the frontmatter writes its values.
	compact = pyjson.Options{}
	// compactASCII is json.dumps(value), as the obs core configuration is written.
	compactASCII = pyjson.Options{ASCII: true}
	// indented is json.dumps(value, indent=1), as the snapshot and the base fence are written.
	indented = pyjson.Options{Indent: 1, ASCII: true}
)

// dumps writes v as Python's json.dumps writes it with the options f.
func dumps(v any, f pyjson.Options) string { return pyjson.Dumps(v, f) }

// loads reads JSON text as Python's json.loads does (pyjson.Decode).
func loads(data []byte) (any, error) { return pyjson.Decode(string(data)) }

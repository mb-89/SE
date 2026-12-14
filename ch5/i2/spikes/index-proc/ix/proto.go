package ix

import "encoding/json"

// Request is one query or update. The same JSON goes to a wasm module and over the unix socket.
type Request struct {
	Op   string `json:"op"`             // id, kind, back, search, put, len
	Arg  string `json:"arg,omitempty"`  // the id, kind, path or text
	Data []byte `json:"data,omitempty"` // put: the new bytes of the file at Arg (wasm); the process reads the file
}

type Response struct {
	Entry *Entry   `json:"entry,omitempty"`
	Paths []string `json:"paths,omitempty"`
	Links []Link   `json:"links,omitempty"`
	N     int      `json:"n,omitempty"`
	Err   string   `json:"err,omitempty"`
}

// Handle answers one request on x. read gives the bytes of a path for put when Data is empty.
func Handle(x *Index, in []byte, read func(string) ([]byte, error)) []byte {
	var q Request
	var r Response
	if err := json.Unmarshal(in, &q); err != nil {
		r.Err = err.Error()
	} else {
		switch q.Op {
		case "id":
			if e, ok := x.ByID(q.Arg); ok {
				r.Entry = &e
			}
		case "kind":
			r.Paths = x.ByKind(q.Arg)
		case "back":
			r.Links = x.Backlinks(x.PathOf(q.Arg))
		case "search":
			r.Paths = x.Search(q.Arg)
		case "len":
			r.N = x.Len()
		case "put", "putfull":
			data := q.Data
			if data == nil && read != nil {
				b, err := read(q.Arg)
				if err != nil {
					r.Err = err.Error()
					break
				}
				data = b
			}
			e := Parse(q.Arg, data)
			if q.Op == "putfull" || !x.Patch(e) {
				x.Apply([]Entry{e}, 1)
			}
			r.N = 1
		default:
			r.Err = "unknown op " + q.Op
		}
	}
	out, _ := json.Marshal(r)
	return out
}

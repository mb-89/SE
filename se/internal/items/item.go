package items

// This file answers items/get and items/put (IT1.3): read one item from the warm index, and write an item in a
// path that the caller owns, or the answer fields of a returned form. The proof of the writer is the hub's stamp
// `source`: a port stamps its own instance on every ask, so a caller cannot name another.

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"slices"
	"sort"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"

	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/msg"
)

// The names this file answers, and the value it writes.
const (
	GetName      = "items/get"
	PutName      = "items/put"
	FindingsName = "findings/items"
)

// templateRule is the rule of a put finding: an answer that the template does not allow.
const templateRule = "items.template"

// Check is the template check of a put (PG2): the problems of the put's fields under the template, none when the
// template allows them. PS2.2 gives the real one; until then a nil check allows every answer.
type Check func(template string, fields map[string]any) []string

// Owners gives the owner rule of items/put (contracts.cue, choices) as a table of the files port: learn writes
// docs/findings/ and docs/retro/, benchmark tools/benchmark/history/, process the rest of docs/. Pages writes only
// the answer fields of a returned form: in the path's owner's name, after the check of this file.
func Owners() files.Owners {
	return files.Owners{
		"docs/":                    "process",
		"docs/findings/":           "learn",
		"docs/retro/":              "learn",
		"tools/benchmark/history/": "benchmark",
	}
}

// remedy gives the remedy of a writer outside its paths.
func remedy(source string) string {
	return map[string]string{
		"learn":     "write the field report under docs/findings/",
		"benchmark": "write the history under tools/benchmark/history/",
		"process":   "write under docs/, outside docs/findings/ and docs/retro/",
	}[source]
}

// Server is the Items element's responder of items/get, items/put and items/query. Its asks are safe at the same time.
type Server struct {
	x     *Index
	tree  sio.Files
	check Check

	mu       sync.Mutex             // one put at a time: the index and the findings change together
	port     sio.HubPort            // the port of Serve; nil before Serve
	findings map[string]msg.Finding // the put findings, by path
	rep      *Reporter              // the one writer of findings/items (IT1.5); nil before Serve or Report
}

// NewServer gives the responder over the index x and the working tree. check may be nil.
func NewServer(x *Index, tree sio.Files, check Check) *Server {
	return &Server{x: x, tree: tree, check: check, findings: map[string]msg.Finding{}}
}

// Serve answers items/get, items/put and items/query on the port of the instance items until stop.
func (s *Server) Serve(p sio.HubPort) (stop func(), err error) {
	s.mu.Lock()
	s.port = p
	if s.rep == nil {
		s.rep = NewReporter(p)
	}
	s.mu.Unlock()
	stopGet, err := p.Answer(GetName, s.Ask)
	if err != nil {
		return nil, err
	}
	stopPut, err := p.Answer(PutName, s.Ask)
	if err != nil {
		stopGet()
		return nil, err
	}
	stopQuery, err := p.Answer(QueryName, s.Ask)
	if err != nil {
		stopGet()
		stopPut()
		return nil, err
	}
	return func() { stopGet(); stopPut(); stopQuery() }, nil
}

// Raw reads an ask strictly from JSON, as the hub does, and answers it. A newer version, an unknown field or
// another type is refused with Q5 before anything is read or written. The ask's `source` is trusted as the hub's
// stamp: only the hub hands bytes to Raw.
func (s *Server) Raw(data []byte) ([]msg.Message, error) {
	var r msg.Request
	if err := msg.DecodeInto(data, &r); err != nil {
		return nil, err
	}
	return s.Ask(&r)
}

// Ask answers one request of items/get, items/put or items/query.
func (s *Server) Ask(ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, refuse("the ask is a "+msg.NameOf(ask)+", not a request", "items answers requests",
			"send a request")
	}
	if want := msg.Version("request"); r.V != 0 && r.V != want {
		return nil, &msg.Refusal{Cause: fmt.Sprintf("request v%d is not the version this se reads (v%d)", r.V, want),
			Expectation: fmt.Sprintf("request with v %d", want),
			Remedy:      "update se on this machine, so that every process on the hub reads the same versions",
			Link:        msg.Contracts}
	}
	switch r.Kind {
	case GetName:
		return s.get(r)
	case PutName:
		return s.put(r)
	case QueryName:
		return s.query(r)
	}
	return nil, refuse("items does not answer "+r.Kind, "items answers items/get, items/put and items/query here",
		"ask the element that answers "+r.Kind)
}

func refuse(cause, expectation, remedy string) *msg.Refusal {
	return &msg.Refusal{Cause: cause, Expectation: expectation, Remedy: remedy}
}

// get answers items/get from the index.
func (s *Server) get(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, []string{"path"}, nil); err != nil {
		return nil, err
	}
	p := r.Args["path"].(string)
	e, ok := s.x.Get(p)
	if !ok {
		return nil, refuse(p+" is no item in the index", "items/get reads an item that the warm index holds",
			"check the path; items/query lists the items")
	}
	return []msg.Message{s.x.derived(e)}, nil
}

// answer gives the item message of an entry (#Item).
func answer(e Entry) *msg.Item {
	fields := e.Fields
	if fields == nil {
		fields = map[string]any{}
	}
	return &msg.Item{Path: e.Path, Template: e.Template, Hash: e.Hash, Fields: fields, Body: e.Body}
}

// args checks the args of an ask against `assume`: the texts it needs, and no other arg than these and the
// others it takes (each checked by its put).
func args(r *msg.Request, texts, others []string) error {
	contract := "the contract of " + r.Kind
	all := append(slices.Clone(texts), others...)
	for _, k := range slices.Sorted(mapKeys(r.Args)) {
		if !slices.Contains(all, k) {
			return refuse(r.Kind+" takes no arg "+k, contract+" names the args "+strings.Join(all, ", "),
				"leave out "+k)
		}
	}
	for _, k := range texts {
		if v, ok := r.Args[k].(string); !ok || v == "" {
			return refuse(r.Kind+" has no text "+k, contract+" takes "+k+" as a text", "give "+k+" as a text")
		}
	}
	return nil
}

// put answers items/put: the owner check, the write through the files port, the index, the template check.
func (s *Server) put(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, []string{"path", "template"}, []string{"fields", "body"}); err != nil {
		return nil, err
	}
	fields, ok := r.Args["fields"].(map[string]any)
	if !ok {
		return nil, refuse("items/put has no map fields", "the contract of items/put takes the fields as a map",
			"give fields, {} for none")
	}
	for _, k := range slices.Sorted(mapKeys(fields)) {
		if strings.HasPrefix(k, derivedPrefix) {
			return nil, refuse("the field "+k+" is derived by SE", "a put writes inputs only; fields that start "+
				"with "+derivedPrefix+" are computed on read (C11)", "leave out "+k)
		}
	}
	body, hasBody := r.Args["body"]
	if hasBody {
		if _, ok := body.(string); !ok {
			return nil, refuse("the body is not a text", "the contract of items/put takes the body as a text",
				"give the body as a text")
		}
	}
	p, template, source := r.Args["path"].(string), r.Args["template"].(string), r.Source
	if err := clean(p); err != nil {
		return nil, err
	}
	by, err := s.owner(source, p, hasBody)
	if err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	var written []byte
	err = s.tree.Update(p, by, func(old []byte) ([]byte, error) {
		b, err := merge(p, old, template, fields, body, hasBody)
		written = b
		return b, err
	})
	var no *sio.Refused
	if errors.As(err, &no) {
		return nil, refuse(no.Msg, "a caller writes only the paths it owns",
			"write a path that the files port gives to "+source)
	}
	var q5 *msg.Refusal
	if errors.As(err, &q5) {
		return nil, q5
	}
	if err != nil {
		return nil, refuse("the write of "+p+" failed: "+err.Error(), p+" is written whole",
			"fix the cause, then put again")
	}
	e := parse(p, written)
	s.x.set(e)
	s.findOn(p, template, fields)
	return []msg.Message{answer(e)}, nil
}

// clean refuses a path that is not a clean, relative Markdown path in the repository.
func clean(p string) error {
	q := path.Clean(p)
	if q != p || path.IsAbs(p) || q == ".." || strings.HasPrefix(q, "../") || strings.Contains(p, `\`) {
		return refuse(p+" is not a clean path of the repository",
			"items/put takes a relative path in the repository, with no . or .. part",
			"give the path from the repository's root, as "+strings.TrimPrefix(path.Clean("/"+p), "/"))
	}
	if !markdown(p) {
		return refuse(p+" is no Markdown file", "an item is a .md file", "give the path of a .md file")
	}
	return nil
}

// owner checks that source may write p and gives the element the files port writes for: the source itself, or
// for a form answer of pages, the owner of the path.
func (s *Server) owner(source, p string, hasBody bool) (string, error) {
	switch source {
	case "learn", "benchmark", "process":
		if o := Owners().Owner(p); o != source {
			return "", refuse(source+" does not own "+p, "a caller writes only the paths it owns", remedy(source))
		}
		return source, nil
	case "pages":
		if hasBody {
			return "", refuse("pages sends a body for "+p, "pages writes only the answer fields of a returned form",
				"send the answers as fields, without a body")
		}
		if _, ok := s.x.Get(p); !ok {
			return "", refuse(p+" is no item; pages answers only a returned form",
				"pages writes only the answer fields of a returned form", "open the form with items/get first")
		}
		o := Owners().Owner(p)
		if o == "" {
			return "", refuse("pages does not own "+p, "a form lies in a path that an element owns",
				"answer a form under docs/ or tools/benchmark/history/")
		}
		return o, nil
	}
	who := source
	if who == "" {
		who = "an ask with no source"
	}
	return "", refuse(who+" is no writer of items/put", "learn, pages, process and benchmark write items",
		"put through the element that owns the path")
}

// merge gives the new bytes of the item at p: the fields set in the front matter, key by key, the other keys,
// their order and comments kept; the template set; a given body replaces the old one.
func merge(p string, old []byte, template string, fields map[string]any, body any, hasBody bool) ([]byte, error) {
	head, oldBody, _ := fenced(string(old))
	doc := &yaml.Node{Kind: yaml.DocumentNode}
	if strings.TrimSpace(head) != "" {
		if err := yaml.Unmarshal([]byte(head), doc); err != nil || len(doc.Content) != 1 ||
			doc.Content[0].Kind != yaml.MappingNode {
			return nil, refuse("the front matter of "+p+" is no YAML map", "a put changes an item it can read",
				"fix the front matter of "+p+", then put again")
		}
	} else {
		doc.Content = []*yaml.Node{{Kind: yaml.MappingNode}}
	}
	m := doc.Content[0]
	keys := make([]string, 0, len(fields))
	for k := range fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if err := setKey(m, k, fields[k]); err != nil {
			return nil, refuse("the field "+k+" of "+p+" is no YAML value: "+err.Error(),
				"fields hold YAML values", "give "+k+" a text, a number, a list or a map")
		}
	}
	_ = setKey(m, "template", template)
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(doc); err != nil {
		return nil, err
	}
	_ = enc.Close()
	text := oldBody
	if hasBody {
		text = body.(string)
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
	}
	return []byte("---\n" + b.String() + "---\n" + text), nil
}

// setKey sets the value of k in the mapping m, in its place, or adds it at the end.
func setKey(m *yaml.Node, k string, v any) error {
	var n yaml.Node
	if err := n.Encode(v); err != nil {
		return err
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == k {
			n.LineComment = m.Content[i+1].LineComment
			m.Content[i+1] = &n
			return nil
		}
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, &n)
	return nil
}

// findOn runs the template check on a put of p. It reports the put findings and the findings of the index, which
// the put changed, through the one writer of findings/items (IT1.5).
func (s *Server) findOn(p, template string, fields map[string]any) {
	var problems []string
	if s.check != nil {
		problems = s.check(template, fields)
	}
	if len(problems) == 0 {
		delete(s.findings, p)
	} else {
		sort.Strings(problems)
		s.findings[p] = msg.Finding{ID: templateRule + "@" + p, Rule: templateRule, Severity: "error", Path: p,
			Cause:       "the template " + template + " does not allow the answer: " + strings.Join(problems, "; "),
			Expectation: "every answer is one that the item's template allows",
			Remedy:      "answer " + p + " again with a value that the template allows",
			Link:        "se help " + templateRule}
	}
	if s.rep == nil {
		return
	}
	fs := make([]msg.Finding, 0, len(s.findings))
	for _, q := range slices.Sorted(mapKeys(s.findings)) {
		fs = append(fs, s.findings[q])
	}
	// A failed write leaves the findings in the reporter; the next report writes them again.
	_ = s.rep.Set(partPut, fs)
	_ = s.rep.Index(s.x)
}

// set puts the entry e in the index: a path written by SE differs from the base until the next commit.
func (x *Index) set(e Entry) {
	x.mu.Lock()
	x.entries[e.Path] = &e
	x.working[e.Path] = true
	x.mu.Unlock()
	x.derive()
}

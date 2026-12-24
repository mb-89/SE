package index

// This file answers items/get and items/put (IT1.3): read one item from the warm index, and write an item in a
// path that the caller owns, or the answer fields of a returned form. The proof of the writer is the hub's stamp
// `source`: a port stamps its own instance on every ask, so a caller cannot name another.

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/io/files"
	"se/internal/items"
	"se/internal/keep"
	"se/internal/msg"
	"se/internal/resolve"
	"se/internal/sedoc"
)

// The names this file answers, and the value it writes.
const (
	GetName      = "items/get"
	PutName      = "items/put"
	FindingsName = "findings/items"
	ownPrefix    = "se." // the names of SE's own fields: a query has them, and no put writes one
)

// remedy gives the remedy of a writer outside its paths: its module's remedy: (MOD1.5), or else the items paths it
// owns (O5).
func remedy(items files.Owners, remedies map[string]string, source string) string {
	if r := remedies[source]; r != "" {
		return r
	}
	var mine []string
	for p, o := range items {
		if o == source {
			mine = append(mine, p)
		}
	}
	slices.Sort(mine)
	return "write under " + strings.Join(mine, " or ")
}

// Server is the Items element's responder of items/get, items/put and items/query. Its asks are safe at the same time.
type Server struct {
	x    *Index
	tree sio.Files

	// items are the paths items/put writes for a caller: the items: entries of the modules' owns: (MOD1.5)
	items    files.Owners
	remedies map[string]string // module -> the remedy of its refused put

	mu   sync.Mutex  // one put at a time: the index and the findings change together
	port sio.HubPort // the port of the element; nil before on

	// Fresh, when set, brings the index up to the working tree before a read (Watcher.Fresh).
	Fresh func() error
	rep   *Reporter // the one writer of findings/items (IT1.5); nil before on
}

// NewServer gives the responder over the index x and the working tree. The template check of a put is the
// reporter's (PS2.2).
func NewServer(x *Index, tree sio.Files) *Server {
	t := resolve.BuiltinTable()
	return &Server{x: x, tree: tree, items: files.Owners(t.Items), remedies: t.Remedy}
}

// on makes p the port of the server and of its reporter.
func (s *Server) on(p sio.HubPort) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.port = p
	if s.rep == nil {
		s.rep = NewReporter(p)
		s.rep.Tree(s.tree)
	}
}

// asks gives the answer of each request of the element.
func asks() map[string]func(*Server, *msg.Request) ([]msg.Message, error) {
	return map[string]func(*Server, *msg.Request) ([]msg.Message, error){
		GetName: (*Server).get, PutName: (*Server).put, QueryName: (*Server).query,
		RequirementsName: (*Server).requirements, items.IDsName: (*Server).ids, items.SinceName: (*Server).since,
	}
}

// answerAll answers each request of the element on p with ask.
func answerAll(p sio.HubPort, ask func(msg.Message) ([]msg.Message, error)) (stop func(), err error) {
	var stops []func()
	stopAll := func() {
		for _, stop := range stops {
			stop()
		}
	}
	for name := range asks() {
		stop, err := p.Answer(name, ask)
		if err != nil {
			stopAll()
			return nil, err
		}
		stops = append(stops, stop)
	}
	return stopAll, nil
}

// Ask answers one request of the items, by its name.
func (s *Server) Ask(ask msg.Message) ([]msg.Message, error) {
	r, ok := ask.(*msg.Request)
	if !ok {
		return nil, msg.Refuse(errid.MsgType, "the ask is a "+msg.NameOf(ask)+", not a request", "items answers requests",
			"send a request")
	}
	if want := msg.Version("request"); r.V != 0 && r.V != want {
		return nil, msg.Refuse(errid.MsgVersion, fmt.Sprintf("request v%d is not the version this se reads (v%d)", r.V, want),
			fmt.Sprintf("request with v %d", want),
			"update se on this machine, so that every process on the hub reads the same versions").See(msg.Contracts)
	}
	if s.Fresh != nil && r.Kind != PutName {
		if err := s.Fresh(); err != nil {
			return nil, msg.Refuse(errid.ItemsIndex, "the item index cannot follow the working tree: "+err.Error(),
				"an answer from the index is the answer of the files", "check the files and Git as the cause says, then ask again")
		}
	}
	if answer, ok := asks()[r.Kind]; ok {
		return answer(s, r)
	}
	return nil, msg.Refuse(errid.ItemsAsk, "items does not answer "+r.Kind, "items answers "+strings.Join(slices.Sorted(maps.Keys(asks())), ", "),
		"ask the element that answers "+r.Kind)
}

// get answers items/get from the index.
func (s *Server) get(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, []string{"path"}, nil); err != nil {
		return nil, err
	}
	p := r.Args["path"].(string)
	e, ok := s.x.Get(p)
	if !ok {
		return nil, msg.Refuse(errid.ItemsUnknown, p+" is no item in the index", "items/get reads an item that the warm index holds",
			"check the path; items/query lists the items")
	}
	return []msg.Message{answer(e)}, nil
}

// answer gives the item message of an entry (#Item).
func answer(e items.Entry) *msg.Item {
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
	for _, k := range slices.Sorted(maps.Keys(r.Args)) {
		if !slices.Contains(all, k) {
			return msg.Refuse(errid.ItemsAsk, r.Kind+" takes no arg "+k, contract+" names the args "+strings.Join(all, ", "),
				"leave out "+k)
		}
	}
	for _, k := range texts {
		if v, _ := r.Args[k].(string); v == "" {
			return noText(r, k)
		}
	}
	return nil
}

// text gives the arg k of an ask, "" where it has none.
func text(r *msg.Request, k string) (string, error) {
	v, given := r.Args[k]
	s, ok := v.(string)
	if given && !ok {
		return "", noText(r, k)
	}
	return s, nil
}

func noText(r *msg.Request, k string) error {
	return msg.Refuse(errid.ItemsAsk, r.Kind+" has no text "+k, "the contract of "+r.Kind+" takes "+k+" as a text", "give "+k+" as a text")
}

// put answers items/put: the owner check, the write through the files port, the index, the template check.
func (s *Server) put(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, []string{"path", "template"}, []string{"fields", "body", "was"}); err != nil {
		return nil, err
	}
	fields, ok := r.Args["fields"].(map[string]any)
	if !ok {
		return nil, msg.Refuse(errid.ItemsAsk, "items/put has no map fields", "the contract of items/put takes the fields as a map",
			"give fields, {} for none")
	}
	for _, k := range slices.Sorted(maps.Keys(fields)) {
		if strings.HasPrefix(k, ownPrefix) {
			return nil, msg.Refuse(errid.ItemsAsk, "the field "+k+" has a name of SE", "the names that start with "+ownPrefix+" are SE's own, for its queries", "leave out "+k)
		}
	}
	body, hasBody := r.Args["body"]
	if hasBody {
		if _, ok := body.(string); !ok {
			return nil, msg.Refuse(errid.ItemsAsk, "the body is not a text", "the contract of items/put takes the body as a text",
				"give the body as a text")
		}
	}
	was, hasWas := r.Args["was"].(string)
	if !hasWas && (r.Args["was"] != nil || r.Source == "pages") {
		return nil, msg.Refuse(errid.ItemsAsk, "items/put has no text was", "was is the hash of the file that the caller read, and \"\" for none; "+
			"pages always gives it", "give was as items/get gave the hash")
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
		if hasWas && was != items.HashOf(old) {
			return nil, msg.Refuse(errid.ItemsChanged, p+" is not as the caller read it", "a file that nobody else wrote in between", "read "+p+" again, then put")
		}
		b, err := merge(p, old, source, template, fields, body, hasBody)
		written = b
		return b, err
	})
	var no *sio.Refused
	if errors.As(err, &no) {
		return nil, msg.Refuse(errid.ItemsOwner, no.Msg, "a caller writes only the paths it owns",
			"write a path that the files port gives to "+source)
	}
	var q5 *msg.Refusal
	if errors.As(err, &q5) {
		return nil, q5
	}
	if err != nil {
		return nil, msg.Refuse(errid.StateWrite, "the write of "+p+" failed: "+err.Error(), p+" is written whole",
			"fix the cause, then put again")
	}
	e := items.Parse(p, written)
	s.x.apply([]items.Entry{e}, nil) // a path written by SE differs from the base until the next commit
	s.findOn()
	return []msg.Message{answer(e)}, nil
}

// clean refuses a path that is not a clean, relative Markdown path in the repository.
func clean(p string) error {
	q := path.Clean(p)
	if q != p || path.IsAbs(p) || q == ".." || strings.HasPrefix(q, "../") || strings.Contains(p, `\`) {
		return msg.Refuse(errid.ItemsPath, p+" is not a clean path of the repository",
			"items/put takes a relative path in the repository, with no . or .. part",
			"give the path from the repository's root, as "+strings.TrimPrefix(path.Clean("/"+p), "/"))
	}
	if !markdown(p) {
		return msg.Refuse(errid.ItemsPath, p+" is no Markdown file", "an item is a .md file", "give the path of a .md file")
	}
	return nil
}

// owner checks that source may write p and gives the element the files port writes for: the source itself, or
// for a form answer of pages, the owner of the path.
func (s *Server) owner(source, p string, hasBody bool) (string, error) {
	switch {
	case slices.Contains(slices.Collect(maps.Values(s.items)), source):
		if o := s.items.Owner(p); o != source {
			return "", msg.Refuse(errid.ItemsOwner, source+" does not own "+p, "a caller writes only the paths it owns", remedy(s.items, s.remedies, source))
		}
		return source, nil
	case source == "pages":
		if hasBody {
			return "", msg.Refuse(errid.ItemsForm, "pages sends a body for "+p, "pages writes only the answer fields of a returned form",
				"send the answers as fields, without a body")
		}
		o := s.items.Owner(p) // a form may make a new item too (PG2.2)
		if o == "" {
			return "", msg.Refuse(errid.ItemsOwner, "pages does not own "+p, "a form lies in a path that an element owns",
				"answer a form under docs/")
		}
		return o, nil
	}
	who := source
	if who == "" {
		who = "an ask with no source"
	}
	return "", msg.Refuse(errid.ItemsOwner, who+" is no writer of items/put", "learn, pages and process write items",
		"put through the element that owns the path")
}

// merge gives the new bytes of the item at p: the fields set in the front matter, key by key, the other keys,
// their order, comments and layout kept; a null of a page takes its field out; the template set; a given body replaces the old one.
func merge(p string, old []byte, source, template string, fields map[string]any, body any, hasBody bool) ([]byte, error) {
	f, ok := keep.Cut(old)
	if !ok {
		f.Open, f.Close = "---"+keep.EOL(f.Body), "---"+keep.EOL(f.Body)
		if rest, marked := strings.CutPrefix(f.Body, keep.BOM); marked {
			f.Open, f.Body = keep.BOM+f.Open, rest
		}
	}
	head := f.Head
	doc := &yaml.Node{Kind: yaml.DocumentNode}
	if err := yaml.Unmarshal([]byte(head), doc); err != nil || len(doc.Content) > 0 && doc.Content[0].Kind != yaml.MappingNode {
		return nil, msg.Refuse(errid.ItemsFrontMatter, "the front matter of "+p+" is no YAML map", "a put changes an item it can read",
			"fix the front matter of "+p+", then put again")
	}
	if len(doc.Content) == 0 {
		doc.Content = []*yaml.Node{{Kind: yaml.MappingNode}}
	}
	m := doc.Content[0]
	for _, k := range slices.Sorted(maps.Keys(fields)) {
		if fields[k] == nil && source == "pages" { // an answer that the person cleared
			if i := keyAt(m, k); i >= 0 {
				m.Content = slices.Delete(m.Content, i, i+2)
			}
			continue
		}
		if err := setKey(m, k, fields[k]); err != nil {
			return nil, msg.Refuse(errid.ItemsAsk, "the field "+k+" of "+p+" is no YAML value: "+err.Error(),
				"fields hold YAML values", "give "+k+" a text, a number, a list or a map")
		}
	}
	var was struct {
		Template string `yaml:"template"`
	}
	_ = m.Decode(&was) // an item that names no template, or no text, has no version to keep
	_ = setKey(m, "template", sedoc.Pin(was.Template, template))
	h, err := keep.YAML([]byte(head), doc)
	var lost keep.Lost
	if errors.As(err, &lost) {
		return nil, msg.Refuse(errid.ItemsFrontMatter, p+": "+lost.Below(1).Error(), "a put keeps what a person wrote around the fields",
			"change these lines of "+p+" by hand, then put again")
	}
	if err != nil {
		return nil, err
	}
	if f.Head = string(h); head == "" { // it has no line end to go by
		f.Head = keep.Like(f.Open, f.Head)
	}
	if text, given := body.(string); given && text != keep.LF(f.Body) {
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		f.Body = keep.Like(f.Open, text)
	}
	if f.Body != "" && !strings.HasSuffix(f.Close, "\n") {
		f.Close += keep.EOL(f.Open)
	}
	return f.Bytes(), nil
}

// setKey sets the value of k in the mapping m, in its place, or adds it at the end.
func setKey(m *yaml.Node, k string, v any) error {
	var n yaml.Node
	if err := n.Encode(v); err != nil {
		return err
	}
	if i := keyAt(m, k); i >= 0 {
		n.LineComment = m.Content[i+1].LineComment
		m.Content[i+1] = &n
		return nil
	}
	m.Content = append(m.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k}, &n)
	return nil
}

// keyAt gives the place of the key k in the mapping m, or -1.
func keyAt(m *yaml.Node, k string) int {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == k {
			return i
		}
	}
	return -1
}

// findOn reports the findings of the index after a put of p, through the one writer of findings/items (IT1.5).
// The put entered the index, so the template check of the index checks it (PS2.2 C5).
func (s *Server) findOn() {
	if s.rep == nil {
		return
	}
	// A failed write leaves the findings in the reporter; the next report writes them again.
	_ = s.rep.Index(s.x)
}

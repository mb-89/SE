// Package lsp is SE's language server: an editor starts `se lsp` and speaks the language server protocol 3.17 on its
// standard input and output. Today it does one thing: it offers the values of a port of components.se.connect in se.yaml
// (MOD1.14). The findings on an item are CK6.1's.
package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"se/internal/msg"
	"se/internal/resolve"
)

// maxMessage is the largest message that the server reads: an editor sends the whole text of a file at each change.
const maxMessage = 64 << 20

// The error codes of JSON-RPC 2.0.
const (
	badJSON   = -32700
	noMethod  = -32601
	badParams = -32602
)

// Server answers one editor. The documents that the editor has open are its state; it writes no file and asks no hub.
type Server struct {
	// Catalog gives the standard names and the modules of SE. The server asks at the first completion.
	Catalog func() (msg.Names, []*resolve.Manifest, error)
	Version string

	names   msg.Names
	modules []*resolve.Manifest
	docs    map[string]string // by URI
	closing bool              // the editor sent shutdown
}

// message is a request, a notification (no ID) or an answer.
type message struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type fault struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// params holds what the server reads of the messages of the editor.
type params struct {
	TextDocument struct {
		URI  string `json:"uri"`
		Text string `json:"text"`
	} `json:"textDocument"`
	ContentChanges []struct {
		Text string `json:"text"`
	} `json:"contentChanges"`
	Position position `json:"position"`
}

// position is a place in a text: both count from 0, and Character counts UTF-16 units.
type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type span struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type edit struct {
	Range   span   `json:"range"`
	NewText string `json:"newText"`
}

type item struct {
	Label    string `json:"label"`
	Kind     int    `json:"kind"`
	Detail   string `json:"detail"`
	TextEdit edit   `json:"textEdit"`
}

// kindValue is the kind Value of a completion item.
const kindValue = 12

// Serve answers the messages of in on out until the editor ends the session. It gives an error when the editor went with
// no shutdown, or sent a frame that cannot be read.
func (s *Server) Serve(in io.Reader, out io.Writer) error {
	s.docs = map[string]string{}
	r := bufio.NewReader(in)
	for {
		b, err := frame(r)
		if errors.Is(err, io.EOF) {
			return s.end()
		}
		if err != nil {
			return err
		}
		var m message
		if err := json.Unmarshal(b, &m); err != nil {
			if err := answer(out, json.RawMessage("null"), nil, &fault{badJSON, "the message is no JSON: " + err.Error()}); err != nil {
				return err
			}
			continue
		}
		if m.Method == "exit" {
			return s.end()
		}
		result, bad := s.handle(m)
		if m.ID == nil {
			continue // a notification has no answer
		}
		if err := answer(out, m.ID, result, bad); err != nil {
			return err
		}
	}
}

func (s *Server) end() error {
	if !s.closing {
		return errors.New("the editor went with no shutdown")
	}
	return nil
}

// frame reads one message: its headers, an empty line, then as many bytes as Content-Length says. io.EOF: the editor
// ended the input between two messages.
func frame(r *bufio.Reader) ([]byte, error) {
	n := -1
	for first := true; ; first = false {
		line, err := r.ReadString('\n')
		if first && line == "" && errors.Is(err, io.EOF) {
			return nil, io.EOF
		}
		if err != nil {
			return nil, fmt.Errorf("the headers of a message end early: %q", line)
		}
		if line = strings.TrimSpace(line); line == "" {
			break
		}
		if name, v, _ := strings.Cut(line, ":"); strings.EqualFold(name, "Content-Length") {
			if n, err = strconv.Atoi(strings.TrimSpace(v)); err != nil {
				n = -1
			}
		}
	}
	if n < 0 || n > maxMessage {
		return nil, errors.New("a message with no right Content-Length")
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return nil, fmt.Errorf("a message ends early: %v", err)
	}
	return b, nil
}

// answer writes the answer to the request id: its result, null for none, or its fault.
func answer(out io.Writer, id json.RawMessage, result any, bad *fault) error {
	m := map[string]any{"jsonrpc": "2.0", "id": id}
	if bad != nil {
		m["error"] = bad
	} else {
		m["result"] = result
	}
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Content-Length: %d\r\n\r\n%s", len(b), b)
	return err
}

// handle does one message and gives the result of a request.
func (s *Server) handle(m message) (any, *fault) {
	var p params
	if strings.HasPrefix(m.Method, "textDocument/") {
		if err := json.Unmarshal(m.Params, &p); err != nil {
			return nil, &fault{badParams, m.Method + ": " + err.Error()}
		}
	}
	uri := p.TextDocument.URI
	switch m.Method {
	case "initialize":
		return map[string]any{
			"capabilities": map[string]any{
				"textDocumentSync":   map[string]any{"openClose": true, "change": 1}, // the full text at each change
				"completionProvider": map[string]any{"triggerCharacters": []string{" ", "/", "."}},
			},
			"serverInfo": map[string]any{"name": "se", "version": s.Version},
		}, nil
	case "shutdown":
		s.closing = true
		return nil, nil
	case "textDocument/didOpen":
		s.docs[uri] = p.TextDocument.Text
		return nil, nil
	case "textDocument/didChange":
		if n := len(p.ContentChanges); n > 0 {
			s.docs[uri] = p.ContentChanges[n-1].Text
		}
		return nil, nil
	case "textDocument/didClose":
		delete(s.docs, uri)
		return nil, nil
	case "textDocument/completion":
		items, err := s.complete(uri, p.Position)
		if err != nil {
			return nil, &fault{badParams, err.Error()}
		}
		return items, nil
	}
	return nil, &fault{noMethod, "SE's language server has no " + m.Method}
}

// projectFile is the file whose connect values the server offers.
const projectFile = "se.yaml"

// complete gives the items for the place at in the document uri: what resolve.Complete offers for the port whose value
// is there. Any other place has none.
func (s *Server) complete(uri string, at position) ([]item, error) {
	none := []item{}
	if uri[strings.LastIndexAny(uri, "/\\")+1:] != projectFile {
		return none, nil
	}
	text := s.docs[uri]
	key, from, to, ok := connectAt(text, at)
	if !ok {
		return none, nil
	}
	if s.names == nil {
		names, modules, err := s.Catalog()
		if err != nil {
			return nil, err
		}
		s.names, s.modules = names, modules
	}
	out := none
	for _, v := range resolve.Complete(s.others(text, key), s.names, s.modules, key) {
		detail := "a standard name"
		if !strings.Contains(v, "/") {
			detail = "a direct link to the port of another module"
		}
		out = append(out, item{Label: v, Kind: kindValue, Detail: detail,
			TextEdit: edit{span{position{at.Line, from}, position{at.Line, to}}, v}})
	}
	return out, nil
}

// others gives the project of text without its value for key, which the person writes now. A text that does not read, or
// that has a fault elsewhere, counts as a project with no change: the fault is no reason to offer nothing here.
func (s *Server) others(text, key string) resolve.Project {
	p, err := resolve.ReadProject([]byte(text))
	if err != nil {
		return resolve.Project{}
	}
	delete(p.Connect, key)
	if _, errs := resolve.Check(p, s.names, s.modules); len(errs) > 0 {
		return resolve.Project{}
	}
	return p
}

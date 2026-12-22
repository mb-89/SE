package forms

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"se/internal/msg"
	"se/internal/pages/data"
	"se/process/pages/form"
)

// Server serves the pages that SE draws itself to the browser of this machine, until #2661 gives them the local door. It
// listens on a loopback port of its own from the first page on. Every address has a token, which a page never keeps in a
// saved file.
type Server struct {
	Pages  *data.List
	In     form.Input
	Reader *Module
	Touch  func() // a request of a page: SE does not stop idle under it; nil: nothing

	mu    sync.Mutex
	token string
	addr  string
	srv   *http.Server
}

// Address gives the address of the page name, and starts to listen when nothing does. item is the file of a document or
// item, or "".
func (s *Server) Address(name, item string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv == nil {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return "", err
		}
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return "", err
		}
		s.token, s.addr = hex.EncodeToString(b), ln.Addr().String()
		s.srv = &http.Server{Handler: s, ReadHeaderTimeout: 2 * time.Second}
		go func() { _ = s.srv.Serve(ln) }()
	}
	q := url.Values{"t": {s.token}}
	if item != "" && item != form.New {
		q.Set(form.Item, item)
	}
	return "http://" + s.addr + "/page/" + name + "?" + q.Encode(), nil
}

// Close ends the server.
func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv != nil {
		_ = s.srv.Close()
		s.srv = nil
	}
}

// maxPage is the largest page that a Send may bring.
const maxPage = 16 << 20

// ServeHTTP gives a page, and takes the answers of one: GET /page/<name>, POST /page/<name>/send. Another Host than the
// server's is a page of somebody else that points here; without the token nobody gets anything.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	token, addr := s.token, s.addr
	s.mu.Unlock()
	if r.Host != addr {
		http.Error(w, "wrong Host", http.StatusMisdirectedRequest)
		return
	}
	if token == "" || subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("t")), []byte(token)) != 1 {
		http.Error(w, "wrong token", http.StatusUnauthorized)
		return
	}
	if s.Touch != nil {
		s.Touch()
	}
	name, sent := strings.CutSuffix(strings.TrimPrefix(r.URL.Path, "/page/"), "/send")
	p, ok := s.Pages.Get(name)
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer") // the address has the token
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	switch {
	case !ok || p.Kind != data.Ready:
		http.Error(w, "no page "+name, http.StatusNotFound)
	case !sent && r.Method == http.MethodGet:
		b, err := p.Bytes(data.Ask{Served: true}, map[string]string{form.Item: r.URL.Query().Get(form.Item)})
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		h.Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b)
	case sent && r.Method == http.MethodPost && r.Header.Get("Content-Type") == "application/json":
		var in struct{ Page, To string }
		if err := json.NewDecoder(io.LimitReader(r.Body, maxPage)).Decode(&in); err != nil {
			http.Error(w, "the answers cannot be read", http.StatusBadRequest)
			return
		}
		h.Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s.send(in.Page, in.To))
	default:
		http.Error(w, "a page is read, and its answers are sent as JSON", http.StatusMethodNotAllowed)
	}
}

// sent is the answer of a Send: the page drawn again, with the file that holds the answers now, or only what SE says.
type sent struct {
	Page string `json:"page,omitempty"`
	Item string `json:"item,omitempty"`
	Says string `json:"says"`
}

// send takes the answers of the page and draws it again: each problem stands at its field, with what was typed.
func (s *Server) send(page, to string) sent {
	no := func(err error) sent {
		says := err.Error()
		if r, ok := err.(*msg.Refusal); ok {
			says = r.Cause + ". " + strings.ToUpper(r.Remedy[:1]) + r.Remedy[1:] + "."
			if r.ID == "form/no-file" {
				says = "Name the file in the project first."
			}
		}
		return sent{Says: says}
	}
	res, err := s.Reader.Read([]byte(page), to)
	if err != nil {
		return no(err)
	}
	ts, err := form.Templates(s.In)
	if err != nil {
		return no(err)
	}
	d := form.Drawing{Served: true, Answers: res.Answers, Problems: res.Problems, Says: res.Says(), Failed: len(res.Problems) > 0, To: to}
	for _, t := range ts {
		if t.Ref == res.Template {
			d.Template = t
		}
	}
	home := res.Item
	if home == "" {
		home = res.Home
	}
	if home != "" {
		e, err := s.In.Find(home)
		if err != nil {
			return no(err)
		}
		d.Existing = &e
	}
	b, err := form.Draw(d, s.In.Tokens)
	if err != nil {
		return no(err)
	}
	return sent{Page: string(b), Item: home, Says: res.Says()}
}

// Says gives the result for the line beside Send.
func (r Result) Says() string {
	return strings.TrimSuffix(r.Text(), ":") + map[bool]string{true: ".", false: ""}[len(r.Problems) > 0]
}

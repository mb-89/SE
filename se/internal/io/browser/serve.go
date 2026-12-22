package browser

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"
)

// ErrNoPage says that there is no page of a name.
var ErrNoPage = errors.New("no such page")

// Server serves the pages that SE draws itself to the browser of this machine (PG2.3), until #2661 gives them the local
// door. It listens on a loopback port of its own from the first address on. Every address has a token.
type Server struct {
	Page  func(name, item string) ([]byte, error)              // the page, or ErrNoPage; item is what it changes, or ""
	Post  func(name, verb string, body []byte) ([]byte, error) // the answer to what a page sent, both as JSON
	Verbs []string                                             // what a page can send: /page/<name>/<verb>
	Touch func()                                               // each request: SE does not stop idle under an open page; nil: nothing

	mu    sync.Mutex
	token string
	addr  string
	srv   *http.Server
}

// maxPage is the largest page that a browser may send.
const maxPage = 16 << 20

// Address gives the address of the page name for item, and starts to listen when nothing does.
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
			_ = ln.Close()
			return "", err
		}
		s.token, s.addr = hex.EncodeToString(b), ln.Addr().String()
		s.srv = &http.Server{Handler: s, ReadHeaderTimeout: 2 * time.Second}
		go func(srv *http.Server) { _ = srv.Serve(ln) }(s.srv)
	}
	q := url.Values{"t": {s.token}}
	if item != "" {
		q.Set("item", item)
	}
	return "http://" + s.addr + "/page/" + name + "?" + q.Encode(), nil
}

// Close ends the server. The next address starts another one, with another token.
func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.srv != nil {
		_ = s.srv.Close()
		s.srv = nil
	}
}

// ServeHTTP gives a page, and takes one that was sent: GET /page/<name>, POST /page/<name>/<verb>. Another Host than the
// server's is a page of somebody else that points here; without the token nobody gets anything.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	token, addr := s.token, s.addr
	s.mu.Unlock()
	switch {
	case r.Host != addr:
		http.Error(w, "wrong Host", http.StatusMisdirectedRequest)
		return
	case token == "" || subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("t")), []byte(token)) != 1:
		http.Error(w, "wrong token", http.StatusUnauthorized)
		return
	}
	if s.Touch != nil {
		s.Touch()
	}
	name, verb, sent := strings.Cut(strings.TrimPrefix(r.URL.Path, "/page/"), "/")
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer") // the address has the token
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	var out []byte
	var err error
	kind := "text/html; charset=utf-8"
	switch {
	case !sent && r.Method == http.MethodGet:
		out, err = s.Page(name, r.URL.Query().Get("item"))
	case sent && slices.Contains(s.Verbs, verb) && r.Method == http.MethodPost && r.Header.Get("Content-Type") == "application/json":
		var body []byte
		if body, err = io.ReadAll(http.MaxBytesReader(w, r.Body, maxPage)); err == nil {
			kind = "application/json"
			out, err = s.Post(name, verb, body)
		}
	default:
		http.Error(w, "a page is read, and its answers are sent as JSON", http.StatusMethodNotAllowed)
		return
	}
	switch {
	case errors.Is(err, ErrNoPage):
		http.Error(w, "no page "+name, http.StatusNotFound)
	case err != nil:
		http.Error(w, err.Error(), http.StatusBadRequest)
	default:
		h.Set("Content-Type", kind)
		_, _ = w.Write(out)
	}
}

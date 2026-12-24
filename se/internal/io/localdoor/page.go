package localdoor

import (
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"

	"se/internal/io/localdoor/talk"
)

// The pages of the door (DEC-U91): a form that a person fills in is served here, and not by a server of its own. The key in
// the address is the one thing that a browser has to show: it has no token. So the door asks more of a request than of a hook: the Host
// is its own, which a name of a foreign page that leads to this computer is not, and a post says that it comes from this page.

// PagePath is the path of the pages; the key follows.
const PagePath = "/form/"

// MaxPage is the largest page that the door takes back. The hub carries it with its quotes.
const MaxPage = 6 << 20

// Page answers for the page with the key: page is nil when the browser opens it, and what the person saved else. body is the
// page, or the JSON for its script; false: no page has this key any more.
type Page func(key string, page []byte) (body []byte, ok bool)

// pageAddr gives the address of the page with the key on the port.
func pageAddr(port int, key string) string { return "http://" + talk.Addr(port) + PagePath + key }

// PageAddr gives the address of the page with the key while the door listens; "" when it does not.
func (s *Socket) PageAddr(key string) string {
	if s.Port() == 0 {
		return ""
	}
	return pageAddr(s.Port(), key)
}

// closed is what a browser gets for a page that is no more.
const closed = "<!doctype html><html lang=\"en\"><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\"><title>Closed</title>" +
	"<body style=\"font: 1rem/1.5 sans-serif; margin: 2rem\"><h1>This form is closed</h1><p>It is filled in, or its time is over. Ask in the chat for a new one.</p>"

// servePage answers a browser on a page.
func servePage(w http.ResponseWriter, r *http.Request, port int, pages Page, touch func()) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	// the page holds its own scripts and styles, loads nothing, speaks with this door alone and stands in no other page
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; img-src data:; font-src data:; "+
		"connect-src 'self'; form-action 'none'; base-uri 'none'; frame-ancestors 'none'")
	if r.Host != talk.Addr(port) {
		http.Error(w, "wrong Host", http.StatusMisdirectedRequest)
		return
	}
	var page []byte
	switch r.Method {
	case http.MethodGet:
	case http.MethodPost:
		if r.Header.Get("Origin") != "http://"+talk.Addr(port) {
			http.Error(w, "wrong Origin", http.StatusForbidden)
			return
		}
		if kind, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || kind != "application/json" {
			http.Error(w, "the body must be application/json", http.StatusUnsupportedMediaType)
			return
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxPage))
		if err != nil {
			http.Error(w, "the page is too large", http.StatusRequestEntityTooLarge)
			return
		}
		var sent struct{ Page string }
		if json.Unmarshal(b, &sent) != nil || sent.Page == "" {
			http.Error(w, "the body holds no page", http.StatusBadRequest)
			return
		}
		page = []byte(sent.Page)
	default:
		http.Error(w, "GET or POST only", http.StatusMethodNotAllowed)
		return
	}
	body, ok := pages(strings.TrimPrefix(r.URL.Path, PagePath), page)
	switch {
	case !ok:
		h.Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusGone)
		_, _ = io.WriteString(w, closed)
		return
	case page == nil:
		h.Set("Content-Type", "text/html; charset=utf-8")
	default:
		h.Set("Content-Type", "application/json")
	}
	if touch != nil {
		touch()
	}
	_, _ = w.Write(body)
}

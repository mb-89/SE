// Package browser is the browser door (AT1.5 merge port): what SE gives the browser over HTTP on 127.0.0.1. It
// holds the protocol of a served page: SE's handler of one finished page file and the addresses the browser opens.
// Starting a server on a port stays the programs door's detached start; opening an address stays the Browser port
// of the pages module.
package browser

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

// FileServer is SE's small server of one finished page file (PG1.2 D8): it answers GET /<name>.html?se-page=<token>
// with the file and anything else with 404.
func FileServer(name, token string, read func() ([]byte, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := r.URL.Query().Get("se-page")
		if r.Method != http.MethodGet || r.URL.Path != "/"+name+".html" ||
			subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			http.NotFound(w, r)
			return
		}
		b, err := read()
		if err != nil {
			http.Error(w, "the page file cannot be read", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
}

// FileLink is the address of the page name on SE's file server at port, with its token (PG1.2 D8).
func FileLink(port int, name, token string) string {
	return fmt.Sprintf("http://127.0.0.1:%d/%s.html?se-page=%s", port, name, url.QueryEscape(token))
}

// LiveLink is the address of the page name on obs-html's live server at port: the token opens the live view and
// the answers (PG1.2 D4).
func LiveLink(port int, name, token string) string {
	t := url.QueryEscape(token)
	return fmt.Sprintf("http://127.0.0.1:%d/%s.html?obs-live=%s&obs-answers=%s", port, name, t, t)
}

// Sends says whether a page at link sends its answers to its own address (obs-html's rule, PG1.3): the address is
// http or https and carries a non-empty parameter param (the first one, as URLSearchParams.get gives). Moved here
// from the pages' save rule, which is no door (AT1.5 merge port).
func Sends(link, param string) bool {
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		// URLSearchParams never fails; take the pairs Go could read.
		q = lenient(u.RawQuery)
	}
	return q.Get(param) != ""
}

// lenient reads the query pairs that decode and skips the rest.
func lenient(raw string) url.Values {
	q := url.Values{}
	for _, pair := range strings.Split(raw, "&") {
		k, v, _ := strings.Cut(pair, "=")
		k, err1 := url.QueryUnescape(k)
		v, err2 := url.QueryUnescape(v)
		if err1 == nil && err2 == nil {
			q.Add(k, v)
		}
	}
	return q
}

// FileURL is the file URL of an absolute path: file:///C:/x.html on Windows, file:///x.html elsewhere.
func FileURL(file string) string {
	p := filepath.ToSlash(file)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

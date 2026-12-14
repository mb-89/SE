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

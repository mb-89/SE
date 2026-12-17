package data

import (
	"crypto/subtle"
	"net/http"
)

// FileServer is SE's small server of one finished page file (D8): it answers GET /<name>.html?se-page=<token> with
// the file and anything else with 404. Serving it on a port is the programs door's detached start.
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

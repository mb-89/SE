package browser

import (
	"net/http/httptest"
	"testing"
)

const page = "<!doctype html>\n<html><head><title>Cockpit</title></head>\n<body><main>queue</main></body></html>\n"

// PG1.2 D8: the file server answers its one file with the token, and 404 to anything else.
func TestFileServerServesOneFile(t *testing.T) {
	h := FileServer("cockpit", "k1", func() ([]byte, error) { return []byte(page), nil })
	for _, c := range []struct {
		method, target string
		code           int
	}{
		{"GET", "/cockpit.html?se-page=k1", 200},
		{"GET", "/cockpit.html", 404},
		{"GET", "/cockpit.html?se-page=k2", 404},
		{"GET", "/other.html?se-page=k1", 404},
		{"POST", "/cockpit.html?se-page=k1", 404},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(c.method, c.target, nil))
		if rec.Code != c.code {
			t.Errorf("%s %s: %d; want %d", c.method, c.target, rec.Code, c.code)
		}
		if c.code == 200 && (rec.Body.String() != page || rec.Header().Get("Content-Type") != "text/html; charset=utf-8") {
			t.Errorf("%s %s: %q %q; want the file as HTML", c.method, c.target, rec.Header(), rec.Body)
		}
	}
}

// The addresses escape the token, so a token with a reserved character still opens its page.
func TestLinksEscapeTheToken(t *testing.T) {
	if got, want := FileLink(8080, "cockpit", "a&b"), "http://127.0.0.1:8080/cockpit.html?se-page=a%26b"; got != want {
		t.Errorf("FileLink: %q; want %q", got, want)
	}
	if got, want := LiveLink(9000, "status", "a b"), "http://127.0.0.1:9000/status.html?obs-live=a+b&obs-answers=a+b"; got != want {
		t.Errorf("LiveLink: %q; want %q", got, want)
	}
}

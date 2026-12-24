package localdoor

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"se/internal/io/localdoor/talk"
)

// The door gives a form to a browser of this computer that has its key, and to nobody else: not to a foreign page, whose name may
// lead to this computer, not to a post of another page, and not for a key that is no more. The hooks beside it stay as they are.
//
// serves: IF4.h
func TestThePageOfAForm(t *testing.T) {
	const own = "127.0.0.1:27190"
	const good = `{"page":"<html>filled</html>"}`
	touched, got := 0, []string{}
	d := New(talk.Config{Port: 27190, Token: "t"})
	d.touch = func() { touched++ }
	d.pages = func(key string, page []byte) ([]byte, bool) {
		got = append(got, key+" "+string(page))
		if page == nil {
			return []byte("<html>form</html>"), key == "k1"
		}
		return []byte(`{"text":"Saved"}`), key == "k1"
	}
	for _, c := range []struct {
		what, method, path, host, origin, kind, body string
		code                                         int
		want, asked                                  string
	}{
		{"the browser opens it", "GET", "/form/k1", own, "", "", "", 200, "<html>form</html>", "k1 "},
		{"Save", "POST", "/form/k1", own, "http://" + own, "application/json", good, 200, `{"text":"Saved"}`, "k1 <html>filled</html>"},
		{"another key", "GET", "/form/k2", own, "", "", "", 410, "This form is closed", "k2 "},
		{"another key at Save", "POST", "/form/k2", own, "http://" + own, "application/json", good, 410, "closed", "k2 <html>filled</html>"},
		{"a foreign name that leads here", "GET", "/form/k1", "evil.example:27190", "", "", "", 421, "wrong Host", ""},
		{"a post of a foreign page", "POST", "/form/k1", own, "https://evil.example", "application/json", good, 403, "wrong Origin", ""},
		{"a post that names no page", "POST", "/form/k1", own, "", "application/json", good, 403, "wrong Origin", ""},
		{"a post that a plain form can make", "POST", "/form/k1", own, "http://" + own, "text/plain", good, 415, "json", ""},
		{"no page in the post", "POST", "/form/k1", own, "http://" + own, "application/json", `{}`, 400, "no page", ""},
		{"too large", "POST", "/form/k1", own, "http://" + own, "application/json", `{"page":"` + strings.Repeat("x", MaxPage) + `"}`, 413, "too large", ""},
		{"another method", "PUT", "/form/k1", own, "", "", "", 405, "GET or POST", ""},
		{"a hook has its token still", "POST", "/hook/claude", own, "http://" + own, "application/json", good, 401, "wrong token", ""},
	} {
		got, touched = nil, 0
		r := httptest.NewRequest(c.method, "http://"+own+c.path, strings.NewReader(c.body))
		r.Host = c.host
		for k, v := range map[string]string{"Origin": c.origin, "Content-Type": c.kind} {
			if v != "" {
				r.Header.Set(k, v)
			}
		}
		w := httptest.NewRecorder()
		d.ServeHTTP(w, r)
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.want) || strings.Join(got, "|") != c.asked || touched != map[bool]int{true: 1}[c.code == 200] {
			t.Errorf("%s: %d %q, asked %q, touched %d; want %d %q, %q", c.what, w.Code, w.Body, got, touched, c.code, c.want, c.asked)
		}
		if h := w.Header(); strings.HasPrefix(c.path, PagePath) && (h.Get("Cache-Control") != "no-store" || h.Get("Referrer-Policy") != "no-referrer" || !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'")) {
			t.Errorf("%s: the headers %v", c.what, h)
		}
	}
	d.pages = nil // a door with no pages, as in a program that serves none
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "http://"+own+"/form/k1", nil)
	if d.ServeHTTP(w, r); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("a door with no pages: %d", w.Code)
	}
}

// The address of a page is there while the door listens.
func TestThePageAddress(t *testing.T) {
	s := &Socket{}
	if a := s.PageAddr("k"); a != "" {
		t.Errorf("no door listens: %s", a)
	}
	s.port.Store(27190)
	if a := s.PageAddr("k"); a != "http://127.0.0.1:27190/form/k" {
		t.Error(a)
	}
}

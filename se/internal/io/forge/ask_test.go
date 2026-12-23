package forge_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"se/internal/io/forge"
)

// The issue with every page of its comments, with no sign-in in any call. A repository that GitHub does not show, and an answer
// about another issue, are errors.
// serves: F64.c
func TestAskReadsAnIssueWithNoSignIn(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.Header.Get("Authorization") != "" {
			t.Errorf("%s %s with the sign-in %q", r.Method, r.URL, r.Header.Get("Authorization"))
		}
		switch r.URL.String() {
		case "/repos/o/r":
			fmt.Fprint(w, `{"private":false}`)
		case "/repos/o/r/issues/9":
			fmt.Fprint(w, `{"number":9,"body":"the text"}`)
		case "/repos/o/r/issues/8":
			fmt.Fprint(w, `{"number":7,"body":"moved"}`)
		case "/repos/o/r/issues/9/comments?per_page=100":
			w.Header().Set("Link", "<"+srv.URL+`/repos/o/r/issues/9/comments?page=2>; rel="next"`)
			fmt.Fprint(w, `[{"id":1},{"id":2}]`)
		case "/repos/o/r/issues/9/comments?page=2":
			fmt.Fprint(w, `[{"id":3}]`)
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"message":"Not Found"}`)
		}
	}))
	defer srv.Close()
	a := forge.Ask(srv.URL, time.Now)
	if err := a.Open("o/r"); err != nil {
		t.Error(err)
	}
	if err := a.Open("o/private"); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("a repository that nobody sees: %v", err)
	}
	i, err := a.Issue("o/r", 9)
	if err != nil || i.Body != "the text" || len(i.Comments) != 3 || string(i.Comments[2]) != `{"id":3}` {
		t.Errorf("%+v %v", i, err)
	}
	if _, err := a.Issue("o/r", 8); err == nil {
		t.Error("another issue: no error")
	}
}

// Package save decides how a page gives its answers back to SE (PG1.3, DEC-2b). A page that SE served sends them
// to SE's page server; any other page keeps them in its file through obs-html's Save: in place where the browser
// has the save picker, else as a download. The page server is PG1.2's; this package holds its hook, Server.
// Reading a returned file back into SE is a later step (PG2.2).
package save

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"time"
)

// Path is the way a page's answers go back.
type Path string

const (
	Send     Path = "send" // Send posts the answers to SE's page server
	Fallback Path = "save" // Save keeps them in the file: in place, or a download
)

// Wait is the longest time Open waits for the page server: the hub's connect timeout.
const Wait = time.Second

// token is the address parameter that makes obs-html's Send post to the page's own address (its answers canary).
const token = "obs-answers"

// Server is the hook of the server path, built by PG1.2: it serves the page file and gives the served address,
// with the obs-answers token (and obs-live for the live status).
type Server interface {
	Serve(ctx context.Context, file string) (string, error)
}

// Decision is the link SE gives for a page and the path its answers take.
type Decision struct {
	Path   Path
	Link   string // the served address, or the page's file URL
	Reason string // why the fallback was taken; "" for Send
}

// Decide is obs-html's rule for a page at link: Send where the address is http or https and carries a non-empty
// obs-answers parameter (the first one, as URLSearchParams.get gives); else Fallback.
func Decide(link string) Path {
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return Fallback
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		// URLSearchParams never fails; take the pairs Go could read.
		q = lenient(u.RawQuery)
	}
	if q.Get(token) == "" {
		return Fallback
	}
	return Send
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

// Open gives the link for the page file, an absolute path. It asks s for the served address and waits at most
// Wait. With no server, an error, the time limit, or an address the page would not send from, it gives the file
// link: the page then saves. An error comes only for a path that is not absolute.
func Open(ctx context.Context, file string, s Server) (Decision, error) {
	if !filepath.IsAbs(file) {
		return Decision{}, fmt.Errorf("save: the page %q is not an absolute path", file)
	}
	fallback := func(reason string) (Decision, error) {
		return Decision{Path: Fallback, Link: fileLink(file), Reason: reason}, nil
	}
	if s == nil {
		return fallback("no page server: the page saves in place or downloads")
	}
	ctx, cancel := context.WithTimeout(ctx, Wait)
	defer cancel()
	link, err := s.Serve(ctx, file)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return fallback(fmt.Sprintf("the page server did not answer within %s", Wait))
	case err != nil:
		return fallback("the page server refused: " + err.Error())
	case Decide(link) != Send:
		return fallback(fmt.Sprintf("the page server gave %q, with no %s token", link, token))
	}
	return Decision{Path: Send, Link: link}, nil
}

// fileLink is the file URL of an absolute path: file:///C:/x.html on Windows, file:///x.html elsewhere.
func fileLink(file string) string {
	p := filepath.ToSlash(file)
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return (&url.URL{Scheme: "file", Path: p}).String()
}

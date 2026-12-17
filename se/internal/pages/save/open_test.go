package save

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// fakeServer is the page server hook in memory.
type fakeServer struct {
	link        string
	err         error
	asked       string
	hadDeadline bool
}

func (f *fakeServer) Serve(ctx context.Context, file string) (string, error) {
	f.asked = file
	_, f.hadDeadline = ctx.Deadline()
	return f.link, f.err
}

// file is an absolute path on any system: C:\work\pages\WP-12.html on Windows.
var file, _ = filepath.Abs("/work/pages/WP-12.html")

func open(t *testing.T, s Server) Decision {
	t.Helper()
	d, err := Open(context.Background(), file, s)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return d
}

// S-1: with no page server, the person gets the file and saves.
func TestNoServerFallsBackToSave(t *testing.T) {
	d := open(t, nil)
	if d.Path != Fallback || !strings.HasPrefix(d.Link, "file:///") || !strings.HasSuffix(d.Link, "/work/pages/WP-12.html") {
		t.Fatalf("got %+v; want save with the file link", d)
	}
	if !strings.Contains(d.Reason, "no page server") {
		t.Errorf("reason %q does not say there is no page server", d.Reason)
	}
}

// S-2: a served address with its token: the page sends.
func TestServedPageSends(t *testing.T) {
	link := "http://127.0.0.1:4711/WP-12.html?obs-answers=t1&obs-live=t2"
	s := &fakeServer{link: link}
	d := open(t, s)
	if d.Path != Send || d.Link != link || d.Reason != "" {
		t.Fatalf("got %+v; want send at %s", d, link)
	}
	if s.asked != file {
		t.Errorf("the hook was asked for %q; want %q", s.asked, file)
	}
}

// S-3: a refusing server: the file, with the reason.
func TestServerErrorFallsBack(t *testing.T) {
	d := open(t, &fakeServer{err: errors.New("port in use")})
	if d.Path != Fallback || !strings.HasPrefix(d.Link, "file://") {
		t.Fatalf("got %+v; want save with the file link", d)
	}
	if !strings.Contains(d.Reason, "port in use") {
		t.Errorf("reason %q does not carry the server's error", d.Reason)
	}
}

// S-4: the ask has a limit; a server that runs past it falls back.
func TestServerAskHasALimit(t *testing.T) {
	s := &fakeServer{err: context.DeadlineExceeded}
	d := open(t, s)
	if !s.hadDeadline {
		t.Error("the hook got a context without a deadline")
	}
	if d.Path != Fallback || !strings.Contains(d.Reason, "1s") {
		t.Fatalf("got %+v; want save with the limit in the reason", d)
	}
}

// S-5: an address the page would not send from is not "connected".
func TestAddressWithoutTokenFallsBack(t *testing.T) {
	d := open(t, &fakeServer{link: "http://127.0.0.1:4711/WP-12.html?obs-live=t2"})
	if d.Path != Fallback || !strings.HasPrefix(d.Link, "file://") {
		t.Fatalf("got %+v; want save with the file link", d)
	}
	if !strings.Contains(d.Reason, "obs-answers") {
		t.Errorf("reason %q does not name the missing token", d.Reason)
	}
}

// S-6: Decide is the rule of obs-html's answers canary.
func TestDecideIsThePagesRule(t *testing.T) {
	for _, c := range []struct {
		link string
		want Path
	}{
		{"file:///work/pages/WP-12.html", Fallback},
		{"file:///work/pages/WP-12.html?obs-answers=t", Fallback},
		{"http://127.0.0.1:4711/WP-12.html", Fallback},
		{"http://127.0.0.1:4711/WP-12.html?obs-answers=", Fallback},
		{"http://127.0.0.1:4711/WP-12.html?obs-live=t", Fallback},
		{"ftp://127.0.0.1/WP-12.html?obs-answers=t", Fallback},
		{"http://127.0.0.1:4711/WP-12.html?obs-answers=t", Send},
		{"HTTPS://se.example/WP-12.html?x=1&obs-answers=a%20b", Send},
		{"http://127.0.0.1:4711/WP-12.html?obs-answers=t&obs-answers=", Send},
		{"::not a link", Fallback},
	} {
		if got := Decide(c.link); got != c.want {
			t.Errorf("Decide(%q) = %q; want %q", c.link, got, c.want)
		}
	}
}

// S-7: a relative file has no file link.
func TestRelativeFileIsRefused(t *testing.T) {
	if _, err := Open(context.Background(), "pages/WP-12.html", nil); err == nil {
		t.Fatal("Open took a relative path")
	}
}

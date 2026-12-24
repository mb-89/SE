package private

import (
	"errors"
	"strings"
	"testing"

	"se/internal/errid"
	sio "se/internal/io/port"
	"se/internal/msg"
)

// The host of an address of Git and of the web; a folder of this computer has none.
func TestHostOf(t *testing.T) {
	for address, want := range map[string]string{
		"https://github.com/o/r.git": "github.com", "https://user:p%40ss@GitHub.com:443/o/r": "github.com", "https://user:p@ss%@git.example.org:443/o/r": "git.example.org",
		"git@github.com:o/r.git": "github.com", "github.com:o/r.git": "github.com", "ssh://git@github.com:22/o/r": "github.com", "git://git.example.org./r": "git.example.org",
		"https://[2001:db8::1]:8443/r": "2001:db8::1", "git@[2001:db8::1]:r": "2001:db8::1", "ssh.github.com:443/o": "ssh.github.com",
		"/w/far.git": "", "../far.git": "", "file:///w/far.git": "", `C:\repos\far.git`: "", "c:/repos/far.git": "", "": "", "./a:b/c": "",
	} {
		if got := HostOf(address); got != want {
			t.Errorf("%q: %q; want %q", address, got, want)
		}
	}
}

func listOf(t *testing.T, text string) *List {
	t.Helper()
	l, err := ParseList(text)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// Each host is public, but the ones that the private list names: as a whole, or by a term.
func TestPublicHost(t *testing.T) {
	l := listOf(t, "Jane Roe\nacme\nhost:git\\.example\\.org\nhost: .*\\.corp\n")
	for host, want := range map[string]bool{"github.com": true, "": false, "git.example.org": false, "GIT.example.org": false, "git.example.org.evil.net": true,
		"a.corp": false, "git.acme.net": false} {
		if got := l.Public(host); got != want {
			t.Errorf("%q: public %v; want %v", host, got, want)
		}
	}
	for _, bad := range []string{"host:(", "host:"} {
		if _, err := ParseList(bad); err == nil {
			t.Errorf("%q is taken as a line of the list", bad)
		}
	}
}

// F54.d: a text with something private does not go to a public host. The refusal names the place, never the text.
func TestSendRefusesSeeded(t *testing.T) {
	l := listOf(t, "Jane Roe\n")
	err := l.Send("git@github.com:o/r.git", []Text{{At: "commit 1a2b3c4, notes/a.md", Line: 12, Body: "fine\nwith Jane Roe"}, {At: "body", Body: "jane.roe@corp.net"}})
	var r *msg.Refusal
	if !errors.As(err, &r) || r.ID != errid.PrivateSendStopped {
		t.Fatalf("%v; want a refusal", err)
	}
	for _, w := range []string{"2 places", "github.com", "commit 1a2b3c4, notes/a.md line 13 column 6: private-term", "body column 1: email-address"} {
		if !strings.Contains(r.Cause, w) {
			t.Errorf("the refusal %q does not say %q", r.Cause, w)
		}
	}
	if strings.Contains(strings.ToLower(r.Error()), "roe") {
		t.Errorf("the refusal holds the private text: %q", r.Error())
	}
	many := l.Send("https://github.com/o/r", []Text{{At: "body", Body: strings.Repeat("Jane Roe\n", 25)}})
	if many == nil || !strings.Contains(many.Error(), "and 5 more") || strings.Count(many.Error(), "private-term") != maxShown {
		t.Errorf("%v; want %d places and the number of the others", many, maxShown)
	}
}

// F54.d: a host that the list calls not public gets each text with no check, and so does a folder.
func TestSendToPrivateHost(t *testing.T) {
	l := listOf(t, "Jane Roe\nhost:git\\.example\\.org\n")
	for _, address := range []string{"https://git.example.org/r", "/w/far.git"} {
		if err := l.Send(address, []Text{{At: "body", Body: "Jane Roe"}}); err != nil {
			t.Errorf("%s: %v", address, err)
		}
	}
}

// Git shows the email address of each author to everybody: it alone stops no push, and a term of the list does.
func TestAuthorEmailPasses(t *testing.T) {
	c := sio.Sent{Commit: sio.Commit{ID: "1a2b3c4d", Author: "J <j@corp.net>", Message: "Fix\n\nBy hand.\n\nCo-Authored-By: K <k@corp.net>"}}
	l := listOf(t, "Jane Roe\n")
	if err := l.Send("https://github.com/o/r", TextsOf(c)); err != nil {
		t.Errorf("the authors stop the push: %v", err)
	}
	for _, change := range []func(c *sio.Sent){func(c *sio.Sent) { c.Author = "Jane Roe <j@corp.net>" }, func(c *sio.Sent) { c.Message += "\nSigned-off-by: Jane Roe <j@corp.net>" },
		func(c *sio.Sent) { c.Message = "Ask kim@corp.net" }, func(c *sio.Sent) { c.Adds = []sio.Added{{Path: "Jane Roe.md", Line: 1, Text: "x"}} }} {
		d := c
		change(&d)
		if l.Send("https://github.com/o/r", TextsOf(d)) == nil {
			t.Errorf("%+v goes out", d)
		}
	}
}

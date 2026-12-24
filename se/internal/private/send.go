package private

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"se/internal/errid"
	sio "se/internal/io"
	"se/internal/msg"
)

// This file decides what may leave the computer (WQ4.4, F54.d): each text of a push, a pull request, an issue or a comment to a
// public host is read first, and one hit stops the send.

// RuleSend is the sentinel rule of a send.
const RuleSend = "private.send"

// Text is one text of a send. At says where it stands, such as "commit 1a2b3c4 a.md", and Line is the line of its first line
// there; 0: At says it all. Path tells a test from another file. Names is a text with the names of people, such as the author of a commit: Git shows them to
// everybody, so only the terms of the private list count in it.
type Text struct {
	At    string
	Path  string // the file that the text goes into; "": none
	Line  int
	Body  string
	Names bool
}

// maxShown is how many hits a refusal names.
const maxShown = 20

// scpAddress is the short form of an address of Git: user@host:path. A single letter before the colon is a drive.
var scpAddress = regexp.MustCompile(`^(?:[^@/\\:]+@)?(\[[0-9a-fA-F:]+\]|[^/\\:@]{2,}):`)

// HostOf gives the host of an address of Git or of the web, in lower case, with no user, password or port. A folder of this
// computer has none: "".
func HostOf(address string) string {
	address = strings.TrimSpace(address)
	if scheme, rest, ok := strings.Cut(address, "://"); ok {
		if strings.EqualFold(scheme, "file") {
			return ""
		}
		if i := strings.IndexAny(rest, "/?#"); i >= 0 {
			rest = rest[:i]
		}
		host := rest[strings.LastIndex(rest, "@")+1:]
		if in, ok := strings.CutPrefix(host, "["); ok { // an address of IPv6 holds colons
			host, _, _ = strings.Cut(in, "]")
		} else {
			host, _, _ = strings.Cut(host, ":")
		}
		return strings.TrimSuffix(strings.ToLower(host), ".")
	}
	if m := scpAddress.FindStringSubmatch(address); m != nil {
		return strings.TrimSuffix(strings.ToLower(strings.Trim(m[1], "[]")), ".")
	}
	return ""
}

// Public says whether everybody may read what is at the host: any host but none, one that a line host:<expression> of the
// private list matches as a whole, and one that holds a term of the list.
func (l *List) Public(host string) bool {
	if host == "" {
		return false
	}
	for _, re := range l.hosts {
		if re.MatchString(host) {
			return false
		}
	}
	for _, p := range l.patterns {
		if p.label == LabelPrivate && p.re.MatchString(host) {
			return false
		}
	}
	return true
}

// Send gives the refusal of a send of the texts to the address, or nil: a public host gets no text in which the list finds
// something. The refusal names each place and label, and never the text it found.
func (l *List) Send(address string, texts []Text) error {
	host := HostOf(address)
	if !l.Public(host) {
		return nil
	}
	var hits []string
	n := 0
	for _, t := range texts {
		for _, h := range l.Hits(t) {
			if n++; n > maxShown {
				continue
			}
			at := t.At
			if t.Line > 0 {
				at = fmt.Sprintf("%s line %d", at, t.Line+h.Line-1)
			} else if h.Line > 1 {
				at = fmt.Sprintf("%s line %d", at, h.Line)
			}
			hits = append(hits, fmt.Sprintf("%s column %d: %s", at, h.Column, h.Label))
		}
	}
	if n == 0 {
		return nil
	}
	if n > maxShown {
		hits = append(hits, fmt.Sprintf("and %d more", n-maxShown))
	}
	places := "1 place"
	if n > 1 {
		places = fmt.Sprintf("%d places", n)
	}
	return msg.Refuse(errid.PrivateSendStopped, fmt.Sprintf("the private check finds something private in %s of what goes to the public host %s: %s", places, host, strings.Join(hits, "; ")),
		"nothing private leaves this computer for a host that everybody can read (F54.d)",
		"take it out, in a commit by writing the commit anew, or write a neutral example such as user or example.org; is the host not public, or that kind no secret: "+
			"the person adds the line host:<expression> or off:<label> to their private list (setting "+KeyList+")")
}

// Where gives the path of the private list of c; `~/` is the folder home.
func (c Config) Where(home string) string {
	p := c.List
	if p == "" {
		p = DefaultList
	}
	if strings.HasPrefix(p, "~/") {
		p = path.Join(home, p[2:])
	}
	return p
}

// Git is what the check asks of version control: what a push sends (vcport.VersionControl).
type Git interface {
	Outgoing(remote, ref string, most int, wanted func(address string) bool) (addresses []string, sent []sio.Sent, err error)
}

// Outgoing is Send for a push of ref to the remote with the port g: it reads the commits that the remote does not have, and the
// texts more. For a host that is not public it reads none. most bounds the bytes that it reads (ErrTooMuch of the port); 0: all.
func Outgoing(g Git, l *List, remote, ref string, most int, more ...Text) error {
	addresses, sent, err := g.Outgoing(remote, ref, most, l.open)
	if err != nil {
		return err
	}
	texts := slices.Clone(more)
	for _, c := range sent {
		texts = append(texts, TextsOf(c)...)
	}
	for _, a := range addresses {
		if err := l.Send(a, texts); err != nil {
			return err
		}
	}
	return nil
}

// open says whether everybody may read what is at the address.
func (l *List) open(address string) bool { return l.Public(HostOf(address)) }

// Goes says whether a push to the remote with the port g goes to a public host. It reads no commit.
func Goes(g Git, l *List, remote string) (bool, error) {
	addresses, _, err := g.Outgoing(remote, "HEAD", 0, func(string) bool { return false })
	return slices.ContainsFunc(addresses, l.open), err
}

// TextsOf gives what a commit sends: its author and the lines of its message that name a person, the rest of its message, and
// the lines that it adds.
func TextsOf(c sio.Sent) []Text {
	id := "the message of " + c.ID
	if !strings.HasPrefix(c.ID, "tag ") {
		id = fmt.Sprintf("the message of commit %.7s", c.ID)
	}
	names, body := []string{c.Author}, strings.Split(c.Message, "\n")
	for i, l := range body {
		if k, _, ok := strings.Cut(l, ":"); ok && slices.ContainsFunc([]string{"co-authored-by", "signed-off-by"}, func(n string) bool { return strings.EqualFold(k, n) }) {
			names, body[i] = append(names, l), "" // the other lines keep their numbers
		}
	}
	out := []Text{{At: strings.TrimPrefix(id, "the message of ") + ", its author", Body: strings.Join(names, "\n"), Names: true},
		{At: id, Body: strings.Join(body, "\n")}}
	last := ""
	for _, a := range c.Adds {
		if a.Path != last {
			last = a.Path
			out = append(out, Text{At: fmt.Sprintf("commit %.7s, the name of a file", c.ID), Body: a.Path})
		}
		out = append(out, Text{At: fmt.Sprintf("commit %.7s, %s", c.ID, a.Path), Path: a.Path, Line: a.Line, Body: a.Text})
	}
	return out
}

// Hits gives what the list finds in the text of a send and what can be real (invented.go).
func (l *List) Hits(t Text) []Hit {
	soft := t.Path != "" && Mild(t.Path)
	_, found := l.scrub(t.Body, func(p pattern, g []string) bool {
		if p.label == LabelPrivate {
			return true
		}
		if p.user > 0 {
			return !t.Names && realUser(p.user, l.user)(g, soft)
		}
		return !t.Names && (p.real == nil || p.real(g, soft))
	})
	return found
}

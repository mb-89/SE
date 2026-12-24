package vcs

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io"
)

// This file reads one commit through the kept process, so that no git starts for it. It answers only what it can say as git
// does (errAsk else): the trailers of a message whose last paragraph is nothing else. The history is Git's: nothing here goes
// from a commit to those before it.

// objectsMost is how many commits a process keeps.
const objectsMost = 20000

// object is a commit as Git stores it.
type object struct {
	sio.Commit      // with no files
	sure       bool // its trailers are read as git reads them
}

// object gives the commit id. What it says never changes, so each is read once in a process.
func (r *Real) object(id string) (o object, err error) {
	k, ok := r.facts(), false
	if k.do(func() { o, ok = k.objects[id] }); ok {
		return o, nil
	}
	return shared(r, "object "+id, func() (object, error) {
		_, typ, b, err := r.ask("contents", id)
		if err != nil || typ != "commit" {
			return object{}, cmp.Or(err, errAsk)
		}
		o, err := objectOf(id, string(b))
		if err == nil {
			k.keepObject(o)
		}
		return o, err
	})
}

func (f *facts) keepObject(o object) {
	f.do(func() {
		if len(f.objects) > objectsMost {
			clear(f.objects)
		}
		f.objects[o.ID] = o
	})
}

// headLines gives the lines of the commit id above its message, as the commit itself says; none where it does not read.
func (r *Real) headLines(id string) []string {
	_, typ, b, err := r.ask("contents", id)
	if err != nil || typ != "commit" {
		return nil
	}
	head, _, _ := strings.Cut(string(b), "\n\n")
	return strings.Split(head, "\n")
}

// parent says whether the commit id names old as a parent of it. Where it does not read, nobody knows.
func (r *Real) parent(old, id string) bool { return slices.Contains(r.headLines(id), "parent "+old) }

// objectOf reads the text of a commit: its headers, a blank line and the message.
func objectOf(id, text string) (object, error) {
	head, message, _ := strings.Cut(text, "\n\n")
	o := object{Commit: sio.Commit{ID: id, Message: strings.TrimSpace(message)}, sure: true}
	for _, l := range strings.Split(head, "\n") {
		name, value, _ := strings.Cut(l, " ")
		switch name {
		case "encoding":
			return o, errAsk // git writes the message in another one
		case "author":
			var err error
			if o.Author, o.Date, err = signed(value); err != nil {
				return o, err
			}
		}
	}
	if o.Date.IsZero() {
		return o, errAsk
	}
	o.Trailers, o.sure = plainTrailers(message)
	return o, nil
}

// signed reads "<name> <<mail>> <seconds> <zone>".
func signed(s string) (who string, at time.Time, err error) {
	i := strings.LastIndex(s, "> ")
	f := strings.Fields(s[max(i, 0):])
	if i < 0 || len(f) != 3 || len(f[2]) != 5 || strings.HasPrefix(s, "<") || strings.HasPrefix(s, " ") || strings.Contains(s[:i], "  ") {
		return "", at, errAsk
	}
	sec, err := strconv.ParseInt(f[1], 10, 64)
	zone, zerr := strconv.Atoi(f[2])
	if err != nil || zerr != nil || sec <= 0 {
		return "", at, errAsk
	}
	at, err = time.Parse(time.RFC3339, time.Unix(sec, 0).In(time.FixedZone("", (zone/100*60+zone%100)*60)).Format(time.RFC3339))
	return s[:i+1], at, err
}

// mayTrail finds a line that git can take for a trailer, or for one that it wrote.
var mayTrail = regexp.MustCompile(`(?m)^(?:[A-Za-z0-9-]+[ \t]*:|\(cherry picked from commit )`)

// plainTrailers reads the trailers of a message where nobody can read them in two ways: the last paragraph is not the first
// one, and each of its lines is "Key: value"; or no line of it can be one. sure is false for any other.
func plainTrailers(message string) (ts sio.Trailers, sure bool) {
	text := strings.TrimRight(message, "\n")
	paragraphs := strings.Split(text, "\n\n")
	last := strings.Trim(paragraphs[len(paragraphs)-1], "\n")
	if strings.Contains(text, "\r") || strings.HasPrefix(text, "\n") || strings.Contains("\n"+last, "\n#") {
		return nil, false // git leaves out a comment, and may look above it
	}
	if len(paragraphs) == 1 || !mayTrail.MatchString(last) { // the title is no block of trailers, nor is a text without one
		return nil, true
	}
	for _, l := range strings.Split(last, "\n") {
		key, value, ok := strings.Cut(l, ": ")
		if !ok || strings.TrimSpace(value) == "" || strings.Trim(key, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-") != "" || key == "" {
			return nil, false
		}
		ts = append(ts, sio.Trailer{Key: key, Value: strings.TrimSpace(value)})
	}
	return ts, true
}

package vcs

import (
	"regexp"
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
	sio.Commit // with no files
	tree       string
	parents    []string
	sure       bool // git reads it in the same way
}

// object gives the commit id. What it says never changes, so each is read once in a process.
func (r *Real) object(id string) (object, error) {
	k := r.facts()
	k.mu.Lock()
	o, ok := k.objects[id]
	k.mu.Unlock()
	if ok {
		return o, nil
	}
	o, err := r.stored(id)
	if err == nil {
		k.keep(id, o)
	}
	return o, err
}

func (f *facts) keep(id string, o object) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.objects == nil || len(f.objects) > objectsMost {
		f.objects = map[string]object{}
	}
	f.objects[id] = o
}

// stored asks the kept process for the commit id: what git shows in its place (git replace) can change its files and its parents.
func (r *Real) stored(id string) (object, error) {
	_, typ, b, err := r.ask("contents", id)
	if err == nil && typ != "commit" {
		err = errAsk
	}
	if err != nil {
		return object{}, err
	}
	return objectOf(id, string(b)), nil
}

// objectOf reads the text of a commit: its headers, a blank line and the message.
func objectOf(id, text string) object {
	head, message, _ := strings.Cut(text, "\n\n")
	o := object{Commit: sio.Commit{ID: id, Message: strings.TrimSpace(message)}}
	o.Trailers, o.sure = plainTrailers(message)
	for _, l := range strings.Split(head, "\n") {
		name, value, _ := strings.Cut(l, " ")
		switch name {
		case "tree":
			o.tree = value
		case "parent":
			o.parents = append(o.parents, value)
		case "encoding":
			o.sure = false // git writes the message in another one
		case "author":
			o.Author, o.Date, _ = signed(value)
		}
	}
	o.sure = o.sure && !o.Date.IsZero()
	return o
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

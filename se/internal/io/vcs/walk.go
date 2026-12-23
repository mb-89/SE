package vcs

import (
	"cmp"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	sio "se/internal/io"
)

// This file reads the history through the kept process, commit by commit, so that no git starts for it: a push asks for the
// history of two branches, for the newest commit and for the checkpoints, and each start costs. It answers only what it can
// say as git does (errAsk else): the order of git log, and the trailers of a message whose last paragraph is nothing else.

// walkMost is the longest history that SE walks. A longer one takes more round trips than a start of git costs.
const walkMost = 20000

// object is a commit as Git stores it.
type object struct {
	sio.Commit // with no files
	parents    []string
	at         int64 // when it was committed, in seconds: git log goes by it
	sure       bool  // its trailers are read as git reads them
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
	_, typ, b, err := r.ask("contents", id)
	if err != nil {
		return object{}, err
	}
	if typ != "commit" {
		return object{}, errAsk
	}
	if o, err = objectOf(id, string(b)); err != nil {
		return object{}, err
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.objects == nil || len(k.objects) > 2*walkMost {
		k.objects = map[string]object{}
	}
	k.objects[id] = o
	return o, nil
}

// objectOf reads the text of a commit: its headers, a blank line and the message.
func objectOf(id, text string) (object, error) {
	head, message, _ := strings.Cut(text, "\n\n")
	o := object{Commit: sio.Commit{ID: id, Message: strings.TrimSpace(message)}, sure: true}
	for _, l := range strings.Split(head, "\n") {
		name, value, _ := strings.Cut(l, " ")
		switch name {
		case "parent":
			o.parents = append(o.parents, value)
		case "encoding":
			return o, errAsk // git writes the message in another one
		case "author", "committer":
			who, date, err := signed(value)
			if err != nil {
				return o, err
			}
			if name == "author" {
				o.Author, o.Date = who, date
			} else {
				o.at = date.Unix()
			}
		}
	}
	if o.Date.IsZero() || o.at == 0 {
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

// parentsPlain says whether each commit names its parents itself: the old file grafts says it otherwise.
func (r *Real) parentsPlain() bool {
	h, err := r.where()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(h.common, "info", "grafts"))
	return errors.Is(err, os.ErrNotExist)
}

// walk gives the commit id and those that it builds on, in the order of git log, until one of them is the last wanted.
func (r *Real) walk(id string, last func(o object, n int) bool) ([]object, error) {
	cut, err := r.cuts()
	if err != nil || !r.parentsPlain() {
		return nil, errAsk
	}
	var q []object // git's queue: the newest commit last, and of two of one second the one that came first
	seen := map[string]bool{}
	add := func(id string) error {
		if seen[id] {
			return nil
		}
		seen[id] = true
		o, err := r.object(id)
		if err == nil && cut[id] {
			o.parents = nil
		}
		if err == nil {
			i, _ := slices.BinarySearchFunc(q, o.at, func(o object, at int64) int { return cmp.Compare(o.at, at) })
			q = slices.Insert(q, i, o)
		}
		return err
	}
	if err := add(id); err != nil {
		return nil, err
	}
	var out []object
	for len(q) > 0 {
		o := q[len(q)-1]
		q = q[:len(q)-1]
		if out = append(out, o); last(o, len(out)) {
			return out, nil
		}
		if len(out) > walkMost {
			return nil, errAsk
		}
		for _, p := range o.parents {
			if err := add(p); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// whole gives the history of the commit id.
func (r *Real) whole(id string) ([]object, error) {
	return r.walk(id, func(object, int) bool { return false })
}

// sureOf gives the commits of os, when the trailers of each are read as git reads them.
func sureOf(os []object) ([]sio.Commit, error) {
	out := make([]sio.Commit, len(os))
	for i, o := range os {
		if !o.sure {
			return nil, errAsk
		}
		out[i] = o.Commit
		out[i].Trailers = slices.Clone(o.Trailers)
	}
	return out, nil
}

// trailedOf is Trailed for commits that the walk read; errAsk where only git knows the answer or its order.
func (r *Real) trailedOf(ref, key string) (cs []sio.Commit, from []string, err error) {
	ids, err := r.fixed(ref)
	if err != nil {
		return nil, nil, errAsk
	}
	a, b, isRange := strings.Cut(ids, "..")
	if !isRange {
		b = a
	}
	if isRange && a == b {
		return nil, nil, nil
	}
	os, err := r.whole(b)
	if err != nil {
		return nil, nil, errAsk
	}
	outside := map[string]bool{}
	if isRange {
		behind, err := r.whole(a)
		if err != nil {
			return nil, nil, errAsk
		}
		for _, o := range behind {
			outside[o.ID] = true
		}
	}
	for _, o := range os {
		if outside[o.ID] {
			continue
		}
		if !o.sure && strings.Contains(strings.ToLower(o.Message), strings.ToLower(key)) { // else it has no such trailer
			return nil, nil, errAsk
		}
		if o.sure && o.Trailers.Get(key) != "" {
			cs = append(cs, sio.Commit{ID: o.ID, Date: o.Date, Trailers: slices.Clone(o.Trailers)})
		}
		if !isRange {
			from = []string{o.ID} // the oldest one at the end
			continue
		}
		if len(o.parents) == 0 {
			from = append(from, o.ID)
		}
		for _, p := range o.parents {
			if outside[p] && !slices.Contains(from, p) {
				from = append(from, p)
			}
		}
	}
	if isRange && len(from) > 1 { // their order is git's
		return nil, nil, errAsk
	}
	return cs, from, nil
}

// joinsMost is the most joins that the walk answers: each of them looks at the whole history again.
const joinsMost = 200

// joinsOf is Joins for commits that the walk read; errAsk where only git knows.
func (r *Real) joinsOf(ref, remote string) ([]sio.Join, error) {
	ids, err := r.fixed(ref)
	cut, cerr := r.cuts()
	if err != nil || cerr != nil {
		return nil, errAsk
	}
	a, b, isRange := strings.Cut(ids, "..")
	if !isRange {
		a, b = "", a
	}
	all, err := r.whole(b)
	if err != nil {
		return nil, errAsk
	}
	parents := map[string][]string{}
	order := make([]string, len(all))
	for i, o := range all {
		parents[o.ID], order[i] = o.parents, o.ID
	}
	below := func(ids ...string) map[string]bool { // these commits, and what they build on
		seen := map[string]bool{}
		for len(ids) > 0 {
			id := ids[len(ids)-1]
			if ids = ids[:len(ids)-1]; !seen[id] {
				seen[id] = true
				ids = append(ids, parents[id]...)
			}
		}
		return seen
	}
	outside := map[string]bool{}
	if a != "" {
		if parents[a] == nil && !slices.Contains(order, a) { // it is no part of this history: its own is another walk
			behind, err := r.whole(a)
			if err != nil {
				return nil, errAsk
			}
			for _, o := range behind {
				outside[o.ID] = true
			}
		} else {
			outside = below(a)
		}
	}
	if remote != "" {
		tips, err := r.remoteTips(remote)
		if err != nil {
			return nil, errAsk
		}
		for _, tip := range tips {
			there, err := r.whole(tip)
			if err != nil {
				return nil, errAsk
			}
			for _, o := range there {
				outside[o.ID] = true
			}
		}
	}
	var js []sio.Join
	for _, o := range all {
		if len(o.parents) < 2 || outside[o.ID] {
			continue
		}
		if len(o.parents) > 2 || len(js) == joinsMost { // git compares the first parent with all the others at once
			return nil, errAsk
		}
		one, two := below(o.parents[0]), below(o.parents[1])
		j := sio.Join{ID: o.ID, Message: o.Message, Parents: slices.Clone(o.parents)}
		held := map[string]bool{} // what a base holds: no base itself
		for _, id := range order {
			if !one[id] || !two[id] || held[id] {
				continue
			}
			for q := range below(id) {
				held[q] = true
			}
			j.Bases = append(j.Bases, id)
		}
		// By dates a base can come before one that it is held by, when a clock went back.
		j.Bases = slices.DeleteFunc(slices.Clone(j.Bases), func(id string) bool {
			return slices.ContainsFunc(j.Bases, func(o string) bool { return o != id && below(o)[id] })
		})
		for _, id := range order {
			if cut[id] && (one[id] || two[id]) && !held[id] {
				j.Cut = append(j.Cut, id)
			}
		}
		js = append(js, j)
	}
	return js, nil
}

// remoteTips gives the commits that the branches of the remote have here, from Git's own files.
func (r *Real) remoteTips(remote string) ([]string, error) {
	h, err := r.where()
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(h.common, "reftable")); err == nil {
		return nil, errAsk
	}
	names := map[string]bool{}
	begin := "refs/remotes/" + remote + "/"
	dir := filepath.Join(h.common, filepath.FromSlash(begin))
	err = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !strings.HasSuffix(p, ".lock") {
			rel, _ := filepath.Rel(dir, p)
			names[begin+filepath.ToSlash(rel)] = true
		}
		return err
	})
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, errAsk
	}
	b, err := r.read(filepath.Join(h.common, "packed-refs"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, errAsk
	}
	for l := range strings.Lines(string(b)) {
		if _, n, ok := strings.Cut(strings.TrimRight(l, "\r\n"), " "); ok && strings.HasPrefix(n, begin) {
			names[n] = true
		}
	}
	tips := map[string]bool{}
	for n := range names {
		id, err := r.tip(n)
		if errors.Is(err, errMissing) && n == begin+"HEAD" { // it names a branch that is gone: git leaves it out too
			continue
		}
		if err != nil {
			return nil, errAsk
		}
		tips[id] = true
	}
	return slices.Collect(maps.Keys(tips)), nil
}

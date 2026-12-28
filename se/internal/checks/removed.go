package checks

import (
	"bytes"
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/items"
	"se/internal/state"
)

// This file says what the work deletes: when something goes, the person hears what is lost, and what it was for.

// Removal is a thing that the work deletes: an item, a test, or a whole file with the things in it.
type Removal struct {
	Name string   // its ID or its path, for a list of names
	What string   // the same with its title and its place
	For  []string // what it was for, by the links that it had
	Up   bool     // a story, a use case or a requirement: it is for nothing else, and other things rest on it
	Left []string // those that still name it
}

func (r Removal) line() string {
	switch {
	case r.Up && len(r.Left) == 0:
		return r.What + ", and nothing names it any more"
	case r.Up:
		return r.What + ", still named by " + strings.Join(r.Left, ", ")
	}
	if len(r.For) == 0 {
		return r.What + ", and no link said what for"
	}
	return r.What + ", for " + strings.Join(r.For, ", ")
}

// Removals gives what the commits from the commit from up to work delete; with work "" what the files as they are now lack. A thing or a file that
// moved to another place is not deleted.
func Removals(x sio.IO, from, work string) ([]Removal, error) {
	span := from
	now := func(p string) ([]byte, error) { return x.Files.Read(p) }
	if work != "" {
		span = from + ".." + work
		now = func(p string) ([]byte, error) { return x.VCS.Show(work, p) }
	}
	changed, err := x.VCS.Changed(span)
	if err != nil {
		return nil, err
	}
	needs := newRun(x).needs()
	type file struct {
		p     string
		b     []byte
		nodes []Node
		gone  bool
		taken bool // of a new file: an old one moved to it
	}
	var olds, fresh []file
	still := map[string]bool{} // the things that a changed file defines now
	missing := func(p string, err error) bool {
		if err == nil || errors.Is(err, sio.ErrNotFound) {
			return err != nil
		}
		if work == "" {
			_, err = x.Files.List(p) // a folder stands there now
		}
		return work == "" && err == nil
	}
	for _, p := range changed {
		old, err := x.VCS.Show(from, p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		was := err == nil
		b, err := now(p)
		gone := missing(p, err)
		if err != nil && !gone {
			return nil, err
		}
		if !gone {
			ns := nodesOf(p, b, needs)
			for _, n := range ns {
				still[n.ID] = still[n.ID] || n.Kind != "" // a row of any table with an ID in it defines nothing
			}
			if !was {
				fresh = append(fresh, file{p: p, b: b, nodes: ns})
			}
		}
		if was {
			olds = append(olds, file{p: p, b: old, nodes: nodesOf(p, old, needs), gone: gone})
		}
	}
	moved := func(f file, same func(f, to file) bool) bool { // each new file is the new place of one old one
		i := slices.IndexFunc(fresh, func(to file) bool { return !to.taken && same(f, to) })
		if i >= 0 {
			fresh[i].taken = true
		}
		return i >= 0
	}
	same := func(f, to file) bool { return len(f.b) > 0 && bytes.Equal(f.b, to.b) }
	links := func(f file) string {
		var on []string
		for _, n := range f.nodes {
			on = append(on, n.Name+" "+strings.Join(n.names(), " "))
		}
		return strings.TrimSpace(strings.Join(on, ";"))
	}
	renamed := func(f, to file) bool { // code with another name and a change, for the same as before
		return isCode(f.p) && path.Ext(f.p) == path.Ext(to.p) && links(f) != "" && links(f) == links(to)
	}
	olds = slices.DeleteFunc(olds, func(f file) bool { return f.gone && moved(f, same) })
	olds = slices.DeleteFunc(olds, func(f file) bool { return f.gone && moved(f, renamed) })
	var today *graph
	left := func(id string) (names []string, here bool) { // what names the thing now, and whether another page defines it
		if today == nil {
			today = newRun(x).graph()
		}
		if i, _, ok := today.find(id); ok { // a row of any table with the ID in it defines nothing
			here = today.nodes[i].Kind != ""
		}
		for _, n := range today.nodes {
			if slices.Contains(n.names(), id) {
				names = append(names, n.ID)
			}
		}
		return names, here
	}
	removal := func(n Node, what string) Removal {
		r := Removal{Name: n.ID, What: what, For: n.names()}
		if n.Kind != "" && !canGo(n.Kind) && stage(n.Kind) < stage(items.KindDesign) {
			r.Up = true
			r.Left, _ = left(n.ID)
		}
		return r
	}
	var out []Removal
	for _, f := range olds {
		lost := slices.DeleteFunc(slices.Clone(f.nodes), func(n Node) bool {
			if still[n.ID] {
				return true
			}
			_, here := left(n.ID)
			return here
		})
		if !f.gone {
			for _, n := range lost {
				out = append(out, removal(n, n.label()))
			}
			continue
		}
		if len(f.nodes) > 0 && len(lost) == 0 { // each thing of it stands elsewhere
			continue
		}
		whole := Removal{Name: f.p, What: f.p}
		for _, n := range lost {
			if n.Own {
				own := removal(n, strings.TrimSpace(n.ID+" "+n.Title)+" ("+f.p+")")
				own.For = append(whole.For, own.For...)
				whole = own
			} else {
				whole.For = append(whole.For, n.names()...)
			}
		}
		whole.For = once(whole.For)
		out = append(out, whole)
	}
	return out, nil
}

// shownRemoved is how many of the things that go the answer of a push names.
const shownRemoved = 10

// RemovedLine says in one line what the commits from the commit from up to work delete, for the answer of a push; "" for nothing. A push does not
// stop for it.
func RemovedLine(x sio.IO, from, work string) string {
	rs, err := Removals(x, from, work)
	if err != nil {
		return "not known what this work deletes (" + err.Error() + ")"
	}
	if len(rs) == 0 {
		return ""
	}
	var names []string
	for _, r := range rs[:min(len(rs), shownRemoved)] {
		if len(r.For) > 0 && !r.Up {
			r.Name += " (for " + strings.Join(r.For, ", ") + ")"
		}
		names = append(names, r.Name)
	}
	list, things := strings.Join(names, ", "), "1 thing"
	if n := len(rs); n > 1 {
		things = fmt.Sprintf("%d things", n)
	}
	if n := len(rs) - shownRemoved; n > 0 {
		list += fmt.Sprintf(" and %d more", n)
	}
	return "this work deletes " + things + ": " + list
}

// removedLines gives the list whole for se check --trace: what the work lacks that the dev branch had where the work began.
func removedLines(x sio.IO) []string {
	from, _, err := lastPush(x, state.Read(x, Settings(), ""))
	if err == nil && from == "" {
		return nil
	}
	var rs []Removal
	if err == nil {
		rs, err = Removals(x, from, "")
	}
	if err != nil {
		return []string{"not known what this work deletes (" + err.Error() + ")"}
	}
	if len(rs) == 0 {
		return nil
	}
	out := []string{"this work deletes:"}
	for _, r := range rs {
		out = append(out, "  "+r.line())
	}
	return out
}

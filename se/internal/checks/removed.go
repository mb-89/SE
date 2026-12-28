package checks

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"

	sio "se/internal/io"
	"se/internal/state"
)

// This file says what the work deletes: when something goes, the person hears what is lost, and what it was for.

// Removal is a thing that the work deletes: an item, a test, or a whole file with the things in it.
type Removal struct {
	Name string   // its ID or its path, for a list of names
	What string   // the same with its title and its place
	For  []string // what it was for, by the links that it had
}

func (r Removal) line() string {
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
		old   []byte
		nodes []Node
		gone  bool
	}
	var olds []file
	var fresh [][]byte         // the bytes of the files that are new
	still := map[string]bool{} // the things that a changed file has now
	for _, p := range changed {
		old, err := x.VCS.Show(from, p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		was := err == nil
		b, err := now(p)
		if err != nil && !errors.Is(err, sio.ErrNotFound) {
			return nil, err
		}
		if err == nil {
			for _, n := range nodesOf(p, b, needs) {
				still[n.ID] = true
			}
			if !was {
				fresh = append(fresh, b)
			}
		}
		if was {
			olds = append(olds, file{p, old, nodesOf(p, old, needs), err != nil})
		}
	}
	var out []Removal
	for _, f := range olds {
		if f.gone && slices.ContainsFunc(fresh, func(b []byte) bool { return bytes.Equal(b, f.old) }) {
			continue
		}
		lost := slices.DeleteFunc(slices.Clone(f.nodes), func(n Node) bool { return still[n.ID] })
		if !f.gone {
			for _, n := range lost {
				out = append(out, Removal{n.ID, n.label(), n.names()})
			}
			continue
		}
		if len(f.nodes) > 0 && len(lost) == 0 { // each thing of it stands elsewhere
			continue
		}
		whole := Removal{Name: f.p, What: f.p}
		for _, n := range lost {
			if whole.For = append(whole.For, n.names()...); n.Own {
				whole.Name, whole.What = n.ID, strings.TrimSpace(n.ID+" "+n.Title)+" ("+f.p+")"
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
		names = append(names, r.Name)
	}
	list, things := strings.Join(names, ", "), "1 thing"
	if n := len(rs); n > 1 {
		things = fmt.Sprintf("%d things", n)
	}
	if n := len(rs) - shownRemoved; n > 0 {
		list += fmt.Sprintf(" and %d more", n)
	}
	return "this work deletes " + things + ": " + list + "; se check --trace says what each was for"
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

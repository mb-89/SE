package checks

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"maps"
	"path"
	"slices"

	"se/internal/checks/errshape"
	"se/internal/items"
	"se/internal/sentinel/sentinelname"
)

// This file keeps over a restart what the owner knows of each file, so that a start checks what changed since, and not the whole project.
// The kept file is a copy that anybody can delete: the next start then checks each file, with the same findings at its end. One that
// does not read, of another program or of other settings counts as none.

// Keep is where the owner keeps what it knows of the files for its next start; the zero value keeps nothing.
type Keep struct {
	Store interface { // whole files in the state folder of the workspace
		Read(name string) ([]byte, error)
		Write(name string, data []byte) error
	}
	Program string // names the build of SE: another one can find something else in the same bytes
}

// keptName is the name of the file in the store.
const keptName = "checks.gob"

// knowledge is what the owner knew when no file was due.
type knowledge struct {
	Program string
	Inputs  map[string][sha256.Size]byte // the files that all findings rest on
	Tree    []string
	Files   map[string]followed
	IDs     items.IDs // what the index said of the IDs that the findings rest on
	Doors   map[string]map[string]map[string]errshape.Door
}

func (k Keep) read() (w knowledge, ok bool) {
	if k.Store == nil || k.Program == "" {
		return w, false
	}
	b, err := k.Store.Read(keptName)
	if err != nil || len(b) < sha256.Size {
		return w, false
	}
	sum := sha256.Sum256(b[sha256.Size:])
	ok = bytes.Equal(b[:sha256.Size], sum[:]) && gob.NewDecoder(bytes.NewReader(b[sha256.Size:])).Decode(&w) == nil && w.Program == k.Program
	return w, ok
}

func (k Keep) write(w knowledge) {
	w.Program = k.Program
	b := bytes.NewBuffer(make([]byte, sha256.Size))
	if gob.NewEncoder(b).Encode(w) != nil {
		return
	}
	sum := sha256.Sum256(b.Bytes()[sha256.Size:])
	copy(b.Bytes(), sum[:])
	_ = k.Store.Write(keptName, b.Bytes()) // else the next start checks each file
}

// save keeps what the owner knows, once no file is due and it checked more files since the last time than a start checks at once.
func (o *Owner) save() {
	if w, ok := o.knows(); ok {
		o.keep.write(w)
	}
}

func (o *Owner) knows() (w knowledge, ok bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.keep.Store == nil || o.keep.Program == "" || !o.se || o.fresh <= passBatch || len(o.due) > 0 || len(o.bad) > 0 || o.merges.Now() {
		return w, false
	}
	tree, err := Tree(o.x.VCS)
	if err != nil {
		return w, false
	}
	if w.IDs, err = o.saidOf(o.files); err != nil {
		return w, false
	}
	// The findings are those up to the mark. What the index and the tree said is of now: nothing may have changed in between.
	ch, err := items.AskRecord[items.Changes](o.x.Hub, sentinelname.ModuleName, "se", items.SinceName, map[string]any{items.FieldMark: o.mark})
	if err != nil || ch.New || ch.All || len(ch.IDs)+len(ch.Twice) > 0 || slices.ContainsFunc(ch.Paths, func(p string) bool { return !o.same(p) }) {
		return w, false
	}
	w.Inputs, w.Tree, w.Files = maps.Clone(o.inputs), tree, maps.Clone(o.files)
	maps.DeleteFunc(w.Files, func(_ string, f followed) bool { // an input that did not read can read at the next start
		return slices.ContainsFunc(f.Res.Missed, func(m Missed) bool { return m.Later || m.Err != nil })
	})
	w.Doors = maps.Clone(o.doors)
	for dir, fs := range w.Doors {
		w.Doors[dir] = maps.Clone(fs)
	}
	o.fresh = 0
	return w, true
}

// same says whether p has the bytes that the owner knows: an index that no watcher helps names each file with an open change.
func (o *Owner) same(p string) bool {
	if sum, in := o.inputs[p]; in {
		return sum == o.sum(p)
	}
	f, held := o.files[p]
	return held && f.Sum == o.sum(p)
}

// recall takes in what the owner before this one knew, after again made each file due. What it leaves due is what can have another
// finding now: a file with other bytes, and one that rests on something else that changed. The caller holds o.mu.
func (o *Owner) recall(tree map[string]bool) {
	w, ok := o.keep.read()
	if !ok || !maps.Equal(w.Inputs, o.inputs) {
		return
	}
	now, err := o.saidOf(w.Files)
	if err != nil {
		return
	}
	news, _, err := sinceHead(o.x.VCS) // the rule on the IDs reads these alone
	if err != nil {
		return
	}
	other := map[string]bool{} // the files with other bytes, and those that came or went
	moved := map[string]bool{} // those that came or went, and the folders that hold them
	uses := false
	note := func(p string, came bool) {
		other[p] = true
		if came {
			within(moved, p)
			uses = uses || isCode(p)
		}
	}
	there, was := map[string]bool{}, setOfAll(w.Tree)
	for p := range tree {
		if within(there, p); !was[p] {
			note(p, true)
		}
	}
	for p := range was {
		if !tree[p] {
			note(p, true)
		}
	}
	due := setOfAll(news)
	for p := range o.due {
		if f, held := w.Files[p]; !held || o.sum(p) != f.Sum {
			due[p] = true
			note(p, false)
		}
	}
	ids, kinds, twice := differing(w.IDs.Known, now.Known), differing(w.IDs.Kinds, now.Kinds), map[string]bool{}
	for _, both := range []map[string][]string{w.IDs.Twice, now.Twice} {
		for id := range both {
			twice[id] = !slices.Equal(w.IDs.Twice[id], now.Twice[id])
		}
	}
	some := now.Items > 0
	first := some != (w.IDs.Items > 0)
	in := func(set map[string]bool) func(string) bool { return func(s string) bool { return set[s] } }
	for p, f := range w.Files {
		r := f.Rests
		switch {
		case !tree[p], r.Git, r.Suite != "", r.None && first, r.Uses && uses, twice[r.Twice],
			slices.ContainsFunc(r.IDs, in(ids)), slices.ContainsFunc(r.Kinds, in(kinds)), slices.ContainsFunc(r.Texts, in(other)),
			// Nobody follows a file that the tree does not hold, such as one that Git ignores.
			slices.ContainsFunc(r.Links, func(l string) bool { return moved[l] || !there[l] }):
			due[p] = true
		}
	}
	for p := range o.due { // the files that are gone, too
		if _, held := w.Files[p]; held && !due[p] {
			delete(o.due, p)
		}
	}
	for p := range w.Files {
		if !tree[p] {
			o.due[p] = true
		}
	}
	if o.files, o.recalled, o.project.some = w.Files, true, &some; w.Doors != nil {
		o.project.doors = w.Doors
	}
}

// saidOf gives what the index says now of the IDs that the findings of fs rest on.
func (o *Owner) saidOf(fs map[string]followed) (items.IDs, error) {
	ids := map[string]bool{}
	for _, f := range fs {
		for _, id := range append(slices.Clone(f.Rests.IDs), f.Rests.Twice) {
			ids[id] = id != ""
		}
	}
	delete(ids, "")
	out := items.IDs{Twice: map[string][]string{}}
	for part := range slices.Chunk(append(slices.Sorted(maps.Keys(ids)), ""), batch) { // "" makes one ask of none, for the number of items
		got, err := items.AskIDs(o.x.Hub, sentinelname.ModuleName, part)
		if err != nil {
			return out, err
		}
		out.Known, out.Kinds, out.Items = append(out.Known, got.Known...), append(out.Kinds, got.Kinds...), got.Items
		maps.Copy(out.Twice, got.Twice)
	}
	return out, nil
}

// within adds p to set, and each folder that holds it.
func within(set map[string]bool, p string) {
	for ; p != "." && p != "/" && !set[p]; p = path.Dir(p) {
		set[p] = true
	}
}

// differing gives what only one of a and b holds.
func differing(a, b []string) map[string]bool {
	x, y := setOfAll(a), setOfAll(b)
	out := map[string]bool{}
	for _, both := range []map[string]bool{x, y} {
		for s := range both {
			out[s] = x[s] != y[s]
		}
	}
	return out
}

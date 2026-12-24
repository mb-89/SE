package items

// This file answers files/since: which files of the project changed after a change that the caller names, and which IDs
// came or went with them. The index is the one follower of the files. Who keeps something per file asks here, and
// watches no file itself. Each burst writes the mark of its last change to files/changed: a reader then knows that it
// must ask, and it misses nothing when it sees only the last of many bursts.

import (
	"crypto/rand"
	"encoding/hex"
	"slices"
	"strconv"
	"strings"

	"se/internal/io/files/filerules"
	"se/internal/msg"
	"se/internal/vc"
)

const (
	// SinceName is the request for the changes after a mark.
	SinceName = "files/since"
	// FilesName is the value that holds the mark of the last change.
	FilesName = "files/changed"
	// FieldMark is the mark in the value of FilesName.
	FieldMark = "mark"
)

// most is the most paths that the journal holds, such as those of a build into a folder that Git ignores.
const most = 20000

// Changes is the answer of files/since.
type Changes struct {
	Mark  string   `json:"mark"`            // the last change: name it in the next ask
	Paths []string `json:"paths"`           // the files that changed, came or went; a file of a lost event may have its old bytes
	IDs   []string `json:"ids"`             // the IDs that came or went
	Twice []string `json:"twice"`           // the IDs, in their normal form, whose items changed while two or more name them
	All   bool     `json:"all"`             // the paths are too many to name: each file may have changed
	New   bool     `json:"new"`             // the index does not know the mark: nothing that was known before holds
	Files []byte   `json:"files,omitempty"` // the bytes of these files, for filerules.Learn: the asker opens none of them again
}

// journal notes for each path and ID the number of its last change since the index started.
type journal struct {
	start             string // tells one start of an index from another
	n, floor          uint64 // the last change, and the last one whose paths were dropped
	paths, ids, twice map[string]uint64
}

func newJournal() journal {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return journal{start: hex.EncodeToString(b), paths: map[string]uint64{}, ids: map[string]uint64{}, twice: map[string]uint64{}}
}

func (j *journal) mark() string { return j.start + "." + strconv.FormatUint(j.n, 10) }

// moved notes a change of ps as one change.
func (j *journal) moved(ps ...string) {
	if len(ps) == 0 {
		return
	}
	j.n++
	for _, p := range ps {
		j.paths[p] = j.n
	}
	if len(j.paths) > most {
		j.floor = j.n
		clear(j.paths)
	}
}

// Since gives the changes after mark; "" stands for no mark.
func (x *Index) Since(mark string) Changes {
	x.mu.RLock()
	defer x.mu.RUnlock()
	j := &x.journal
	out := Changes{Mark: j.mark()}
	start, num, _ := strings.Cut(mark, ".")
	n, err := strconv.ParseUint(num, 10, 64)
	if start != j.start || err != nil {
		out.New = true
		return out
	}
	after := func(m map[string]uint64) []string {
		return slices.Sorted(func(yield func(string) bool) {
			for k, at := range m {
				if at > n && !yield(k) {
					return
				}
			}
		})
	}
	out.Paths, out.IDs, out.Twice, out.All = after(j.paths), after(j.ids), after(j.twice), n < j.floor
	return out
}

// begin notes the paths that differ from the base at the start and are no Markdown: a rescan after lost events must name
// them again, for they may have their old bytes then. They are no change yet.
func (x *Index) begin(moved []string) {
	for _, p := range moved {
		if !markdown(p) {
			x.journal.paths[p] = 0
		}
	}
}

// idsMoved notes the IDs of es that came or went: call it before a change of the entries es, and the function that it
// gives after the change. The caller holds the write lock.
func (x *Index) idsMoved(es []*Entry) (after func()) {
	held, named := map[string]bool{}, map[string][]string{}
	for _, e := range es {
		if e == nil {
			continue
		}
		for _, id := range e.defines() {
			held[id] = len(x.ids[id]) > 0
		}
		if e.names() {
			id := vc.NormalID(e.Named)
			named[id] = slices.Clone(x.items[id])
		}
	}
	return func() {
		x.journal.n++
		for id, was := range held {
			if was != (len(x.ids[id]) > 0) {
				x.journal.ids[id] = x.journal.n
			}
		}
		for id, was := range named {
			if now := x.items[id]; max(len(was), len(now)) > 1 && !slices.Equal(was, now) {
				x.journal.twice[id] = x.journal.n
			}
		}
	}
}

// since answers files/since.
func (s *Server) since(r *msg.Request) ([]msg.Message, error) {
	if err := args(r, nil, []string{FieldMark}); err != nil {
		return nil, err
	}
	mark, _ := r.Args[FieldMark].(string)
	ch := s.x.Since(mark)
	ps := ch.Paths
	if ch.New { // each file may have changed: what this process had to open, it changed since the last run
		ps = filerules.Of(s.tree).Opened()
	}
	ch.Files = filerules.Of(s.tree).Share(ps)
	return Record(SinceName, ch)
}

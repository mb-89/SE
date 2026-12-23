package retro

import (
	"cmp"
	"slices"
	"strings"
)

// Script is one ad hoc script that came into the repository since the last retro (F22.i): its place, the work that ran it, and
// whether its output stands beside it.
type Script struct {
	Path   string
	Work   []string // the folders of docs/scripts that hold a script of this name: the branches, or the days
	Output bool
}

// Disposition is what becomes of a script, once the person says yes.
type Disposition string

const (
	Promote Disposition = "promote" // it becomes a tool
	Freeze  Disposition = "freeze"  // it stays as it is, as evidence
	Drop    Disposition = "drop"    // it leaves the repository
)

// Disposed is a script with the one disposition that the retro proposes, and why.
type Disposed struct {
	Script
	Disposition Disposition
	Reason      string
}

// Dispositions proposes exactly one disposition for each script, sorted by path. The first rule that fits holds: what several
// pieces of work ran is worth a tool; a script with its output is evidence; one with no output proves nothing.
func Dispositions(scripts []Script) []Disposed {
	var out []Disposed
	for _, s := range scripts {
		d := Disposed{s, Drop, "it kept no output, so it is no evidence"}
		switch {
		case len(s.Work) > 1:
			d.Disposition, d.Reason = Promote, count(len(s.Work), "piece", "pieces")+" of work ran it: "+strings.Join(s.Work, ", ")
		case s.Output:
			d.Disposition, d.Reason = Freeze, "one piece of work ran it, and its output is beside it"
		}
		out = append(out, d)
	}
	slices.SortFunc(out, func(a, b Disposed) int { return cmp.Compare(a.Path, b.Path) })
	return out
}

// action is what the yes of the person does with the script.
func (d Disposed) action() string {
	return "on your yes, " + string(d.Disposition) + " it: " + map[Disposition]string{
		Promote: "build one tool for it, then remove the script",
		Freeze:  "leave it as it is, and change it no more",
		Drop:    code("git rm " + d.Path),
	}[d.Disposition]
}

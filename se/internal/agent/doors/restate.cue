// The restate rule of AB4.3: which state the agent gets back after a compaction or a resume, in which order, how
// much, and in which words. Go only reads the hub and fills `in` (the person's rule: where CUE gives the logic, use
// CUE). No settings values (the person, at bless).
import (
	"list"
	"strings"
)

in: {
	source:  "compact" | "resume"
	package: string | *""
	// known: a writer of work/state or of a findings value answered
	known: bool
	// state: the work/state message; its values hold the step, the out-of-date steps and Q
	state?: values: {
		step?:        string
		out_of_date?: [...string]
		Q?:           _
		...
	}
	findings: *[] | [...{
		rule:     string
		severity: string
		path?:    string
		line?:    int
		...
	}]
}

// #cut cuts s to n characters, the last one "…" (AB4 open point 1: under 200 tokens).
#cut: {
	s:   string
	n:   int
	_r:  strings.Runes(s)
	out: [if len(_r) > n {strings.SliceRunes(s, 0, n-1) + "…"}, s][0]
}

// #more joins the first n of xs with sep and counts the rest.
#more: {
	xs:  [...string]
	n:   int
	sep: string
	out: [
		if len(xs) > n {strings.Join(list.Slice(xs, 0, n), sep) + sep + "and \(len(xs)-n) more"},
		strings.Join(xs, sep),
	][0]
}

_rank: {critical: 0, error: 1}

_open: [for f in in.findings if _rank[f.severity] != _|_ {
	rank: _rank[f.severity]
	rule: f.rule
	where: [
		if f.path != _|_ if f.line != _|_ if f.line > 0 {"\(f.path):\(f.line)"},
		if f.path != _|_ {
			// TODO(cue-fix): under the old semantics the embedding below closed the
			// enclosing struct when the comprehension fired; it no longer does.
			f.path...
		},
		"",
	][0]
}]

_sorted: list.Sort(_open, {
	x:    _
	y:    _
	less: x.rank < y.rank || (x.rank == y.rank && (x.rule < y.rule || (x.rule == y.rule && x.where < y.where)))
})

_head: "[SE] state after " + {compact: "compaction", resume: "resume"}[in.source]
_tail: [
	if in.package != "" {"package " + (#cut & {
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		s: in.package...
		n: 40
	}).out},
	if !in.known {"not known"},
	if !in.known {"remedy: run se once in the project to start SE's elements"},
]

_step: string | *""
if in.state != _|_ if in.state.values.step != _|_ {
	// NOTE(cue-fix): the spread operator below may not be needed: it only matters
	// if the value is a closed struct, or closes a nested struct at a path which
	// the enclosing struct also declares.
	_step: in.state.values.step...
}
_ood: [...string] | *[]
if in.state != _|_ if in.state.values.out_of_date != _|_ {
	// NOTE(cue-fix): the spread operator below may not be needed: it only matters
	// if the value is a closed struct, or closes a nested struct at a path which
	// the enclosing struct also declares.
	_ood: in.state.values.out_of_date...
}
_where: [
	if _step != "" {"step: " + (#cut & {
		// NOTE(cue-fix): the spread operator below may not be needed: it only matters
		// if the value is a closed struct, or closes a nested struct at a path which
		// the enclosing struct also declares.
		s: _step...
		n: 120
	}).out},
	if len(_ood) > 0 {"out of date: " + (#more & {
		xs: [for o in _ood {
			// TODO(cue-fix): under the old semantics the embedding below closed the
			// enclosing struct when the comprehension fired; it no longer does.
			(#cut & {
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				s: o...
				n: 20
			}).out...
		}], n: 5, sep: ", "
	}).out},
]

_q: [if in.state != _|_ if in.state.values.Q != _|_ if (in.state.values.Q & int) != _|_ if in.state.values.Q > 0 {
	// TODO(cue-fix): under the old semantics the embedding below closed the
	// enclosing struct when the comprehension fired; it no longer does.
	in.state.values.Q...
}]

out: lines: [
	_head + [if len(_tail) > 0 {": " + strings.Join(_tail, "; ")}, ""][0],
	if len(_where) > 0 {strings.Join(_where, "; ")},
	for q in _q {"waiting for you: \(q) " + [if q == 1 {"item"}, "items"][0]},
	if len(_sorted) > 0 {"open: " + (#more & {
		xs: [for f in _sorted {
			"\([for k, v in _rank if v == f.rank {
				// TODO(cue-fix): under the old semantics the embedding below closed the
				// enclosing struct when the comprehension fired; it no longer does.
				k...
			}][0]) " + (#cut & {
				// NOTE(cue-fix): the spread operator below may not be needed: it only matters
				// if the value is a closed struct, or closes a nested struct at a path which
				// the enclosing struct also declares.
				s: f.rule...
				n: 40
			}).out +
				[if f.where != "" {" " + (#cut & {
					// NOTE(cue-fix): the spread operator below may not be needed: it only matters
					// if the value is a closed struct, or closes a nested struct at a path which
					// the enclosing struct also declares.
					s: f.where...
					n: 60
				}).out}, ""][0]
		}]
		n:   3
		sep: "; "
	}).out},
]

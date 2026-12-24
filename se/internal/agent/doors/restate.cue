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
	// known: a writer of work/state answered, or each writer of findings, or there is a finding
	known: bool
	// state: the work/state message; its values hold the step, the out-of-date steps and Q
	state: values: {step: string | *"", out_of_date: [...string] | *[], Q: _ | *0, ...}
	// age: how old Q is, such as "Q is 4 days old"; "" when not known
	age:      string | *""
	findings: *[] | [...{rule: string, severity: string, path: string | *"", line: int | *0, ...}]
}

// #cut cuts s to n characters, the last one "…" (AB4 open point 1: under 200 tokens).
#cut: {
	s:   string
	n:   int
	out: [if len(strings.Runes(s)) > n {strings.SliceRunes(s, 0, n-1) + "…"}, s][0]
}

// #more joins the first n of xs with sep and counts the rest.
#more: {
	xs:  [...string]
	n:   int
	sep: string
	out: strings.Join([for i, x in xs if i < n {x}, if len(xs) > n {"and \(len(xs)-n) more"}], sep)
}

// severities ranks the severities that the agent gets back. Go hands the rule no other finding: a project has
// thousands, and the rule takes seconds for them.
severities: {critical: 0, error: 1}

_open: [for f in in.findings if severities[f.severity] != _|_ {
	severity: f.severity
	rule:     f.rule
	where:    [if f.path != "" && f.line > 0 {"\(f.path):\(f.line)"}, f.path][0]
}]

_sorted: list.Sort(_open, {
	x:     _
	y:     _
	_rank: severities[x.severity] - severities[y.severity]
	less:  _rank < 0 || (_rank == 0 && (x.rule < y.rule || (x.rule == y.rule && x.where < y.where)))
})

_head: "[SE] state after " + {compact: "compaction", resume: "resume"}[in.source]
_tail: [
	if in.package != "" {"package " + (#cut & {s: in.package, n: 40}).out},
	if !in.known {"not known"},
	if !in.known {"remedy: run se once in the project to start SE's elements"},
]

_now: in.state.values
_where: [
	if _now.step != "" {"step: " + (#cut & {s: _now.step, n: 120}).out},
	if len(_now.out_of_date) > 0 {"out of date: " + (#more & {xs: [for o in _now.out_of_date {(#cut & {s: o, n: 20}).out}], n: 5, sep: ", "}).out},
]

// _q is Q, when somebody waits; it is "?" while nobody knows it.
_q: [if (_now.Q & int) != _|_ if _now.Q > 0 {_now.Q}]

// _shown gives an open finding in words.
_shown: [for f in _sorted {
	f.severity + " " + (#cut & {s: f.rule, n: 40}).out + [if f.where != "" {" " + (#cut & {s: f.where, n: 60}).out}, ""][0]
}]

out: lines: [
	_head + [if len(_tail) > 0 {": " + strings.Join(_tail, "; ")}, ""][0],
	if len(_where) > 0 {strings.Join(_where, "; ")},
	for q in _q {"waiting for you: \(q) " + [if q == 1 {"item"}, "items"][0] + [if in.age != "" {" (\(in.age))"}, ""][0]},
	if len(_shown) > 0 {"open: " + (#more & {xs: _shown, n: 3, sep: "; "}).out},
]
